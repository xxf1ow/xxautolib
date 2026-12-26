[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$WorkRoot,
    [Parameter(Mandatory = $true)][string]$VSInstance
)

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$vcpkgCommit = '9967a8eb5f4f5cd7be2b6717d31ddb7ff84c4751'
$vcpkgHash = 'c770a86306dcf57a151e2bac2ff3ee62d3c18f3340524a986aec56005b1ac53b'
$dependencies = Join-Path $WorkRoot 'zlmediakit-dependencies'
$vcpkg = Join-Path $dependencies 'vcpkg'
$triplets = Join-Path $dependencies 'triplets'
$ports = Join-Path $dependencies 'ports'
New-Item -ItemType Directory -Force $vcpkg, $triplets | Out-Null
$archive = Join-Path $dependencies 'vcpkg.tar.gz'
Invoke-WebRequest -Uri "https://codeload.github.com/microsoft/vcpkg/tar.gz/$vcpkgCommit" -OutFile $archive -MaximumRetryCount 2
if ((Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash -ne $vcpkgHash) {
    throw 'vcpkg archive checksum mismatch.'
}
& tar.exe -xf $archive -C $vcpkg --strip-components=1

$env:VCPKG_DISABLE_METRICS = '1'
$env:VCPKG_MAX_CONCURRENCY = '4'
@(
    'set(VCPKG_TARGET_ARCHITECTURE x64)'
    'set(VCPKG_CRT_LINKAGE dynamic)'
    'set(VCPKG_LIBRARY_LINKAGE static)'
    'set(VCPKG_BUILD_TYPE release)'
    'set(VCPKG_PLATFORM_TOOLSET v142)'
    "set(VCPKG_VISUAL_STUDIO_PATH [==[$VSInstance]==])"
) | Set-Content (Join-Path $triplets 'zlm-x64.cmake')
& (Join-Path $vcpkg 'bootstrap-vcpkg.bat') -disableMetrics
& (Join-Path $vcpkg 'vcpkg.exe') install 'libsrtp[openssl]:zlm-x64' "--overlay-triplets=$triplets" "--x-install-root=$ports"

$prefix = Join-Path $ports 'zlm-x64'
Add-Content -LiteralPath $env:GITHUB_ENV -Value "AUTOLIB_ZLM_DEPENDENCY_ROOT=$prefix"
