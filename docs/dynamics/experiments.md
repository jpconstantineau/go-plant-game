# What else can disturb the plant?

[Current workshop](README.md) · [Interactive diagrams and shift data](index.html)

The default workshop now enforces physical input moves, employee travel, qualifications, exclusive assignments and setup changes. The small controlled scenarios below still have different clocks and resource rules. Their results cannot be pooled with the ten workshop shifts. A trial that moves stock on a timer can test an isolated ordering rule but cannot establish physical feasibility.

## Mechanics present elsewhere in the game

### Building and operating the dedicated pump line

```mermaid
flowchart TD
  supplier[Supplier truck] --> bay[Receiving bay] --> raw[Raw stores]
  raw -->|blank by vehicle| saw[Saw]
  saw --> cut[Cut shafts]
  cut -->|vehicle or belt| ground[Grinder]
  ground -->|vehicle| shaft[Ground shafts]
  raw -->|housing and seal by vehicle| kit[Assembly kit]
  kit --> bench[Assembly]
  shaft --> bench
  bench -->|vehicle| test[Test]
  test -->|pass| stock[Finished]
  stock -->|vehicle| dock[Loaded]
  dock -->|pickup| buyer[Customer]
  test -->|fail| hold[Quality hold]
  hold -->|timed review and rework| test
  hold -->|reject and replace| raw
  space[Destination space] -. gates .-> cut
  power[Four utility networks] -. limits .-> ground
  fatigue[Worker fatigue] -. speed .-> bench
  fatigue -. defect risk .-> test
  repairs[Installer, spares and service] -. downtime .-> ground
```

- **Shell, Defects, Resume, Restart, Scrap.** A 36-part truck takes ten minutes, waits for receiving space and unloads for two minutes. Raw capacity is 48 or 96 after expansion. The cut-shaft buffer is eight and the initial finished rating is twelve. Operators wait on kits, handlers, access and services. Saw and assembly require attendance. Grinding and testing check attendance at start. The line tracks handoffs and has distinct commissioning, staffing and transfer rules. [Stores](../../plant/stores.go) · [Cells](../../plant/production.go) · [Carriers](../../plant/transport.go)
- **Networks.** Flow competes at plant, connection and port levels for power, water, compressed air and waste. Requests protect grinding, test, saw and assembly in that order. The optional three-position saw belt uses 5 kW and blocks at its exit. Moving a station drains it. A second crossing lane or bypass changes contention. [Utilities](../../plant/utilities.go) · [Belt](../../plant/conveyor.go) · [Relocation](../../plant/relocation.go)
- **Uptime and loss.** Age prompts service, a restricted service window builds maintenance debt and an occupied installer can delay repair. A spare may take 120 seconds. Work can resume, restart or be scrapped under the trial rule. Fatigue can slow attended cells and affect first-pass yield. A failed test holds output for at least 60 seconds, then a qualified review returns it to test or triggers a replacement kit. [Service](../../plant/maintenance.go) · [Quality](../../plant/quality.go)
- **Original line trials.** Truck, Paced, FastSaw, FastGrinder, Whole, Quote, Delayed, Tight, Grade and Hold vary the inherited work, pace, transit, acceptance and loading gates. These minute-based comparisons abstract interstage transfer and stock. [Line](../../plant/line.go)

### Commercial and supply trials

```mermaid
flowchart LR
  draw[Demand draw] --> backlog[Unserved units]
  backlog -->|+| gap[Stock shortfall]
  gap -->|pack rounding| po([Prepay order])
  po --> transit[Open supplier units]
  transit -->|lead and slips| held[Held for release]
  held -->|delay| usable[Usable units]
  usable --> use([Consumption])
  use -->|−| backlog
  use -->|−| usable
  usable -->|−| gap
  transit -->|−| gap
  held -->|−| gap
  po -->|−| funds[Cash]
  funds -. affordability .-> po
```

| Mode | Actual interaction and what remains separate |
|---|---|
| Packs | B11 in the explorer. Every ten minutes one unit of demand arrives. Need equals two plus reserve and backlog less usable, held and open supply. Round up by pack, order at least two, allow one open purchase. Normal or express lead is ten or six minutes. Slips add eight. Receipt is at most two per minute with a six-minute hold after the latest receipt. Demand variance is zero, so an order-to-demand variance ratio is undefined. [Supply](../../plant/supply.go) |
| Scarcity and Release | Earlier due dates win a separate allocation calculation with locked quantities protected. Release can wait for a kit or take WIP space before a delayed housing. Workshop purchases remain job-specific. [Allocation](../../plant/supply.go) |
| Priority, Trip and Order42 | A common cart can be diverted by due date, a wrong-grade shaft can strand housings, and labor and power outages can overlap. The attended test counts overlapping delays only once. These are scripted counterexamples. [Dispatch](../../plant/dispatch.go) · [Trips and overlap](../../plant/experiments.go) |
| Mixed and Fleet | Multiple job types and synchronized vehicle space interact with partial versus whole-order departures, a missing truck and late fees. A large unshippable whole order can remain open even with stock ready. [Market](../../plant/market.go) |
| Growth, Cover and Rescue | Exposure and lateness limits gate future capacity. A commissioning slip retains the promise. A suspended installation can use external supply after a delay at a premium. Emergency cash covers two trial cycles, with fee and principal repayment gates. [Finance](../../plant/finance.go) |
| Earlier managed plants and Works | Saved products, optional speculative stock, retirement loss, restricted grants, staffing, driver delays, setup reduction and testing improvements are separate controls. Research consumes budget, 18 minutes of effort and a drained installation. The 500-person trial adds individual auditors and path closure. Auditor counts do not represent 500 interchangeable operators. [Portfolio](../../plant/portfolio.go) · [Research](../../plant/research.go) · [Clock](../../plant/clock.go) |
| Hall, reporting and voice | Individual routines, breaks, walking and inspection exercise rendering and timing. The report observes past intervals. Optional voice can choose local wording. Neither report nor model output dispatches work. [Reports](../../plant/report.go) · [Voice](../../plant/voice.go) |

### Five rescue scenarios

[Challenge code](../../plant/challenge.go) keeps each attempt's random draws and compares the end-of-shift score with its inherited baseline. A scored challenge is a separate bounded exercise.

| Scenario | Feedback or disturbance |
|---|---|
| Busy plant | Faster cutting or a two-job release cap changes accumulated waiting before grinding. |
| Missing kit | Delayed housing competes with finished movements for a cart window. |
| Cheap supply | Large pack purchases create surplus and credit exposure. Smaller lots sacrifice freight. |
| Maintenance holiday | Service debt, available spares, repair, verification and deferred expense determine future availability. |
| Second line | A funded annex still needs its connection before new commitments can use it. |

## Finite capacity in the autonomous workshop

Each serial has a single output position. Watch one piece move from completion through loading in the [shift explorer](index.html). The observed port count is instantaneous. The cumulative blocked time also captures stops shorter than one minute.

```mermaid
flowchart TD
    work[Machine runs with qualified crew] --> finish([Complete once])
    finish --> port[Output occupied by one lot]
    port -. blocks new starts .-> work
    port --> choose{Next destination}
    choose -->|another step| inputs[Reserve destination and all its inputs]
    choose -->|finished product| dock[Reserve cart and staging space]
    inputs --> mover{Carrier available}
    mover -->|mobile| driver[Qualified driver and free vehicle]
    mover -->|intermediate only| belt[One powered shuttle]
    driver --> approach[Travel to pickup]
    belt --> approach
    dock --> approach
    approach --> load[Load for ten seconds]
    load --> clear([Release source port])
    clear -. eligible next scheduling pass .-> work
    load --> travel[Carry lot to destination]
    travel --> unload[Unload for ten seconds]
    unload -->|at input| all{All inputs present}
    all -->|yes| work
    unload -->|at shipping| staged[Two or eight dock slots]
    staged --> truck[Four shared slots per hour]
    truck -. more dock space .-> dock
    truck --> receipt[Receipt after ten minutes]
```

A parked piece can hold up every upstream step. The preceding operation does not lose the lot or keep adding wear. A pickup reservation survives a save but leaves the position occupied until loading ends. If two parallel machines complete, each has its own port. Raw parts travel from stores by vehicle. Finished product uses the cart via Finished. A shuttle carries intermediate pieces over the aisle independently of road traffic.

```mermaid
flowchart LR
    orders[Prepaid kits] --> backlog[Supplier workload]
    backlog -->|finite rate| arrival[Arrival time]
    arrival -->|limits| starts[Possible starts]
    practice[Two people at idle port] -->|30 attended minutes| skill[Second trade]
    skill --> starts
    starts -->|interrupts| practice
    starts --> load[Shared power, water, air and waste]
    load -->|capacity limit| starts
    starts --> wear[Wear]
    wear --> visits[Faults or preventive visits]
    visits -->|consume| parts[Spare stock]
    parts -->|limits| service[Technician work]
    visits -->|order replacement| supply[20 minute parts delay]
    supply --> parts
    service -->|restores| starts
    fatigue[Fatigue] --> correction[Inspection and correction]
    correction -->|delays| ship[Shipment]
    ship --> cash[Cash]
    cash --> orders
    ship -->|last arrival vs deadline| trust[Confidence by buyer]
    trust -->|limits repeat volumes| orders
```

| Issue | In the workshop | What to check |
|---|---|---|
| [#88](https://github.com/jpconstantineau/go-plant-game/issues/88) | A port holds through approach and loading. Passing another busy vehicle adds six seconds. | Save during load. At the last second the source still holds the lot. On pickup the source frees even before delivery. |
| [#89](https://github.com/jpconstantineau/go-plant-game/issues/89) | Each of three vendors produces one kit at a time at three parts/minute, rounding each kit up. | Order both pump variants together. The second kit waits even though both are prepaid. Estimated lead is informational. |
| [#90](https://github.com/jpconstantineau/go-plant-game/issues/90) | Practice pauses for customer work. A tired operator can hold the fixture for a three-minute correction. | Compare the relief worker’s credentials before and after automation. Check wages, arrivals, operation inputs and exclusive duties. |
| [#91](https://github.com/jpconstantineau/go-plant-game/issues/91) | Late orders lower the cap across the buyer’s products. Trust recovers with time. | Miss one pump variant. Check the other variant, an unaffected account and the same account next morning. |
| [#92](https://github.com/jpconstantineau/go-plant-game/issues/92) | The truck manifest, reserved dock space, carrying cost and handling bill are shared constraints. | Sum job slots for each departure. A wider rack provides no extra truck. |
| [#93](https://github.com/jpconstantineau/go-plant-game/issues/93) | Every connected service segment and port must admit the load. A belt consumes 5 kW. Planned and reactive service share one technician and one replenished spare. | Compare the matched belt/no-belt pair. Check power, shuttle trips, blocked time, interrupted minutes and receipts. |

### Reality checks for future changes

1. Follow a lot from its current physical location. Record owner, path, capacity, loading, travel, unload and destination. A released job, a lot and a pallet can describe the same work. Never add them as units of inventory.
2. For each person, sort assignments by start time. Use half-open intervals. Require a compatible credential, no overlap and sufficient elapsed walking time between locations. Include setup, supervision, repairs, training and handoffs. Sleeping, paused or saved time cannot repair a scheduling conflict.
3. For each machine, keep the fixture, input reservation and remaining work on that serial. A setup consumes machine time. A blocked or broken job cannot complete a second time after restore.
4. Vary one constraint at a time, then a pair. Measure receipts, WIP age, delay causes and net cash. Record the concrete physical explanation for a surprising result. If none exists, reproduce the behavior as a bug before approving the change.
5. Keep known approximations visible. The rate, travel and risk parameters are game assumptions. Vendor transport and direct-to-technician spare delivery use elapsed lead times. There is no supplier fleet or individual spare courier. Vehicle passing is a delay model, without detailed collision avoidance. Customers do not operate their own simulated plants. Overtime, buyer substitution and speculative ordering experiments remain outside the workshop. Legacy trials use their own rules.
