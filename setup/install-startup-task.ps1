<#
Registers a Windows Task Scheduler task that starts the Task Logging
Service, hidden, whenever the current user logs on.

Usage (from the project root, or anywhere):
    .\setup\install-startup-task.ps1

By default this rebuilds server.exe first. Pass -SkipBuild to reuse an
existing server.exe instead:
    .\setup\install-startup-task.ps1 -SkipBuild

No admin rights required — "at logon" tasks run in the current user's own
session, unlike "at system startup" tasks which need elevation.
#>
param(
    [switch]$SkipBuild
)

$ErrorActionPreference = 'Stop'

# $PSScriptRoot is this script's own directory (…\setup); the project root
# is one level up. Resolving paths this way (instead of hardcoding a drive
# letter) is what lets this script work regardless of where the repo is
# checked out or who's running it.
$projectDir = Split-Path -Parent $PSScriptRoot
$exePath = Join-Path $projectDir 'server.exe'
$taskName = 'TaskLoggerService'

if (-not $SkipBuild) {
    Push-Location $projectDir
    try {
        go build -o server.exe ./cmd/server
        if ($LASTEXITCODE -ne 0) { throw 'go build failed' }
    } finally {
        Pop-Location
    }
}

if (-not (Test-Path $exePath)) {
    throw "server.exe not found at $exePath - build it first (omit -SkipBuild)"
}

# server.exe is a plain console app and would otherwise flash a visible
# console window at logon. Launching it through a hidden PowerShell
# Start-Process keeps it fully in the background.
$psArgs = "-WindowStyle Hidden -Command `"Start-Process -FilePath '$exePath' -WorkingDirectory '$projectDir' -WindowStyle Hidden`""

$action = New-ScheduledTaskAction -Execute 'powershell.exe' -Argument $psArgs
$trigger = New-ScheduledTaskTrigger -AtLogOn
$settings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -StartWhenAvailable

Register-ScheduledTask -TaskName $taskName -Action $action -Trigger $trigger -Settings $settings `
    -Description 'Starts the Task Logging Service backend at user logon' -Force | Out-Null

Write-Host "Registered scheduled task '$taskName'."
Write-Host "It will run $exePath (hidden, working dir $projectDir) at your next logon."
Write-Host "To start it right now without logging out: Start-ScheduledTask -TaskName '$taskName'"
