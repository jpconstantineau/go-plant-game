# Playtest log

## M1 · Windows 11 Pro

Ryzen 7 5700G, 32 GB system memory, RTX 5060 Ti 16 GB installed, driver 610.88. Go 1.26.2 and Wails 3.1.0. Tested the production-tagged app with a test-only WebView2 automation connection and isolated files on an existing Windows account.

- Created and switched between two shell saves, made a standalone copy and restored paused. Verified one writer per save. Simulated disk-full and lost acknowledgement at the persistence boundary. Corrupted the latest payload and tested recovery, retry, duplicate protection and newer-format rejection.
- Verified inclusive event ordering, pause edits, a 15-minute break, stale action rejection, reload and clock gaps. Compared 1×, 10× and 60× histories. The event ordering test uses synthetic events until live shipments arrive in M2.
- Inspected reference equipment and selected a floor cell. Tested orbit, wall toggle, overhead, pan, zoom and reset. Forced WebGL context failure on reload and verified the saved hall remained accessible.
- Followed worker 500, returned to full view and sampled 20 clicks. At 275 simulated seconds, every person matched headless replay including the duty history digest. Across 282 frame intervals, median 16.7 ms, p95 17.0 ms. Pointer release to next animation callback p95 16.4 ms. About 58.6 simulated seconds per second including UI overhead at 60×. Each full JSON snapshot was about 73.5 kB at a nominal 150 ms interval. A dropped view update is replaced by the next full snapshot.
- First run found the test driver generated invalid pointer capture events. Switched to native browser input and enforced JavaScript error checks. The forced graphics failure logs a Three.js error by design. The Wails runtime probes an absent optional custom.js.
- This small geometry set uses repeated equipment and walking routes. Full snapshots and per-frame shadow rendering are early costs to remeasure. Production, collisions, realistic movement, and the combined 1080p acceptance benchmark remain later work.

## M2 · Standard pump reference line

The Go tests exercise a commissioned four-cell line with dedicated one-minute transfers and zero transit. Operators are supplied for the trial. There is no manual dispatch. All quantities, ledger postings and dates use the simulated clock. The **Run to minute** buttons use the same second-by-second transitions while the plant is paused between inspections.

| Windows playthrough | Delivered at minute 80 | Observation |
|---|---:|---|
| Original inherited order | 10 | Reopened at 80. Cash $3,852, then $4,052 at 120. Last ready at 89. |
| Fast saw | 10 | The last unit is ready at 87. |
| Paced release | 10 | Grinder wait falls from 132 to zero piece-minutes. |
| Fast grinder | 12 | The last unit is ready at 77. |
| No partial loads | 0 | Single dispatch at 120. |
| Fresh quote | 8 | Declines 80, accepts 120 and waits for purchased inputs. |
| Supplier delay | 7 | Revised arrival at 18, stock usable at 20. |
| Wrong grade | 0 | Assembly waits for Seal A. |
| Quality hold | 1 | One held lot and a single finished slot block the test station. |
| One-slot queue | 8 | Upstream blocking, transfer and recovery without duplicate shafts. |

Playwright inspected the flow, orders, cash and lots views in each case and traced a source through final products. The first automation run targeted a hidden title instead of the save list. Scoped the selection to the library and reran. Go tests additionally cover a 10 → 4 + 6 split, custody across save/load, payment once per pickup, inclusive delivery and incompatible cell rejection. These are reproducible diagnostic plants. The empty shell still needs its construction and operations systems.

## M3 · Build to payment

Two Windows scenarios started with the founding manager and an empty hall. Harbor Works placed and rotated a saw, undid the placement, cleared and redrafted a $6,200 line, approved before hiring, chose a crew with relief and reopened during construction. By 200 minutes all 12 pumps were delivered on time. The bank entry and delivery are separate. Dock Trial started with an installer, added a line crew, queued an inbound truck behind a 10-slot bay, opened 36 slots, removed all power and inspected the waiting saw. Restored electricity, changed water, air and waste limits and enabled two lanes. The second run also delivered 12/12.

The first run exposed an unreadably long cash history and a case-sensitive test against a capitalized heading. Grouped charges in the player report, kept time-stamped Go records, and reran both sites and all ten reference lines. Go tests include an initially disconnected saw, installation retry, preserving an in-flight cart, 20 / 40 second crossing arbitration, 60 + 30 kW under a 100 kW limit, all-or-nothing utility grants, break coverage, shift pay and cash reconciliation. The last replay matched all 500 people at second 276. Sample p95 frame interval was 18 ms.

The initial material model counts input and pump units as individual slots. Service corridors carry four utility types. The starting two-way aisle includes a crossing at 7,4. These are first-line tuning choices. The original pump trials still isolate capacity with fixed transfers.

## M4 · Disruption and expansion

- Tested 240 operating seconds on a worn six-minute grinder. Resume left 120 seconds, restart left 360 and scrap posted one loss and replacement. Compared matched preventive and reactive runs. The cross-trained installer services one machine at a time. A held spare blocked repair. A saved repair resumed and repeated verification used no extra spare.
- Replayed a held pump through one retest and its ancestry. The separate Windows defect trial used zero rework allowance and verified one scrapped unit and eventual replacement.
- Tested three occupied belt slots against a blocked exit, one-position advancement, lost power, retained progress and 12 belt transfers. A powered three-position conveyor currently connects the standard saw and grinder.
- Relocated a draining saw to cell 1,3, with an overlap rejection, cancellation and retained wear. Reopened an east-hall build before commissioning and verified the one-time raw capacity increase from 48 to 96. Reran the line with the receiving bypass.
- Five additional Windows runs reached 12/12 delivered under resume with a spare hold, preventive service with a move, scrap, a quality defect, and a conveyor with expansion and bypass. Reran prior scenarios, Go tests, vet and production build. The fixed wear and defect onsets are diagnostic options. Ordinary starts use separate deterministic wear and quality streams.

## M5 · Competing orders

Go checks cover mixed assembly, the parallel gear path, setup penalties, partial commitments, physical locks, staged versus full-kit release, WIP limits, individual forecasts, late fees, supplier packs, rescue funding and temporary cover. A new forecast test caught aggregate arrival dates masking one customer's unaffected pickup. Separate contract forecasts now distinguish a quoted 100 from the revised 130 and retain 100 for the second contract.

Windows coverage includes the two-job grinder run, delayed housing, scarce seals, missing and present second trucks, supplier delay, reserve and expedited purchasing, ordinary and growth quotes, exposure refusal, subcontractor availability, two dispatch priorities, late technical relief, delayed loaded travel and the two-cycle rescue. The trials use their own commissioned layouts and simplified calendars. The forecast replays scheduled work on an isolated copy. The supply comparison shows open claims apart from the physical kit stock.

At minute 28 the earliest-deadline policy has $196 and the receipt policy has $96. Both have $376 at 50, with two and one timely contracts respectively. The separate rescue test draws $248 with a $12.40 fee. At minute 110 the next cycle retains $948 and principal is $8.40. At minute 220 cash is $1,191.60 without another draw.

## M6 · Product launch matrix

For each row the Go run creates a fresh site, funds a crew and layout, saves and reopens at 90 minutes, and verifies the shipped recipe steps, source costs and ledger by 180 minutes. Each independent Windows run founds the site through the catalog picker, plays to minute 60, then checks the order at minute 150.

| Family | Product | Go | Windows |
|---|---|---|---|
| Pumps | Standard pump | Passed | 1/1 on time |
| Pumps | High-duty pump | Passed | 1/1 on time |
| Geared drives | Compact drive | Passed | 1/1 on time |
| Geared drives | Heavy drive | Passed | 1/1 on time |
| Metal cabinets | Wall cabinet | Passed | 1/1 on time |
| Metal cabinets | Floor cabinet | Passed | 1/1 on time |
| Tool carts | Service cart | Passed | 1/1 on time |
| Tool carts | Mobile bench | Passed | 1/1 on time |
| Office furniture | Desk | Passed | 1/1 on time |
| Office furniture | Workstation | Passed | 1/1 on time |
| Light fixtures | Strip light | Passed | 1/1 on time |
| Light fixtures | Panel light | Passed | 1/1 on time |
| Ventilation fans | Tabletop fan | Passed | 1/1 on time |
| Ventilation fans | Pedestal fan | Passed | 1/1 on time |
| Packing equipment | Sealer | Passed | 1/1 on time |
| Packing equipment | Labeler | Passed | 1/1 on time |
| Bicycle wheels | Commuter wheel | Passed | 1/1 on time |
| Bicycle wheels | Cargo wheel | Passed | 1/1 on time |
| Storage systems | Shelf | Passed | 1/1 on time |
| Storage systems | Bin rack | Passed | 1/1 on time |

Other checks include the $12,094 example, all 20 products sharing one hall, delayed light driver, waste saturation, rotor recheck time, staging and vehicle limits, retirement at a safe stop and a restricted expansion grant. The shared grinder formula gives 510 minutes for trial C against 450 available and 450 minutes for the three-product example. The first catalog test run needed a selector correction after the form gained a second button.

The multi-product scheduler uses minute-level work, shared equipment and simplified movement. Each second-by-second handling stress test uses the separate pump sandbox. Family geometry is procedural and intentionally simplified at this stage.

## M7 · Inspection, research and investments

Replayed the Windows suite with reports, camera location and return, a $5 pilot followed by a $30 authorization, qualification and installation. The simulated loopback endpoint selected a permitted greeting. Muting and disconnecting restored authored text. Go tests cover slow and invalid output, off-machine rejection and unaffected operations, cash and evidence. No real language model was used.

* Missed pickup at minute 80 showed 10 of 12 received. Wrong-grade material retained its wait on reload. Over 120 minutes the original line accumulated 408 piece-minutes for 12 jobs (34 minutes per completed unit). The grinder ran 72 minutes. The next window retained the previous 28,800 seconds.
* Mixed orders took 70 minutes to final delivery, separate from both shop residence times. The $5 pilot stopped after 300 seconds and resumed from SQLite to 1,080 seconds for $18 total. Both improvements retained the previous jobs. The different setup and test durations still caught the same pickup at minute 247, with four units delivered by minute 257. A comparison test caught a test-cell upgrade also improving the grinder. The correction limits that change to the grinder project.
* A powered conveyor was stopped with occupied slots. The recovery crew drained the line and all twelve units were delivered. Camera and status-label checks are automated interactions. The procedural models remain a visual prototype and need art review for industrial realism.

## M8 · Five seeded rescue scenarios

Each row was played in the Windows application with three different policies. Each new game draws a seed and stores the event series. Comparing a strategy with its baseline uses the same draw within one game. Independently started games will have different quantities and timing.

| Scenario | Passed | Failed as expected |
|---|---|---|
| Busy plant | Cap at two jobs | Unrestricted release, faster saw |
| Missing kit | Reserve the crossing | Bulk priority, request extra fleet |
| Cheap shipment | Pay small-lot freight | Bulk discount, decline a quarter of units |
| Maintenance holiday | Service and pay | Defer repairs, leave invoices unpaid |
| Second hall | Build and connect | Stay in one hall, build without connection |

The five-shift queue test integrates waiting units each minute. Missing kits uses one shared cart with a timed crossing reservation. The two-cycle cash minimum includes the projected prepaid debit and committed payroll before rescue credit. The second hall earns work on its additional grinder only after commissioning. Expansion capital and principal movements are excluded from operating result. These are compact contract simulations with scheduled crossing, service and installation events, independent of the layout editor.

Go replay checks cover a saved missed pickup, three-minute repair verification, different seeds, identical replay, immutable scores and continuation. The Windows run reopens a missed pickup and advances a separate sandbox through day six. A test selector originally matched the hidden plant title as well as the library entry. Restricting the selector to the library fixes that ambiguity.

## M9 · Windows preview candidate

**Release decision — keep first-playable acceptance open.** The package is suitable for a playtest. The ordinary scene missed 60 fps, the exact 8 GB configuration is untested and an independent first-time player has yet to report a result. See [performance](https://github.com/jpconstantineau/go-plant-game/issues/69), [first shift](https://github.com/jpconstantineau/go-plant-game/issues/70) and [acceptance](https://github.com/jpconstantineau/go-plant-game/issues/72).

### Reproduction

Run the commands in [README](README.md). The test build uses the production simulation and renderer with a temporary WebView2 connection. The installer exercise uses the ordinary executable with a self-test on a separate empty profile. There is no automation port in the shipped binary. All desktop runs are automated on this Windows computer.

### End-to-end checks

| Trial | Observed result |
|---|---|
| A and B | Original pickup 10 of 12, then 12 at 120. Cash $3,852 then $4,052. Faster cutting still delivered ten at 80. Faster grinding delivered twelve. |
| C | 510 grinder minutes against 450, a gap of 60. The three-product comparison requires 450. This is a planning calculation with 30-minute setups. The catalog uses its own shorter per-job setups. |
| D | At minute 25, three assemblies when matching shafts go first, one when extra housings go first. A full rack forces shafts first. Wrong-grade shafts yield zero under either priority. |
| E | Checked contested stock, saturated buffers, restart and resume, quality disposition, route protection, duplicate payment prevention, two successive inbound slips on one purchase, saved work, camera-independent replay and new-format rejection. |
| F | [Order 42](evidence/order42.png) reopened paused at 29 with six minutes remaining. Labor and power each accounted for three minutes. Partial dispatch credits of $200 and $380 produced $1,080 with final arrival exactly at 60. Whole loads achieved the same balance in one departure. Late power left the drive behind with four pumps delivered and $900 cash at 60. |
| G | Deadline priority delivered 2/2 on time. Receipt priority delivered 1/2. Both ended at $376. Also exercised delayed relief and a delayed cart. |
| Portfolio | Repeated the 20 individual launches listed under M6, a [mixed opening](evidence/portfolio-mix.png), all twenty in one operating plant, staffing freeze, both release rules, setup changes, stock replacement, retirement and one-time grants. Pump plus compact drive opens with $12,094. The finance exercise ends with $1,191.60. |
| Challenges | Repeated all 15 scenario-policy pairs above. See [busy plant score](evidence/rescue-Busy.png). Each strategy is evaluated against a baseline simulated with its own saved sequence. |
| Recovery | Forked active plant saves during installation, transport and research. Restored and uninterrupted plant structures matched after normalizing the copy's ID and name. Verified old-format backup, unsupported-version refusal, simulated write failure, lost acknowledgement, prior generation and stale command rejection. |
| Reporting | Tested the optional loopback selector with a simulated endpoint, timeout, invalid reply and disconnection. Authored evidence remains available offline. The connection test uses a local stub, without running a third-party model. |

The M9 portfolio simulations now include physical cart and forklift travel including service contention. An active job retains progress during a utility hold. A five-product quote test originally predicted arrival at minute 88 for a heavy drive that arrived at minute 148. Forecasting now runs a separate copy of the scheduler. The two research comparisons still deliver four units, with the drive now arriving at 257 or 317 depending on the selected change. The exact M7 pickup comparison describes that earlier build.

### Performance

Windows 11 Pro 10.0.26300, AMD Ryzen 7 5700G, 32 GB RAM, GeForce RTX 5060 Ti **16 GB**, NVIDIA 610.88, WebView2 159.0.4402.72, ANGLE D3D11, 59 Hz display. Go 1.26.2, Wails 3.1.0, production and playtest tags. The WebView canvas measured 1920 × 1080. [Measurement data](evidence/qualification.json) contains user agent and GPU strings.

| Scene | Samples | fps | Frame p50 / p95 | Pick p95 | App / JS MiB | Sim seconds per second | Overdue events |
|---|---:|---:|---:|---:|---:|---:|---:|
| [10-person pump plant](evidence/near-Shell.png) | 248 | 57.0 | 17.4 / 18.1 ms | 15.8 ms | 42 / 14 | 57.5 | 0 |
| [500-person operating plant](evidence/wide-Works.png) | 248 | 57.6 | 17.3 / 18.1 ms | 17.7 ms | 44 / 24 | 57.3 | 0 |

These short interactive samples include orbit, close following, click selection, a slow optional endpoint and saving. Pick latency measures pointer release to the next animation callback. Memory is a sampled application process working set and JS heap, excluding total WebView subprocess and GPU memory. The rate includes UI and pause overhead at 60×. The closed aisle, mid-shift reload, reopened path and full first shift matched headless people, orders, inventory, cash and future events. The operating benchmark uses individual auditors performing repeated warehouse duties alongside the production staff. It is not a measurement of 500 concurrent machining operators.

### Remaining limits

- The ordinary target is 60 fps and the stress target is 30. The latter passed here. Recheck both on an 8 GB dedicated GPU with a display capable of exceeding 60 Hz.
- A guide, warning navigation and policy links were exercised through automated controls. A fresh player still needs to attempt a shipment, investigate a delay and change a policy. Record the first place they get stuck and retest after any changes.
- The 3D assets are original procedural models. Visual fidelity remains provisional. Dedicated trials exercise detailed breakdowns, conveyor recovery, protected sales and rescues. Some of those controls operate only in their respective starting sites. The product sandbox simulates intermediate manufacturing steps at minute resolution.
- The package is unsigned. The installation check uses isolated folders on an existing Windows account with WebView2. The missing-runtime diagnostic is tested at its preflight boundary.
### Installed build

Installed the extracted package into a new per-test folder, opened an empty WebView2 profile and completed a shipment, export and paused reopen using the ordinary executable. Replaced an older executable with this candidate using Setup. Verified both SQLite files were byte-identical after upgrade and removal. The initial attempt to drive a normal build using browser debugging failed because Wails clears those environment flags. The production self-test now exercises the bundled UI in its own profile without a debugging connection.

- Windows executable SHA-256 `57405652F355AB8B9BD6421C0F559DE1C81C232CABDDD6E10DE49EC45E088FBD`
- Local ZIP SHA-256 `6B469951E010D288CA8EDD08D97AD390F0DC38094D773A881F773A6411BB18D4`

These hashes identify the pre-commit test build. Rebuilding with a different Git revision or archive timestamp can change the hashes.

## Repeat business and rescue comparisons · issues 73–75

Windows 11, WebView2, RTX 5060 Ti 16 GB. Automated runs in isolated saves. The [design](docs/engagement.md) and [study plan](docs/research/player-motivation.md) separate mechanics from human enjoyment.

- Before changing the economics, the default pump line delivered two orders, then had zero cash at minute 400. The regression now reaches a third order under all three limits. The volume run crosses into day two with four bookings and no emergency draws. The $800 shared fee is provisional.
- Go tested same-minute receipts, construction reserves, prepaid stock, scope of policy changes, out-of-range values, no payment before departure, one fee across two products, a vehicle too small for heavy pumps, the missed order and later recovery. Standard pumps in that same plant earned four while heavy pumps returned to one.
- The first Windows check expected the second batch to arrive together. Only one staging slot was available. The revised check follows both dispatches and receipts. At 1/2, demand remained two. At 2/2 it rose to four with a $256 prepayment preview. The plant was saved and reopened paused before dispatch. [Order inspection](evidence/repeat-order.png) · [Customer receipt](evidence/repeat-delivery.png)
- Ran five rescue sites with three policies each. Each original policy matched the same-seed baseline through every shift. Each alternative produced its expected verdict. In [one busy-plant example](evidence/comparison.png) the capped line shipped the same 40 and eliminated 766 queue piece-minutes relative to its baseline. Other seeds can differ.
- All 20 product openings and a three-product mix delivered on time. Replayed the existing scenario suite, full hall comparison, save and graphics recovery. The forced WebGL failure and optional Wails custom.js request produced the expected diagnostics. Go vet, Go tests, production build, qualification, WebView2 playthroughs and the isolated install, upgrade, removal and save-preservation tests passed their automated checks.
- At 1920 × 1080 the ordinary scene averaged 57.1 fps across 245 samples and the 500-worker scene averaged 57.5 fps across 247. Ordinary performance remains below 60. Verification on an 8 GB GPU and independent player observation remain open.
- Tested Windows executable SHA-256 `4CA01592A5B9064F19FD2AD97EEF967BAD30FA1FA17FA4DB5E8469E3EFB1E212`
- Tested local ZIP SHA-256 `5F5F07FB68DEBB113971840AB7918074DA438CFBBFF1F6BF5A8903320BDB6660`

## Autonomous workshop · issues 79–81

The [workshop design](docs/workshop.md) describes this default sandbox. These are automated runs on Windows. They demonstrate the rules and leave player enjoyment and discoverability open for observation.

- The public clock advanced a new workshop without a single player command. Staff joined, seal kits were prepaid, assembled, tested and moved by real vehicles. Customers returned with larger orders. Running saves resumed at the same speed and time. A deliberate pause persisted. The accelerated night reached the next working day.
- In separate layouts the crew discovered and delivered every catalog product within the first shift. A saw on its own did not create pump orders. A high-duty pump was still outstanding at minute 90 with two staging spaces. With the same production machines and a dispatch rack, it had arrived.
- In the Windows UI, the first check looked only at the oldest outstanding kit. Pump orders had already arrived while that kit awaited dispatch. The revised panel follows work in progress and shows the other open orders. Verified [purchases during pause](evidence/workshop-build.png), [new pump orders](evidence/workshop-run.png), no operational prompts and saved removal while draining. A separate simulation confirmed salvage, continued service and reinstatement.
- Paired single-shift runs measured 28 interrupted machine-minutes without a maintenance bay and 7 with one. The bay consumed 20 kW. An independent copy made during a breakdown produced the same condition, complete ledger and cash as the original after recovery.
- A longer run bought a saw, grinder, dispatch rack and maintenance bay, expanded east and installed a press in bay 25. The manager ran operations through three days. The press alone could not start a new product family.

| Day end | Units shipped to date | Late orders to date | Faults to date | Cash |
|---|---:|---:|---:|---:|
| 1 | 19 | 1 | 14 | $4,557.90 |
| 2 | 39 | 2 | 32 | $4,955.18 |
| 3 | 57 | 3 | 53 | $4,948.86 |

This is a single reproducible run. The high frequency of interruptions is a tuning risk. Observe whether players can see the cause of a delay and test their own solution before another fault occurs.

The full regression covered Go vet and tests, production build, 20 managed openings, mixed plant, 15 rescue runs, other existing scenarios, recovery and package install, replacement and removal. The additional three-day test ran separately. At 1080p on the RTX 5060 Ti 16 GB, the ordinary reference averaged 59.7 fps and the 500-worker reference averaged 59.9 fps. The ordinary target and exact 8 GB hardware check remain open.

- Tested executable SHA-256 `7D1BB204C80F3607E031CCD52FD89AFB5F4BA4DE0828290150FFE601834D2E61`
- Tested ZIP SHA-256 `F3B1C5C1B28213599BCF33AFCA02BC523DD267E73E559D52411B35C3C9863A75`

## Parallel capacity

**21 December 2026 · Windows preview · #82, #83, #84**

- **Sales.** In 20 fresh workshops we bought the equipment missing from one customer inquiry and a dispatch rack. All 20 requested products reached their named buyers within the first shift without a product, order or staff command. The tests sampled every 120 simulated minutes. The mobile bench was still outstanding at minute 180 after two cabinet orders and a coater repair. Its delivery was confirmed by the minute 360 check. Fulfillment and on-time performance are distinct.
- **Capacity.** The same pump demand and two saws fed one or two grinders. At minute 20 the single grinder showed one active operation and one ready job. The paired run had overlapping operations on separate stations. The second grinding step ended at minute 31 instead of 35. With only one saw in an earlier trial the blanks arrived too far apart for overlap. The cart and truck can still determine delivery time.
- **Retirement.** We removed the first grinder while both were working, reopened and drained the outstanding load. The second grinder remained available for pump work. A replacement used serial 3.
- **Workforce.** A powered assembly cell commissioned during a manual cycle left the operator on the bench until completion. In another run the same person took the saw, keeping headcount at 12. Removing the last automatic cell restored manual staffing. With automatic assembly and two powered testers, both testers dispatched completed work, customers received units and both former bench operators were on relief.
- **Windows automation.** The WebView2 run verified the absence of the family picker, [inquiries and purchases](evidence/parallel-build.png), [both grinders running](evidence/parallel-run.png), bench staffing and a draining unit after reopening. It also loaded 20 managed fixtures and a mixed case, ran all five rescue scenarios three ways, and exercised the existing logistics, disruption, performance and recovery trials. Managed fixtures were created through the session API. These were automated tests. Independent first-time and return-play observations remain outstanding.
- **Validation.** Go vet, the uncached Go suite, production build, Windows playtest and isolated installer checks passed. The installed release shipped a product, reopened an independent save and retained saves through replacement and removal.

At 1920 × 1080 on the RTX 5060 Ti 16 GB, the ordinary scene averaged 57.0 fps over 246 samples and the 500-worker scene averaged 57.6 over 247. The respective 95th percentile frame times were 18.1 and 18.0 ms. Neither scene reported overdue events. The 60 fps ordinary target and the 8 GB hardware check remain open in #69.

- Tested executable SHA-256 `F4A8FAC51A3836101179FE67911B14D4A3D1D15ABC8F10C940B9B45D8479E4ED`
- Tested ZIP SHA-256 `BB19D0E79E2BA39DE3CFFC80474AC75BE82A2EA3AB95B8628A760868A6E339A7`

## Physical workshop

**21 December 2026 · #85, #86, #87**

- A cut shaft previously arrived at a grinder without a move. [Public session regressions](plant/physical_test.go) now require source, destination, driver, vehicle, lot IDs and elapsed handling before each operation. Exported a save with a moving shaft and a draining destination. Both continuations matched on orders, cash, fleet and lot history.
- A former hand assembler was able to take a precision grinder, and new hires could change cells immediately. Tests now cover qualified reassignment to a saw, hiring a grinder specialist, initial walking delay, operator presence, technician exclusivity and holds across an eight-hour shift. Two pump variants share the saw cut. Changing the shaft profile occupies a grinder for three minutes.
- Repeating the [one versus two grinder comparison](docs/dynamics/README.md) gave second grinding completion at minute 40 versus 33. The nine layouts produced 4,329 snapshots with reconciled cash, units, dispatch, power, WIP and staging. Earlier results above are historical. Compare shipments, receipts and queue lengths separately.
- Go vet and the full uncached suite passed. The Windows playthrough showed both grinders running, confirmed named transfers from Raw to Saw and Saw to Grinder in Production, and reopened a draining machine. The first UI assertion missed uppercase log text and passed after case normalization. All 20 managed fixtures, the mixed case, 15 challenge runs, line and commercial trials, graphics recovery and isolated install, replacement and removal checks passed. A challenge can correctly record failure for an inherited strategy.
- The ordinary scene averaged 57.1 fps and the 500-worker scene 57.2 fps at 1080p on the RTX 5060 Ti 16 GB. Neither reported overdue events. The 60 fps ordinary target, 8 GB hardware and independent player checks remain open.
- Rendered eight Mermaid diagrams. Edge exercised the offline overview, 16 feedback loops, 21 routes, 25 comparison metrics and 32 crew timeline configurations. The illustrative two-job scheduler is separate from recorded game observations.

Tested Windows package hashes (SHA-256)

- Executable `1966474E19E7859543DDCD3766E68B9252125A6B8A885118AB750B3CB7CC8CE6`
- ZIP `1DD43D767CD390D916796956629D9E76C7550AF490C88EFDA03CC7858A680449`

## Finite capacity

Windows workshop checks for [issues 88–93](https://github.com/jpconstantineau/go-plant-game/issues/88). The [ten recorded shifts](docs/dynamics/README.md) supersede the earlier timings for the autonomous workshop.

- Reproduced a saw taking work at minute 16 with its prior output still on the machine. Verified the reservation persists across SQLite reopen, the source clears on completed loading, and the blocked bench accumulates no wear. In the two-saw, one-grinder run, lot 68 held the test bench from at least minute 400 through 420 and reached its customer at 490. Another job finished on the same bench without intervention.
- Checked the supplier burst, shared four-slot manifests, handling charges, customer confidence, paid supervised training, fatigue corrections, powered transport, service usage, spare consumption, planned service and recovery. A light bench run avoided failure through preventive work. With one saw, one grinder and a rack, adding a maintenance bay changed interrupted machine-minutes from 263 to 125.
- The first Windows run exposed a mentor continuing practice while a second pump needed grinding. Replayed the opening and gave released work priority. Both grinders then operated concurrently. Production showed the automatic saw-to-grinder transfer, and the draining unit survived a paused reopen. The two-grinder comparison finished the second grinding operation at minute 34 versus 41 with one.
- Windows playthrough passed the 20 managed products and mix, 15 policy/challenge combinations, commercial trials, ten line variants, shift and camera controls, save recovery, 500-worker comparison, service restoration and graphics failure handling. Expected challenge failures were checked against their respective policies. The isolated package passed installation, replacement, removal and save preservation.
- Edge exercised 18 feedback loops, 21 routes, 35 comparison measures and 32 illustrative crew configurations. Ten independent saves supplied 4,810 minute samples with unit, WIP, dock, cash and power checks. Nine Mermaid diagrams rendered. See [finite storage and shared resources](docs/dynamics/experiments.md#finite-capacity-in-the-autonomous-workshop).
- Windows 1080p qualification on the RTX 5060 Ti 16 GB measured 57.2 fps in Shell and 57.5 fps in Works with 500 people, with no overdue events. The ordinary 60 fps goal and the 8 GB card check remain open. This was automated testing.

Tested Windows package hashes (SHA-256)

- Executable `D92E18D112AFB5EE9130C18745EBD271F8A311C521CA73A8A4B24954634310B9`
- ZIP `189DCBCAB629826486BA6FDCACCEE21853E0FFE19C0CF90EA1B71D79D45D038D`

## Freight and traffic

- After [#94](https://github.com/jpconstantineau/go-plant-game/issues/94) and [#95](https://github.com/jpconstantineau/go-plant-game/issues/95), replayed a save with a kit on a supplier truck and another during a forklift lane change. Fixed an early unload caused by processing one minute twice during paused advances. The receiving apron stays occupied until actual pickup. The Windows run paused at unloading, showed both grinders active, checked the supplier trip history in Production and reopened a draining unit. See the [receiving door](evidence/truck-at-gate.png).
- The [coverage check](docs/workshop-coverage.md) exercised every recipe in separate workshop layouts and accounted for 22 station types and 20 operator qualifications. A hiring label mismatch had advertised a saw post for the technician. The opening roster now agrees with hiring notices. The staffed calibration test checked premium pay and clock-out for both people. The late-order test preserved all four heavy units and checked a subsequent buyer choice at the next morning review.
- Eleven isolated plants yielded 5,291 samples. With a rack but no bay, adding a second grinder increased bookings from 10 to 14 while receipts fell from 10 to 9. Waiting for inbound trucks rose from 24 to 100 cumulative minutes. These measured layouts supersede the timings in the previous entry. Edge checked 21 loops, 21 routes, 41 measures and 32 illustrative crew configurations. All 12 Mermaid diagrams rendered.
- Go vet, the uncached Go suite and automated Windows playthrough passed, including the 20 managed products and mix, 15 challenge/strategy combinations, commercial and line trials, 500-worker save comparison, graphics fallback and isolated installation, replacement and removal. The ordinary challenge strategies intentionally include unsuccessful outcomes. WebView2 logged a missing optional custom.js during startup. The graphics failure test deliberately disables WebGL.
- At 1080p on an RTX 5060 Ti 16 GB, Shell measured 59.7 fps and Works measured 59.9 fps with 500 people. Neither reported overdue events. The ordinary 60 fps target, qualification on an 8 GB card and independent first-time player observation remain open.

Tested Windows package hashes (SHA-256)

- Executable `806E701AA9EFAA6E198DFF6635AB2FCCDBB7A7B7BB570B048AD85FCFC831A344`
- ZIP `0659E2F81662D5911AD2879EEE61687591A5938E9116355D9F33A8BE14277196`

## Production campus

**22 December 2026 · Windows desktop · #98–103**

[Captured Windows session](evidence/campus.png) · [Dynamics](docs/dynamics/industrial.md) · [Route diagrams](docs/dynamics/routes.md) · [Product research](docs/research/factory-routes.md) · [Session tests](plant/campus_test.go)

| Run | Result |
|---|---|
| Factory catalog and route coverage | Fresh leased benches per family. Buy only the equipment indicated for the first variant and leave staff to discover work. All 26 families shipped their two opening variants and the developed design within 40 simulated hours per family. The starter kit also shipped separately. |
| Industrial district | 120 halls, paused session advanced in two one-hour windows. At minute 60, 94 halls ran 44 distinct product codes. At minute 120, 3,034 people were on duty, 50 halls ran 18 codes and 99 units had departed. Reopening the SQLite save preserved hall 118, its people and the entire campus summary. |
| Desktop | Build and copy radiator equipment, switch halls and open Industrial district. Inspect hall 20. At 10:00:06 the Windows UI reported 3,034 people on duty, 60 active operations, 99 units shipped and zero late orders still open. An operation count can exceed the number of busy halls. |
| Two shifts with an automatic assembly unit, tank crimper and leak test | 11 orders, 15 incoming inspections, one rejection, two recounts, 14 releases, two calibrations and two die regrinds. Expediter changed priorities 18 times. Vehicles used the bypass 23 times, turned 164 times and pedestrians encountered 25 seconds of pad contention. |
| Seal kit practice | First assembly cycle took six minutes. The best observed cycle took five. Two rejected parts returned to the supplier. Two fresh parts were consumed. |
| Roster continuity | A separate run reached a fifth handoff, paid out the departing employee's accrued wages and recorded 17 departures on day three. A mixed sewing and radiator shop exercised delayed cover at minute 495. No movement or work accrued during absence. |
| Replay | Export a two-hall save at 2,950 seconds. Advance the original and reloaded branch to 7,200 seconds. Campus summaries, active market and department state matched. |

These are deterministic regression cases. The large test counts individually simulated workers on duty, including people walking and waiting for inputs. It does not measure 3,034 simultaneous machine operations or render the entire campus in one scene. The existing 500-person graphical benchmark is separate. Use `go test ./plant -run 'TestFactoryCatalog|TestIndustrialDay|TestCampus|TestProductionRoutes|TestSkillAndReturns|TestCrewReplacement|TestAbsenceCoverage' -count=1 -v` to rerun the new checks. Use `npm run playtest` for the desktop path.

The final suite passed Go vet, Go tests, the Windows application playthrough, all five rescue scenarios across the three strategy settings, both save paths and isolated installer replacement and removal with saves retained. Expected failed rescue outcomes and the deliberately disabled WebGL case are assertions in that run. All 42 Mermaid blocks rendered in Edge. The classic interactive SVG checks passed separately. The Windows preview archive SHA256 is `248E1C944BD568F5F1FE6019B7A47D8CCBCD3E90E92F6E0677EEAAE9D78C611F`.

## Graphical toolbox

22 December 2026 · [Issue 104](https://github.com/jpconstantineau/go-plant-game/issues/104)

- The public session test `go test ./plant -run TestBuiltBay -count=1 -v` rejected unsupported, overlapping and out-of-bounds construction. The preview left cash and reservations alone. The charged reservation matched the quote. After reopening during installation at second 128, the installer walked the new route. Transfers recorded drivers and elapsed travel. A compact radiator shipped at minute 120.
- The Windows [toolbox](evidence/toolbox-catalog.png) rendered 51 distinct thumbnails across eight groups. The pointer test placed a [bay and two machines](evidence/toolbox-plan.png) at selected coordinates through Customer demand. It observed [radiator orders](evidence/toolbox-floor.png), running and repair states and toggled the optional labels. The [stopped bench](evidence/toolbox-maintenance.png) shows crossed bars. The [guide](docs/dynamics/toolbox.html) passed the hide-names and radiator search checks. Distinct images alone cannot establish how reliably players recognize every machine.
- Go vet, the complete Go suite, Windows playthrough and graphical qualification passed. The desktop suite included three strategies for each of five rescue scenarios, expected losses, ten line variants, save recovery and an intentional WebGL outage. The district reported 3,034 on duty, 99 shipped and zero late. The separate 500-worker Works benchmark measured 59.9 fps at 1920 × 1080 on an RTX 5060 Ti. Only the selected hall is drawn in the district.
- All 43 Mermaid diagrams rendered in Edge and the interactive dynamics checks passed. Isolated Windows installation, cold start, replacement and removal preserved the save and its copy. Archive SHA256 `1CE01EEE11618FF8B3E81448DDAE12D7871598E80C5164DFD5483640586CD4B8`.

## Atlas Works

22 December 2026 · [Issue 105](https://github.com/jpconstantineau/go-plant-game/issues/105) · [Interactive storage comparison](docs/dynamics/batches.html) · [Layout and batch rules](docs/dynamics/industrial.md#batch-transfers-and-rack-capacity)

**Load the showcase.** Open **Atlas Works · 120 halls**. The plant is paused on day one at 13:05 with Hall 11 selected. [Live production](evidence/atlas-board.png) lists machines in process and in changeover. Select any machine to go to it. The [tent line](evidence/atlas-batch.png) shows multiple variants at once. Hall 1 contains [two custom bays and a pair of racks](evidence/atlas-hub.png). Use 1× for individual trips and 10× to watch queues develop.

**Reproduce the checkpoint.** Run `go run ./cmd/showcase` to create a new save. Set `PLANT_SAVES` to a separate directory for an isolated run. The generator builds in a normal district and advances the public session to a busy point. It closes and reopens the SQLite save to verify pause state, hall activity and market history. The Windows test uses a copy of that file. Set `SHOWCASE` to its full SQLite path and run `npm run playtest` to check selection from the library, card navigation, resuming production and returning to the library. Clear both environment variables afterwards.

| Observed at minute 305 | Count |
| --- | ---: |
| Staff on duty | 3,038 |
| Machines processing | 103 |
| Machines in setup | 25 |
| Distinct products in process | 48 |
| Two-unit batches in process | 21 |
| Units shipped so far | 287 |

The 3D scene shows the selected hall. The board reports every hall. The standard district regression uses a different Hall 1. At minute 120 that case had 3,034 people on duty and 97 units shipped. See [observations](docs/dynamics/industrial.md#observations) for the change from the previous build.

**Physical checks.** The [public session tests](plant/design_test.go) exercised a hand-built aisle, six pads, all four service directions across the suite, rotated footprints, competing work, reserved pads, supplier freight, verification at a new rack, complete paired transfers, a separate goods retrieval and shipment. A checkpoint in transit reproduced the same market history after reopening. The [Windows pointer test](tests/builder.mjs) placed [a manual connection, rotated bay, two racks and another crimper](evidence/designed-plan.png), followed [the inbox](evidence/batch-in.png) and [outbox](evidence/batch-out.png), and verified movement and processing. The skill comparison measures minutes per unit over two production days because grouping kits reduces inspection count per order.

**Qualification.** The Windows benchmark at 1920 × 1080 measured 57.5 fps for the separate 500-worker Works case on an RTX 5060 Ti. The installer passed a cold start, replacement and removal with saves retained. Windows preview archive SHA256 `E16559788DB284AA98D4F7188488D79F3C31074951AB1975361C0ADB4FA5C95E`.

Go vet and the full Go suite passed. The final Windows run passed the placement and batch checks, all five rescue scenarios at three strategy settings, the district, the controlled product and line trials, empty-shell commissioning, save recovery and the deliberately disabled WebGL case. The rescue comparisons include expected losses. All 44 Mermaid diagrams rendered. The interactive storage comparison displayed the measured values in all three layouts. The original workshop SVG checks also passed.

## Driver and pedestrian clearance at shared ports (#106)

The Factory save at minute 50 showed the cart driver's boots at floor height, passing through the deck at shipping. The same overlap occurred with the clerk hidden and playback stopped. Both vehicles now carry the seated driver with them during playback. On-foot staff use the clear side of a shared port or an adjacent live aisle when both lanes are occupied. That change was visual only. The simulation now reserves actual posts and walking space as described below.

Run `node tests/clearance.mjs` with Edge installed. It checks rendered body parts against the cart and forklift decks at rest, during movement and after pausing. It also checks the shipping clerk, inventory clerk and test operator. Nine snapshots of an autonomous Factory session from minutes 10 through 120 showed no deck intersections after the fix. See the [shipping dock close-up](evidence/driver-clearance.png).

## Empty factory and floor traffic (#107)

Use the [step-by-step floor plan and dynamics](docs/dynamics/industrial.md#starting-with-an-empty-factory). The default site is an empty shell. The earlier Factory preset and Atlas Works remain available. The installer test chooses the equipped Factory because its first assertion requires an autonomous seal kit.

| Check | Observation |
| --- | --- |
| [Public movement test](plant/clearance_test.go) | Before the fix, workers 7 and 8 both had active walks across (1, 4) at second 193. After the fix only one held that crossing. A parked vehicle and a walker can share a tile on distinct tracks. |
| [New site](plant/greenfield_test.go) | Roads through a bench, wall or rack failed placement. Without a truck door no job was released. The crew then delivered a kit to shipping via staffed assembly, WIP storage, automatic test and finished storage. [Windows view](evidence/greenfield.png) |
| [Storage pressure](plant/pressure_test.go) | Saving at second 22,200 preserved the overflow lot 32. Two hours later the lot was consumed and replay matched the original people, site and market. [Windows spill](evidence/aisle-spill.png) |
| [Atlas Works](plant/atlas_traffic_test.go) | A private copy of the 120-hall save ran for four minutes. Across 1,440 hall observations, the test verified 85 completed walking legs and 582 completed vehicle legs, excluding overhead transfers. The sample found no off-route movements or overlapping claims in the same lane. |
| [Windows playthrough](tests/plant-floor.mjs) | The live board opened on 103 machines processing 48 products and 25 in setup. The test clicked 11 visible machines in Hall 1 and matched each serial and coordinate. Five sections of the right rail retained their positions during live updates. [Inspection view](evidence/atlas-stats.png) |
| Fresh district | Assigning every standby specialist a gate position initially left the clerk unable to work. Moving standby staff to the entrance waiting area restored 95 concurrently operating halls at one hour and 97 shipments in units at two hours. |

Run `go test ./...` with `ATLAS_SAVE` pointing to a closed Atlas Works SQLite file to include the optional large-save test. Set `BARE=1` for the empty-floor and spill runs of `npm run playtest`. In a separate run set `SHOWCASE` to the same path for the Windows Atlas inspection. Both large-save tests make private copies. The regular Windows suite exercised the five rescues, the industrial district, the classic workshop and its recovery path, and the controlled trials. The focused Windows runs were repeated after correcting gate occupancy. The regression tests check discrete traffic reservations. They do not certify arbitrary continuous mesh clearances.

## Loaded turns and the save library

Tested in the Windows WebView2 build with isolated SQLite saves. The [U-shaped plan](docs/dynamics/industrial.md#loaded-turns-and-two-way-aisles) uses the same construction actions as the toolbox.

- **Before the change** a public session recorded a two-metre forklift move from (2,4) to (1,4) entirely in the last second before arrival. The new [route tests](plant/u_route_test.go) verify the elapsed legs, two loaded turns and a saved load in motion. The Windows test built a single-track corner, saw the [blocked forklift](evidence/loop-blocked.png), commissioned the upgrade and confirmed [shipment](evidence/loop-shipped.png). A one-square upgrade costs $10. Both early-upgrade and wide-from-start simulations caught the minute 120 pickup.
- **Opposed traffic** exposed a mutual wait beside two adjacent rack turns. With a whole-tile exclusion the near-rack run stalled at five customer units. Testing the vehicle envelope against the other lane restored 12. The [warehouse comparison](plant/design_test.go) records 11 with distant racks and 12 without added racks. Driver handoff exposed a separate stall when a truck kept a reservation that excluded the relief driver. The planner now ends runs before the break or shift boundary.
- **Atlas Works** opened with 103 machines running across 48 products and 25 in setup. The [audit](plant/atlas_traffic_test.go) ran four simulated minutes on a private copy. Across 1,440 hall samples it verified 85 completed walks and 547 cart or forklift legs. It checked assigned drivers, active reservations, shared endpoints and simultaneous lane claims. The sample excludes the overhead shuttle and cannot prove safety on all layouts.
- **Saved plants** showed [Hall 120 before opening](evidence/atlas-preview.png). The test cancelled deletion, deleted and restored its temporary copy, opened from the map, moved between halls in both directions, inspected 11 machines, ran the clock and closed. [Go tests](plant/library_test.go) also compare the original bytes after restoration and reject open saves and invalid names. Delete is reversible and retains the database on disk.
- **Rendering** passed [32 loaded turn combinations](tests/turns.mjs) covering both lanes, forward and reverse, all quarter turns and 401 samples each. [Clearance checks](tests/clearance.mjs) include a paused redraw at the turn midpoint. Positions are scaled and the model assumes recessed loading berths.

Run `node tests/turns.mjs` and `node tests/clearance.mjs`. Set `LOOP=1` for the U-layout Windows playthrough or `SHOWCASE` to a closed Atlas Works file for the library playthrough, then run `npm run playtest`. For the headless audit set `ATLAS_SAVE` to the same file and run `go test ./... -count=1`.
