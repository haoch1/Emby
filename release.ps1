[CmdletBinding(DefaultParameterSetName = 'LocalKey')]
param(
    [Parameter(Mandatory, ParameterSetName = 'LocalKey')] [string]$KeyPath,
    [Parameter(Mandatory, ParameterSetName = 'CIKey')] [switch]$SigningSeedFromEnvironment,
    [string]$OutputDirectory = 'dist',
    [string]$GoExe = 'go',
    [string]$Version,
    [string]$Repository = 'haoch1/Emby',
    [switch]$SkipFrontend,
    [switch]$Packaged
)

$ErrorActionPreference = 'Stop'
$root = $PSScriptRoot
$localGo = Join-Path (Split-Path -Parent $root) '.tools\go1.26.11\go\bin'
if (Test-Path -LiteralPath (Join-Path $localGo 'go.exe')) {
    $env:PATH = "$localGo;$env:PATH"
}
$env:CGO_ENABLED = '0'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'

if ($SigningSeedFromEnvironment) {
    if (-not $env:EMBY_UPDATE_SIGNING_SEED) { throw 'Configure the EMBY_UPDATE_SIGNING_SEED release secret.' }
    $signArgs = @('sign-env')
} else {
    $signArgs = @('sign', (Resolve-Path -LiteralPath $KeyPath).Path)
}
if (-not $Version) {
    $Version = (Get-Content -LiteralPath (Join-Path $root 'frontend\package.json') -Raw | ConvertFrom-Json).version
}
if (-not [IO.Path]::IsPathRooted($OutputDirectory)) { $OutputDirectory = Join-Path $root $OutputDirectory }
$releaseDir = (New-Item -ItemType Directory -Path $OutputDirectory -Force).FullName
$portableManifest = Join-Path $releaseDir 'update-portable-v2.json'
$zipName = 'Emby-windows-amd64-portable.zip'
$portable = Join-Path $releaseDir $zipName
$checksums = Join-Path $releaseDir 'SHA256SUMS.txt'
if (Test-Path -LiteralPath $portableManifest) { throw "Release manifest already exists: $portableManifest" }

if (-not $Packaged) {
    & (Join-Path $root 'build.ps1') -GoExe $GoExe -OutputDirectory $releaseDir -Version $Version -SkipFrontend:$SkipFrontend
}
$hash = (Get-FileHash -LiteralPath $portable -Algorithm SHA256).Hash.ToLowerInvariant()
if ((Get-Content -LiteralPath $checksums -Raw).Trim() -cne "$hash  $zipName") {
    throw 'The portable archive does not match SHA256SUMS.txt.'
}
$publicKey = Join-Path $root 'update_public_key.txt'
Push-Location $root
try {
    & $GoExe run ./cmd/embysign @signArgs $publicKey $Repository $Version $portable $portableManifest
    if ($LASTEXITCODE -ne 0) { throw 'Portable update signing failed.' }
} finally {
    Pop-Location
}
Get-Item -LiteralPath $portable, $checksums, $portableManifest
