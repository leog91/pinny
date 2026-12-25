#requires -Version 7.0
param(
    [string]$BloodExe = 'blood.exe',
    [string]$SourceArchive,
    [ValidateSet('UI', 'Win32')][string]$Variant = 'UI'
)

$ErrorActionPreference = 'Stop'
$version = '0.0.23'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$blood = (Get-Command $BloodExe -CommandType Application).Source
$reportedVersion = & $blood --version
if ($LASTEXITCODE -ne 0 -or $reportedVersion -notmatch "^blood $([regex]::Escape($version))\s") {
    throw "Pinny.Blood requires Blood $version. Found $reportedVersion"
}

$stage = Join-Path $repo 'dist/blood-build'
$native = Join-Path $repo 'dist/native'
New-Item -ItemType Directory -Force -Path $stage, $native | Out-Null
if (-not $SourceArchive) {
    $SourceArchive = Join-Path $stage "blood-$version.tar.gz"
    if (-not (Test-Path -LiteralPath $SourceArchive)) {
        $download = "$SourceArchive.download"
        & curl.exe -fsSL "https://codeload.github.com/anomalyco/blood/tar.gz/refs/tags/v$version" -o $download
        if ($LASTEXITCODE -ne 0) { throw 'Blood source download failed.' }
        Move-Item -LiteralPath $download -Destination $SourceArchive
    }
}
if ((Get-FileHash -LiteralPath $SourceArchive -Algorithm SHA256).Hash -ne
    '0C2FD699B09525D0CAE2F31167295BAEA5DD85DB3B13FD4337DB675C0CB7272C') {
    throw "Blood $version source archive checksum mismatch: $SourceArchive"
}

# Build inside the pinned upstream workspace so Blood UI and its sibling
# packages resolve together when building the UI variant.
$upstream = Join-Path $stage "blood-$version"
if (-not (Test-Path -LiteralPath (Join-Path $stage 'source-extracted'))) {
    & tar.exe -xf $SourceArchive -C $stage
    if ($LASTEXITCODE -ne 0) { throw 'Blood source extraction failed.' }
    New-Item -ItemType File -Path (Join-Path $stage 'source-extracted') | Out-Null
}
$folder = if ($Variant -eq 'Win32') { 'Pinny.BloodWin32' } else { 'Pinny.Blood' }
$package = if ($Variant -eq 'Win32') { 'pinny_blood_win32' } else { 'pinny_blood' }
$app = Join-Path $upstream "apps/$package"
New-Item -ItemType Directory -Force -Path $app | Out-Null
$sources = Get-ChildItem -LiteralPath (Join-Path $repo "Experiments/$folder") -File |
    Where-Object Extension -in @('.blood', '.c')
Copy-Item -LiteralPath $sources.FullName -Destination $app

$exe = Join-Path $native "$folder.exe"
Push-Location -LiteralPath $upstream
try {
    & $blood build "$package.main" --target windows-x64 --release -o $exe
    if ($LASTEXITCODE -ne 0) { throw "$folder build failed." }
} finally {
    Pop-Location
}
Write-Host "Built $exe"
