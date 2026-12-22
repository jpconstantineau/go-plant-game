# Production campus dynamics

[All 27 station diagrams](routes.md) · [Research and assumptions](../research/factory-routes.md) · [Automated playthroughs](../../plant/campus_test.go) · [Classic workshop experiment](README.md)

**Builder’s experiment** — Place a Tank crimper and Leak test in a Factory. The crew uses the leased assembly bench to mate bought cores, tanks and seals. Watch the inspector, cart and truck. Add a second crimper and see which resource now sets the pace. A second crimper needs an operator, tooling, incoming stock and a free exit. Engineering competes for payroll and creates new demand without a player prompt.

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

The factory starts with leased benches and an existing service spine. Each new bay has 1 to 60 contiguous 2 m pads and an adjacent bidirectional aisle. The site boundary limits usable length. The builder chooses the side of the aisle and can connect runs manually. A 90° turn swaps the width and depth of a long machine. Its service port rotates with it. The connection avoids equipment and other reserved pads. It can join a planned spur, so queued work can depend on earlier construction. Each new square costs $20 for the aisle and $30 for services. Hovering spends nothing. Clicking rechecks the plan, including the operating reserve. Automatic linking minimizes new squares. Manual links must already touch a connected run. A short shared route can increase traffic delays.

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
  out -->|Intermediate WIP| feed
  out -->|Final release| finished[Reserve finished storage]
  finished -->|Put away| rack[Goods rack]
  rack -->|Second pickup| dock[Shipping stage]
  dock -->|Clerk and trailer| ship[Dispatch]
  rack -. Full .-> finished
  dock -. Full .-> rack
  carrier -. Busy vehicle delays pickup .-> out
```

**Batch sizing.** Each new Factory or district order groups two identical units when both fit the six-component supplier pallet, the two-slot outbound limit and available staging capacity. Larger products, four-component recipes and odd remainders run singly. A four-unit order can become two two-unit jobs. A pair consumes two of the four WIP units, prepays two sets of components and uses two cycles of processing time plus one setup. The supplier makes three components per minute. The carrier picks up the complete lot. A cart or the one-unit overhead shuttle cannot split a pair. The twelve-unit forklift handles it with its own driver. The production record retains every source lot, including separate branch inputs to assembly.

**Station stocks.** Each machine has a single batch inbox, a processing position and a single batch outbox. Dispatch favors a free compatible machine, then allows staging behind a busy one in Factory. The inset blue tray counts actual components delivered. The orange tray counts finished units still on the station. Job reservations are visible before parts arrive. Consuming a batch and producing its output are atomic at cycle completion. There is no partial transfer of the first piece. Setup, resource holds and inspection can lengthen this interval. Money and customer receipts count units, even when a single job contains two.

**Warehouse stocks.** Each parts rack adds twelve component positions. A complete pallet reserves space during put-away. The clerk walks to that rack. Each goods rack has eight shipping slots. Stock holds its space through the loading interval. A loaded carrier frees the source, and only unloading gives the next station use of the load. The parts store provides overflow. When installed goods racks fill, the finished outbox stays blocked. Without a dedicated goods rack the leased station is a cross-dock waypoint. A dispatch rack only expands staging.

**Measured transfer.** In [TestBatchTransfers](../../plant/design_test.go) the forklift booked job material at second 16,925, finished loading lot 21 at 16,948 and delivered it at 17,005. Both radiators reached the customer at minute 433. In a separate two-product run, Assembly had the next inputs before the previous cycle ended at minute 45. Its next start was minute 46 after pickup.

### Distance and storage experiment

[Compare the three layouts interactively](batches.html) or run `go test ./plant -run TestWarehouseExperiment -count=1 -v`. Each autonomous Factory starts with a Tank crimper at (4, 3), Leak test at (8, 3) and identical two-pad west-facing bays at (9, 8) and (9, 30). The parts rack uses the first pad, the goods rack the second. Each run covers 16 simulated hours.

| Storage | Parts pickup through unload | Carrier trips | Blocked station-seconds | Units delivered |
| --- | ---: | ---: | ---: | ---: |
| Leased stores | 57–69 s | 70 | 14,389 | 12 |
| Racks at row 8 | 56–69 s | 75 | 6,917 | 12 |
| Racks at row 30 | 100–113 s | 75 | 7,180 | 11 |

The pickup interval includes travel, traffic and unloading after the driver has loaded the parts. Total trips include receiving, feeding, finished storage and dispatch. Blocked time sums occupied outboxes during on-shift seconds across machines, including release inspection and loading. Each layout with added storage recorded eleven retrievals. The extra buffer let the line free its outbox before dock space became available. Relocating the racks 44 m farther along the same branch increased the shortest observed parts transfer by 44 seconds. Staffing, traffic, mix and truck cutoffs can change as the run proceeds. These results describe this particular order stream.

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

**Physical resolution.** A forklift reserves its port and both neighboring squares along the machine face for a six-second turn. A rotation changes which row or column is affected. A cart reserves only its port. Walking entries share a timed pad approach. The crossing closes to new vehicle entries for 45 seconds each hour. The direct external road periodically closes to new entries. A bypass adds four minutes. These rules model conflicts by time and cells. They do not solve continuous turning geometry or citywide road routing.

**Scope.** One SQLite save, one clock and up to 128 halls. The camera shows one selected hall. Other halls continue to run all orders, people, lots, machines, vehicles and utilities. Each has a separate purchasing budget, supplier service, customers and access roads. There is no cross-hall material routing or crew sharing. Copying buys the same machine types on free bays. It does not duplicate people, inventory, research, history, annexes or precise coordinates. Each hour a hall can remit surplus above its $12,000 operating allocation or receive support below $3,000 if Hall 1 can afford it. This makes funds a shared constraint while keeping local bottlenecks observable.

## Observations

In the standard 120-hall regression, 96 halls had an operation or setup active at minute 60 across 44 products. At minute 120 there were 3,034 staff on duty, 47 active halls, 16 active products and 97 units shipped. The previous build shipped 99. Pre-staging lets the next order take a carrier before the previous output frees its port. That changes traffic and which loads can catch the hourly pickup. The two-hour observation alone does not establish a long-run throughput trend.

[Atlas Works](../../PLAYTESTS.md#atlas-works) adds a custom layout to Hall 1. At minute 305 it had 103 machines processing 48 products, 25 more changing setup and 21 paired batches in process. The board excludes setup from the running count. Select a machine to visit its hall.

See [the production campus playtest log](../../PLAYTESTS.md#production-campus) for measured counts, time windows and remaining limits. The [interactive SVG](index.html) still represents the original single-shift Workshop experiments. Its outcomes should not be used as estimates of the larger factory.
