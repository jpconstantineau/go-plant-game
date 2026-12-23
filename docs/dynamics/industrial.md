# Production campus dynamics

[All 27 station diagrams](routes.md) · [Research and assumptions](../research/factory-routes.md) · [Automated playthroughs](../../plant/campus_test.go) · [Classic workshop experiment](README.md)

**Builder’s experiment** — Place a Tank crimper and Leak test in a Factory. The crew uses the leased assembly bench to mate bought cores, tanks and seals. Watch the inspector, cart and truck. Add a second crimper and see which resource now sets the pace. A second crimper needs an operator, tooling, incoming stock and a free exit. Engineering competes for payroll and creates new demand without a player prompt.

## Starting with an empty factory

Choose **Empty factory · Build from scratch**. The existing shell has a west entrance and administrative desks. The player buys the production infrastructure. A manager recruits an installer, then hires the production crew when logistics are available. The clock, payroll and construction continue without a prompt. The other factory presets still offer leased infrastructure.

1. Open **Plan**. Set the length to 16 and rotate **Aisle** east. Place the first square at the yellow entrance (0, 4).
2. Open **Facilities and flow**. Face south. Place **Truck dock** at (0, 3), **Hand assembly** at (6, 3) and the **Test** machine at (10, 3).
3. Face north. Along row 5 place **Receiving**, **Raw stock**, **Cart**, **WIP rack**, **Forklift**, **Finished stock** and **Shipping** at columns 0, 2, 3, 5, 8, 13 and 15 respectively. Add a partition at (4, 3) facing south to reserve that square. The rack and partition are optional.
4. Run the clock. A seal kit needs assembly and test. Watch the receiver, inspector, stock clerk, operator and drivers, then follow the order to shipment. Each additional rack and each parallel station has its own address. Click a machine on the floor to inspect that serial. Blue indicates installation. Rack tops indicate low stock in amber, ordinary stock in green, full in orange and an aisle pallet in red.

The receiving door fits the west boundary. One inbound berth, one receiving area, one shipping area, one cart and one forklift serve a hall. The external outbound trailer uses Shipping. A remote receiving desk costs an extra forklift trip from the door. Rejections make the return trip. Raw stock has six component places and finished stock holds two shipping slots in an empty factory. Additional parts and goods racks add 12 and 8 respectively. A WIP rack stores two intermediate pieces. A pallet outside storage can only appear after a staffed unloading operation. Each affected port accepts one overflow batch. The next load waits upstream or moves directly to a reserved inbox if feasible. The pickup removes the obstruction. This is a failure condition, not a recommended storage practice.

### Loaded turns and two-way aisles

On **Empty factory**, pause and enter **Plan**. Choose two-way aisles. Start at (0,4) and draw east 11 squares, south 3 from (10,5), then west 10 from (9,7). The runs join by their edges. Receiving and shipping share a wall while their ports face opposite legs. The shortest path between those ports is 23 squares. To keep the U, leave the middle free of cross-links.

| Tool | Anchor | Face |
| --- | --- | --- |
| Truck dock | (0,3) | South |
| Receiving · Forklift | (0,5) · (2,5) | North |
| Shipping · Cart | (0,6) · (4,6) | South |
| Raw stock · Hand assembly · Test · Finished stock | (9,8) · (7,8) · (4,8) · (2,8) | North |

```mermaid
flowchart LR
  door[Truck dock] --> recv[Receiving]
  recv -->|Loaded fork east| top[Turn at 10,4]
  top -->|South| bottom[Turn at 10,7]
  bottom -->|West| raw[Raw stock]
  raw --> assemble[Hand assembly] --> test[Test] --> fg[Finished stock] --> ship[Shipping]
  ship -.->|Payment funds lane work| apron[Passing space and turning apron]
  apron -.-> top
  apron -.-> bottom
```

[Two public-session runs](../../plant/u_route_test.go) each shipped at minute 120. In the second, single track at (10,4) blocked a loaded forklift at (9,4). The lot stayed aboard through the hold. A one-square upgrade let it continue. The delay fit inside the pickup window. The same tests reopen a save with the loaded vehicle in motion.

```mermaid
flowchart TD
  work[Loads waiting for pickup] --> routes[Loaded path and direction of approach]
  space[Lane width and load diagonal] --> routes
  routes -->|Too tight| alternate{Wide alternative?}
  alternate -->|Yes| routes2[Longer route]
  alternate -->|No| hold[Stop before the bend with lot aboard]
  widen[Installer completes passing lane] --> space
  hold -->|Widened| routes
  routes2 --> reserve
  routes -->|Fits| reserve{Braking distance clear?}
  foot[Walking and bay claims] --> reserve
  fleet[Other truck and lane changes] --> reserve
  shift[Break or relief due] --> reserve
  reserve -->|No| wait[Wait with driver and load]
  wait --> reserve
  reserve -->|Yes| claim[Claim adjacent links and turn exit]
  claim --> ramp[Accelerate, cruise, slow for bend, brake]
  ramp -->|On arrival| free[Release behind truck]
  free -->|Less contention| reserve
  ramp --> unload[Unload and return carrier to pool]
  unload -->|Fewer loads| work
  hold -->|Less pickup capacity| work
```

**Model limits.** The [Go movement scheduler](../../plant/driving.go) reserves up to four links, or the two halves of a bend, before departure. Each ramp lasts two seconds, adding one second above cruise time. A loaded forklift cruises at two metres every three seconds, other mobile carriers at one metre per second. Each half of a bend adds a second. Reversing backs out. A parking or loading port is a recessed alignment area. Shift relief walks to the parked vehicle. The map saves direction, load and outstanding reservations.

The two-metre grid measures route distance. Widths use scaled clearances within a tile. Comparing the body diagonal plus clearance with the apron allows a compact cart or empty fork through a tight bend while a pallet needs a wider one. A paid upgrade uses that tile's reserved space. It does not consume a neighboring plot. This is a conservative traffic model with discrete reservations and curved visual interpolation. The sample speeds, sizes and ramps are gameplay settings. They cannot size a real warehouse. [OSHA on speed and rear swing](https://www.osha.gov/etools/powered-industrial-trucks/operating-forklift/traveling-maneuvering) and [Toyota on load dimensions and turning clearance](https://www.toyotaforklift.com/resource-library/blog/warehousing-operations/calculating-forklift-aisle-width-minimums) informed the constraints.

### Traffic and incentives

```mermaid
flowchart TD
  demand[Customer orders] --> planner[Planner releases work]
  planner --> active[Active WIP]
  active -->|More chances to fill idle stations| runs[Cycles and setups]
  runs -->|Use and wear| repairs[Service demand]
  repairs -->|Lower usable capacity| backlog[Unfinished orders]
  runs --> stock[Finite output and rack positions]
  stock -->|Overflow after unload| spill[Aisle pallet]
  spill -->|Longer trips| waits[Traffic queue]
  walks[Walking claims at both junctions] --> waits
  waits -->|Fewer pickups| stock
  waits --> backlog
  backlog --> expedite[Expediter pushes tight jobs]
  expedite -->|May break a run| runs
  setup[Reuse fixture to reduce cost] --> runs
  board[Kanban board] -->|Restrict new releases| planner
  runs --> shipped[Departure and income]
  shipped -->|Free capacity| stock
  shipped --> margin[Operating profit estimate]
  repairs -->|Cost| margin
```

Each walking leg claims both ends until arrival. The Go scheduler validates adjacent live cells and rejects footprints intersecting planned or installed equipment, walls or racks. A port has six work or waiting positions, a separate walking strip, one or two vehicle tracks and space at its edge for one misplaced pallet. At shift change, excess staff wait off the floor by the entrance. The driver occupies the vehicle. Stationary vehicles leave walking clearance. An active pedestrian crossing holds motor traffic. A lane change claims both tracks. An aisle pallet costs eight extra seconds on an affected approach or exit, subject to the existing slow-pass rule. The floor scales people and equipment to these symbolic positions. Go controls the timing and clearance envelope. Impacts and tire physics are outside the model. The separate controlled trials retain their own movement assumptions.

The industrial planner releases up to eight units. The scheduler favors ready work, paired batches and reuse of a setup. Maintenance discourages routing to machines near service. Expediting competes with setup reuse until the last 15 minutes, when shipment time takes precedence. Building the $200 board switches to four circulating units and earliest due dates. Existing jobs keep their assignments. This is a simplified plant-wide pull rule. The dispatch display counts changes in recommended priority, not forced preemptions. The profit estimate recognizes materials at shipment and expenses current operating costs. It excludes capital purchases, grants, principal and inter-hall transfers. It does not depreciate machines or allocate labor to inventory. Machine utilization counts productive minutes divided by staffed-calendar observation minutes. Counters on older saves begin with the upgrade.

**Measured result.** [The two-shift comparison](../../plant/pressure_test.go) ran a WIP rack, crimper, leak test, wire stripper, terminal crimper, electrical test and automated assembly and test. Each layout prepared 13 manifests, accumulated 2,721 occupied spill seconds and added 48 seconds of slow travel. The board left $31,302.58 against $31,502.58 without it. Here the extra spending bought no improvement in departures. A full rack initially caused a circular wait. Direct movement to an already reserved inbox restored flow while retaining real loading and travel. The distant storage layout below made 75 trips. The longer acceleration and travel intervals kept its deliveries below the nearby layout.

### Industrial precedents

- [Delphi Delco, Kokomo](https://www.lean.org/the-lean-post/articles/following-four-steps-to-a-lean-material-handling-system-leads-to-a-leap-in-performance/) documented aisle congestion, separate stores near receiving and shipping and intermediate stock for assembly. [An assembly-line material-flow project](https://news.orgatex.com/en/case-studies/en/von-der-staplerversorgung-zur-sicheren-taktstra%C3%9Fe-materialfluss-mit-fifo-und-milkrun-neu-organisiert) also recorded obstructed aisles. [Oasis Foods](https://www.asafe.com/en-us/resources/case-studies/oasis-foods/) separated people and powered traffic.
- [Iowa City brush production](https://www.lean.org/the-lean-post/articles/toothbrush-plant-reverses-decay-in-competitiveness/) used material handlers, intermediate trays and replenishment cards. [Lean accounting field study](https://www.lean.org/the-lean-post/articles/creating-the-course-and-tools-for-a-lean-accounting-system/) explains the conflict between unit cost and system performance.
- [Equipment stability study](https://www.lean.org/the-lean-post/articles/build-your-house-of-production-on-a-stable-foundation/) used maintenance histories and operator signals. [Carolina Precision Manufacturing](https://www.machinemetrics.com/carolina-precision) monitored machine uptime, jobs and setups. Vendor cases establish examples of use. The game’s timings, prices, capacities, scoring weights and service thresholds are design choices.

## Placing a line

```mermaid
flowchart LR
  inquiry[Customer inquiry] --> needs[Required machines and missing steps]
  needs --> choice[Player chooses equipment and site]
  choice --> turn[Orientation and run length]
  turn -->|Manual| join[Join adjacent powered segments]
  turn -->|Automatic bay link| spur[Find shortest clear connection]
  join --> path[Service pads and aisle graph]
  spur --> path
  path --> quote[Combined aisle and utility quote]
  quote -->|Purchase reserves cash| install[Installer walks and extends network]
  install -->|Commission| capacity[Compatible stations]
  capacity -->|Feasible route| orders[Sales and material commitments]
  orders --> queue[Work waiting by station]
  queue -->|Visible pressure| choice
  queue --> cycle[Setup and processing]
  capacity --> cycle
  resources[Skilled labor and power] --> cycle
  cycle --> output[Output held for collection]
  output -->|Blocks next start| cycle
  output --> move[Staffed transfer to free space]
  path -->|Distance and shared crossings| move
  move -->|Frees station| capacity
  move --> ship[Downstream operations and shipment]
  ship -->|Repeat demand| inquiry
```

The preset Factory starts with leased benches and an existing service spine. Each new bay has 1 to 60 contiguous 2 m pads and an adjacent bidirectional aisle. The site boundary limits usable length. The builder chooses the side of the aisle and can connect runs manually. A 90° turn swaps the width and depth of a long machine. Its service port rotates with it. The connection avoids equipment and other reserved pads. It can join a planned spur, so queued work can depend on earlier construction. Each new square costs $20 for the aisle and $30 for services. Hovering spends nothing. Clicking rechecks the plan, including the operating reserve. Automatic linking minimizes new squares. Manual links must already touch a connected run. A short shared route can increase traffic delays.

In the [public session check](../../plant/bay_test.go), a bay at (8, 8) supports a Tank crimper at (8, 8) and Leak test at (10, 8). Reopening at second 128 preserves the installation. The installer walks to the new row, the crew transfers the work and the first compact radiator ships at minute 120. This is a single layout observation. The controlled workshop comparisons use their original layouts. Only recent movement segments used for display are transient. The saved simulation determines each person's position and job.

## Material and time

Arrows between stocks are physical transfers unless labeled as information. A station's output remains blocked until a capable carrier picks it up. The next operation needs every named input at its own port. Supplier and customer trips reserve one of two approaches. An hourly truck opportunity can go unused.

```mermaid
flowchart TD
  PO[Prepaid kits] --> V[Supplier production backlog]
  V -->|Finite vendor lorries| Road[Main access or longer bypass]
  Road --> Gate[Receiving queue]
  Gate -->|One receiver and bay space| Inspect[Incoming inspection]
  Inspect -->|Reject| Hold[Quarantine on receiving apron]
  Hold -->|Staff reload| Back[Return truck]
  Back -->|Warranty replacement after return| V
  Inspect -->|Pass| Fork[Forklift and driver]
  Fork -->|Reserve free space before pickup| Check[Unverified stock in selected parts rack or raw store]
  Check -->|Count or recount| Raw[Usable stock]
  Raw -->|Feed vehicle or cart| Inputs[Station inputs]
  Inputs -->|Setup and processing| Out[One output slot per serial]
  Out -->|Intermediate trip| Inputs
  Out -->|Final operation| QA[Inspector with calibrated gauge]
  QA -->|No extra rack installed| Ship[Finite dispatch staging]
  QA -->|Reserve rack and carry load| FG[Stored finished batches]
  FG -->|Separate trip when dock has space| Ship
  Ship -->|Clerk packs and loads| Trailer[One destination per departure]
  Trailer -->|Cash on departure| Funds[Hall balance]
  Trailer -->|Travel and return delay| Customer[Delivery and buyer confidence]
  Customer -. Repeat orders .-> PO
  Funds -. Purchase budget .-> PO
```

Every ninth inspection in a hall rejects a complete pallet. Rejected lots retain their identity at the supplier. A fresh set arrives in another trip. Every seventh job requires an extra eight minutes of counting effort. These deterministic disruptions let players reproduce a failure. They are game assumptions. The return route uses the vendor lorry. Receiving space remains occupied through quarantine. Five releases trigger a four-minute gauge check before the next release. Packing and loading consume two minutes plus one per slot at full proficiency. Four trailer slots serve one order, with another pickup required for further loads.

## Batch transfers and rack capacity

```mermaid
flowchart LR
  PO[Order quantity] --> split[Form feasible batches]
  split -->|Parts and freight space| kits[Purchased component lots]
  kits -->|Inspected and delivered| stock[Parts rack or raw store]
  stock -->|Clerk counts at rack| free[Verified lots for this job]
  free --> feed[Reserve destination inbox]
  feed -->|Empty travel and loading| carrier[Carrier owns all loaded lots]
  carrier -->|Travel and unload| inbox[Blue inbox for one batch]
  inbox -->|All parts present| cycle[Changeover then processing]
  labor[Qualified crew and services] --> cycle
  cycle -->|All units complete| out[One batch in orange outbox]
  out -->|Holds next start until pickup| cycle
  out -->|No rack or full rack and reserved inbox| feed
  out -->|Carrier loads intermediate| hold[WIP rack]
  hold -->|Separate retrieval| feed
  hold -->|Overflow pallet| narrow[Narrowed aisle]
  narrow -->|Extra seconds per passage| carrier
  out -->|Final release| finished[Reserve finished storage]
  finished -->|Put away| rack[Goods rack]
  rack -->|Second pickup| dock[Shipping stage]
  dock -->|Clerk and trailer| ship[Dispatch]
  rack -. Full .-> finished
  dock -. Full .-> rack
  carrier -. Busy vehicle delays pickup .-> out
```

**Batch sizing.** Each new Factory or district order groups two identical units when both fit the six-component supplier pallet, the two-slot outbound limit and available staging capacity. Larger products, four-component recipes and odd remainders run singly. A four-unit order can become two two-unit jobs. A pair consumes two WIP units, prepays two sets of components and uses two cycles of processing time plus one setup. The supplier makes three components per minute. The carrier picks up the complete lot. A cart or the one-unit overhead shuttle cannot split a pair. The twelve-unit forklift handles it with its own driver. The production record retains every source lot, including separate branch inputs to assembly.

**Station stocks.** Each machine has a single batch inbox, a processing position and a single batch outbox. Dispatch favors a free compatible machine, then allows staging behind a busy one in Factory. The inset blue tray counts actual components delivered. The orange tray counts finished units still on the station. Job reservations are visible before parts arrive. Consuming a batch and producing its output are atomic at cycle completion. There is no partial transfer of the first piece. Setup, resource holds and inspection can lengthen this interval. Money and customer receipts count units, even when a single job contains two.

**Warehouse stocks.** Each parts rack adds twelve component positions. A complete pallet reserves space during put-away. The clerk walks to that rack. Each goods rack has eight shipping slots. Stock holds its space through the loading interval. A loaded carrier frees the source, and only unloading gives the next station use of the load. The parts store provides overflow. When installed goods racks fill, the finished outbox stays blocked. Without a dedicated goods rack the leased station is a cross-dock waypoint. A dispatch rack only expands staging.

**Measured transfer.** In [TestBatchTransfers](../../plant/design_test.go) the forklift booked job material at second 16,985, finished loading lot 21 at 17,008 and delivered it at 17,082. Both radiators reached the customer at minute 436. In a separate two-product run, Assembly had the next inputs before the previous cycle ended at minute 45. Its next start was minute 46 after pickup.

### Distance and storage experiment

[Compare the three layouts interactively](batches.html) or run `go test ./plant -run TestWarehouseExperiment -count=1 -v`. Each autonomous Factory starts with a Tank crimper at (4, 3), Leak test at (8, 3) and identical two-pad west-facing bays at (9, 8) and (9, 30). The parts rack uses the first pad, the goods rack the second. Each run covers 16 simulated hours.

| Storage | Parts pickup through unload | Carrier trips | Blocked station-seconds | Units delivered |
| --- | ---: | ---: | ---: | ---: |
| Leased stores | 64–88 s | 71 | 14,398 | 12 |
| Racks at row 8 | 73–125 s | 75 | 6,941 | 12 |
| Racks at row 30 | 133–177 s | 75 | 7,263 | 11 |

The pickup interval includes travel, traffic and unloading after the driver has loaded the parts. Total trips include receiving, feeding, finished storage and dispatch. Blocked time sums occupied outboxes during on-shift seconds across machines, including release inspection and loading. Each layout with added storage recorded eleven retrievals. The extra buffer let the line free its outbox before dock space became available. Relocating the racks 44 m farther along the same branch increased the shortest observed parts transfer by 60 seconds. Staffing, traffic, mix and truck cutoffs can change as the run proceeds. These results describe this particular order stream.

## People, priority and changing constraints

```mermaid
flowchart LR
  Build[Player buys equipment] --> Ports[Installed routes]
  Ports --> R[Engineer develops third variant]
  R -->|120 effective minutes| Drawings[Released designs]
  Ports --> Sales[Sales review]
  Drawings --> Sales
  Sales --> Plan[Planning review] --> Buy[Buyer prices kit] --> Book[Accepted orders]
  Book --> Slack[Due date less remaining work and travel]
  Priority[Priority contract] -->|Subtract 45 min| Slack
  Slack -->|Five minutes of review| Expedite[Expediter promotes one job]
  Expedite --> Q[Release, feeding, free machines and dispatch]
  Q --> Work[Active job]
  Work -->|Practice| Skill[Job experience]
  Skill -->|Shorter next cycle| Q
  Work -->|Fatigue and wear| Delay[Rework or breakdown]
  Delay -->|Qualified repair and spare| Q
  Work -->|Time passes| Slack
  Work -->|Consumes tool life| Setter[Setter queue and regrinds]
  Setter --> Q
  Shift[Shift, breaks and absence] -->|Walking and handoff| Q
  Work -->|Earned wages| Cost[Payroll and cash pressure]
  Cost --> Buy
```

Sales, planning and buying each spend three effective minutes on the next review batch. A batch can book two accounts. Every third contract starting with the second has priority. The expediter considers open jobs within 60 minutes of adjusted slack or already late. Changing priority moves a job to the head of eligible work. It cannot interrupt a live operation or take material from a carrier. An older order can lose its next turn. The estimate uses nominal uncompleted steps and a ten-minute delivery allowance. It is a heuristic, not a guaranteed arrival.

Active practice is separate from qualification. A new worker takes up to 1.5 times nominal processing time. The penalty declines to zero over 60 productive minutes on that job. Machine cycles round up to minutes and use skill at start. Service tasks accumulate fractional progress. Walking, queuing, changeover and suspended intervals do not teach machine processing. A cure dwell has fixed duration. Breaks and wear can still make an experienced crew slower over a whole shift.

Two crews work 08–16 and 16–00. A crew change preserves the lots, carriers, remaining operation and repair state. The incoming people start at the entrance and must reach their posts. Absence can delay a post by 15 minutes. Every fifth handoff replaces a station worker with a qualified novice after a 30-minute hiring delay. Seat IDs are local to a hall and shared by successive shifts. Experience and wages follow the individual roster entry. The staff count includes off-duty relief once recruited.

## Scale, contention and feedback

```mermaid
flowchart TD
  Bank[Hall 1 funds] -->|Transfer 12000 dollars| Hall[New hall]
  Hall -->|Installer and purchases| Lines[Parallel production lines]
  Lines --> Moves[Trips and turn reservations]
  Moves --> Congestion[Pad and crossing waits]
  Congestion --> Block[Blocked outputs]
  Block -->|Lower throughput| Late[Late orders]
  Late -->|Lower repeat demand| Demand[Customer demand]
  Demand --> Lines
  Lines -->|Shipments| Cash[Local cash]
  Cash -->|Hourly surplus| Bank
  Bank -->|Hourly support| Cash
  Lines --> Payroll[Staff and maintenance]
  Payroll -->|Expense| Cash
```

**Reinforcing loops.** Experience improves cycle time and creates more opportunities to practice. Timely receipts earn repeat business. Funded installations attract customers and can finance other halls.

**Balancing loops.** More machines increase trips, power demand, payroll and wear. Congestion blocks upstream stations. An expediter may protect one customer at another’s expense. Extra designs increase changeovers. A setter has to reach each die station. Six uses require reconditioning. Mechanical and electrical service require different workers, with one shared repair queue per hall.

**Physical resolution.** A forklift reserves its port and both neighboring squares along the machine face for a six-second turn. A rotation changes which row or column is affected. A cart reserves only its port. Walking entries share a timed pad approach. The crossing closes to new vehicle entries for 45 seconds each hour. The direct external road periodically closes to new entries. A bypass adds four minutes. These rules model conflicts by time and cells. See [turn clearance](#loaded-turns-and-two-way-aisles) for on-floor travel. External routing remains a road-capacity model.

**Scope.** One SQLite save, one clock and up to 128 halls. The camera shows one selected hall. Other halls continue to run all orders, people, lots, machines, vehicles and utilities. Each has a separate purchasing budget, supplier service, customers and access roads. There is no cross-hall material routing or crew sharing. Copying buys the same machine types on free bays. It does not duplicate people, inventory, research, history, annexes or precise coordinates. Each hour a hall can remit surplus above its $12,000 operating allocation or receive support below $3,000 if Hall 1 can afford it. This makes funds a shared constraint while keeping local bottlenecks observable.

## Observations

In the standard 120-hall regression, 93 halls had an operation or setup active at minute 60 across 44 products. At minute 120 there were 3,034 staff on duty, 53 active halls, 19 active products and 96 units shipped. The previous traffic rules gave 95 active halls at minute 60 and 46 at minute 120 with 97 units shipped. Pre-staging lets the next order take a carrier before the previous output frees its port. That changes traffic and which loads can catch the hourly pickup. The two-hour observation alone does not establish a long-run throughput trend.

[Atlas Works](../../PLAYTESTS.md#atlas-works) adds a custom layout to Hall 1. At minute 305 it had 103 machines processing 48 products, 25 more changing setup and 21 paired batches in process. The board excludes setup from the running count. Select a machine to visit its hall.

See [the production campus playtest log](../../PLAYTESTS.md#production-campus) for measured counts, time windows and remaining limits. The [interactive SVG](index.html) still represents the original single-shift Workshop experiments. Its outcomes should not be used as estimates of the larger factory.
