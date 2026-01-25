<#
.SYNOPSIS
  This script builds the ExShell binary and deploys it for the current user on Windows.
#>

# Stop the script if any command fails
$ErrorActionPreference = "Stop"

# Get the directory of this script to run commands from the project root
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location "$ScriptDir/.."

Write-Host "--- Building ExShell Binary ---"
go build -o bin/exshell.exe .
Write-Host "Build complete."
Write-Host ""

# Define platform-specific directories
$InstallDir = "$env:USERPROFILE\ExShell\bin"
# Use the standard AppData roaming directory for configuration
$ConfigDir = "$env:APPDATA\ExShell"

Write-Host "--- Creating Directories ---"
Write-Host "Creating installation directory at: $InstallDir"
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
Write-Host "Creating configuration directory at: $ConfigDir"
New-Item -ItemType Directory -Force -Path $ConfigDir | Out-Null
Write-Host "Directories are ready."
Write-Host ""

Write-Host "--- Deploying ExShell ---"
Copy-Item "bin\exshell.exe" -Destination "$InstallDir\exshell.exe"
Write-Host "Binary copied to $InstallDir"
Write-Host ""

Write-Host "🎉 Success! ExShell has been deployed."
Write-Host ""


# Check if the installation directory is in the user's PATH
$UserPath = [System.Environment]::GetEnvironmentVariable("Path", "User")
if (-not ($UserPath -like "*$InstallDir*")) {
  Write-Host "--- IMPORTANT: Manual Step Required ---" -ForegroundColor Yellow
  Write-Host "Your PATH does not seem to include '$InstallDir'."
  Write-Host "To run 'exshell' from anywhere, you need to add it to your user Path."
  Write-Host "1. Press the Windows key and search for 'env'."
  Write-Host "2. Select 'Edit the system environment variables'."
  Write-Host "3. Click the 'Environment Variables...' button."
  Write-Host "4. Under 'User variables for <YourUser>', select 'Path' and click 'Edit...'"
  Write-Host "5. Click 'New' and paste in the following path:"
  Write-Host $InstallDir -ForegroundColor Green
  Write-Host "6. Click OK on all windows. You may need to restart your terminal."
} else {
  Write-Host "You can now run 'exshell' from anywhere in your terminal!" -ForegroundColor Green
}
