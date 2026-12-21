$ErrorActionPreference = "Stop"
$root = Join-Path ([System.IO.Path]::GetTempPath()) ("Plant-Floor-" + [guid]::NewGuid())
$install = Join-Path $root "Install"
$saves = Join-Path $root "Saves"
$source = Join-Path $root "Media"
Expand-Archive -LiteralPath "bin/PlantFloor-Windows.zip" -DestinationPath $source
$setup = Join-Path $source "Setup.exe"
& $setup -destination $install
if ($LASTEXITCODE) {throw "Installer failed"}
$exe = Join-Path $install "PlantFloor.exe"
$run = Start-Process -FilePath $exe -ArgumentList "--self-test" -WindowStyle Hidden -Environment @{PLANT_SAVES=$saves} -Wait -PassThru
if ($run.ExitCode) {throw "Installed cold start failed $($run.ExitCode)"}
$files = @(Get-ChildItem -LiteralPath $saves -Filter *.sqlite)
if ($files.Count -lt 2) {throw "Missing save or exported copy"}
$before = @(Get-FileHash -LiteralPath $files.FullName)
# Simulate the previous installation layout with an older build on disk.
if (Test-Path "bin/previous/PlantFloor.exe") {
 Copy-Item -LiteralPath "bin/previous/PlantFloor.exe" -Destination $exe -Force
}
& $setup -destination $install
if ($LASTEXITCODE) {throw "Installer failed"}
if ((Get-FileHash $exe).Hash -ne (Get-FileHash "bin/PlantFloor.exe").Hash) {throw "Upgrade failed"}
& $setup -destination $install -remove
if ($LASTEXITCODE) {throw "Installer failed"}
if (Test-Path -LiteralPath $exe) {throw "Removal failed"}
foreach ($hash in $before) {
 if ((Get-FileHash -LiteralPath $hash.Path).Hash -ne $hash.Hash) {throw "Save changed"}
}
"PASS isolated installation, replacement, removal, saved game and independent copy"
