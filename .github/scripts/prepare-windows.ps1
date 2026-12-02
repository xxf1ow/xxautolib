[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$Config,
    [Parameter(Mandatory = $true)][string]$Plan,
    [Parameter(Mandatory = $true)][ValidateSet('windows-x86_64')][string]$Platform,
    [Parameter(Mandatory = $true)][string]$WorkRoot
)
$ErrorActionPreference = 'Stop'
$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '../..')).Path
$configPath = (Resolve-Path -LiteralPath $Config).Path
$planPath = (Resolve-Path -LiteralPath $Plan).Path
New-Item -ItemType Directory -Force -Path $WorkRoot | Out-Null
$WorkRoot = (Resolve-Path -LiteralPath $WorkRoot).Path
$configDocument = Get-Content -LiteralPath $configPath -Raw | ConvertFrom-Json
$planDocument = Get-Content -LiteralPath $planPath -Raw | ConvertFrom-Json
$platformPlan = @($planDocument.platforms | Where-Object id -eq $Platform)
if ($platformPlan.Count -ne 1) { throw "Plan must contain exactly one platform entry for $Platform." }

$cmakeVersion = [string]$configDocument.cmake.version
if ([string]::IsNullOrWhiteSpace($cmakeVersion)) {
    throw 'cmake.version is required.'
}
if ($configDocument.cmake.checksums_url -ne "https://github.com/Kitware/CMake/releases/download/v$cmakeVersion/cmake-$cmakeVersion-SHA-256.txt") {
    throw 'Configured CMake checksums URL does not match cmake.version.'
}
$asset = @($configDocument.cmake.assets | Where-Object platform -eq $Platform)
if ($asset.Count -ne 1 -or $asset[0].filename -ne "cmake-$cmakeVersion-windows-x86_64.zip" -or $asset[0].url -notmatch ('/cmake-' + [regex]::Escape($cmakeVersion) + '-windows-x86_64\.zip$')) {
    throw 'Configured Windows CMake asset is missing or inconsistent.'
}
$tools = Join-Path $WorkRoot 'ci-tools'
$bin = Join-Path $tools 'bin'
New-Item -ItemType Directory -Force -Path $bin | Out-Null
$archive = Join-Path $WorkRoot $asset[0].filename
Invoke-WebRequest -Uri $asset[0].url -OutFile $archive -MaximumRetryCount 2 -RetryIntervalSec 5
$actual = (Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash.ToLowerInvariant()
if ($actual -ne $asset[0].sha256) { throw "CMake SHA256 mismatch: $actual" }
Expand-Archive -LiteralPath $archive -DestinationPath $tools -Force
$cmakeDirName = [IO.Path]::GetFileNameWithoutExtension([string]$asset[0].filename)
$cmakeDir = Join-Path $tools $cmakeDirName
if (-not (Test-Path -LiteralPath $cmakeDir -PathType Container)) { throw 'Pinned CMake archive has unexpected contents.' }
$cmakeCommand = Join-Path $cmakeDir 'bin/cmake.exe'
$cmakeVersion = & $cmakeCommand --version | Select-Object -First 1
if ($cmakeVersion -ne "cmake version $($configDocument.cmake.version)") { throw "CMake version does not match configuration: $cmakeVersion" }

$vswhere = Join-Path ${env:ProgramFiles(x86)} 'Microsoft Visual Studio/Installer/vswhere.exe'
$vsRoot = & $vswhere -latest -version '[17.0,18.0)' -products '*' -requires Microsoft.VisualStudio.ComponentGroup.VC.Tools.142.x86.x64 -property installationPath
if ($LASTEXITCODE -ne 0 -or -not $vsRoot) { throw 'Windows CI requires Visual Studio 2022 with v142 x64 C++ tools.' }
$vcvars = Join-Path $vsRoot 'VC/Auxiliary/Build/vcvarsall.bat'
$bootstrap = Join-Path $tools 'autolib-msvc.cmd'
Set-Content -LiteralPath $bootstrap -Encoding Ascii -Value @(
    '@echo off'
    ('call "{0}" amd64 -vcvars_ver=14.29' -f $vcvars)
    'if errorlevel 1 exit /b %errorlevel%'
    'set'
)
Push-Location -LiteralPath $tools
try {
    $compilerEnvironment = & cmd.exe /d /c autolib-msvc.cmd
    if ($LASTEXITCODE -ne 0) { throw 'Could not initialize MSVC v142 (14.29) x64.' }
} finally {
    Pop-Location
}
$values = @{}
foreach ($line in $compilerEnvironment) {
    if ($line -match '^(INCLUDE|LIB|LIBPATH|PATH|VCToolsInstallDir|VCToolsVersion|VSINSTALLDIR)=(.+)$') {
        $values[$matches[1]] = $matches[2]
    }
}
foreach ($key in @('INCLUDE', 'LIB', 'LIBPATH', 'PATH', 'VCToolsInstallDir', 'VCToolsVersion', 'VSINSTALLDIR')) {
    if (-not $values[$key]) { throw "MSVC environment did not set $key." }
}
$cl = Join-Path $values['VCToolsInstallDir'] 'bin/Hostx64/x64/cl.exe'
$clBanner = (& $cl '/?' 2>&1 | Out-String)
$clVersion = [regex]::Match($clBanner, '\b[0-9]{2}\.[0-9]{2}\.[0-9]+(?:\.[0-9]+)?\b').Value
if ($values['VCToolsVersion'] -notmatch '^14\.29\.' -or $clVersion -notmatch '^19\.29\.') {
    throw "Expected MSVC 19.29.x. Detected cl.exe $clVersion and toolset $($values['VCToolsVersion']) at $cl."
}
[Console]::Error.WriteLine("Windows CI compiler: MSVC $clVersion ($cl)")
if ($env:GITHUB_ENV) {
    foreach ($key in @('INCLUDE', 'LIB', 'LIBPATH', 'VCToolsInstallDir', 'VCToolsVersion', 'VSINSTALLDIR')) {
        Add-Content -LiteralPath $env:GITHUB_ENV -Value "$key=$($values[$key])"
    }
    Add-Content -LiteralPath $env:GITHUB_ENV -Value "AUTOLIB_WINDOWS_VS_INSTANCE=$vsRoot"
}
if ($env:GITHUB_PATH) {
    $compilerDir = Split-Path -Parent $cl
    $nativeTools = @($values['PATH'] -split ';' | Where-Object { $_ -and $_ -ne $compilerDir -and $_ -notin ($env:PATH -split ';') })
    [array]::Reverse($nativeTools)
    foreach ($directory in $nativeTools) { Add-Content -LiteralPath $env:GITHUB_PATH -Value $directory }
    Add-Content -LiteralPath $env:GITHUB_PATH -Value $compilerDir
}

if (@($platformPlan[0].description.modules | Where-Object name -eq 'ffmpeg').Count -gt 0) {
    $msysRoot = Join-Path $env:SystemDrive 'msys64'
    $bash = Join-Path $msysRoot 'usr/bin/bash.exe'
    $make = Join-Path $msysRoot 'usr/bin/make.exe'
    if (-not (Test-Path -LiteralPath $bash)) { throw 'FFmpeg requires the MSYS2 Bash from the Windows CI image.' }
    if (-not (Test-Path -LiteralPath $make)) {
        & $bash -lc 'pacman -Sy --needed --noconfirm make' 2>&1 | ForEach-Object { [Console]::Error.WriteLine($_) }
        if ($LASTEXITCODE -ne 0) { throw 'MSYS2 GNU Make installation failed.' }
    }
    if (-not (Test-Path -LiteralPath $make)) { throw 'MSYS2 did not provide GNU Make.' }
    if ($env:GITHUB_ENV) { Add-Content -LiteralPath $env:GITHUB_ENV -Value "FFMPEG_MSYS2_ROOT=$msysRoot" }
}

$goSdkScript = Join-Path $repoRoot 'src/autolib-builder/go-sdk.cmake'
& $cmakeCommand -P $goSdkScript -- build -mod=readonly -trimpath -o (Join-Path $WorkRoot 'autolib-ci.exe') ./src/autolib-ci 2>&1 | ForEach-Object { [Console]::Error.WriteLine($_) }
if ($LASTEXITCODE -ne 0) { throw "Private Go SDK CI tool preparation failed: $LASTEXITCODE" }

if ($env:GITHUB_PATH) { Add-Content -LiteralPath $env:GITHUB_PATH -Value (Join-Path $cmakeDir 'bin') }
$result = [ordered]@{ cmake_command = $cmakeCommand; make_program = ''; budget = 0 }
$result | ConvertTo-Json -Compress
