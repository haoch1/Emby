package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"debug/pe"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"emby/internal/appupdate"
	"emby/internal/mpv"
	"emby/internal/protected"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 3 && args[0] == "init" {
		return initialise(args[1], args[2])
	}
	if len(args) == 7 && args[0] == "sign" {
		return sign(args[1], args[2], args[3], args[4], args[5], args[6])
	}
	if len(args) == 6 && args[0] == "sign-env" {
		value := strings.TrimSpace(os.Getenv("EMBY_UPDATE_SIGNING_SEED"))
		seed, err := base64.StdEncoding.Strict().DecodeString(value)
		defer clear(seed)
		if err != nil || len(seed) != ed25519.SeedSize || base64.StdEncoding.EncodeToString(seed) != value {
			return errors.New("EMBY_UPDATE_SIGNING_SEED must contain a base64-encoded Ed25519 seed")
		}
		key := ed25519.NewKeyFromSeed(seed)
		defer clear(key)
		return signArtifact(key, args[1], args[2], args[3], args[4], args[5])
	}
	if len(args) == 2 && args[0] == "inspect-libmpv" {
		return inspectLibmpv(args[1])
	}
	return errors.New("embysign init <私钥文件> <公钥文件> | embysign sign <私钥文件> <公钥文件> <仓库> <版本> <便携 ZIP> <清单> | embysign sign-env <公钥文件> <仓库> <版本> <便携 ZIP> <清单> | embysign inspect-libmpv <DLL>")
}

func initialise(secretPath, publicPath string) error {
	key, err := readKey(secretPath)
	if errors.Is(err, os.ErrNotExist) {
		if _, err := os.Stat(publicPath); !errors.Is(err, os.ErrNotExist) {
			return errors.New("已有发布公钥，请找回对应的私钥")
		}
		_, key, err = ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return err
		}
		defer clear(key)
		ciphertext, err := protected.Protect(key)
		if err != nil {
			return err
		}
		if err := writeNew(secretPath, ciphertext); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	defer clear(key)

	public := base64.StdEncoding.EncodeToString(key.Public().(ed25519.PublicKey))
	current, err := os.ReadFile(publicPath)
	if err == nil && strings.TrimSpace(string(current)) == public {
		return nil
	}
	if err == nil {
		return errors.New("本机私钥与已有发布公钥不匹配")
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return writeNew(publicPath, []byte(public+"\n"))
}

func sign(secretPath, publicPath, repo, version, archive, manifest string) error {
	key, err := readKey(secretPath)
	if err != nil {
		return err
	}
	defer clear(key)
	return signArtifact(key, publicPath, repo, version, archive, manifest)
}

func signArtifact(key ed25519.PrivateKey, publicPath, repo, version, artifact, manifest string) error {
	if filepath.Base(artifact) != appupdate.PortableAsset {
		return fmt.Errorf("release asset must be named %s", appupdate.PortableAsset)
	}
	text, err := os.ReadFile(publicPath)
	if err != nil {
		return err
	}
	public, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(text)))
	if err != nil || !bytes.Equal(public, key.Public().(ed25519.PublicKey)) {
		return errors.New("用于签名的私钥必须与应用内置的公钥匹配")
	}
	file, err := os.Open(artifact)
	if err != nil {
		return err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	data, err := appupdate.BuildPortableManifest(repo, version, key, file, info.Size())
	if err != nil {
		return err
	}
	return writeNew(manifest, data)
}

func inspectLibmpv(dllPath string) error {
	dll, err := pe.Open(dllPath)
	if err != nil {
		return err
	}
	defer dll.Close()
	if dll.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || dll.Characteristics&pe.IMAGE_FILE_DLL == 0 {
		return errors.New("libmpv-2.dll is not an AMD64 Windows DLL")
	}
	if _, ok := dll.OptionalHeader.(*pe.OptionalHeader64); !ok {
		return errors.New("libmpv-2.dll has no PE32+ optional header")
	}
	symbols, err := dll.ImportedSymbols()
	if err != nil {
		return err
	}
	dependencies := make(map[string]bool)
	for _, symbol := range symbols {
		if _, name, ok := strings.Cut(symbol, ":"); ok {
			dependencies[strings.ToLower(name)] = true
		}
	}
	var names []string
	for name := range dependencies {
		names = append(names, name)
	}
	slices.Sort(names)
	if err := os.Setenv("EMBY_LIBMPV_PATH", dllPath); err != nil {
		return err
	}
	caps := mpv.Probe()
	if !caps.Available() {
		return fmt.Errorf("libmpv loader check: %s", caps.Error)
	}
	fmt.Printf("libmpv Windows AMD64 API %d.%d; imports: %s\n", caps.APIVersion>>16, caps.APIVersion&0xffff, strings.Join(names, ", "))
	return nil
}

func readKey(path string) (ed25519.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	plain, err := protected.Unprotect(data)
	if err != nil {
		return nil, errors.New("当前 Windows 用户无法读取发布私钥")
	}
	if len(plain) != ed25519.PrivateKeySize {
		clear(plain)
		return nil, errors.New("发布私钥格式无效")
	}
	return ed25519.PrivateKey(plain), nil
}

func writeNew(path string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(content)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		_ = os.Remove(path)
		return err
	}
	return nil
}
