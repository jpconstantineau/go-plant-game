# Plant Floor · The next order

**Managed plant · 21 December 2026**

The [autonomous workshop](workshop.md) now opens by default. This document describes the optional managed plant and scored rescue challenges. In the workshop the crew chooses products and handles repeat demand without prompting the player.

[Video analysis](research/city-builder-engagement.md) · [Playtest proposal](research/player-motivation.md) · [Evidence](../PLAYTESTS.md)

**The design question**

Can I earn a larger order and still get every unit to the customer on time? The plant answers with physical work, a bank balance and an arrival record. The player chooses whether to expand. A small, reliable shop is a valid destination.

## Try this in the game

1. Create a plant with the standard pump. Plan the selected lines, choose a crew with relief and approve. Set staging to one slot.
2. While paused, select **Next event**. Inspect the first order, use **Find** on the indicated station, then advance through dispatch and delivery. Cash moves before the customer receives the unit.
3. Select **Volume**. Review the $128 material prepayment against the first batch's $64. Save a copy if you want a comparison. The next booking is two pumps with the same 180 minutes to deliver.
4. Stop after the first receipt. One unit is still outstanding. At the second receipt, check whether the next review can fund four units for $256. Compare with two staging slots. If the extra slot did not help, look at ready times and the carrier schedule.
5. Stay small, test a different limit or add a compact drive that shares the grinder. Reopen the plant paused at any time.

[Order on the floor](../evidence/repeat-order.png) · [Full delivery](../evidence/repeat-delivery.png) · [Matched rescue result](../evidence/comparison.png)

## Three decisions at different times

| When | What becomes visible | Decision |
|---|---|---|
| Within an order | Current job, actual vehicle or relevant port, pickup and arrival | Investigate release, material, staging or transport. NPCs retain dispatch authority. |
| At the next sales review | Earned demand, affordable quantity and upfront purchases by product | Keep volume steady, accept more exposure or change the product mix. |
| Across shifts | A saved plant and the consequences of previous commitments. In rescues, a matched comparison with the original policy. | Fund changes, compare a copy or stop at a satisfying result. |

## Sales and pricing rules

Applies to **Choose products · Empty hall**. The 500-person benchmark, dedicated training jobs and rescue challenges retain their existing economics. The starting-site selector groups those experiments by purpose. No catalog entry requires a win. Default sales policy is **Steady**. Higher limits are optional and available immediately.

| Previous outcomes for one product, in booking order | Earned units | Steady | Grow | Volume |
|---|---:|---:|---:|---:|
| New product or most recent resolved order missed | 1 | 1 | 1 | 1 |
| One complete on-time order since the last miss | 2 | 1 | 2 | 2 |
| Two or more consecutive complete on-time orders | 4 | 1 | 2 | 4 |

- A contract in this sandbox covers a single product and one or more unit jobs. Each job keeps its own inputs, processing, slot requirement, shipment and arrival. The policy caps each product independently. A policy change never edits a booked quantity or its deadline.
- Count a success only when all arrivals have occurred by the original due minute, inclusive. When the next review coincides with the deadline, count any arriving unit at that minute. Ignore unresolved orders until a result exists. A later receipt completes the obligation while preserving the miss. The next timely order can rebuild demand. Retiring and reselecting the product retains its history.
- At review, take the lower of earned demand and policy. Allocate eligible prepaid stock to that product first, including uncommitted work in progress. Fund remaining units from cash less construction reservations in catalog order. Reduce quantity to what is affordable and skip zero. Any subsequent replenishment follows the separate stock policy. The preview assumes today's cash and stock, excluding future expenses and replenishment. No money moves when the player adjusts the limit.
- The first review requires commissioning, staffing and an open shift. Further reviews normally occur every 180 simulated minutes during working hours. A portfolio revision can trigger an earlier review. Existing transport, labor, utilities, WIP limits, recipes and carrier times remain in force. The displayed review time is a lower bound.
- Unit revenue posts at departure. A customer group also pays a single **$800 setup fee** per booking window. Use the integer part of the acceptance minute divided by 180, across all selected products. The first complete order in that window to depart with at least ten minutes left earns the fee. Earlier partial loads still receive their unit sales. A late order earns no fee. The qualifying contract records the payment. The dispatch ledger and shift sales include it. At payout, emergency fees and principal can be repaid from cash above construction reserves and $948 operating reserve.
- For a standalone pump, 13 staff at $18 and a manager at $24 cost up to $774 for three hours. One unit contributes $36 before wages and utilities. The original schedule exhausted cash before a third booking. A qualifying $800 payment leaves $62 above those three hours of wages before other costs. A fourth product earns no additional setup payment in the same window. These are tunable game prices. Check inflation, rare products, late shipments and high-volume portfolios in longer playtests.

## State, persistence and presentation

| Data or action | Owner and invariant |
|---|---|
| Portfolio.RepeatPolicy | Go stores 0, 1 or 2 for a cap of 1, 2 or 4. Reject other values. The absent value on an old save selects Steady. |
| View.Outlook | Go derives product code, name, earned quantity, currently affordable quantity and prepayment in cents from actual job history. The UI cannot grant sales. Forecast simulations work on detached copies. |
| Contract.SetupPaid | Stored once with the contract. New rules apply to future qualifying dispatches in existing saves. Past transactions are never reposted. |
| NextChange | A paused, saved product plant processes the normal second-by-second simulation. Stop after the first booking, departure, receipt, missed cutoff or shift transition. Resolve ties in the ordinary clock, keep periodic checkpoints and save the stop. A save error requires retry. No offline progress. |
| Order focus | First outstanding order, otherwise latest completed. Show its first undelivered job. Find a matching vehicle by its claimed lot, or inspect the relevant port. A port can be a destination. An offsite truck has no fabricated floor position. |
| Attempt.BaseHistory and ClosingPolicy | Store the cumulative original strategy through each shift using the attempt's own draws, plus the player's policy at each shift close. Old attempts without matching data retain their original final reference. Hide unavailable deltas. |

The save remains one local SQLite file with JSON snapshots written by Go. The additive fields require no schema change. Load paused. Save copies remain independent. No external service, model call or telemetry is needed.

## Rescue feedback

For each finished shift subtract the original strategy's cumulative results through **that same shift** from the player's. Show shipped units, queue piece-minutes, on-time orders and operating profit. Explain the sign through the metric. Fewer queue minutes with the same shipments can be worthwhile. The closing policy is context, especially if the player changed policy partway through the shift. The comparison does not isolate a causal effect of that last setting. Existing final goals, seed behavior and continuation in a separate sandbox remain intact.

## Acceptance and further decisions

| Status | Scope | Evidence or decision |
|---|---|---|
| Implemented | [#73](https://github.com/jpconstantineau/go-plant-game/issues/73) repeat business | [Policy, stock and recovery checks](../plant/engagement_test.go), [cutoff and reserved funds](../plant/offers_test.go) |
| Implemented | [#74](https://github.com/jpconstantineau/go-plant-game/issues/74) order inspection and event stops | [Windows route, paused reopening and split deliveries](../tests/play.mjs) |
| Implemented | [#75](https://github.com/jpconstantineau/go-plant-game/issues/75) comparable rescues | Original policy exactly matches each reference shift. Exercise all five scenarios with all three choices. |
| Research | [#76](https://github.com/jpconstantineau/go-plant-game/issues/76) independent players | Observe the first obstacle, prediction accuracy, opt-in replay and seven-day return separately. |
| Proposed | [#77](https://github.com/jpconstantineau/go-plant-game/issues/77) one-change experiment | Preserve the original missed truck while comparing a fork on service and queue time. |
| Proposed | [#78](https://github.com/jpconstantineau/go-plant-game/issues/78) attachment to a workplace | Test named work areas and a worker's actual experience across shifts. |

The cap, shared fee and interaction design are proposed balance choices implemented for testing. They do not amend the player's original 55 answers. The performance, first-time observation and release decisions remain separate.
