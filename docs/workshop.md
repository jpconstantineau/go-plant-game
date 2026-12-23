# The workshop that runs itself

**Classic workshop · 21 December 2026**

The current [Factory sandbox and Industrial district](dynamics/industrial.md) extend this design with two shifts, staffed departments and [expanded production routes](dynamics/routes.md). This page preserves the original rules for existing Workshop saves and controlled comparisons.

Build the conditions for a factory. Let the people in it decide what work they can do. The question that drives play is “What happens if I change this part of my floor?”

[SimCity transcript review](research/city-builder-engagement.md) · [Simulation checks](../plant/workshop_test.go) · [Windows playthroughs](../PLAYTESTS.md)

## Building from the toolbox

In **Factory**, read **Customer demand** to see the equipment for one inquiry or accepted order in the selected hall. A check means the station exists, a clock means it is scheduled and a plus gives the purchase price. The list covers released products. Looking at one leaves the crew free to make anything feasible. A check cannot guarantee a delivery date, available power or a free operator.

Use the equipment pictures or click a requirement to pick up a placement tool. Click an equipped requirement to buy parallel capacity. To add floor space for equipment, use **Place a bay**. Choose a length in grid squares and point at the leftmost or topmost pad. Check the highlighted connection and quote. Click to reserve construction or press Esc to drop the tool. Red indicates a rejected position. Machines can be queued on the planned pads. The installer completes access first. Work and construction wait while paused.

### Visit another hall or preview a save

On **Saved plants**, choose **Map** for a paused floor plan. Switch halls in the preview and hover a tile to see its identity, state and coordinates. **Open plant** resumes the saved view and speed. **Delete** asks before moving the closed SQLite file to **Deleted plants**. Choose **Restore** there to bring it back, even after restarting. This keeps the file on disk. A scenario without a saved floor has no map.

Inside a factory, use the arrows beside the hall selector or choose a hall by number. Click an active machine in **Live production** to jump to its hall. Hall budgets interact but the buildings have independent workforces, fleets and inventories. An aisle joins bays within one hall.

### Draw an aisle network

The number field sets either pad count or aisle run length, from 1 to 60 within the floor boundary. Each square measures 2 m. Use **R** while a tool is selected or click the compass button. For aisles the arrow is the drawing direction. For machines and racks it points from the anchor square to the service port. For bays the arrow points from the pads to the parallel aisle. A bay facing east or west runs down the screen in Plan. North and south bays run across it. The orientation stays selected for the next purchase. Rotation is a placement choice. Existing equipment retains its original orientation.

Use **Aisle** to add a straight connected segment. The selector gives per-square prices including power. **Single track** carries traffic in either direction, one vehicle at a time. **Two-way** provides a passing lane and a loaded turning apron. To upgrade, select **Widen to 2 lanes**, set the length, then draw over commissioned single track. Choose length 1 to clear just a bend. Watch for the installer to finish before judging the change. See the [tested U-shaped plan with adjacent receiving and shipping](dynamics/industrial.md#loaded-turns-and-two-way-aisles). Join runs at adjacent squares to make corners. Enable **Manual bay links** to require the new bay aisle to touch an existing or queued route. With that option off, the quote includes a shortest available link. You can also place a machine directly beside an existing powered aisle without buying a separate bay. The crew installs from the connected end. The same network carries traffic and utilities. New runs extend reach while available power stays finite.

Try the following layout on a fresh Factory floor in Plan. Coordinates appear in the preview.

1. Point south and add three aisle squares starting at (7, 5).
2. Set six pads, rotate to west, enable manual links and place a bay at (8, 8). Its aisle runs along column 7.
3. Keep west selected. Place **Parts rack** at (8, 8), **Goods rack** at (8, 9), **Tank crimper** at (8, 10) and **Leak test** at (8, 11). Resume to watch the installer and first orders.

### Batch flow

A parts rack costs $400 and holds 12 purchased components. Receiving reserves space for the pallet before lift. The inventory clerk walks to the actual rack and verifies the goods in Factory mode. Each goods rack also costs $400 and holds eight outbound slots. With a finished rack installed, the carrier puts the batch away before a separate trip to shipping. **Dispatch rack** expands dock staging, a separate bottleneck.

Click a **Batch flow** row to focus its station, rack or transfer destination. Read the job number across rows. The blue tray shows delivered parts and the orange tray shows completed units. An empty reserved inbox may still be waiting for a carrier. **Live production** in multi-hall factories shows current operations and setups. Select a card to focus the machine. Other halls keep running at the same speed.

### Reading the floor without captions

| What you see | What to investigate |
| --- | --- |
| Striped barrier and blue lamp | Installation outstanding |
| Still machine with white lamp | Idle capacity |
| Moving mechanism and turning green beacon | Active work |
| Amber gate | Setup or a waiting operation. Inspect the station for the reason |
| Orange tray with workpieces | Output still occupies the machine. Check pickup and downstream space |
| Red cross on top and front | Service stop. Check the technician and spare |

Workers follow the simulation's timed route segments. At high speeds some short trips pass quickly. Use 1× to follow a walk. **Labels** is optional. The [equipment guide](dynamics/toolbox.html) includes a hide-names exercise and links tools to product families.

## The first five minutes

**Watch.** Open a workshop and leave the controls alone. The lease includes assembly and testing, stores, receiving, shipping, handling equipment and a powered aisle. Elena hires a crew. Sales finds work the two benches can handle. Purchasing prepays for parts, the forklift brings them into stores, operators assemble and test seal kits, and a cart moves finished goods toward a pickup. The player has given no operational instruction.

**Disturb it.** Buy a saw. Its port turns from a construction site into an idle machine. Seeing it idle is information. A grinder makes ground shafts possible. Sales finds pump customers, and the shop starts using both machines without a product selection screen. New work competes with commitments the crew already made.

**Follow a consequence.** Watch the staging area when a standard and high-duty pump finish close together. A two-space dock can hold either load, but the two together occupy three spaces. A dispatch rack lets more leave on a pickup. Higher service attracts larger orders and more wear on shared equipment.

**Try a different idea.** A maintenance bay makes repairs faster and consumes 20 kW continuously. An east hall supplies another 40 kW and more powered bays, with longer routes to remote machines. Removing a machine can simplify the plant. The crew finishes promised work before salvage. A copy of a save lets the player compare choices from the same conditions.

There is no ideal score, loss screen, mandatory upgrade or end-of-shift decision. A quiet workshop, a busy export business or a carefully arranged floor can each be satisfying. The five scored rescues remain separate optional challenges.

## Player and crew responsibilities

| Player changes | The simulation decides | Evidence on screen |
|---|---|---|
| Machine purchase and optional bay placement | Installer route, staffing, discovery of feasible products, sales rotation | Construction state, actual machine labels, worker position, first material payment |
| Available production routes | Customer mix, quantities, procurement, releases and processing | Orders, actual lots and operations in Production |
| Physical dispatch storage | Which finished loads fit, departure and customer receipt | Occupied spaces, cart movement, dispatch credits and delivery status |
| Repair facilities and building footprint | Breakdown timing, technician travel, queue, repairs and power allocation | Worn and repair labels, technician duty, repair costs and interrupted minutes |
| Remove a specialist machine or support facility | Stop offering affected routes, protect accepted jobs, clear and salvage | Draining label, retained order history and salvage transaction |
| Time speed, pause, inspection, saves and independent copies | Every ordinary operational decision | No approval, staffing, recipe, WIP, sales or dispatch menu in this mode |

## Sales and equipment

Only the builder buys machinery. The crew can prepay for materials, recruit, install purchases and fulfill orders without waiting for instructions. New games have no product or family picker. A machine's product list describes possible uses, so a grinder can show both pumps and geared drives even before either route is complete.

Liv Moore's **Customer inquiries** shows standing requests for the 20 catalog products across ten families, plus seal kits while relevant. Each request displays the buyer, quantity, purchased inputs per unit and one of three states.

| Signal | What the crew does |
|---|---|
| Needs Saw + Grinder | Keeps the request visible. Queued purchases do not satisfy it. No promise or payment has been made. |
| Ready for sales review | At least one commissioned, retained station exists for each required step. Sales considers the request alongside other work, staffing, cash and earlier commitments. |
| Booked with an order number | Purchasing and production handle it. The order stays open through dispatch until the customer receives the last unit. |

Buying a second grinder affects capacity. It creates no new buyer and guarantees no extra orders. A broken machine still represents an installed capability. The crew may wait for repair while pressure builds elsewhere. Requests use a fixed buyer per family and receipts determine subsequent quantities. They are a simplified model of demand.

## Physical work and crew qualifications

[Industrial dynamics and measured shifts](dynamics/README.md) · [Interactive diagrams](dynamics/index.html) · [Physical transfers #85](https://github.com/jpconstantineau/go-plant-game/issues/85) · [Crew and setup #86](https://github.com/jpconstantineau/go-plant-game/issues/86)

A released job can wait for parts. When all required lots exist, the scheduler reserves a specific destination. The forklift or cart travels to the source, loads, carries the parts on connected aisles and unloads at the assigned unit. **A machine with a full output stops.** Each serial has room for one completed batch. A Factory station can receive one more batch in its separate inbox while busy. The classic Workshop processes one unit per job. The lot stays there while a pickup is reserved, while the carrier approaches and throughout loading. The machine adds no wear and cannot start another cycle. After loading, the port clears and the crew can start the next job without waiting for the previous batch to reach its destination. The label shows the blocked lot on the floor. The next step needs every input at its own port. It cannot borrow parts from a different job. A pending transfer pins the destination through removal or automation. The same two vehicles also serve receiving and dispatch.

Each operator has a persistent qualification. Bench and saw workers can cover one another, as can wiring and calibration workers. Other trades are specific to their tool. An individual walks between posts and cannot serve multiple jobs at once. Driver positions follow their own vehicle after walking to it. A repair takes priority over electrical supervision. An attended operation holds through absence or a break. The initial fixture is assumed ready. Later changes occupy that specific unit and its operator or run an automatic program change. Pump saw cuts share a fixture, while grinding the other shaft profile takes a three-minute change.

## Parallel machines

A recipe asks for a kind of tool. Each purchased copy has its own bay, operator if required, setup, wear, repairs and history. **Auto-place** finds a connected position. **Place machine** lets the builder choose the grid square. Both preserve the operating reserve.

- **Read the queue.** Running counts productive operations. Ready in queue counts work with inputs available before assignment or delivered at the assigned unit. Staging and setup are separate. A blank still being cut contributes nothing to the grinder queue. A ready job can still be waiting on people, power or another shared service.
- **Assign the work.** At each scheduling pass, the crew chooses a free commissioned unit of the required kind, favoring compatible setup, then less wear, then floor order. Repairs, travel to the station, the shared technician, power and waste capacity constrain starts. One operation occupies one unit. Another job may use its neighbor in the same minute. A breakdown holds the original job and inputs at that unit.
- **Follow the result.** In the two-saw comparison the second grinder reduced sampled minutes of waiting from 142 to 28, but both shops delivered eight units. Follow the [blocked-output diagram](dynamics/experiments.md#finite-capacity-in-the-autonomous-workshop) and the next departure to see why.
- **Remove a unit.** Stop routing new starts to the retiring unit if another is retained. A last specialist still serves existing commitments while Sales stops taking new ones. Keep a unit until dependent shipments depart, salvage it and release its operator. The remaining machines keep their identities.

The save records the high-water mark per type in `Portfolio.Serial`, the installed unit in `Asset.Unit` and the assignment in `Operation.Station`. The original unit uses its kind as its key, including in older saves. Removing Grinder while Grinder #2 remains makes the next purchase Grinder #3. The job, input lots, final cart pickup, repair destination and floor labels all refer to the assigned unit.

## Hand tools and automatic cells

The lease includes manual assembly and testing with one worker each. **Auto Assembly** ($800) and **Auto Test** ($600) replace the corresponding hand process for new starts when commissioned. A busy hand operator completes the current operation first. Each powered cell halves base processing time rounded up to a whole minute, retains setup time and uses 30 kW while running. It still needs inputs, a bay, maintenance and outbound handling. The leased bench occupies the first position in the numbering, so the first powered assembly cell is #2.

The released person stays on payroll and joins receiving relief. The manager fills vacancies from qualified relief before recruiting, preserving the worker's identity. Inspect the crew counts and the machine's assigned operator to see the change. Additional automatic cells allow concurrent work without dedicated operators. Removing the last one restores manual staffing. A temporary fault alone does not reactivate a hand bench.

[Purchase screen](../evidence/parallel-build.png) · [Two live grinders](../evidence/parallel-run.png) · [Parallel dispatch #82](https://github.com/jpconstantineau/go-plant-game/issues/82) · [Sales #83](https://github.com/jpconstantineau/go-plant-game/issues/83) · [Labor #84](https://github.com/jpconstantineau/go-plant-game/issues/84)

## What keeps a successful shop changing

1. **An improvement changes demand.** The crew reviews inquiries about every 90 working-day minutes, stopping new bookings past minute 400 and resuming on the next staffed day. A changed set of routes prompts an earlier review. Sales rotates among feasible catalog products, taking at most two different product orders per review. Each product waits for its outstanding order to arrive before placing another. Seal kits are bench work when no specialist route exists. A disappearing route never cancels a contract.
2. **Reliable deliveries increase load.** One full timely delivery earns demand for two units. Two consecutive successes earn four. A missed deadline reduces that product to one. Actual receipts count, including the deadline minute. Available cash and prepaid stock limit purchases. The existing shared setup fee rewards a timely complete dispatch once per 180-minute booking window. The NPC manager can use fee-bearing emergency credit for commitments, repairs and one restart order when idle. It cannot fund a building purchase. The purchase check leaves $1,000 outside construction reservations.
3. **The work consumes the equipment.** An operating machine initially tolerates 30–38 active minutes. Its next interval shortens by two minutes per failure, up to twelve minutes of cumulative reduction. A loaded station can interrupt its job. Idle tools acquire no wear. The damage stays local. Already performed work, the input lots and the original deadline remain attached to that job.
4. **Repairs compete for time.** Lee walks to the affected port on shift. One technician attends faults in installation order, with breaks and off-shift periods. The technician walks to Receiving for a spare and then carries it to the machine. Its $42 replacement takes at least 20 minutes and shares the receiving door. Without the part, repair work waits. Every two hours an idle unit at 75% of its wear interval can receive five minutes of preventive service. Normal service requires 28–37 working minutes plus travel and waiting. A live maintenance bay quarters the repair work, rounded down. This change applies to subsequent faults.
5. **The fix has a price elsewhere.** The $950 maintenance bay takes a real slot. With a 100 kW feed and 30 kW per machine, its 20 kW continuous load lowers the simultaneous running limit from three machines to two. The $450 dispatch rack raises staging capacity from two to eight slots, enabling shipments that can bring back larger orders. New capacity is never a permanent immunity to failure.

6. **An idle machine can become a classroom.** A learner and a qualified mentor can spend 30 minutes together at an idle specialist port. Released work takes priority. A second credential allows redeployment. Fatigue increases the chance of a failed check. The same operator and machine then spend three extra minutes gauging and correcting that piece.
7. **Handlers and services compete.** Drivers slow by six seconds when passing another busy vehicle. A $700 transfer belt adds one automated overhead carrier for intermediate pieces. It uses 5 kW, follows the aisle, travels empty to collect a piece and handles one lot at a time. Machine loads share finite power, air, water and waste. A second machine may sit idle for lack of services.
8. **Suppliers and buyers remember the load.** Prepaid kits queue by supplier. The buyer sees promised and estimated times. A missed order lowers confidence across that customer's variants. Each 48-point loss fades at one point per half-hour. Requests never fall below one. The hourly shared truck takes four slots. Staging is reserved before pickup. Finished stock costs one cent per slot-minute and handling costs 50 cents per slot.

9. **Freight ties up trucks.** Two trucks per supplier each carry one pallet. The receiver unloads one vehicle at a time. A queued truck remains unavailable until it unloads and returns. The forklift then clears the pallet from receiving. See the [freight and traffic diagrams](dynamics/experiments.md#inbound-freight-and-spare-parts).
10. **Staff can finish a cycle.** A qualified operator and any required supervisor can stay up to 30 minutes at time and a half. They leave on completion or suspension. New work waits for the next shift.
11. **The next order can change.** A buyer with reduced confidence after a completed late high-duty pump or heavy drive may request a standard pump or compact drive next time. This is limited to those two pairs. Previously accepted orders stay intact.

See [product, role and equipment coverage](workshop-coverage.md).

The equipment intervals and contract prices are compressed game parameters. Players see conditions, shipments and tradeoffs. No hidden difficulty controller penalizes a good result and no meter tells the builder when the plant is finished.

## Time, state and compatibility

- New workshops run at 60×. Normal night hours at that speed are further compressed by a factor of 60. Each second still passes through the scheduler. No time advances outside the session. Pausing is voluntary for building, removal or inspection. Load restores the workshop's saved speed, including an explicit pause. A long wall-clock gap is discarded. Recovery of a damaged save and a failed write still stop time to protect the player.
- A single Go process writes each SQLite save. Machine condition, technician travel, maintenance queue, random state, pending removals, service history and accepted jobs travel with the world snapshot. The scheduler forecasts on a detached copy. The manager does not consult an LLM.
- A purchased machine appears as queued, then is physically installed. Only a live station can complete a recipe. A paid specialist asset can be removed for 25% salvage after its last dependent load departs. A loaded dispatch rack or busy maintenance bay drains first. The leased core stays in place.
- Existing [managed saves](engagement.md) keep their saved products, policies, event stepping and paused load. Separate experiments remain available for conveyor, planning and recovery controls. In the workshop, the same carrier pool handles receiving, internal movement and dispatch. Older training trials keep their own simplified assumptions.
- Production machines can repeat within the available budget and connected floor space. The dispatch rack, maintenance bay and east hall are single improvements. Further freeform buildings and external disasters remain outside this revision.

## What to observe in player testing

Do not tell participants which pair of machines makes a pump. Give them a running shop and watch what they buy, what they inspect and what happens when they do nothing. Ask for a prediction before their second change. Record the first observation that corrected their prediction. In particular, can they connect a repair to a missed pickup, identify where a queue moved and describe a goal of their own? Check whether they can distinguish a missing part from a queue, predict where work will go after a second purchase and find a reassigned worker. Record voluntary return separately from time spent waiting.

[Autonomous operation #79](https://github.com/jpconstantineau/go-plant-game/issues/79) · [Floor discovery #80](https://github.com/jpconstantineau/go-plant-game/issues/80) · [Deterioration #81](https://github.com/jpconstantineau/go-plant-game/issues/81) · [Independent play #76](https://github.com/jpconstantineau/go-plant-game/issues/76)
