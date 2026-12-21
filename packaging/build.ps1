$ErrorActionPreference = "Stop"
$stage = Join-Path $PWD "bin/media"
New-Item -ItemType Directory -Force -Path $stage | Out-Null
go build -tags production -ldflags=-H=windowsgui -o bin/PlantFloor.exe .
if ($LASTEXITCODE) {throw "Game build failed"}
go build -o bin/media/Setup.exe ./packaging
if ($LASTEXITCODE) {throw "Setup build failed"}
Copy-Item -LiteralPath "bin/PlantFloor.exe","packaging/Readme.txt" -Destination $stage -Force
$info = go version -m bin/PlantFloor.exe
@("Plant Floor preview","Game SHA256 " + (Get-FileHash bin/PlantFloor.exe).Hash,$info) | Set-Content -LiteralPath "$stage/Build.txt"
$licenses = "$stage/Notices.txt"
Get-Content -LiteralPath LICENSE | Set-Content -LiteralPath $licenses
"Three.js" | Add-Content -LiteralPath $licenses
Get-Content node_modules/three/LICENSE | Add-Content -LiteralPath $licenses
$modules = go list -deps -tags production -f '{{with .Module}}{{if not .Main}}{{.Dir}}{{end}}{{end}}' . | Sort-Object -Unique
foreach($dir in @((go env GOROOT))+$modules) {
 if (!$dir) {continue}
 $matchesLicense = Get-ChildItem -LiteralPath $dir -File | Where-Object { $_.Name -match '^(LICENSE|COPYING|NOTICE)([.-].*)?$' }
 foreach ($item in $matchesLicense) {
  ("--- " + (Split-Path -Leaf $dir) + " ---") | Add-Content -LiteralPath $licenses
  Get-Content -LiteralPath $item.FullName | Add-Content -LiteralPath $licenses
 }
}
Compress-Archive -LiteralPath "$stage/PlantFloor.exe","$stage/Setup.exe","$stage/Readme.txt","$stage/Build.txt",$licenses -DestinationPath "bin/PlantFloor-Windows.zip" -Force
Get-FileHash "bin/PlantFloor-Windows.zip"
