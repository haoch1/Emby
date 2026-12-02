[CmdletBinding()]
param(
    [string]$GoExe = 'go',
    [string]$OutputDirectory = 'dist',
    [string]$Version,
    [string]$CacheDirectory,
    [switch]$SkipFrontend
)

$ErrorActionPreference = 'Stop'
$sourceRoot = $PSScriptRoot
$localGo = Join-Path (Split-Path -Parent $sourceRoot) '.tools\go1.26.11\go\bin'
if (Test-Path -LiteralPath (Join-Path $localGo 'go.exe')) {
    $env:PATH = "$localGo;$env:PATH"
}
$env:CGO_ENABLED = '0'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'

if (-not [IO.Path]::IsPathRooted($OutputDirectory)) {
    $OutputDirectory = Join-Path $sourceRoot $OutputDirectory
}
$dist = (New-Item -ItemType Directory -Path $OutputDirectory -Force).FullName
$distItem = Get-Item -LiteralPath $dist
if ($distItem.Attributes -band [IO.FileAttributes]::ReparsePoint) {
    throw 'The portable output directory must not be a junction or symbolic link.'
}
if (-not $CacheDirectory) { $CacheDirectory = Join-Path $dist '.cache' }
elseif (-not [IO.Path]::IsPathRooted($CacheDirectory)) { $CacheDirectory = Join-Path $sourceRoot $CacheDirectory }
$cache = (New-Item -ItemType Directory -Path $CacheDirectory -Force).FullName

if (-not $Version) {
    $Version = (Get-Content -LiteralPath (Join-Path $sourceRoot 'frontend\package.json') -Raw | ConvertFrom-Json).version
}
if ($Version -notmatch '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$') {
    throw 'Version must be MAJOR.MINOR.PATCH.'
}

$archiveName = 'libmpv-v0.42.0-x86_64-w64-mingw32-lgpl.zip'
$archiveURL = "https://github.com/mpv-player/mpv/releases/download/v0.42.0/$archiveName"
$archiveSHA256 = '8e5f77430efc53ef175804ba6618527e3af0448a0dcabf04d3cc72659d1a6fce'
$archive = Join-Path $cache $archiveName
function Test-LibmpvHash([string]$Path) {
    return (Test-Path -LiteralPath $Path -PathType Leaf) -and
        (Get-FileHash -LiteralPath $Path -Algorithm SHA256).Hash -eq $archiveSHA256
}

function Get-VerifiedLibmpvArchive {
    if (-not (Test-LibmpvHash $archive)) {
        $download = Join-Path $cache ".$archiveName.$([Guid]::NewGuid().ToString('N')).download"
        try {
            Invoke-WebRequest -Uri $archiveURL -UseBasicParsing -OutFile $download
            if (-not (Test-LibmpvHash $download)) { throw "SHA-256 mismatch for $archiveName." }
            Move-Item -LiteralPath $download -Destination $archive -Force
        } finally {
            if (Test-Path -LiteralPath $download) { Remove-Item -LiteralPath $download -Force }
        }
    }
    if (-not (Test-LibmpvHash $archive)) { throw "SHA-256 mismatch for cached $archiveName." }
}

if (-not $SkipFrontend) {
    Push-Location (Join-Path $sourceRoot 'frontend')
    try {
        npm.cmd ci --no-audit --no-fund
        if ($LASTEXITCODE -ne 0) { throw 'Frontend dependency installation failed.' }
        npm.cmd run check
        if ($LASTEXITCODE -ne 0) { throw 'Frontend validation failed.' }
        npm.cmd run build
        if ($LASTEXITCODE -ne 0) { throw 'Frontend build failed.' }
    } finally {
        Pop-Location
    }
}

Add-Type -AssemblyName System.IO.Compression.FileSystem
Add-Type -AssemblyName System.IO.Compression
$staging = (New-Item -ItemType Directory -Path (Join-Path $dist ".build-$([Guid]::NewGuid().ToString('N'))")).FullName
$portableZip = 'Emby-windows-amd64-portable.zip'
$stageEmby = Join-Path $staging 'Emby'
$stageRuntime = Join-Path $stageEmby 'runtime'
$stageExe = Join-Path $stageEmby 'Emby.exe'
$stageDLL = Join-Path $stageRuntime 'libmpv-2.dll'
$stageLicenses = Join-Path $stageRuntime 'LICENSES'
$finalEmby = Join-Path $dist 'Emby'
$finalExe = Join-Path $finalEmby 'Emby.exe'
$finalRuntime = Join-Path $finalEmby 'runtime'
$preserveStaging = $false

try {
    New-Item -ItemType Directory -Path $stageLicenses -Force | Out-Null
    Push-Location $sourceRoot
    try {
        # Keep the generated source images in staging so the build never edits assets/.
        & $GoExe run ./cmd/genwinres -version $Version -out rsrc_windows_amd64.syso `
            -icon (Join-Path $staging 'emby.ico') -png (Join-Path $staging 'emby.png')
        if ($LASTEXITCODE -ne 0) { throw 'Windows resource generation failed.' }
        $ldflags = "-s -w -H windowsgui -X main.appVersion=$Version -X emby/internal/media.ClientVersion=$Version"
        & $GoExe build -trimpath -ldflags $ldflags -o $stageExe .
        if ($LASTEXITCODE -ne 0) { throw 'Windows build failed.' }
    } finally {
        Pop-Location
    }

    Get-VerifiedLibmpvArchive
    $zip = [IO.Compression.ZipFile]::OpenRead($archive)
    try {
        $dllEntries = @($zip.Entries | Where-Object { $_.Name -ceq 'libmpv-2.dll' })
        $licenseEntries = @($zip.Entries | Where-Object { $_.Name -ceq 'LICENSE.LGPL' })
        if ($dllEntries.Count -ne 1 -or $licenseEntries.Count -ne 1) {
            throw 'The libmpv archive must contain exactly one DLL and LGPL license.'
        }
        [IO.Compression.ZipFileExtensions]::ExtractToFile($dllEntries[0], $stageDLL)
        [IO.Compression.ZipFileExtensions]::ExtractToFile($licenseEntries[0], (Join-Path $stageLicenses 'LICENSE.LGPL'))
    } finally {
        $zip.Dispose()
    }
    Push-Location $sourceRoot
    try {
        & $GoExe run ./cmd/embysign inspect-libmpv $stageDLL
        if ($LASTEXITCODE -ne 0) { throw 'libmpv PE, export, or dependency checks failed.' }
    } finally {
        Pop-Location
    }

    $stagedZip = Join-Path $staging $portableZip
    $zipStream = [IO.File]::Open($stagedZip, [IO.FileMode]::CreateNew)
    try {
        $package = [IO.Compression.ZipArchive]::new($zipStream, [IO.Compression.ZipArchiveMode]::Create, $true)
        try {
            foreach ($file in (Get-ChildItem -LiteralPath $stageEmby -File -Recurse | Sort-Object FullName)) {
                $relative = $file.FullName.Substring($stageEmby.Length + 1).Replace('\', '/')
                [IO.Compression.ZipFileExtensions]::CreateEntryFromFile($package, $file.FullName, "Emby/$relative",
                    [IO.Compression.CompressionLevel]::Optimal) | Out-Null
            }
        } finally {
            $package.Dispose()
        }
    } finally {
        $zipStream.Dispose()
    }
    $checksum = (Get-FileHash -LiteralPath $stagedZip -Algorithm SHA256).Hash.ToLowerInvariant()
    $stagedChecksums = Join-Path $staging 'SHA256SUMS.txt'
    "$checksum  $portableZip" | Set-Content -LiteralPath $stagedChecksums -Encoding ascii

    if (Test-Path -LiteralPath $finalEmby) {
        $existing = Get-Item -LiteralPath $finalEmby
        if (-not $existing.PSIsContainer -or ($existing.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
            throw 'Existing portable folder must be a regular directory.'
        }
        foreach ($item in (Get-ChildItem -LiteralPath $finalEmby -Force)) {
            if ($item.Name -notin 'Emby.exe', 'runtime', 'data') { throw "Unexpected portable root entry: $($item.Name)" }
            if ($item.Name -ne 'data' -and ($item.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
                throw "Portable output entry is a junction or symbolic link: $($item.Name)"
            }
        }
        $oldExe = Join-Path $staging 'old.exe'
        $oldRuntime = Join-Path $staging 'old-runtime'
        $installedExe = $false
        $installedRuntime = $false
        try {
            if (Test-Path -LiteralPath $finalRuntime) { Move-Item -LiteralPath $finalRuntime -Destination $oldRuntime }
            if (Test-Path -LiteralPath $finalExe) { Move-Item -LiteralPath $finalExe -Destination $oldExe }
            Move-Item -LiteralPath $stageRuntime -Destination $finalRuntime
            $installedRuntime = $true
            Move-Item -LiteralPath $stageExe -Destination $finalExe
            $installedExe = $true
        } catch {
            $buildError = $_
            try {
                if ($installedExe) { Move-Item -LiteralPath $finalExe -Destination $stageExe }
                if ($installedRuntime) { Move-Item -LiteralPath $finalRuntime -Destination $stageRuntime }
                if (Test-Path -LiteralPath $oldExe) { Move-Item -LiteralPath $oldExe -Destination $finalExe }
                if (Test-Path -LiteralPath $oldRuntime) { Move-Item -LiteralPath $oldRuntime -Destination $finalRuntime }
            } catch {
                $preserveStaging = $true
                throw "Unable to restore the previous portable output. Backups are in $staging. $_"
            }
            throw $buildError
        }
    } else {
        Move-Item -LiteralPath $stageEmby -Destination $finalEmby
    }
    Move-Item -LiteralPath $stagedZip -Destination (Join-Path $dist $portableZip) -Force
    Move-Item -LiteralPath $stagedChecksums -Destination (Join-Path $dist 'SHA256SUMS.txt') -Force
    Get-Item -LiteralPath $finalExe, (Join-Path $dist $portableZip), (Join-Path $dist 'SHA256SUMS.txt')
} finally {
    if (-not $preserveStaging -and (Test-Path -LiteralPath $staging)) {
        $resolved = (Resolve-Path -LiteralPath $staging).ProviderPath
        if ((Split-Path -Parent $resolved) -ne $dist -or (Split-Path -Leaf $resolved) -notmatch '^\.build-[0-9a-f]{32}$') {
            throw "Invalid build cleanup path: $resolved"
        }
        Remove-Item -LiteralPath $resolved -Recurse -Force
    }
}
