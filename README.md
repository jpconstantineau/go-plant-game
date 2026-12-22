# Plant Floor

Windows 11 manufacturing simulation in Go, Wails v3, SQLite and Three.js. Work is in progress on the [milestones](https://github.com/jpconstantineau/go-plant-game/milestones).

## Factory and industrial district

Choose **Factory** to build from two leased benches. Choose **Industrial district** for a 120-hall start. The game has 26 production families with 78 variants plus starter seal kits. Buying equipment changes the work NPCs can accept. Select a machine to see compatible families and outstanding station needs. A product engineer develops the third variant. Follow an operator to see time spent practicing each job.

### Tour a running plant

Load **Atlas Works · 120 halls** in the plant library. It opens paused at 13:05. Choose **Live production** to inspect the [district board](evidence/atlas-board.png), click any card to visit its machine and press 1× or 10× to watch it run. Hall 11 runs several tent variants. Hall 1 shows [two custom bays and both kinds of warehouse rack](evidence/atlas-hub.png). On another PC, `go run ./cmd/showcase` creates a new SQLite plant in the game's save directory. It uses normal purchases, staffing and gameplay to reach a busy checkpoint. Each run creates a separate save.

### Design a floor

Try a radiator line in **Factory**. Switch to **Plan**, choose **Place a bay** and point at the first pad. Use the number beside **Aisle** to set length in 2 m squares. Press **R** with a tool selected to rotate it. **Manual bay links** lets you choose the connection by placing your own aisle runs. The preview includes the route and price. Click to buy or press Esc to cancel. In **Customer demand**, inspect **Compact radiator** and click **Tank crimper** and **Leak test** in turn to put each on a free pad. Return to **Center** and watch the installer, operators and cart. Buying another copy lets the crew split work when the other resources are available.

The toolbox pictures use the same models as the floor. Captions start off. Look for a turning green beacon during a cycle, an orange tray holding completed work and a red cross during a service stop. **Labels** switches captions on. In **Departments and expansion**, open another hall. The hall selector changes the 3D view. All halls keep running until you pause.

**Parts rack** adds 12 parts spaces. **Goods rack** adds eight finished goods slots. Follow the **Batch flow** buttons to see [incoming parts](evidence/batch-in.png), the current operation and [finished WIP awaiting pickup](evidence/batch-out.png). A finished goods rack creates an extra handling trip. Try putting one far from shipping.

[See the toolbox](evidence/toolbox-catalog.png) · [Place a line](evidence/toolbox-plan.png) · [Watch the floor](evidence/toolbox-floor.png) · [Find the stopped bench](evidence/toolbox-maintenance.png) · [Browse the 51 equipment models](docs/dynamics/toolbox.html)

[Campus playthrough](evidence/campus.png) · [Industrial feedback loops](docs/dynamics/industrial.md) · [Every recipe and station diagram](docs/dynamics/routes.md) · [Manufacturing sources](docs/research/factory-routes.md) · [Playtest results](PLAYTESTS.md#production-campus)

## Open workshop

Found a plant and watch the first order take shape. The crew runs the factory even if you touch nothing. Spend on machines, choose a bay or let the installer find one. Inspect a worker, order or machine. Pause whenever you want to build, remove or look closer. There is no finish line.

[Workshop design](docs/workshop.md) · [Product, machine and role coverage](docs/workshop-coverage.md) · [What we learned from SimCity](docs/research/city-builder-engagement.md) · [Building](evidence/workshop-build.png) · [First new orders](evidence/workshop-run.png)

## Study the plant

Open the [interactive dynamics diagrams](docs/dynamics/index.html) in a local browser. Compare eleven shifts recorded from the game, inspect a product route and follow a worker in the separate two-job demonstration. See the [stock and flow equations](docs/dynamics/README.md), [crew timeline](docs/dynamics/crew.svg) and [finite capacity and remaining approximations](docs/dynamics/experiments.md).

## Follow the work

Open **Customer inquiries**. Sales shows buyers, quantities, parts and missing equipment. Select a machine to see which products and families it serves. Only the player can buy equipment. The crew decides what to sell and how to make it once the machines are installed.

Try two saws and a grinder. When the grinder has a job running and another ready, add a second grinder. Watch which unit takes the next job, then see whether assembly or shipping starts to back up. **Auto Assembly** and **Auto Test** release hand operators for other stations when their current work finishes. A released employee must qualify for a new post and walk there. Open **Production** and scroll to a job to see the inputs delivered by each driver, the stations, elapsed seconds and changeover time.

[Buying a machine](evidence/parallel-build.png) · [Two grinders at work](evidence/parallel-run.png) · [How the crew assigns work](docs/workshop.md#parallel-machines)

## Build and play

Install Go 1.26.2, Node 24 with npm and Microsoft WebView2. From the repository root in PowerShell run

```powershell
npm ci
npm run build
.\bin\PlantFloor.exe
```

Open a workshop, or use the starting site list to try an empty hall, a furnished machining bay or the 500-person shift trial. Pick a cell or worker, drag to orbit, right-drag to pan and scroll to zoom. Plan switches to overhead. The dropdown follows an individual in the trial. In the shift trial, select a break policy and resume at 1×, 10× or 60×.

Saves are local to the Windows account under `%APPDATA%\PlantFloor\Saves`. Each SQLite file uses its plant UUID as its filename. Keep the filename intact when transferring a closed save or an independent **Save copy** file. Autosave runs every 15 plant minutes. Workshops reopen at their saved speed, including pause. Other trials reopen paused.

## Verification

```powershell
go vet ./...
go test ./... -count=1
npm run playtest
npm run qualify
```

Playtests open a separate Windows app with a temporary save folder and WebView2 profile. The playtest build enables a local automation port for the run. The standard build omits it. Screenshots are saved under `test-results`. See [playtest notes](PLAYTESTS.md) for coverage and limits.

Meshes are original procedural geometry. Three.js supplies rendering and OrbitControls under the MIT license.

## Pump line trials

Choose **Missed truck · Original line** and run to minute 80. Inspect the assembly and test stations, switch to Cash, then advance to 120. Compare with faster cutting, faster grinding and paced release. The Lots tab shows direct sources, ancestors and affected outputs. Fresh quotes wait for a supplier delivery. The inherited contract starts with prepaid parts.

## Found a working site

1. Create an **Empty hall**. Select **Pump line plan** for an editable layout or select individual tools and click grid cells. The entrance is cell 0,4. Run aisles from it to the amber ports, with service connections on the same grid. Aisles at zero rotation allow two-way traffic. Quarter turns select west, north and east respectively.
2. Choose **Crew with relief** and **Approve**. Advance to 10, 30 and 60 minutes. The manager hires, the installer tests each asset, and the buyer orders from the supplier. A truck needs 36 receiving slots.
3. Toggle **Production** to inspect queue times, genealogy, orders and payments. Advance to 120 and 200 minutes. The first sandbox contract is for twelve standard pumps with physical handling and ten minutes of outbound transit. Set supply limits and crossing lanes under **Build**. Utility limits are electricity in kW and hourly rates for water, air and waste.

## Disruption trials

Start a worn-grinder or defect site and follow the empty-hall steps. Build includes spare holds, preventive thresholds, quality dispositions and a protected service window. For a powered belt, add the belt after drafting the pump line and before approval. It spans three eastbound cells between the saw and grinder. To relocate an independent saw on the default layout, select **Move Saw**, enter column 1 and row 3 and choose **At cell**. Approve to drain and move. The east hall extends storage and utility capacity. The receiving bypass diverts traffic around 1,4.

## Commercial trials

Choose **Two customers · One cart**. Compare earliest-deadline and receipt-sequence policy on separate runs at minutes 17, 28 and 50. Try a delayed cart or delayed relief during a repair. Other starting sites exercise purchase packs, scarce seals, a delayed housing, a mixed order, split vehicle capacity, late fees, a protected installation, temporary cover and finance. These are commissioned experiments with controlled demand, transport assumptions and starting cash.

## Existing managed saves

Older plants retain their saved products and operating policies. New workshops discover products from the equipment on the floor. The product and family selection screens have been retired. For the older controls and trial results, see [managed saves and rescue challenges](docs/engagement.md).

## Shift review

Open **Shift report** to follow a warning, find the cell and return to the previous view. Reports compare elapsed eight-hour periods. Mean WIP is piece-seconds divided by elapsed seconds. In contract plants, lead time ends on arrival of the last unit and shop time runs from job release to readiness. A dash means no completed observation. Under Local voice, an optional loopback OpenAI-compatible endpoint can select a greeting. All evidence and advice is generated locally by the game.

In research trials, choose grinder or testing research before funding it. The receiving analyst needs a test station, staff and 18 paid minutes. Approve the installation when qualified. The improved production method is used for later eligible portfolio jobs. A loaded conveyor can be drained from the build view before removal.

## Rescue challenges

Choose a rescue from **Starting site**. Set a standing policy and use **Finish shift** while paused for a full shift, or run to intermediate times. Each attempt generates its own product mix, supply and service windows. The baseline uses the same draws under inherited policies. Read the cumulative results under **Baseline and history**. No expansion grants are available in these scenarios.

Each cohort is scored in full at its original delivery cutoff. **Continue as sandbox** creates an independent save in the plant list after the last shift. It keeps the recorded result and continues using the scenario's equipment and repeating event cycle. The original result stays locked.
## Windows preview package

From a Windows checkout with the build prerequisites and PowerShell 7.4 or newer, run

```powershell
npm run assets
./packaging/build.ps1
./packaging/test.ps1
```

Extract `bin/PlantFloor-Windows.zip` and run **PlantFloor.exe**. For an installation under the current user's Programs folder, run **Setup.exe**. To remove installed files while retaining saves, run `./Setup.exe -remove` from the extracted folder. Included notices, runtime requirements and executable SHA-256 are in the ZIP. No language model or development tools are needed for play.

The installer test uses an isolated folder, empty profile and the release executable's `--self-test` switch. A previous executable in `bin/previous/PlantFloor.exe` enables the older-build replacement test. The installed app ships a product and reopens a separate copy. The removal test compares hashes of the saves.

Format 2 retains three generations per plant. Opening a compatible format 1 plant first writes a separate `.sqlite.v1.bak`. With the app closed, move a damaged file aside and restore the matching backup under its original UUID and `.sqlite` suffix. Unsupported newer formats are rejected. Keep the original backup.

## Comparison trials

- **Assembly · Two cart trips** compares delivery priority, a full rack and mismatched shafts at minute 25.
- **Order 42 · Power and relief** compares partial loads, late power recovery and a single shipment. Save at minute 29, reopen, then run to 60.
- **Operating plant · 500 people** opens at minute 30. It combines all twenty products with individual stock auditors. Close the audit aisle, follow auditor 500 and reopen the route. The smaller 500-person shift trial isolates rendering and scheduling.

This is an unsigned preview. The [test record](PLAYTESTS.md) lists release gates and limits.
