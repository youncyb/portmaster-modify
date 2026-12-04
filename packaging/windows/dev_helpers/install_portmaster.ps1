#------------------------------------------------------------------------------
# Portmaster standalone installer / updater (no official installer required)
#------------------------------------------------------------------------------
# What it does:
#   - Fresh machine: downloads official components and registers the service
#   - Existing install: replaces core / UI / kext, keeps data and config
#
# The official installer only adds service registration, data directories and
# autostart. This script does the same. The kernel driver service is created
# automatically by portmaster-core at startup.
#
# Requirements: PowerShell 5.1+, administrator rights, access to updates.safing.io
#
# Usage:
#   .\install_portmaster.ps1
#   .\install_portmaster.ps1 -InstallDir "C:\apps\Portmaster" -Version 2.2.9
#   .\install_portmaster.ps1 -CorePath ..\..\..\.tmp-build\portmaster-core.exe `
#                            -UiZipPath ..\..\..\desktop\angular\dist\portmaster.zip `
#                            -KextPath  ..\..\..\.tmp-build\portmaster-kext_v2-1-2.sys `
#                            -SkipDownload
#   .\install_portmaster.ps1 -SkipService
#------------------------------------------------------------------------------

[CmdletBinding()]
param (
    [string]$InstallDir = "D:\app\Portmaster",

    # core / UI / kext release tag; URLs use 2-2-9 form
    [string]$Version = "2.2.9",

    # Desktop shell (Tauri app) release, usually one version behind core
    [string]$AppVersion = "2.2.8",

    # Explicit proxy, e.g. http://127.0.0.1:1086
    # Empty: read HTTP_PROXY / HTTPS_PROXY, then probe common local ports.
    [string]$Proxy = "",

    # Force direct connection and skip proxy detection
    [switch]$NoProxy,

    # Do not prompt for a proxy when no route works (CI / unattended)
    [switch]$NonInteractive,

    # Local build artifacts take precedence over downloads
    [string]$CorePath = "",
    [string]$UiZipPath = "",
    [string]$KextPath = "",

    [string]$ServiceName = "PortmasterCore",
    [string]$DataDir = "C:\ProgramData\Portmaster",

    [switch]$SkipDownload,
    [switch]$SkipService,
    [switch]$Force
)

$ErrorActionPreference = "Stop"

function Write-Step([string]$m) { Write-Host ""; Write-Host "==> $m" -ForegroundColor Cyan }
function Write-Ok([string]$m) { Write-Host "    $m" -ForegroundColor Green }
function Write-Warn2([string]$m) { Write-Host "    $m" -ForegroundColor Yellow }

function Test-IsAdmin {
    $id = [Security.Principal.WindowsIdentity]::GetCurrent()
    $principal = New-Object Security.Principal.WindowsPrincipal($id)
    return $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
}

function Assert-Admin {
    if (-not (Test-IsAdmin)) {
        throw "Administrator rights required. Start PowerShell as administrator."
    }
}

# Probe URL: small, stable, and on the same host as the real downloads.
$ProbeUrl = 'https://updates.safing.io/windows_amd64/kext/portmaster-kext_v2-1-2.sys'

# Test-DownloadRoute performs a real HTTPS request through the given route.
# An empty proxy URL means a direct connection. Returns $true when the probe
# could be fetched; a TCP-only port check is not enough (TLS may still fail).
function Test-DownloadRoute([string]$proxyUrl) {
    try {
        $params = @{
            Uri         = $ProbeUrl
            Method      = 'Head'
            TimeoutSec  = 12
            ErrorAction = 'Stop'
        }
        if (-not [string]::IsNullOrWhiteSpace($proxyUrl)) {
            $params['Proxy'] = $proxyUrl
        }
        $response = Invoke-WebRequest @params
        return ($response.StatusCode -ge 200 -and $response.StatusCode -lt 400)
    } catch {
        return $false
    }
}

function Get-ProxyCandidates {
    $candidates = New-Object System.Collections.Generic.List[string]

    foreach ($envName in 'HTTPS_PROXY', 'https_proxy', 'HTTP_PROXY', 'http_proxy', 'ALL_PROXY', 'all_proxy') {
        $v = [Environment]::GetEnvironmentVariable($envName)
        if (-not [string]::IsNullOrWhiteSpace($v)) { $candidates.Add($v) }
    }

    foreach ($candidate in @(
            'http://127.0.0.1:1086',
            'http://127.0.0.1:7890',
            'http://127.0.0.1:10809',
            'http://127.0.0.1:8080',
            'http://127.0.0.1:1080'
        )) {
        $candidates.Add($candidate)
    }

    return ($candidates | Select-Object -Unique)
}

# Resolve-DownloadRoute tests connectivity before choosing a route:
#   1. explicit -Proxy: tested first
#   2. direct connection
#   3. environment / common local proxies
#   4. interactive prompt for a proxy, when running in a console
# A route is only selected when the probe request actually succeeds.
function Resolve-DownloadRoute {
    if ($NoProxy) {
        Write-Ok "testing direct connection (forced)"
        if (Test-DownloadRoute "") { return "" }
        throw "Direct connection cannot reach $ProbeUrl. Retry without -NoProxy."
    }

    if (-not [string]::IsNullOrWhiteSpace($Proxy)) {
        Write-Ok ("testing configured proxy: {0}" -f $Proxy)
        if (Test-DownloadRoute $Proxy) { return $Proxy }
        Write-Warn2 "configured proxy failed the connectivity test"
    }

    Write-Ok "testing direct connection"
    if (Test-DownloadRoute "") {
        Write-Ok "direct connection works"
        return ""
    }
    Write-Warn2 "direct connection failed"

    foreach ($candidate in (Get-ProxyCandidates)) {
        if ($candidate -eq $Proxy) { continue }
        Write-Ok ("testing proxy: {0}" -f $candidate)
        if (Test-DownloadRoute $candidate) {
            Write-Ok ("proxy works: {0}" -f $candidate)
            return $candidate
        }
        Write-Warn2 "proxy failed"
    }

    if ([Environment]::UserInteractive -and -not $NonInteractive) {
        for ($attempt = 1; $attempt -le 3; $attempt++) {
            $entered = Read-Host "No working route found. Enter proxy URL (e.g. http://127.0.0.1:1086), empty to stop"
            if ([string]::IsNullOrWhiteSpace($entered)) { break }
            Write-Ok ("testing proxy: {0}" -f $entered)
            if (Test-DownloadRoute $entered) {
                Write-Ok ("proxy works: {0}" -f $entered)
                return $entered
            }
            Write-Warn2 "proxy failed"
        }
    }

    Write-Warn2 "no route passed the connectivity test; download will try direct and fail if unavailable"
    return ""
}

function Get-Url([string]$url, [string]$outFile, [string]$proxyUrl) {
    if ((Test-Path -LiteralPath $outFile) -and -not $Force) {
        Write-Ok ("skip (exists): {0}" -f (Split-Path -Leaf $outFile))
        return
    }

    $attempts = @()
    if (-not [string]::IsNullOrWhiteSpace($proxyUrl)) {
        $attempts += @{ Label = "proxy $proxyUrl"; Proxy = $proxyUrl }
        $attempts += @{ Label = "direct"; Proxy = $null }
    } else {
        $attempts += @{ Label = "direct"; Proxy = $null }
    }

    $lastError = $null
    foreach ($attempt in $attempts) {
        try {
            if ($attempt.Proxy) {
                Invoke-WebRequest -Uri $url -OutFile $outFile -Proxy $attempt.Proxy -TimeoutSec 300
            } else {
                Invoke-WebRequest -Uri $url -OutFile $outFile -TimeoutSec 300
            }
            $size = (Get-Item -LiteralPath $outFile).Length
            if ($size -le 0) { throw "empty file" }
            Write-Ok ("downloaded via {0}: {1} ({2} bytes)" -f $attempt.Label, (Split-Path -Leaf $outFile), $size)
            return
        } catch {
            $lastError = $_.Exception.Message
            Write-Warn2 ("download failed via {0}: {1}" -f $attempt.Label, $lastError)
            if (Test-Path -LiteralPath $outFile) { Remove-Item -LiteralPath $outFile -Force -ErrorAction SilentlyContinue }
        }
    }

    throw ("failed to download {0}: {1}" -f $url, $lastError)
}

function Invoke-Sc([string[]]$arguments) {
    $out = & sc.exe @arguments 2>&1
    if ($LASTEXITCODE -ne 0) {
        throw ("sc.exe {0} failed: {1}" -f ($arguments -join ' '), $out)
    }
    return $out
}

# ---- main ----

$verTag = $Version -replace '\.', '-'
$appTag = $AppVersion -replace '\.', '-'

Write-Host ("Portmaster standalone install: {0}" -f $InstallDir) -ForegroundColor Green
Write-Host ("core/UI/kext: {0}   desktop shell: {1}" -f $Version, $AppVersion)

# Why two phases:
# A local HTTP proxy is often reachable only from the normal user token.
# After UAC elevation the process may fail to connect to 127.0.0.1:<proxy>
# ("socket access permissions"). So downloads happen before elevation and
# the elevated phase only deploys files and registers the service.

$isAdmin = Test-IsAdmin

if (-not $isAdmin) {
    Write-Step "Prepare install directory (user phase)"
    try {
        New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    } catch {
        throw ("Cannot write to {0}. Use -InstallDir with a writable path." -f $InstallDir)
    }
    Write-Ok $InstallDir

    if (-not $SkipDownload) {
        Write-Step "Resolve download route"
        $effectiveProxy = Resolve-DownloadRoute
        if ([string]::IsNullOrWhiteSpace($effectiveProxy)) {
            Write-Ok "route: direct"
        } else {
            Write-Ok ("route: proxy {0}" -f $effectiveProxy)
        }

        Write-Step "Download official components"

        Get-Url "https://updates.safing.io/windows_amd64/core/portmaster-core_v$verTag.exe" (Join-Path $InstallDir 'portmaster-core.exe') $effectiveProxy
        Get-Url "https://updates.safing.io/all/ui/modules/portmaster_v$verTag.zip"         (Join-Path $InstallDir 'portmaster.zip') $effectiveProxy

        Get-Url "https://updates.safing.io/windows_amd64/app2/portmaster_v$appTag.exe"     (Join-Path $InstallDir 'portmaster.exe') $effectiveProxy
        Get-Url "https://updates.safing.io/windows_amd64/app2/WebView2Loader_v$appTag.dll" (Join-Path $InstallDir 'WebView2Loader.dll') $effectiveProxy

        Get-Url "https://updates.safing.io/windows_amd64/dll/portmaster-core_v1-6-33.dll"  (Join-Path $InstallDir 'portmaster-core.dll') $effectiveProxy
        Get-Url "https://updates.safing.io/all/ui/modules/assets_v0-3-8.zip"               (Join-Path $InstallDir 'assets.zip') $effectiveProxy

        Get-Url "https://updates.safing.io/windows_amd64/kext/portmaster-kext_v2-1-2.sys"  (Join-Path $InstallDir 'portmaster-kext.sys') $effectiveProxy
    } else {
        Write-Warn2 "downloads skipped"
    }

    if ($SkipService) {
        Write-Warn2 "user phase only; service registration skipped."
        exit 0
    }

    Write-Step "Elevate for installation"
    if (-not (Test-Path -LiteralPath $PSCommandPath)) {
        throw ("Cannot locate own script path: {0}" -f $PSCommandPath)
    }
    Write-Ok ("script: {0}" -f $PSCommandPath)

    $argList = @(
        '-NoProfile', '-ExecutionPolicy', 'Bypass',
        '-File', ('"{0}"' -f $PSCommandPath),
        '-SkipDownload',
        '-InstallDir', ('"{0}"' -f $InstallDir),
        '-DataDir', ('"{0}"' -f $DataDir),
        '-ServiceName', ('"{0}"' -f $ServiceName),
        '-Version', $Version,
        '-AppVersion', $AppVersion
    )
    if (-not [string]::IsNullOrWhiteSpace($CorePath)) { $argList += @('-CorePath', ('"{0}"' -f $CorePath)) }
    if (-not [string]::IsNullOrWhiteSpace($UiZipPath)) { $argList += @('-UiZipPath', ('"{0}"' -f $UiZipPath)) }
    if (-not [string]::IsNullOrWhiteSpace($KextPath)) { $argList += @('-KextPath', ('"{0}"' -f $KextPath)) }

    $elevated = Start-Process powershell.exe -ArgumentList $argList -Verb RunAs -PassThru -Wait
    if ($elevated.ExitCode -ne 0) {
        throw ("elevated installation failed with exit code {0}" -f $elevated.ExitCode)
    }
    Write-Ok "installation finished"
    exit 0
}

# ---- administrator phase ----

$adminLog = Join-Path $env:TEMP 'pm-install-admin.log'
try {
    Start-Transcript -Path $adminLog -Force | Out-Null
} catch {
    # Transcript is best-effort; continue without it.
}

Assert-Admin

Write-Step "Prepare data directories"
New-Item -ItemType Directory -Path $DataDir -Force | Out-Null
foreach ($sub in 'logs', 'databases', 'intel', 'download_binaries', 'download_intel', 'exec') {
    New-Item -ItemType Directory -Path (Join-Path $DataDir $sub) -Force | Out-Null
}
Write-Ok $DataDir

if ($SkipDownload) {
    Write-Ok "using files prepared by the user phase"
}

function Install-LocalArtifacts {
    if (-not [string]::IsNullOrWhiteSpace($CorePath)) {
        Write-Step "Apply local core"
        Copy-Item -LiteralPath $CorePath -Destination (Join-Path $InstallDir 'portmaster-core.exe') -Force
        Write-Ok $CorePath
    }
    if (-not [string]::IsNullOrWhiteSpace($UiZipPath)) {
        Write-Step "Apply local UI"
        Copy-Item -LiteralPath $UiZipPath -Destination (Join-Path $InstallDir 'portmaster.zip') -Force
        Write-Ok $UiZipPath
    }
    if (-not [string]::IsNullOrWhiteSpace($KextPath)) {
        Write-Step "Apply local kext"
        Copy-Item -LiteralPath $KextPath -Destination (Join-Path $InstallDir 'portmaster-kext.sys') -Force
        Write-Ok $KextPath
    }
}

function Assert-RequiredFiles {
    Write-Step "Verify required files"
    $required = 'portmaster-core.exe', 'portmaster.zip', 'portmaster.exe', 'WebView2Loader.dll', 'portmaster-core.dll', 'assets.zip', 'portmaster-kext.sys'
    $missing = @()
    foreach ($f in $required) {
        if (-not (Test-Path -LiteralPath (Join-Path $InstallDir $f))) { $missing += $f }
    }
    if ($missing.Count -gt 0) {
        throw ("Missing files: {0}`nRun this script once as a normal user so it can download components, " +
            "or pass -CorePath/-UiZipPath/-KextPath, or drop -SkipDownload." -f ($missing -join ', '))
    }
    foreach ($f in $required) {
        $i = Get-Item (Join-Path $InstallDir $f)
        Write-Ok ("{0}  {1} bytes" -f $f, $i.Length)
    }
}

if ($SkipService) {
    Install-LocalArtifacts
    Assert-RequiredFiles
    Write-Warn2 "service registration skipped; files are ready."
    exit 0
}

Write-Step "Stop existing service"
Stop-Service -Name $ServiceName -Force -ErrorAction SilentlyContinue
Start-Sleep -Seconds 2
Get-Process -Name 'portmaster-core', 'portmaster' -ErrorAction SilentlyContinue |
    Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep -Seconds 2
$state = (Get-Service -Name $ServiceName -ErrorAction SilentlyContinue).Status
Write-Ok ("service: {0}" -f $state)

# Files are only writable after the service and the driver released them.
Install-LocalArtifacts
Assert-RequiredFiles

Write-Step "Register / update core service"
$binPath = '"{0}" --log-dir={1}' -f (Join-Path $InstallDir 'portmaster-core.exe'), (Join-Path $DataDir 'logs')
$existing = Get-Service -Name $ServiceName -ErrorAction SilentlyContinue
if ($existing) {
    Invoke-Sc @('config', $ServiceName, 'binPath=', $binPath, 'start=', 'auto', 'obj=', 'LocalSystem') | Out-Null
    Write-Ok "existing service updated"
} else {
    Invoke-Sc @('create', $ServiceName, 'binPath=', $binPath, 'start=', 'auto', 'DisplayName=', 'Portmaster Core', 'obj=', 'LocalSystem') | Out-Null
    Write-Ok "service created"
}
Invoke-Sc @('description', $ServiceName, 'Portmaster Application Firewall - Core Service') | Out-Null
Invoke-Sc @('failure', $ServiceName, 'reset=', '86400', 'actions=', 'restart/5000/restart/10000/restart/30000') | Out-Null
Write-Ok $binPath

Write-Step "Register desktop app to start with Windows"
$runKey = 'HKLM:\Software\Microsoft\Windows\CurrentVersion\Run'
$appPath = Join-Path $InstallDir 'portmaster.exe'
New-ItemProperty -Path $runKey -Name 'Portmaster' -Value ('"{0}" --with-prompts --with-notifications --background' -f $appPath) -PropertyType String -Force | Out-Null
Write-Ok $appPath

Write-Step "Write uninstall entry"
$uninstallKey = 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\Portmaster'
New-Item -Path $uninstallKey -Force | Out-Null
$uninstallScript = Join-Path $InstallDir 'Uninstall-Portmaster.ps1'
$uninstallBody = @"
# Generated by install_portmaster.ps1
`$ErrorActionPreference = 'Continue'
Stop-Service -Name '$ServiceName' -Force -ErrorAction SilentlyContinue
Get-Process -Name 'portmaster-core','portmaster' -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep 2
& sc.exe delete '$ServiceName' | Out-Null
Remove-ItemProperty -Path '$runKey' -Name 'Portmaster' -ErrorAction SilentlyContinue
Remove-Item -Path '$uninstallKey' -Recurse -Force -ErrorAction SilentlyContinue
Write-Host 'Removed service and autostart. Files kept in $InstallDir, data kept in $DataDir.'
"@
Set-Content -LiteralPath $uninstallScript -Value $uninstallBody -Encoding UTF8

$estSize = [int]((Get-ChildItem -LiteralPath $InstallDir -File | Measure-Object -Property Length -Sum).Sum / 1024)
$props = @{
    DisplayName     = 'Portmaster'
    DisplayIcon     = $appPath
    DisplayVersion  = $Version
    Publisher       = 'safing'
    InstallLocation = $InstallDir
    UninstallString = ('powershell.exe -NoProfile -ExecutionPolicy Bypass -File "{0}"' -f $uninstallScript)
    NoModify        = '1'
    NoRepair        = '1'
    EstimatedSize   = [string]$estSize
    MainBinaryName  = 'portmaster.exe'
}
foreach ($k in $props.Keys) {
    New-ItemProperty -Path $uninstallKey -Name $k -Value $props[$k] -PropertyType String -Force | Out-Null
}
Write-Ok $uninstallKey

Write-Step "Start core service"
Start-Service -Name $ServiceName
Start-Sleep -Seconds 5
$svc = Get-Service -Name $ServiceName
Write-Ok ("service: {0}" -f $svc.Status)

$kext = Get-CimInstance Win32_SystemDriver -Filter "Name='PortmasterKext'" -ErrorAction SilentlyContinue
if ($kext) {
    Write-Ok ("driver: {0}  {1}" -f $kext.State, $kext.PathName)
} else {
    Write-Warn2 "driver not registered yet; core may still be starting."
}

Write-Host ""
Write-Host "Install finished." -ForegroundColor Green
Write-Host ("  Program: {0}" -f $InstallDir)
Write-Host ("  Data:    {0}" -f $DataDir)
Write-Host ("  Start:   {0}" -f $appPath)
