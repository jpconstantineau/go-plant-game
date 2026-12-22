# Industrial dynamics of Plant Floor

[Open the interactive SVG diagrams](index.html) · [Standalone plant map](overview.svg) · [Workshop design](../workshop.md) · [Interaction gaps and experiments](experiments.md)

**Where did the queue go?** Two saws feeding a single grinder left grinding work waiting at 157 of 481 minute marks. A second grinder cut that to 29. Both workshops shipped and delivered 10 units by the end of the shift. The second workshop ended with $1,815.44 less cash. The queue was real. The case for spending on it depended on the rest of the plant.

![Workshop material, information and cash flows](overview.svg)

## Scope and interpretation

This is an executable observation study and a causal model of [the physical workshop simulation](../../plant/). The **workshop** is the autonomous game. [Other experiments](experiments.md) use distinct rules. **Proposals** are explicitly hypothetical. The Go scheduler remains authoritative. The diagrams aggregate its individual people, jobs, lots and events. They cover business and physical rules, excluding graphics, save mechanics and dialogue wording.

Use the [offline explorer](index.html) by opening the file in a browser after checkout. GitHub's file view shows source. Select a feedback loop, inspect any of the 20 catalog recipes or the fallback kit, then compare recorded shifts at the same time. The diagrams require no server.

A **stock** is a quantity at an instant. A **flow** changes it over an interval. A **delay** separates a decision from its effect. A **gate** admits or refuses a discrete event. Every stock follows `next = previous + entries − exits` in its own units. Counts below are events over an interval. Divide by its duration for rates. In causal diagrams a + link means that more of the cause tends to increase the effect, holding other inputs fixed. A − link reverses direction. An even number of negative links reinforces a disturbance (R). An odd number balances it (B). A delay can make a balancing response overshoot. These are local tendencies, not a claim that output grows indefinitely.

This interpretation follows [MIT's introduction to stocks, flows and feedback](https://ocw.mit.edu/courses/esd-04j-frameworks-and-models-in-engineering-systems-engineering-system-design-spring-2007/1ee1403e66dd11620b11f677d6984554_lec23.pdf). Separating information from physical shipments draws on the [MIT production and distribution game](https://proceedings.systemdynamics.org/1988/proceed/sterm334.pdf). The timings and economics below come from the game.

## A shift with the same starting plant

Two saws in every run. New workshop, original leased benches, automatic bay selection, purchases in the listed sequence before the clock moves. Each row is a separate eight-hour shift. Rack means eight staging slots instead of two. Bay means faster repairs and a continuous 20 kW load. Auto means powered assembly. Figures are cumulative through 16:00 except closing cash.

| Grinders | Rack | Bay | Auto | Booked units | Shipped | Received | Late orders | Faults | Interrupted machine-min | Cash |
|---:|:---:|:---:|:---:|---:|---:|---:|---:|---:|---:|---:|
|1|–|–|–|14|10|10|1|6|302|$8,757.93|
|2|–|–|–|10|10|10|2|4|315|$6,942.49|
|1|yes|–|–|11|11|11|2|5|196|$8,655.13|
|2|yes|–|–|18|15|14|1|10|442|$7,025.81|
|1|–|yes|–|18|14|12|0|8|91|$8,532.53|
|2|–|yes|–|18|15|14|0|9|111|$7,270.39|
|1|yes|yes|–|18|18|18|0|11|119|$8,513.09|
|2|yes|yes|–|18|18|17|0|11|107|$7,154.11|
|2|yes|yes|yes|22|19|18|0|13|107|$6,038.27|

**Interaction test.** At the original dock, the effect of adding a grinder on receipts changes by `(14 − 12) − (10 − 10) = 2` units when the maintenance bay is installed. With the rack, the equivalent contrast is `(17 − 18) − (14 − 11) = −4`. With both the rack and the bay, one and two grinders both shipped 18. One unit from the two-grinder run was still in transit at shift end. These are separate runs with demand feedback.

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
  pay([Buyer prepays]) --> pipe[Inbound before ETA]
  pipe --> eta([Lead time elapses]) --> recv[Due at receiving]
  recv --> book([Reserve pallet]) --> fork[Approach, load and forklift travel]
  fork --> put([Unload]) --> raw[Store · unissued purchased lots]
  raw --> match([Reserve one destination for the step])
  semi[Intermediate at source port] --> match
  match --> move[Cart or forklift · load and travel]
  move --> docked[Input lots at reserved station]
  docked --> issue([All inputs here and crew present])
  issue --> held[Lots issued to one station]
  shifts -.-> move
  crossing -.-> move
  held --> convert([Finish and consume source lots])
  convert -->|more steps| semi
  convert -->|last step| ready[Saleable output in Store]
  ready --> collect([Reserve cart]) --> cart[Product on outbound move]
  cart -->|via Finished| slots[Carrier staging]
  slots --> pickup([Pickup]) --> carrier[In transit] --> customer([Customer receipt])
  slots -. "free space gates collection" .-> collect
  shifts[Drivers and shifts] -.-> fork
  shifts -.-> cart
  crossing[Shared aisle crossing] -.-> cart
  crossing -.-> fork
```

| Location or stock | Units and change | Gate or delay |
|---|---|---|
| Purchasing pipeline | Parts prepaid less parts reaching ETA | Fixed lead of 6 or 10 minutes by catalog product, 4 for kits. The supplier has no simulated queue. |
| Receiving | Due parts less parts reserved on a pallet | One forklift takes due parts of one job, up to the smaller of receiving limit and 12. The default limit is 36. This limits grouping, with no hard cap on accumulated due parts. |
| Reserved, pallet and vehicle | Items assigned less items put away | One representative lot carries the inbound trip. Companion lots move into Store on the same unload. Both vehicles also feed workstations. Avoid counting the vehicle and its lots twice. |
| Raw store | Inbound unloads less reservations for work | Exact job claims. Each part needs another trip to the machine. |
| Intermediate output | Step completions less collections, by source port | Output stays at the producing unit until collected. Output storage has no independent slot cap. |
| Internal transfer | Lots booked less lots unloaded | One cart or forklift and its driver. Group lots only for the same source and destination step within vehicle capacity. A driver cannot work two moves. |
| Machine input | Delivered components less issues | One assigned operation per unit including its staging time. Wait for every required lot at that unit. |
| Machine or bench | Input lots issued less lots consumed at completion | Setup, work, utility holds and faults. A finished operation produces one output lot with all parent IDs and summed input cost. Piece counts change at joins. |
| Finished goods | Final outputs less departures | Includes waiting product, cart reservations, movement and staged goods. Finished is a waypoint on the cart path. The WIP and Hold floor areas do not enforce workshop storage or inspection. |
| Dock | Occupied slots increase on unload and decrease at departure | One cart carries a unit. A job uses one or two staging slots. Check available space and the vehicle allowance of two before booking. Loading rounds up to a whole minute. |
| Outbound pipeline | Units dispatched less units received | Ten minutes. Receipt of the last required unit determines on-time service. |

Vehicle timing includes approach, two seconds per path step, ten seconds each for loading and unloading, and a 20-second reservation at the timed crossing. The workshop starts with two crossing lanes and two vehicles that compete for internal deliveries. The one-lane circular-wait case belongs to trials. Travel stops for the driver calendar. [Pallets and outbound](../../plant/portfolio.go) · [Physical transfer records](../../plant/feed.go) · [Vehicle events](../../plant/transport.go) · [Workshop layout](../../plant/workshop.go)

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
  X -->|+ if all parts present| J[Next station queue]
  B[Maintenance bay] -->|+| T
  B -->|+| P
```

Repeat this structure for **each serial**, sharing the ready pool by machine type. Each rotation of the scheduler inspects released jobs and their steps in stored order. A step can start when its own material dependencies have cleared. Independent operations can overlap, including two branches of the same job. A compact drive requires turning then grinding on one branch, gear cutting on another, plus bought-in bearings and a motor at assembly. A second grinder cannot produce a missing gear. The [route view](index.html) derives all catalog edges from [step inputs and outputs](../../plant/catalog.go). The kit is the leased [fallback recipe](../../plant/workshop.go).

| Quantity | Discrete rule and nonlinearity |
|---|---|
| Ready queue for tool k | Count unassigned released steps with every input available and assigned steps whose inputs have all arrived. During staging the operation leaves this count. Waiting for delivery, changing setup and running are distinct states. |
| Eligible serial | Live, free, serviceable, staffed at port or automatic, reachable services. Prefer compatible setup, then lower wear, then layout order. Leave a draining unit for committed work only if no retained alternative. |
| Concurrent starts | Bounded by ready matches, free eligible units and `floor(remaining kW / 30)`. Existing operations get priority. This is an upper bound, since tools, job order and secondary services can prevent matches. |
| Additional limits | Coating requires 25 waste units of 45. A color change adds four cleaning minutes and $3 beyond normal setup. Wiring and calibration require an electrical operator plus the same roaming technician at the port. Repairs take priority. Supervised work pauses when the technician leaves. Packing needs sufficient staging rating for one unit. |
| Work remaining | Base recipe minutes plus setup and special delays. Automatic Assembly and Test use `ceil(base / 2)`. Each serial remembers the part fixture. The two pump variants use a common saw fixture. A new grinding profile takes three minutes. See [setup rules](#setup-and-transport). Truing can repeat its base time, with 5% risk at workshop staffing. A suspended minute extends the due completion by one. |
| Wear and faults | A powered, on-shift minute of active work adds one wear unit. Draw the next threshold after reset as `30 + draw(0…8) − min(2 × failures, 12)`. At threshold, retain the job, debit $42, increment failures and start a repair. |
| Repair backlog | Remaining technician-minutes summed over failed serials. Each fault adds 28–37 minutes, or the integer part of one quarter of that for new faults with a live bay. At most one such minute clears per working minute after walking. Reset wear at completion, keep accumulated failures. |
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
- **Operators and relief.** Required posts come from attended units. Compatible relief precedes recruitment. Hand assembly and sawing share a credential. Wiring and calibration share another. Other operator trades are separate. If needed, the crew checks for additional operators every ten seconds on shift. Commissioned automation replaces new hand starts. An occupied bench keeps its operator through completion. Removing the last automatic cell allows manual work again. Relief stays on payroll. A newly freed worker may just wait if there is no vacant post.
- **Technician and drivers.** A single technician walks to failed equipment in layout order. Each vehicle has a dedicated qualified driver who walks to it before driving. Vehicles carry inputs between all production stages. Individual walking takes two seconds per cell plus one at fatigue 10,000 or above. Active seconds raise fatigue by one to 18,000. Break and off-duty seconds remove ten to zero. Wages accrue on paid seconds at $24/hour for the manager and $18/hour otherwise. Current workshop fatigue affects walking, with no direct general defect or machining penalty.
- **Removal.** Sales re-evaluates the route. A last specialist retains promised work, and jobs that used the serial protect it through departure. Salvage is one quarter of cost. A rack must clear staged loads and the maintenance bay waits for repairs. Acquired floor space and worker availability are separate effects.

**Clock boundary.** The plant steps each simulated second. The default shift is 08:00–16:00 with a 30-minute break at noon and a staggered relief break. The minute scheduler blocks starts during the common break and checks the unmodified recipe time against shift end. Attended work, including setup, holds without its qualified operator at the port. Automatic Assembly and Test can finish unattended. Loading, walking, repairs and wear observe calendar gates. The machine scheduler resolves time in whole minutes and transport in seconds.

On a production minute the crew can review sales before processing. Customer history checks arrival timestamps, including that minute. Service and utility arbitration precede completions, then release, cart booking, customer receipts and pickups, deadline checks and new work. The same-minute receipt counts. A staging space vacated at pickup may only admit another cart on the next booking pass. Forecasts replay a detached schedule for up to 365 minutes in this mode and do not bind sales. A deliberate pause freezes simulated time. Saved speed resumes without offline production.

[Clock](../../plant/clock.go) · [Management and construction](../../plant/site.go) · [Labor](../../plant/labor.go) · [Staffing](../../plant/stations.go) · [Tick order](../../plant/forecast.go)

## 5 · Customers, supplier commitments and working capital

```mermaid
flowchart TD
  cash[Unreserved cash] -->|+ B1| accept([Units booked])
  accept -->|+| pay([Prepayments])
  pay -->|−| cash
  pay -->|+ after lead| input[Material available]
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
3. For product p, the on-time streak is capped at two and resets on a miss. Requested units are `2^streak`. In a fresh workshop the ordinary booked amount is bounded by that request and `floor(max(0, cash − reserved) / material cost)`, consuming the available budget in review order. The buyer prepays immediately. A review with no affordable offer and no outstanding work can finance one restart.
4. Due time is acceptance plus 180 minutes. Reviews append pickup opportunities at offsets 60, 120, 170, 230, 290 and 350 minutes. These times are shared across orders, even when a review books nothing. Capacity normally resets to 12 **per order** at a pickup. There is no single workshop truck competing across all orders. Actual dock space and cart availability still limit what can load.
5. Each departure earns unit revenue. A complete dispatch projected to arrive on time may earn $800 once per 180-minute **acceptance** window. Customer receipt comes ten minutes later. A one-minute pickup miss can postpone payment and reset the next order size. A due order remains open.
6. Cash changes by shipment revenue, setup credit, salvage and borrowing, less prepayments, installation, recruiting, payroll, utility charges, repair parts, cleaning and debt service. A reservation changes affordability before it changes cash. Emergency draws cover designated gaps and add a 5% fee rounded up to cents. At setup payment, available cash above reserved funds plus $948 pays fees first and then principal.

[Requests](../../plant/inquiries.go) · [History, affordability and fees](../../plant/offers.go) · [Booking](../../plant/portfolio.go) · [Dispatch](../../plant/market.go) · [Credit](../../plant/finance.go)

## Reproduce or challenge the findings

Run from the repository root in PowerShell 7 with Go, Node, the project's existing Playwright installation and Edge. These commands refresh only the documentation exhibit. Review changes to the measured table and narrative when rules change.

```powershell
go run docs/dynamics/observe.go | node docs/dynamics/render.mjs
node docs/dynamics/check.mjs
```

[Observer](observe.go) uses isolated temporary SQLite saves, the public session, actual clock and snapshot APIs. Each sample checks the unit partition, dispatched units, WIP and staging bounds, the site cash ledger and the electricity ceiling. [Renderer](render.mjs) embeds the samples and catalog into the HTML. [Browser check](check.mjs) exercises the diagrams and exports the SVG. The seal kit is defined separately in the workshop and mirrored in the route view. The nine runs use an unchanged starting seed. The fifth tab and [crew timeline](crew.svg) are a separate illustrative two-job example. Its cell distances, roster, fixture time and dispatch sequence are independent of the recorded runs. These are regression observations, not independent statistical replications.

For flow studies, sum job-seconds over the interval and divide by elapsed seconds for average released WIP. Compare this with completion rate times mean residence time only on a consistent, sufficiently stable boundary. Opening and closing cohorts distort a one-shift comparison. For example, shipped units include goods still in transit, while completed jobs can be sitting at the dock. Use per-unit timestamps to explain a single delay.

Continue to the [scenario map and proposed experiments](experiments.md).
