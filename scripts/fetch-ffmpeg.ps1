# SPDX-License-Identifier: MIT
# Download the pinned ffmpeg build and reject it when the SHA-256 does not match.
param(
    [string]$Lock = "packaging/ffmpeg.lock.json",
    [string]$Dest = "tools/ffmpeg",
    [string]$Platform = ""
)
$ErrorActionPreference = "Stop"
Set-Location (Split-Path -Parent $PSScriptRoot)
$argsList = @("run", "./scripts/fetchffmpeg", "--lock", $Lock, "--dest", $Dest)
if ($Platform -ne "") {
    $argsList += @("--platform", $Platform)
}
& go @argsList
exit $LASTEXITCODE
