# Production campus dynamics

[All 27 station diagrams](routes.md) · [Research and assumptions](../research/factory-routes.md) · [Automated playthroughs](../../plant/campus_test.go) · [Classic workshop experiment](README.md)

**Builder’s experiment** — Place a Tank crimper and Leak test in a Factory. The crew uses the leased assembly bench to mate bought cores, tanks and seals. Watch the inspector, cart and truck. Add a second crimper and see which resource now sets the pace. A second crimper needs an operator, tooling, incoming stock and a free exit. Engineering competes for payroll and creates new demand without a player prompt.

## Placing a line

```mermaid
flowchart LR
  inquiry[Customer inquiry] --> needs[Required machines and missing steps]
  needs --> choice[Player chooses equipment and site]
  choice --> path[Four pads and shortest clear spur to an aisle]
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

The factory starts with leased benches and an existing service spine. Each new bay has a fixed orientation, four 2 m pads and an adjacent aisle. The connection avoids equipment and other reserved pads. It can join a planned spur, so queued work can depend on earlier construction. Each new square costs $20 for the aisle and $30 for services. Hovering spends nothing. Clicking rechecks the plan, including the operating reserve. The preview optimizes connection length only. A short shared route can increase traffic delays.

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
  Fork --> Check[Unverified raw stock]
  Check -->|Count or recount| Raw[Usable stock]
  Raw -->|Feed vehicle or cart| Inputs[Station inputs]
  Inputs -->|Setup and processing| Out[One output slot per serial]
  Out -->|Intermediate trip| Inputs
  Out -->|Final operation| QA[Inspector with calibrated gauge]
  QA -->|Cart via finished goods| Ship[Finite dispatch rack]
  Ship -->|Clerk packs and loads| Trailer[One destination per departure]
  Trailer -->|Cash on departure| Funds[Hall balance]
  Trailer -->|Travel and return delay| Customer[Delivery and buyer confidence]
  Customer -. Repeat orders .-> PO
  Funds -. Purchase budget .-> PO
```

Every ninth inspection in a hall rejects a complete pallet. Rejected lots retain their identity at the supplier. A fresh set arrives in another trip. Every seventh job requires an extra eight minutes of counting effort. These deterministic disruptions let players reproduce a failure. They are game assumptions. The return route uses the vendor lorry. Receiving space remains occupied through quarantine. Five releases trigger a four-minute gauge check before the next release. Packing and loading consume two minutes plus one per slot at full proficiency. Four trailer slots serve one order, with another pickup required for further loads.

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

**Physical resolution.** A forklift reserves its port and adjacent columns for a six-second turn. A cart reserves only its port. Walking entries share a timed pad approach. The crossing closes to new vehicle entries for 45 seconds each hour. The direct external road periodically closes to new entries. A bypass adds four minutes. These rules model conflicts by time and cells. They do not solve continuous turning geometry or citywide road routing.

**Scope.** One SQLite save, one clock and up to 128 halls. The camera shows one selected hall. Other halls continue to run all orders, people, lots, machines, vehicles and utilities. Each has a separate purchasing budget, supplier service, customers and access roads. There is no cross-hall material routing or crew sharing. Copying buys the same machine types on free bays. It does not duplicate people, inventory, research, history, annexes or precise coordinates. Each hour a hall can remit surplus above its $12,000 operating allocation or receive support below $3,000 if Hall 1 can afford it. This makes funds a shared constraint while keeping local bottlenecks observable.

## Observations

See [the production campus playtest log](../../PLAYTESTS.md#production-campus) for measured counts, time windows and remaining limits. The [interactive SVG](index.html) still represents the original single-shift Workshop experiments. Its outcomes should not be used as estimates of the larger factory.
