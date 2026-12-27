[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$Stage,
    [Parameter(Mandatory = $true)][string]$WorkRoot,
    [Parameter(Mandatory = $true)][string]$CMake
)

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$source = Join-Path $PSScriptRoot '../../tests/autolib/clean-zlmediakit'
$windows = (Get-Content (Join-Path $PSScriptRoot '../ci-tools.json') -Raw | ConvertFrom-Json).production.windows
$Stage = (Resolve-Path $Stage).Path
$WorkRoot = (Resolve-Path -LiteralPath $WorkRoot).Path

function Import-SdkArchive($Name, $Root) {
    $archive = Join-Path $Stage "packaged/$Name/$Name"
    $record = (Get-Content (Join-Path $Stage 'results/windows-x86_64.json') -Raw | ConvertFrom-Json).packages |
        Where-Object { $_.record.archive.name -eq $Name }
    if ($record.status -ne 'staged' -or (Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash -ne $record.record.archive.sha256) {
        throw "Archive differs from the staged package: $Name"
    }
    New-Item -ItemType Directory -Path $Root | Out-Null
    Copy-Item -LiteralPath (Join-Path $Stage 'install/autolib.cmake'), (Join-Path $Stage 'install/autolib-importer-windows-x86_64.exe') -Destination $Root
    Push-Location -LiteralPath $Root
    try {
        & $CMake -E tar xf $archive
    } finally {
        Pop-Location
    }
}

$zlmediakit = Join-Path $WorkRoot 'zlmediakit-sdk'
$libsrtp = Join-Path $WorkRoot 'libsrtp-sdk'
Import-SdkArchive 'zlmediakit-0629d2ad72cd-windows-x86_64.tar.zst' $zlmediakit
Import-SdkArchive 'libsrtp-2.8.3-windows-x86_64.tar.zst' $libsrtp

Remove-Item Env:OPENSSL_ROOT_DIR, Env:OpenSSL_DIR, Env:CMAKE_PREFIX_PATH, Env:PKG_CONFIG_PATH -ErrorAction SilentlyContinue
$env:PATH = ($env:PATH -split ';' | Where-Object { $_ -notmatch '(?i)openssl|vcpkg|msys64' }) -join ';'
$excluded = @(
    (Join-Path $env:ProgramFiles 'OpenSSL-Win64'),
    (Join-Path $env:ProgramFiles 'OpenSSL'),
    (Join-Path $env:SystemDrive 'OpenSSL-Win64'),
    (Join-Path $env:SystemDrive 'vcpkg')
) -join ';'
$configure = @('-S', $source, '-G', $windows.generator, '-A', $windows.platform, '-T', $windows.toolset,
    "-DCMAKE_GENERATOR_INSTANCE=$env:AUTOLIB_WINDOWS_VS_INSTANCE", "-DCMAKE_MSVC_RUNTIME_LIBRARY=$($windows.runtime)",
    '-DCMAKE_FIND_USE_PACKAGE_REGISTRY=FALSE', '-DCMAKE_FIND_USE_SYSTEM_PACKAGE_REGISTRY=FALSE',
    "-DCMAKE_IGNORE_PREFIX_PATH=$excluded")

$build = Join-Path $WorkRoot 'zlmediakit-build'
& $CMake @configure -B $build "-DSDK_ROOT=$zlmediakit"
& $CMake --build $build --config Release
$dll = Join-Path $zlmediakit 'zlmediakit/0629d2ad72cd/bin/mk_api.dll'
$oldPath = $env:PATH
try {
    $env:PATH = "$(Split-Path -Parent $dll);$oldPath"
    & (Join-Path $build 'Release/probe.exe') $dll
} finally {
    $env:PATH = $oldPath
}

$PSNativeCommandUseErrorActionPreference = $false
$output = & $CMake @configure -B (Join-Path $WorkRoot 'libsrtp-build') "-DSDK_ROOT=$libsrtp" -DLIBSRTP_PROBE=ON 2>&1 | Out-String
if ($LASTEXITCODE -eq 0 -or $output -notmatch 'Could NOT find OpenSSL') {
    throw "Expected the libSRTP import to fail for missing OpenSSL development files: $output"
}
Write-Output $output
