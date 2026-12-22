# What else can disturb the plant?

[Current workshop](README.md) · [Interactive diagrams and shift data](index.html)

The default workshop now enforces physical input moves, employee travel, qualifications, exclusive assignments and setup changes. The small controlled scenarios below still have different clocks and resource rules. Their results cannot be pooled with the nine workshop shifts. A trial that moves stock on a timer can test an isolated ordering rule but cannot establish physical feasibility.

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

## Proposed interactions and falsifiable tests

All links below are design candidates. They are absent or only partially represented in the default workshop. Preserve autonomous play. Every disturbance needs an observable cause, a recovery path for the crew and a physical change the player can try.

```mermaid
flowchart TD
  output[Output waiting for pickup] -->|+ P1| blocked[Blocked ports and aisle demand]
  blocked -->|+| lead[Move delay]
  lead -->|+ R4| output
  lead -->|+| short[Perceived shortage]
  short -->|+ P2| po[Orders to supplier]
  po -->|+| backlog[Supplier backlog]
  backlog -->|+| slip[Delivery lead]
  slip -->|+ R3| short
  po -->|+ B11| pipeline[Confirmed open supply]
  pipeline -->|−| short
  slip -->|+| late[Work under time pressure]
  late -->|+ P3| extra[Overtime]
  extra -->|+| tired[Fatigue]
  tired -->|+| fail[Rework demand]
  fail -->|+ R5| late
  late -->|− P4| trust[Customer trust]
  trust -->|+| demand[Future inquiries]
  demand -->|+| late
```

| Priority | Missing mechanism and rule to try | Matched test and evidence that would change the design |
|---|---|---|
| P1 · finite output positions | Let each machine have one output place. Reserve destination space before pickup. When full, leave the finished piece on its source and block the next start. Let operators identify the waiting handler. | Repeat the grinder pair with one and two free positions, then a bypass. Record blocked seconds, empty travel and receipts. If the crew can deadlock, add automatic recovery before tuning capacity. |
| P2 · suppliers with their own work | Accumulate supplier backlog as accepted parts less completions, cap production and transport, record a promised date separately from arrival. Base buying on usable plus confirmed pipeline minus commitments. Use a moving estimate of lead time. | Inject one delayed batch then restore capacity. Compare pipeline-aware buying with shortage-only buying. Measure peak backlog, recovery time and excess cash tied up. For varying demand, compare order and consumption variance on equal intervals. |
| P3 · skills, learning and fatigue | Extend current specialist credentials with supervised qualification hours. Training occupies a mentor. Extra work reduces rest, fatigue impairs quality, held output consumes inspection capacity and rework returns to the same queue. | Compare one extra qualified operator, a trainee and another machine. Record time to first independent job, overtime, rejects, WIP age and paid hours. Reject training rules that let a mentor operate two places at once. |
| P4 · durable customer memory | Keep a delivery reliability stock per buyer with slow recovery and explicit product substitution. Retain accepted work. Allow demand to fall and gradually recover without player input. | Delay only pumps. Measure the buyer's other product requests, repeat interval and recovery. Ensure losing demand cannot permanently silence the plant. |
| P5 · shared carriers and storage | Give each pickup a shared manifest, mass or slot limit and destination schedule. Charge holding and handling costs for finished stock and reserve outbound space in transit. | Compare wider staging with another scheduled departure. Trace the exact order displaced. Check that no slot is spent twice and no change generates a free truck. |
| P6 · linked infrastructure | Bring branch ratings, air and water, spares, preventive work and powered conveyor contention into the workshop. Make common-cause outages traceable to the failed branch. | Compare a second grinder on the same feed with an independent supply path. Log utility waits, inspection hours, service cost and deliveries. Keep the plant recoverable without a mandatory prompt. |

### Reality checks for future changes

1. Follow a lot from its current physical location. Record owner, path, capacity, loading, travel, unload and destination. A released job, a lot and a pallet can describe the same work. Never add them as units of inventory.
2. For each person, sort assignments by start time. Use half-open intervals. Require a compatible credential, no overlap and sufficient elapsed walking time between locations. Include setup, supervision, repairs, training and handoffs. Sleeping, paused or saved time cannot repair a scheduling conflict.
3. For each machine, keep the fixture, input reservation and remaining work on that serial. A setup consumes machine time. A blocked or broken job cannot complete a second time after restore.
4. Vary one constraint at a time, then a pair. Measure receipts, WIP age, delay causes and net cash. Record the concrete physical explanation for a surprising result. If none exists, reproduce the behavior as a bug before approving the change.
5. Keep known approximations visible. Supplier ETAs are prescribed, output space is effectively unbounded, walking and vehicle paths do not model full collision avoidance, skill groups and setup durations are initial assumptions, and remote customers have no simulated internal operations. Validation of the default workshop cannot certify every legacy trial as physically realistic.
