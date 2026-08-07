<#
Removes the Task Scheduler task created by install-startup-task.ps1.

Usage:
    .\setup\uninstall-startup-task.ps1
#>
$ErrorActionPreference = 'Stop'
$taskName = 'TaskLoggerService'

if (Get-ScheduledTask -TaskName $taskName -ErrorAction SilentlyContinue) {
    Unregister-ScheduledTask -TaskName $taskName -Confirm:$false
    Write-Host "Removed scheduled task '$taskName'."
} else {
    Write-Host "No scheduled task named '$taskName' found."
}
