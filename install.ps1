& {
    $ErrorActionPreference = 'Stop'
    $architecture = $env:PROCESSOR_ARCHITEW6432
    if (-not $architecture) { $architecture = $env:PROCESSOR_ARCHITECTURE }
    if ($architecture -ne 'AMD64') { throw 'Chronova supports x64 Windows.' }

    $releaseUrl = 'https://github.com/crisbraatz/chronova/releases'
    $root = Join-Path $env:LOCALAPPDATA 'Chronova'
    $versions = Join-Path $root 'versions'
    $bin = Join-Path $root 'bin'
    $work = Join-Path $root ('.install-' + [Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Force -Path $versions, $bin, $work | Out-Null

    function Save-File([string]$source, [string]$destination) {
        if ([IO.File]::Exists($destination)) {
            [IO.File]::Replace($source, $destination, [NullString]::Value)
        } else {
            [IO.File]::Move($source, $destination)
        }
    }

    try {
        $manifest = Join-Path $work 'SHA256SUMS'
        Invoke-WebRequest -UseBasicParsing -TimeoutSec 30 -Uri "$releaseUrl/latest/download/SHA256SUMS" -OutFile $manifest
        $entries = @(Get-Content -LiteralPath $manifest | ForEach-Object {
            if ($_ -match '^([a-fA-F0-9]{64})\s+(chronova-(v(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*))-windows-amd64\.zip)$') {
                [PSCustomObject]@{ Hash = $Matches[1]; Name = $Matches[2]; Version = $Matches[3] }
            }
        })
        if ($entries.Count -ne 1) { throw 'No stable Chronova release found for this system.' }

        $release = $entries[0]
        $archive = Join-Path $work $release.Name
        $packageName = [IO.Path]::GetFileNameWithoutExtension($release.Name)
        Invoke-WebRequest -UseBasicParsing -TimeoutSec 120 -Uri "$releaseUrl/download/$($release.Version)/$($release.Name)" -OutFile $archive
        if ((Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash -ne $release.Hash) {
            throw 'Chronova release archive checksum mismatch.'
        }
        Expand-Archive -LiteralPath $archive -DestinationPath $work
        $exe = Join-Path (Join-Path $work $packageName) 'chronova.exe'
        if (-not [IO.File]::Exists($exe)) { throw 'The release archive is missing the Chronova executable.' }
        $versionDir = Join-Path $versions $release.Version
        New-Item -ItemType Directory -Force -Path $versionDir | Out-Null
        $installedExe = Join-Path $versionDir 'chronova.exe'
        if (-not [IO.File]::Exists($installedExe) -or
            (Get-FileHash -LiteralPath $installedExe).Hash -ne (Get-FileHash -LiteralPath $exe).Hash) {
            Save-File $exe $installedExe
        }
        Save-File $archive (Join-Path $versionDir $release.Name)

        $launcher = @'
@echo off
setlocal DisableDelayedExpansion
set "root=%~dp0.."
"%SystemRoot%\System32\findstr.exe" /r /x "v[0-9][0-9]*\.[0-9][0-9]*\.[0-9][0-9]*" "%root%\current" >nul 2>&1 || goto unavailable
set "version="
set /p "version="<"%root%\current"
if not defined version goto unavailable
setlocal EnableDelayedExpansion
"!root!\versions\!version!\chronova.exe"
exit /b !errorlevel!
:unavailable
echo Chronova installation is incomplete. Run the installer again. 1>&2
exit /b 1
'@
        $launcherPath = Join-Path $work 'chronova.cmd'
        Set-Content -LiteralPath $launcherPath -Value ($launcher -replace '\r?\n', "`r`n") -Encoding ASCII
        Save-File $launcherPath (Join-Path $bin 'chronova.cmd')
        $marker = Join-Path $work 'current'
        Set-Content -LiteralPath $marker -Value $release.Version -Encoding ASCII
        Save-File $marker (Join-Path $root 'current')

        $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
        if (($userPath -split ';') -notcontains $bin) {
            $updatedPath = (@($userPath, $bin) | Where-Object { $_ }) -join ';'
            [Environment]::SetEnvironmentVariable('Path', $updatedPath, 'User')
        }
        if (($env:Path -split ';') -notcontains $bin) { $env:Path += ";$bin" }

        Write-Host "Chronova $($release.Version) is installed. Run chronova to start."
    } finally {
        Remove-Item -LiteralPath $work -Recurse -Force
    }
}
