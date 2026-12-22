# Workshop production coverage

[Workshop](workshop.md) · [Dynamics](dynamics/README.md) · [Production catalog](../plant/catalog.go) · [Route checks](../plant/workshop_test.go) · [Staff and freight tests](../plant/realism_test.go) · [Receiving door in the Windows playthrough](../evidence/truck-at-gate.png)

## Factory and industrial district

The new modes use [78 product variants in 26 families plus a seal kit](dynamics/routes.md). Each of 48 production station types has a staffed route or supported bench automation. The purchase menu adds a dispatch rack, maintenance bay and transfer belt. There are 46 operator qualification groups because Assembly shares a credential with Saw and Wiring shares one with Calibration. The ten original staff posts include mechanical service. Eight additional roles cover product engineering, expediting, incoming inspection, warehouse counting, shipping, tool setting, electrical service and final release. Operator jobs are identified by station type and serial. Relief is a temporary assignment.

See [the evidence and make-or-buy choices](research/factory-routes.md), [the added loops](dynamics/industrial.md) and [public session playthroughs](../plant/campus_test.go). The following counts and gap list describe the original Workshop only.

## Counting the classic floor

| What is counted | Count | Scope |
|---|---:|---|
| Catalog products | 20 | Ten families with two variants each |
| Sellable workshop products | 21 | The seal kit adds Bench work as an eleventh group when no specialist route is available |
| Production station types | 22 | Twenty specialist types plus Assembly and Test. A manual and powered version of the same function count once. Copies share a type. |
| Purchase options in the equipment list | 25 | The 22 types, including paid automatic Assembly and Test, plus the dispatch rack, maintenance bay and transfer belt. Hall expansion is separate. |
| Core roles | 10 | Founder plus nine initial hires |
| Operator qualifications | 20 | Two pairs share trades across the 22 production posts |
| Job types by required skill or core function | 30 | Ten core roles plus 20 operator trades. A person can qualify in two trades. |
| Distinct base assignments | 33 | Ten core posts, 22 station posts and the Workshop relief assignment. Separate serials and temporary duties do not add job types. |

These counts apply to the autonomous game. The dedicated trials, scenario rosters and the 500-worker stress scene have their own staff and rules. Supplier drivers are outside the payroll.

## What each family needs

Both variants in each row use the listed capabilities. Workload, purchased components, shipping space and lead time vary. Arrows show prerequisites. A plus sign denotes a join. The interactive [route view](dynamics/index.html) includes purchased inputs.

| Family | Sellable products | Required station capabilities |
|---|---|---|
| Pumps | Standard pump, High-duty pump | Saw → Grinder → Assembly → Test |
| Geared drives | Compact drive, Heavy drive | (Lathe → Grinder) + Gear cutter → Assembly → Test |
| Metal cabinets | Wall cabinet, Floor cabinet | Shear → Bender → Coater → Assembly → Test |
| Tool carts | Service cart, Mobile bench | Shear → Bender → Coater → Assembly → Test |
| Office furniture | Desk, Workstation | Panel saw → Edge bander → Drill → Assembly → Test |
| Light fixtures | Strip light, Panel light | Press → Assembly → Electrical test → Packer |
| Ventilation fans | Tabletop fan, Pedestal fan | Press + Balancer → Assembly → Test |
| Packing equipment | Sealer, Labeler | Mill + Wiring → Assembly → Calibration |
| Bicycle wheels | Commuter wheel, Cargo wheel | Roller → Assembly → Truing → Test |
| Storage systems | Shelf, Bin rack | Saw → Rail punch → Coater → Assembly → Packer |
| Bench work | Seal kit | Assembly → Test, available from the lease |

Every current catalog recipe has a purchasable or leased station for each step and an available qualification. The workshop regression builds each route on a fresh floor, checks the installed serial, attended operator and output at each step and requires a customer arrival by minute 480. The combined managed fixture separately delivers all 20. A single new workshop still has a construction budget, finite bays, limited power and a shared dock. Coverage of the recipes does not guarantee an affordable all-products floor on day one.

## People and constraints

- **Core roles** include Manager, Installer, Technician, Buyer, Sales, Planner, Cart driver, Forklift driver, Receiver and Relief operator. The installer, technician, drivers and receiver gate physical work. The technician also supervises Wiring and Calibration. The receiver occupies a single berth. The relief operator belongs to the opening staff. Workshop relief is a separate assignment for displaced station operators.
- **Operator qualifications** include Bench and saw, Electrical, Grinder, Test, Lathe, Gear cutter, Shear, Bender, Coater, Panel saw, Edge bander, Drill, Press, Electrical test, Packer, Balancer, Mill, Roller, Truing and Rail punch. Bench and saw covers Assembly and Saw. Electrical covers Wiring and Calibration. Electrical test is separate. Automation can release an operator for training or reassignment.
- **An individual** cannot staff simultaneous posts. Workstations can need two people. At the end of a shift an in-progress calibration needs the same operator and technician through completion or suspension. Overtime pays 150% for at most 30 minutes. It cannot start a fresh order, move a pallet after hours or revive a broken station.

## What the classic workshop omits

No station or job is missing **against the current in-game recipes**. These are deliberately compressed routes. A real plant would depend on product specifications, materials, purchased subassemblies and required quality checks.

| Current abstraction | Useful next addition and its consequence |
|---|---|
| Suppliers provide finished components, complete incoming kits and external trucking. | Incoming inspection, quarantine and supplier returns with a receiving inspector. A truck arrival would no longer guarantee usable supply. |
| The same technician covers breakdowns and electrical supervision. Operators handle setup and corrections. | Separate mechanical and electrical maintenance, tool setting, gauge calibration and quality release with their own queues and qualifications. |
| Shared Assembly and Test, with purchased motors, seals, bearings and other components | Optional product-specific machining, deburring, welding, curing, balancing and functional testing where needed. A pump could require a pressure-test fixture and a qualified tester. |
| The outbound cart stages the product. An hourly carrier takes it. | Packing labor across more routes, shipping clerks, trailer loading time, carrier destinations and finite return trips. |
| Sales, procurement, planning and management are scheduler-driven. Opening relief has no general shift-cover dispatcher. | Individual office backlogs, absence coverage, additional shifts and handoffs. The player would see orders waiting for decisions by staff. |
| Directional pedestrian segments, a timed crossing and a two-lane aisle | Vehicle turning envelopes, pedestrian group spacing at work pads, route closures and more complicated intersections. External roads use travel times rather than a street network. |

The new factory models these interactions at the resolution described in [campus dynamics](dynamics/industrial.md). The original workshop remains available for comparison.
