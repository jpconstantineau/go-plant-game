# Plant Floor

Windows 11 manufacturing simulation in Go, Wails v3, SQLite and Three.js. Work is in progress on the [milestones](https://github.com/jpconstantineau/go-plant-game/milestones).

## Build and play

Install Go 1.26.2, Node 24 with npm and Microsoft WebView2. From the repository root in PowerShell run

```powershell
npm ci
npm run build
.\bin\PlantFloor.exe
```

Name an empty hall or try a furnished machining bay or the 500-person shift trial. Pick a cell or worker, drag to orbit, right-drag to pan and scroll to zoom. Plan switches to overhead. The dropdown follows an individual in the trial. Select a break policy and resume at 1×, 10× or 60×.

Saves are local to the Windows account under `%APPDATA%\PlantFloor\Saves`. Each SQLite file uses its plant UUID as its filename. Keep the filename intact when transferring a closed save or an independent **Save copy** file. Autosave runs every 15 plant minutes. Opening a save always pauses the clock.

## Verification

```powershell
go vet ./...
go test ./... -count=1
npm run playtest
```

Playtests open a separate Windows app with a temporary save folder and WebView2 profile. The playtest build enables a local automation port for the run. The standard build omits it. Screenshots are saved under `test-results`. See [playtest notes](PLAYTESTS.md) for coverage and limits.

Meshes are original procedural geometry. Three.js supplies rendering and OrbitControls under the MIT license.
## Pump line trials

Choose **Missed truck · Original line** and run to minute 80. Inspect the assembly and test stations, switch to Cash, then advance to 120. Compare with faster cutting, faster grinding and paced release. The Lots tab shows direct sources, ancestors and affected outputs. Fresh quotes wait for a supplier delivery. The inherited contract starts with prepaid parts.
