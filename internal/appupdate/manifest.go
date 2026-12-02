package appupdate

import (
	"bufio"
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

const (
	PortableAsset         = "Emby-windows-amd64-portable.zip"
	PortableManifestAsset = "update-portable-v2.json"
	portableSchema        = 2
	maxArtifactSize       = 256 << 20
	maxManifestSize       = 16 << 10
	maxPEHeaderSize       = 64 << 10
)

type manifest struct {
	Schema            int    `json:"schema"`
	Repository        string `json:"repository"`
	Version           string `json:"version"`
	Platform          string `json:"platform"`
	Arch              string `json:"arch"`
	Asset             string `json:"asset"`
	Size              int64  `json:"size"`
	SHA256            string `json:"sha256"`
	ArtifactSignature string `json:"artifactSignature"`
	Signature         string `json:"signature"`
}

// BuildPortableManifest validates and signs the exact bytes of a portable ZIP.
func BuildPortableManifest(repository, version string, key ed25519.PrivateKey, archive io.ReaderAt, size int64) ([]byte, error) {
	if _, err := openPortableArchive(archive, size); err != nil {
		return nil, err
	}
	repository, err := canonicalRepository(repository)
	if err != nil {
		return nil, err
	}
	if _, ok := stableVersion(version); !ok {
		return nil, errors.New("release version must be a stable major.minor.patch version")
	}
	version = strings.TrimPrefix(version, "v")
	if len(key) != ed25519.PrivateKeySize {
		return nil, errors.New("invalid Ed25519 signing key")
	}
	canonicalKey := ed25519.NewKeyFromSeed(key[:ed25519.SeedSize])
	validKey := bytes.Equal(key, canonicalKey)
	clear(canonicalKey)
	if !validKey {
		return nil, errors.New("invalid Ed25519 signing key")
	}
	hash := sha256.New()
	written, err := io.Copy(hash, io.NewSectionReader(archive, 0, size))
	if err != nil {
		return nil, fmt.Errorf("read portable ZIP: %w", err)
	}
	if written != size {
		return nil, errors.New("portable ZIP size changed during signing")
	}
	digest := hash.Sum(nil)
	m := manifest{
		Schema: portableSchema, Repository: repository, Version: version, Platform: "windows", Arch: "amd64",
		Asset: PortableAsset, Size: size, SHA256: hex.EncodeToString(digest),
		ArtifactSignature: base64.StdEncoding.EncodeToString(ed25519.Sign(key, digest)),
	}
	m.Signature = base64.StdEncoding.EncodeToString(ed25519.Sign(key, manifestMessage(m)))
	return json.MarshalIndent(m, "", "  ")
}

func isWindowsAMD64PE(reader *bufio.Reader, dll bool) bool {
	const signatureAndCOFFSize = 24
	const minimalOptionalSize = 112 // PE32+ through NumberOfRvaAndSizes
	dos, err := reader.Peek(64)
	if err != nil || string(dos[:2]) != "MZ" {
		return false
	}
	peOffset := binary.LittleEndian.Uint32(dos[60:64])
	if peOffset < 64 || peOffset > maxPEHeaderSize-signatureAndCOFFSize-minimalOptionalSize {
		return false
	}
	header, err := reader.Peek(int(peOffset) + signatureAndCOFFSize + minimalOptionalSize)
	if err != nil {
		return false
	}
	pe := header[peOffset:]
	characteristics := binary.LittleEndian.Uint16(pe[22:24])
	return string(pe[:4]) == "PE\x00\x00" && binary.LittleEndian.Uint16(pe[4:6]) == 0x8664 &&
		binary.LittleEndian.Uint16(pe[6:8]) != 0 && binary.LittleEndian.Uint16(pe[20:22]) >= minimalOptionalSize &&
		characteristics&0x0002 != 0 && (characteristics&0x2000 != 0) == dll && binary.LittleEndian.Uint16(pe[24:26]) == 0x020b
}

func manifestMessage(m manifest) []byte {
	// Stable framing and a domain prefix distinguish metadata signatures
	// from the raw-digest signatures consumed by Wails.
	return []byte(fmt.Sprintf("emby-desktop/update-manifest/v%d\n%s\n%s\n%s\n%s\n%s\n%d\n%s\n%s\n",
		m.Schema, m.Repository, m.Version, m.Platform, m.Arch, m.Asset, m.Size, m.SHA256, m.ArtifactSignature))
}

func checkManifest(data []byte, repository, version string, size int64, publicKey ed25519.PublicKey) (*updater.Verification, error) {
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil || m.Schema != portableSchema ||
		m.Repository != repository || m.Version != version || m.Platform != "windows" || m.Arch != "amd64" ||
		m.Asset != PortableAsset || m.Size != size || m.Size <= 0 || m.Size > maxArtifactSize {
		return nil, errors.New("更新描述与发布文件不匹配")
	}
	digest, err := hex.DecodeString(m.SHA256)
	if err != nil || len(digest) != sha256.Size || hex.EncodeToString(digest) != m.SHA256 {
		return nil, errors.New("更新描述的文件摘要无效")
	}
	manifestSignature, err := decodeBase64(m.Signature, ed25519.SignatureSize)
	if err != nil || len(publicKey) != ed25519.PublicKeySize || !ed25519.Verify(publicKey, manifestMessage(m), manifestSignature) {
		return nil, errors.New("更新描述的签名无效")
	}
	artifactSignature, err := decodeBase64(m.ArtifactSignature, ed25519.SignatureSize)
	if err != nil || !ed25519.Verify(publicKey, digest, artifactSignature) {
		return nil, errors.New("更新文件的签名无效")
	}
	return &updater.Verification{
		DigestAlgo: "sha256", Digest: digest, SignatureAlgo: "ed25519", Signature: artifactSignature,
	}, nil
}

func decodeBase64(value string, size int) ([]byte, error) {
	raw, err := base64.StdEncoding.Strict().DecodeString(value)
	if err != nil || len(raw) != size || base64.StdEncoding.EncodeToString(raw) != value {
		return nil, errors.New("invalid signature encoding")
	}
	return raw, nil
}

func canonicalRepository(value string) (string, error) {
	owner, name, ok := strings.Cut(value, "/")
	if !ok || !validRepoPart(owner) || !validRepoPart(name) {
		return "", errors.New("更新仓库名称无效")
	}
	return strings.ToLower(owner + "/" + name), nil
}

func validRepoPart(value string) bool {
	return value != "" && len(value) <= 100 && value != "." && value != ".." && strings.IndexFunc(value, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("-_.", r))
	}) < 0
}

func stableVersion(version string) ([3]uint64, bool) {
	var result [3]uint64
	parts := strings.Split(strings.TrimPrefix(version, "v"), ".")
	if len(parts) != len(result) {
		return result, false
	}
	for i, part := range parts {
		n, err := strconv.ParseUint(part, 10, 64)
		if err != nil || strconv.FormatUint(n, 10) != part {
			return result, false
		}
		result[i] = n
	}
	return result, true
}
