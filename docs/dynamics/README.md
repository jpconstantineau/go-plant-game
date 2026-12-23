# Industrial dynamics of Plant Floor

[Open the interactive SVG diagrams](index.html) · [Standalone plant map](overview.svg) · [Workshop design](../workshop.md) · [Interaction gaps and experiments](experiments.md)

## Factory and industrial district

[Empty factory, aisle spills and local targets](industrial.md#starting-with-an-empty-factory) · [Evidence and limits](industrial.md#industrial-precedents)

[Follow a loaded forklift around a U-shaped floor](industrial.md#loaded-turns-and-two-way-aisles). In the classic single-grinder shift, reserving the braking distance ahead reduced passing waits from 198 to 120 seconds. Occupied outputs rose from 18,711 to 19,112 station-seconds. The slower approach and departure still allowed ten units onto the same pickups.

[Compare three storage layouts](batches.html) · [Draw a floor](../workshop.md#draw-an-aisle-network) · [Build and connect a bay](industrial.md#placing-a-line) · [Batch transfers and rack capacity](industrial.md#batch-transfers-and-rack-capacity) · [Atlas Works](../../PLAYTESTS.md#atlas-works) · [Equipment recognition guide](toolbox.html) · [Reading machine states](../workshop.md#reading-the-floor-without-captions)

To refresh the guide in PowerShell, run `npm run build`, set `$env:BUILDER="1"`, run `npm run playtest`, then `Remove-Item Env:BUILDER` and `node docs/dynamics/toolbox.mjs`. The generator uses the actual WebView2 thumbnail captures and the route tables. Open the resulting HTML locally.

[Production campus dynamics](industrial.md) adds the two-shift roster, learning, engineering, expediting, quality gates, access traffic, trailers and hall budgets. [Station diagrams](routes.md) trace the 78 variants plus the starter kit directly from game recipes. [Source notes](../research/factory-routes.md) explain why those stations were chosen. The original SVG and measurements below use the classic workshop.

**Where did the queue go?** Two saws feeding a single grinder left grinding work waiting at 145 of 481 minute marks. A second grinder cut that to 31. Both shops dispatched ten units and delivered eight by shift end. Two were in transit. The second shop ended with $1,318.68 less cash. Inspect the output ports and truck schedule before investing in another machine.

![Workshop material, information and cash flows](overview.svg)

## Scope and interpretation

This is an executable observation study and a causal model of [the physical workshop simulation](../../plant/). The **workshop** is the original single-shift autonomous sandbox. [Other experiments](experiments.md) use distinct rules. **Proposals** are explicitly hypothetical. The Go scheduler remains authoritative. The diagrams aggregate its individual people, jobs, lots and events. They cover business and physical rules, excluding graphics, save mechanics and dialogue wording.

Use the [offline explorer](index.html) by opening the file in a browser after checkout. GitHub's file view shows source. Select a feedback loop, inspect any of the 20 catalog recipes or the fallback kit, then compare recorded shifts at the same time. The diagrams require no server.

A **stock** is a quantity at an instant. A **flow** changes it over an interval. A **delay** separates a decision from its effect. A **gate** admits or refuses a discrete event. Every stock follows `next = previous + entries − exits` in its own units. Counts below are events over an interval. Divide by its duration for rates. In causal diagrams a + link means that more of the cause tends to increase the effect, holding other inputs fixed. A − link reverses direction. An even number of negative links reinforces a disturbance (R). An odd number balances it (B). A delay can make a balancing response overshoot. These are local tendencies, not a claim that output grows indefinitely.

This interpretation follows [MIT's introduction to stocks, flows and feedback](https://ocw.mit.edu/courses/esd-04j-frameworks-and-models-in-engineering-systems-engineering-system-design-spring-2007/1ee1403e66dd11620b11f677d6984554_lec23.pdf). Separating information from physical shipments draws on the [MIT production and distribution game](https://proceedings.systemdynamics.org/1988/proceed/sterm334.pdf). The timings and economics below come from the game.

## A shift with the same starting plant

Two saws in each of these ten pump runs. New workshop, original leased benches, automatic bay selection, purchases in the listed sequence before the clock moves. Each row is a separate eight-hour shift. Rack means eight staging slots instead of two. Bay means faster repairs and a continuous 20 kW load. Extra means powered assembly or the overhead transfer belt. Blocked seconds sum occupied output time across machines, including loading and breaks during the shift, excluding the off shift. Truck minutes sum time that completed kits and spares waited for a supplier vehicle. Berth minutes sum waiting at the gate before unloading. Passing seconds include lane changes and slow passes. Figures are cumulative through 16:00 except closing cash.

| Grinders | Rack | Bay | Extra | Booked units | Shipped | Received | Late orders | Faults | Interrupted machine-min | Blocked s | Truck min | Berth min | Passing s | Cash |
|---:|:---:|:---:|:---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
|1|–|–|–|10|10|8|2|5|201|19112|12|19|120|$8,246.41|
|2|–|–|–|10|10|8|2|4|189|16081|12|0|156|$6,927.73|
|1|yes|–|–|10|10|10|1|5|171|14338|24|0|138|$8,597.25|
|2|yes|–|–|14|11|9|2|7|359|12308|100|0|252|$6,108.79|
|1|–|yes|–|14|11|10|0|8|104|19693|40|19|174|$7,711.18|
|2|–|yes|–|14|11|10|0|7|138|15393|40|15|192|$6,393.14|
|1|yes|yes|–|14|13|11|1|8|100|17831|100|0|240|$7,534.49|
|2|yes|yes|–|14|14|12|1|7|128|7156|100|0|264|$6,359.03|
|2|yes|yes|auto|14|14|12|1|6|82|5973|100|0|204|$5,603.50|
|2|yes|yes|belt|14|14|12|1|7|130|5916|100|0|234|$5,654.15|

**Interaction test.** With the rack alone, a second grinder increased bookings from 10 to 14 but lowered receipts from 10 to 9. The two-grinder run accumulated 100 minutes waiting for vendor trucks, against 24 with one grinder. Adding the maintenance bay to the two-grinder shop cut interruptions from 359 to 128 machine-minutes. That shop delivered 12 units. The additional belt made 42 trips and reduced blocked time from 7,156 to 5,916 seconds with the same 12 deliveries.

**Eleventh run.** The packing line uses Mill, Wiring and Calibration. The two upstream operations join at Assembly. At 16:00 calibration fell outside the 30-minute finish window. Six units had reached customers. In the separate overtime test a transfer belt advanced kit delivery enough for both the operator and supervisor to stay, finish the cycle and clock out within the cap.

The same initial random state does not keep later shocks identical. The sequence of wear draws, mix, promises, staffing and pickup opportunities changes as stations start and stop. Multiple broken units can accumulate more than 480 interrupted machine-minutes. Late counts include only orders whose deadlines have passed. Cash includes capital purchases and timing of receipts, so it is a poor stand-in for profit. The samples establish outcomes for these layouts. They do not isolate a unique cause of every missed truck.

## 1 · Three ledgers for the same job

Rectangles hold amounts. Parentheses are events or processes. Solid arrows carry the indicated quantity. Dotted links control events or transfer information. Raw pieces, production jobs and dollars have different units.

```mermaid
flowchart LR
  ask([Book]) --> U[Paid jobs waiting]
  U --> rel([Release]) --> W[Released WIP]
  W --> fin([Final operation]) --> F[Finished on site]
  F --> ship([Dispatch]) --> T[Carrier units]
  T --> drop([Receive]) --> D[Cumulative deliveries]
  W -. "4-job gate" .-> rel
  ask -. "new units owed" .-> O[Open obligations]
  drop -. "reduce by receipts" .-> O
  O -. "same product waits" .-> ask
  ship -. "credit now" .-> C[Cash]
  C -. "affordability" .-> ask
  ask -. "prepay inputs" .-> C
```

For workshop orders at an observation boundary, measured in **finished-product units**,

```text
booked to date = waiting for release + released WIP + finished on site
                + outbound in transit + delivered to date
owed           = booked to date − delivered to date
shipped        = outbound in transit + delivered to date
ΔWIP           = releases − final completions
Δfinished      = final completions − departures
Δin transit    = departures − customer receipts
```

These identities assume one job per unit and no cancellations or speculative stock, as in the measured workshop. Partition by product before comparing rates. One kit and one heavy drive are very different workloads. **Released WIP includes jobs still waiting for supplier parts.** The ready queue excludes operations currently staging inputs. A job can supply multiple ready branches, or none. The WIP cap of four cannot directly limit the stock of finished jobs waiting for a cart. See [release](../../plant/supply.go), [completion and shipping](../../plant/market.go) and [observed WIP](../../plant/report.go).

## 2 · Inventory locations, lot transformations and delays

```mermaid
flowchart TD
  pay([Plant prepays]) --> vendor[Supplier queue] -->|3 parts per minute| pipe[In transit]
  pipe --> eta([Wait for a staffed berth]) --> recv[Unloaded at receiving]
  recv --> book([Reserve pallet]) --> fork[Approach, load and forklift travel]
  fork --> put([Unload]) --> raw[Store · unissued purchased lots]
  raw --> match([Reserve one destination for the step])
  semi[One output per source] --> match
  match --> move[Cart, forklift or powered shuttle]
  move --> docked[Input lots at reserved station]
  docked --> issue([All inputs here and crew present])
  issue --> held[Lots issued to one station]
  shifts -.-> move
  crossing -.-> move
  held --> convert([Finish and consume source lots])
  convert -->|more steps| semi
  convert -->|last step| ready[Product on final port]
  ready --> collect([Reserve dock and cart]) --> cart[Product on outbound move]
  cart -->|via Finished| slots[Carrier staging]
  slots --> pickup([4 slots each hour]) --> carrier[In transit] --> customer([Customer receipt])
  slots -. "free space gates collection" .-> collect
  shifts[Drivers and shifts] -.-> fork
  shifts -.-> cart
  crossing[Shared aisle crossing] -.-> cart
  crossing -.-> fork
```

| Location or stock | Units and change | Gate or delay |
|---|---|---|
| Purchasing pipeline | Parts prepaid less parts unloaded at receiving | Three components per minute per supplier in job order. A single kit takes 4, 6 or 10 minutes including baseline travel. A completed kit can wait for a vehicle, the berth and a receiver. Two vendor trucks each hold one pallet of up to six parts. A truck cannot be reused until its empty return ends. |
| Receiving | Parts unloaded less parts physically lifted by forklift | One receiver at the berth, one minute per truck, space for 36 parts. A reserved pallet remains here during approach and loading. A spare goes to the receiving cabinet. |
| Reserved, pallet and vehicle | Items assigned less items put away | One representative lot carries the inbound trip. Companion lots move into Store on the same unload. Both vehicles also feed workstations. Avoid counting the vehicle and its lots twice. |
| Raw store | Inbound unloads less reservations for work | Exact job claims. Each part needs another trip to the machine. |
| Intermediate output | Step completions less collections, by source port | A single piece blocks the serial until a carrier finishes loading. Approach and loading count as occupied. Completion at another serial cannot clear this one. |
| Internal transfer | Lots booked less lots unloaded | One cart or forklift and its driver, or one overhead carrier on the optional 5 kW belt. Only vehicles collect from Raw. A vehicle slows by six seconds when passing another busy vehicle. Group lots only for the same source and destination step within vehicle capacity. A driver cannot work two moves. |
| Machine input | Delivered components less issues | One assigned operation per unit including its staging time. Wait for every required lot at that unit. |
| Machine or bench | Input lots issued less lots consumed at completion | Setup, work, utility holds and faults. A finished operation produces one output lot with all parent IDs and summed input cost. Piece counts change at joins. |
| Finished goods | Final outputs less departures | Includes waiting product, cart reservations, movement and staged goods. Finished is a waypoint on the cart path. The WIP and Hold floor areas do not enforce workshop storage or inspection. |
| Dock | Occupied slots increase on unload and decrease at departure | One cart carries a unit. A job uses one or two staging slots. Check available space and the vehicle allowance of two before booking. Loading rounds up to a whole minute. |
| Outbound pipeline | Units dispatched less units received | Ten minutes. Receipt of the last required unit determines on-time service. |

[Vehicle timing](../../plant/driving.go) includes approach, acceleration, cruise, braking, loading, unloading and a 20-second reservation at the timed crossing. A loaded forklift takes three seconds per two-metre step at cruise. A cart or empty forklift takes two. The classic line allows ten seconds each to load and unload. Industrial halls add bay turns and driver proficiency. The workshop starts with two crossing lanes and two vehicles that compete for internal deliveries. The one-lane circular-wait case belongs to trials. Travel stops for the driver calendar. [Pallets and outbound](../../plant/portfolio.go) · [Physical transfer records](../../plant/feed.go) · [Vehicle events](../../plant/transport.go) · [Workshop layout](../../plant/workshop.go)

**Example of a material balance.** A pump starts with one blank, one housing and one seal. The blank becomes a cut piece and then a ground shaft. Assembly consumes the shaft, housing and seal. Test consumes the assembled pump. One final unit carries three purchased ancestors. Count only live lots at each location. Never add historical parents to current inventory. For a job and item, `Δmachine input = internal unloads − operation issues`. This is a balance by item code, not conservation of the number of pieces through assembly.

## 3 · The same feedback structure surrounds each physical unit

```mermaid
flowchart TD
  Q[Ready operations by tool] -->|+| S([Reserve free unit])
  S -->|− B4| Q
  S -->|+| M[Transport requests]
  M -->|after delivery| A[Setup and active work]
  A -->|+| P[Power used]
  P -->|−| H[Spare power]
  H -->|+ B7| S
  A -->|+ if powered| U[Busy minutes]
  U -->|+| W[Wear]
  W -->|+ threshold| F([Fault])
  F -->|+| D[Unfinished repairs]
  D -->|− B5| U
  D -->|+ if on shift| T([Technician service])
  T -->|− B6| D
  T -->|− reset| W
  F -->|+| N[Lifetime failures]
  N -->|−| I[Next service interval]
  I -->|− R2| F
  U -->|+ after cycle| X([Completion])
  X -->|−| A
  X -->|+| O[Occupied output port]
  O -->|− B13| S
  O -->|+ if all parts present| J[Next station queue]
  J -->|+ destination reserved| K[Carrier demand]
  K -->|after approach and loading| L([Physical pickup])
  L -->|−| O
  K -->|+| M
  B[Maintenance bay] -->|+| T
  B -->|+| P
```

**Follow a stoppage.** Compare occupied outputs and passing time on the one-grinder run. The [public-session regression](../../plant/dynamics_test.go) samples the test bench every five minutes, verifies that a retained lot adds blocked time without wear and follows it through delivery and another output. A [second regression](../../plant/realism_test.go) saves while the forklift changes lanes at the parked cart. It verifies the reserved pallet still occupies Receiving and replay preserves both drivers, their vehicles and all lots.

Repeat this structure for **each serial**, sharing the ready pool by machine type. Each rotation of the scheduler inspects released jobs and their steps in stored order. A step can start when its own material dependencies have cleared. Independent operations can overlap, including two branches of the same job. A compact drive requires turning then grinding on one branch, gear cutting on another, plus bought-in bearings and a motor at assembly. A second grinder cannot produce a missing gear. The [route view](index.html) derives all catalog edges from [step inputs and outputs](../../plant/catalog.go). The kit is the leased [fallback recipe](../../plant/workshop.go).

| Quantity | Discrete rule and nonlinearity |
|---|---|
| Ready queue for tool k | Count unassigned released steps with every input available and assigned steps whose inputs have all arrived. During staging the operation leaves this count. Waiting for delivery, changing setup and running are distinct states. |
| Eligible serial | Live, free with an empty output, serviceable, staffed at port or automatic, reachable services. Prefer compatible setup, then lower wear, then layout order. Leave a draining unit for committed work only if no retained alternative. |
| Concurrent starts | Bounded by ready matches, free eligible units and `floor(remaining kW / 30)`. Existing operations get priority. This is an upper bound, since tools, job order and secondary services can prevent matches. |
| Services | The same connected path must supply all four flows. Default plant limits in power/water/air/waste order are 100/60/50/45. Link limits are 160/60/50/45 and port limits 80/40/40/30. Ordinary stations request 30/0/5/0. Grinding, turning, milling and gear cutting use 30/15/10/5. Presses, benders and packers use 30/0/25/0. Coating uses 30/30/20/25. The bay and belt draw 20 and 5 kW first. |
| Additional limits | Coating requires 25 waste units of 45. A color change adds four cleaning minutes and $3 beyond normal setup. Wiring and calibration require an electrical operator plus the same roaming technician at the port. Repairs take priority. Supervised work pauses when the technician leaves. Packing needs sufficient staging rating for one unit. |
| Work remaining | Base recipe minutes plus setup and special delays. Automatic Assembly and Test use `ceil(base / 2)`. Each serial remembers the part fixture. The two pump variants use a common saw fixture. A new grinding profile takes three minutes. See [setup rules](#setup-and-transport). Truing can repeat its base time, with 5% risk at workshop staffing. A suspended minute extends the due completion by one. |
| Wear and faults | A powered, on-shift minute of active work adds one wear unit. Draw the next threshold after reset as `30 + draw(0…8) − min(2 × failures, 12)`. At threshold, retain the job, increment failures and start a repair. |
| Repair backlog | Remaining technician-minutes summed over failed serials. Each fault adds 28–37 minutes, or the integer part of one quarter of that for new faults with a live bay. At most one such minute clears per working minute after walking. One spare is stocked. The technician collects it at Receiving, prepays $42 and carries it to the machine. Baseline replacement takes 20 minutes plus truck and berth waits. Without one, wait. Every two hours on duty an unoccupied serial at 75% of its interval can instead receive five minutes of preventive service. Reset wear at completion, keep accumulated failures. |
| Utilities | 100 kW supply plus 40 if expanded. Subtract 20 while the bay is live, then 30 for each running operation. Capacity steps are 3, 2, 4 and 4 for base, bay, extension, both. Electricity and waste use accrue charges, with integer rounding on cumulative consumption. |

[Assignment](../../plant/stations.go) · [Work and setup](../../plant/market.go) · [Special operations](../../plant/portfolio.go) · [Wear](../../plant/wear.go) · [Interruption order](../../plant/forecast.go) · [Metering](../../plant/utilities.go)

### Setup and transport

The [physical rules](../../plant/crew.go) use fixture changes of one minute for test and electrical test, three for grinding, four for turning and milling, five for bending, six for gear cutting and two otherwise. Coating adds four cleaning minutes on a change. The first fixture is assumed to be ready. Manual changeover occupies the unit and qualified operator. Powered assembly and test use a timed automatic program change. These are tuning assumptions. The operation keeps setup minutes remaining across interruptions.

Each station has one input reservation. The [transfer scheduler](../../plant/feed.go) pins the step to a specific unit and records its input lot IDs. Every five seconds idle vehicles look for work in job and recipe order. The forklift first checks inbound arrivals. The shipping cart can also be busy with a feed move when a finished job calls for it. A vehicle starts at its last position. It must travel empty to the origin before loading. Production exposes driver, vehicle, source, destination, lots and elapsed seconds. Those records survive a save and drain. One unit cannot have another operation start while awaiting components. A specialist can be idle precisely because both vehicles are busy.

![Two-job example with exclusive walking, setup, equipment and driving intervals](crew.svg)

The example starts with one licensed driver. A second cart alone leaves the finish at 515 seconds. Adding a second qualified driver too lowers it to 498. Without a dedicated assembler the cross-trained setter has to walk back and forth and takes 612 seconds. These are examples for reasoning about exclusive claims, not workshop cycle estimates.

## 4 · People, building and time

```mermaid
flowchart LR
  player([Player purchase]) --> reserve[Reserved capital]
  reserve -->|installer travel and testing| units[Live equipment]
  units -->|manual posts| vacant[Unstaffed posts]
  vacant -->|use relief first| fill([Assign])
  hire([Recruit if needed]) --> staff[People employed]
  staff --> fill
  fill -->|walk| port[Operator in place]
  port -->|− B9| vacant
  port -->|+| start([New work])
  units -->|automatic alternative| handoff([Finish manual cycle])
  handoff --> relief[Relief pool]
  relief --> fill
  staff --> wages([Earn wages])
  wages -->|−| cash[Cash]
  cash -. affordability .-> player
  time[Time on duty] -->|+| fatigue[Fatigue]
  rest[Break or night] -->|−| fatigue
  fatigue -->|+ step delay| walking[Walking time]
  walking -->|delays| port
  remove([Player removal]) --> drain[Draining equipment]
  drain -->|dependent loads departed| salvage([Salvage])
  salvage --> cash
  salvage --> relief
```

- **Manager and installer.** The core roster grows toward nine hires beyond the founder. Hiring costs $25 each with initial arrival delays of 120 seconds plus ten per role index. The installer follows an aisle, typically adding 25 seconds for a machine plus two per path step. Reserve the quote immediately and pay as equipment goes live. Construction must leave $1,000 clear when purchased. Only the builder changes the footprint or orders equipment.
- **Sales, buyer and planner.** These named workers report actions of the common scheduler. Sales reviews compatible requests, the buyer prepays and the planner tracks receipts. They have no independent inbox processing times or learning model. Receiving support is a duty label. Its headcount does not multiply forklift speed.
- **Operators and relief.** Required posts come from attended units. Compatible relief precedes recruitment. Hand assembly and sawing share a credential. Wiring and calibration share another. Other operator trades are separate. If needed, the crew checks for additional operators every ten seconds on shift. Commissioned automation replaces new hand starts. An occupied bench keeps its operator through completion. Removing the last automatic cell allows manual work again. Relief stays on payroll. Released jobs take priority over training. With no vacancy, a learner can earn a second trade after 1,800 shared seconds with an idle specialist at their port. A mentor cannot simultaneously operate.
- **Technician and drivers.** The technician collects a spare at Receiving and keeps that assignment until the repair ends. Each vehicle has a dedicated qualified driver who walks to it before driving. Vehicles carry inputs between all production stages. Individual walking takes two seconds per cell plus one at fatigue 10,000 or above. Active seconds raise fatigue by one to 18,000. Break and off-duty seconds remove ten to zero. Wages accrue on paid seconds at $24/hour for the manager and $18/hour otherwise. After 5,400 fatigue seconds, attended operations add one percentage point of correction risk per 600 further seconds, capped at 15%. Each failed check adds three minutes to gauge and correct the same clamped work plus $2.50. There is no second roll.
- **Removal.** Sales re-evaluates the route. A last specialist retains promised work, and jobs that used the serial protect it through departure. Salvage is one quarter of cost. A rack must clear staged loads and the maintenance bay waits for repairs. Acquired floor space and worker availability are separate effects.

**Clock boundary.** The plant steps each simulated second. The default shift is 08:00–16:00 with a 30-minute break at noon and a staggered relief break. The minute scheduler blocks starts during the common break and checks the unmodified recipe time against shift end. Attended work, including setup, holds without its qualified operator at the port. Automatic Assembly and Test can finish unattended. For an active cycle that is past setup and due within 30 minutes, only its operator and any required supervisor may stay at 150% pay. They leave on completion, suspension or at 16:30. Loading, walking, repairs and wear observe calendar gates. The machine scheduler resolves time in whole minutes and transport in seconds.

On a production minute the crew can review sales before processing. Customer history checks arrival timestamps, including that minute. Service and utility arbitration precede completions, then release, cart booking, customer receipts and pickups, deadline checks and new work. The same-minute receipt counts. A staging space vacated at pickup may only admit another cart on the next booking pass. Forecasts replay a detached schedule for up to 365 minutes in this mode and do not bind sales. A deliberate pause freezes simulated time. Saved speed resumes without offline production.

[Clock](../../plant/clock.go) · [Management and construction](../../plant/site.go) · [Labor](../../plant/labor.go) · [Staffing](../../plant/stations.go) · [Tick order](../../plant/forecast.go)

## 5 · Customers, supplier commitments and working capital

```mermaid
flowchart TD
  cash[Unreserved cash] -->|+ B1| accept([Units booked])
  accept -->|+| pay([Prepayments])
  pay -->|−| cash
  pay -->|+| queue[Supplier work outstanding]
  queue -->|+ delay| input[Material available]
  input -->|+ if released| made([Production])
  made -->|+| stage[Slots occupied]
  stage -->|− B8| room[Space for next load]
  room -->|+| load([Cart unloads])
  load -->|+| stage
  stage -->|+ at pickup| depart([Departures])
  depart -->|−| stage
  depart -->|+ R1| cash
  depart -->|+ after ten minutes| receipt([Receipts])
  receipt -->|+ if complete by due| streak[Success streak]
  streak -->|+ 1 to 2 to 4| size[Next request]
  size -->|+ at review| accept
  accept -->|+ near saturation| delay[Time to last unit]
  delay -->|− B2| streak
  delay -->|miss| trust[Buyer confidence]
  trust -->|caps every variant| size
  cash -->|−| gap[Protected shortfall]
  gap -->|+ B10| draw([Credit draw])
  draw -->|+| cash
  draw -->|+ principal and fee| debt[Outstanding debt]
  debt -->|+ if eligible| repay([Repayment])
  repay -->|−| debt
  repay -->|−| cash
```

1. A route is eligible when every tool kind has a live retained unit. A breakdown leaves capability installed. If no specialist route qualifies, the crew offers seal kits. Named buyers represent standing demand for each product. An inquiry is information. Only booking creates a contract.
2. A changed product set prompts review on the next minute. Otherwise Sales normally reviews every 90 minutes through minute 400 on staffed days. Rotate among feasible products and consider at most two different products per pass. Each product waits for its previous delivery. This gate is by **product**, even when the buyer is the same.
3. For product p, the on-time streak is capped at two and resets on a miss. Requested units are the smaller of `2^streak` and the buyer-wide cap. Each missed order subtracts 48 from 100 confidence across the account. Each loss decays by one every 30 minutes. Below 60 the cap is one, below 85 two, otherwise four. Accepted quantities stay fixed. After a completed late high-duty pump or heavy drive, confidence below 85 permits one future review to favor the standard pump or compact drive respectively. Both variants must be available without outstanding orders. There is no general interchangeability rule. In a fresh workshop the ordinary booked amount is bounded by that request and `floor(max(0, cash − reserved) / material cost)`, consuming the available budget in review order. The buyer prepays immediately. A review with no affordable offer and no outstanding work can finance one restart.
4. Due time is acceptance plus 180 minutes. A shared truck departs at minutes 60, 120, …, 480 each day with four slots for the entire manifest. Check each staged unit in order. A job that does not fit remains at the dock. Storage costs $0.01 per finished slot-minute on site. Handling costs $0.50 per slot at staging.
5. Each departure earns unit revenue. A complete dispatch projected to arrive on time may earn $800 once per 180-minute **acceptance** window. Customer receipt comes ten minutes later. A one-minute pickup miss can postpone payment and reset the next order size. A due order remains open.
6. Cash changes by shipment revenue, setup credit, salvage and borrowing, less prepayments, installation, recruiting, payroll, utility charges, repair parts, cleaning and debt service. A reservation changes affordability before it changes cash. Emergency draws cover designated gaps and add a 5% fee rounded up to cents. At setup payment, available cash above reserved funds plus $948 pays fees first and then principal.

[Requests](../../plant/inquiries.go) · [History, affordability and fees](../../plant/offers.go) · [Booking](../../plant/portfolio.go) · [Dispatch](../../plant/market.go) · [Credit](../../plant/finance.go)

## Reproduce or challenge the findings

Run from the repository root in PowerShell 7 with Go, Node, the project's existing Playwright installation and Edge. These commands refresh only the documentation exhibit. Review changes to the measured table and narrative when rules change.

```powershell
go run docs/dynamics/observe.go | node docs/dynamics/render.mjs
node docs/dynamics/check.mjs
```

[Observer](observe.go) uses isolated temporary SQLite saves, the public session, actual clock and snapshot APIs. Each sample checks the unit partition, dispatched units, WIP and staging bounds, the site cash ledger and the electricity ceiling. [Renderer](render.mjs) embeds the samples and catalog into the HTML. [Browser check](check.mjs) exercises the diagrams and exports the SVG. The seal kit is defined separately in the workshop and mirrored in the route view. The eleven runs use an unchanged starting seed. The fifth tab and [crew timeline](crew.svg) are a separate illustrative two-job example. Its cell distances, roster, fixture time and dispatch sequence are independent of the recorded runs. These are regression observations, not independent statistical replications.

For flow studies, sum job-seconds over the interval and divide by elapsed seconds for average released WIP. Compare this with completion rate times mean residence time only on a consistent, sufficiently stable boundary. Opening and closing cohorts distort a one-shift comparison. For example, shipped units include goods still in transit, while completed jobs can be sitting at the dock. Use per-unit timestamps to explain a single delay.

Continue to the [scenario map and capacity tests](experiments.md).
