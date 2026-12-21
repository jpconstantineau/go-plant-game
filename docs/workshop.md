# The workshop that runs itself

**Default sandbox · 21 December 2026**

Build the conditions for a factory. Let the people in it decide what work they can do. The question that drives play is “What happens if I change this part of my floor?”

[SimCity transcript review](research/city-builder-engagement.md) · [Simulation checks](../plant/workshop_test.go) · [Windows playthroughs](../PLAYTESTS.md)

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

## What keeps a successful shop changing

1. **An improvement changes demand.** The crew reviews inquiries about every 90 working-day minutes, stopping new bookings past minute 400 and resuming on the next staffed day. A changed set of routes prompts an earlier review. Sales rotates among feasible catalog products, taking at most two different product orders per review. A customer waits for its outstanding order to arrive before placing another. Seal kits are bench work when no specialist route exists. A disappearing route never cancels a contract.
2. **Reliable deliveries increase load.** One full timely delivery earns demand for two units. Two consecutive successes earn four. A missed deadline reduces that product to one. Actual receipts count, including the deadline minute. Available cash and prepaid stock limit purchases. The existing shared setup fee rewards a timely complete dispatch once per 180-minute booking window. The NPC manager can use fee-bearing emergency credit for commitments, repairs and one restart order when idle. It cannot fund a building purchase. The purchase check leaves $1,000 outside construction reservations.
3. **The work consumes the equipment.** An operating machine initially tolerates 30–38 active minutes. Its next interval shortens by two minutes per failure, up to twelve minutes of cumulative reduction. A loaded station can interrupt its job. Idle tools acquire no wear. The damage stays local. Already performed work, the input lots and the original deadline remain attached to that job.
4. **Repairs compete for time.** Lee walks to the affected port on shift. One technician attends faults in installation order, with breaks and off-shift periods. Each breakdown consumes $42 in parts. Normal service requires 28–37 working minutes plus travel and waiting. A live maintenance bay quarters the repair work, rounded down. This change applies to subsequent faults.
5. **The fix has a price elsewhere.** The $950 maintenance bay takes a real slot. With a 100 kW feed and 30 kW per machine, its 20 kW continuous load lowers the simultaneous running limit from three machines to two. The $450 dispatch rack raises staging capacity from two to eight slots, enabling shipments that can bring back larger orders. New capacity is never a permanent immunity to failure.

The equipment intervals and contract prices are compressed game parameters. Players see conditions, shipments and tradeoffs. No hidden difficulty controller penalizes a good result and no meter tells the builder when the plant is finished.

## Time, state and compatibility

- New workshops run at 60×. Normal night hours at that speed are further compressed by a factor of 60. Each second still passes through the scheduler. No time advances outside the session. Pausing is voluntary for building, removal or inspection. Load restores the workshop's saved speed, including an explicit pause. A long wall-clock gap is discarded. Recovery of a damaged save and a failed write still stop time to protect the player.
- A single Go process writes each SQLite save. Machine condition, technician travel, maintenance queue, random state, pending removals, service history and accepted jobs travel with the world snapshot. The scheduler forecasts on a detached copy. The manager does not consult an LLM.
- A purchased machine appears as queued, then is physically installed. Only a live station can complete a recipe. A paid specialist asset can be removed for 25% salvage after its last dependent load departs. A loaded dispatch rack or busy maintenance bay drains first. The leased core stays in place.
- This is an explicit change to the default experience. The previous [managed plant](engagement.md) retains its selected catalog, policies, event stepping and paused load. Existing saves stay in their original mode. Separate experiments remain available for detailed conveyor, planning and recovery controls.
- The first workshop uses one of each specialist type along the serviced aisle. The east extension is a fixed building project. A rule-based catalog, rotating demand and machine wear create variety within that footprint. Freeform additional halls, duplicate parallel machines and external disasters are outside this revision.

## What to observe in player testing

Do not tell participants which pair of machines makes a pump. Give them a running shop and watch what they buy, what they inspect and what happens when they do nothing. Ask for a prediction before their second change. Record the first observation that corrected their prediction. In particular, can they connect a repair to a missed pickup, identify where a queue moved and describe a goal of their own? Record voluntary return separately from time spent waiting.

[Autonomous operation #79](https://github.com/jpconstantineau/go-plant-game/issues/79) · [Floor discovery #80](https://github.com/jpconstantineau/go-plant-game/issues/80) · [Deterioration #81](https://github.com/jpconstantineau/go-plant-game/issues/81) · [Independent play #76](https://github.com/jpconstantineau/go-plant-game/issues/76)
