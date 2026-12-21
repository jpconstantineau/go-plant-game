# What would make a player try another shift?

[Pump line experiment](../../PLAYTESTS.md#m2--standard-pump-reference-line) · [Playtest limits](../../PLAYTESTS.md#remaining-limits)

**Assessment of the original preview at 7d931675.** See [the revised plant](../engagement.md) for implemented changes and outstanding experiments.

**Test the missed truck first.** A player can make a prediction, change one thing and see whether two more pumps reach a customer. The [Windows preview checks](../../PLAYTESTS.md#remaining-limits) leave first-time player behavior untested. The risks below are hypotheses about that build.

In [Ryan, Rigby and Przybylski (2006), Study 1, Table 2](https://selfdeterminationtheory.org/wp-content/uploads/2020/10/2006_RyanRigbyPrzybylski_MandE.pdf), players who felt capable and free to choose reported greater enjoyment. When the researchers offered another game, only perceived competence independently predicted staying with the first game. That was an immediate choice in a platform game. Measure later returns to Plant Floor separately.

## Where the player might lose interest

**The opening hides a good question.** The [35 starting sites][sites] list the original pump line and its alternatives as separate plants. Comparing a change means returning to plant creation. Offer a short optional challenge alongside free building. Show the truck leaving two pumps behind, let the player inspect both unfinished pumps, then offer a replay with one change. Keep the original result visible and let the player choose between filling the truck and cutting queue time.

| [Pump trial][truck] | Delivered by minute 80 | Grinder wait across the batch by minute 120, piece-minutes |
|---|---:|---:|
| Original | 10/12 | 132 |
| Faster saw | 10/12 | 264 |
| Paced release | 10/12 | 0 |
| Faster grinder | 12/12 | 66 |

**The first suggested change can have no effect.** The [default selection][catalog] is one pump. The [scheduler][orders] normally orders one unit per selected product every 180 minutes. After delivery the [guide][guide] suggests changing the work-in-progress limit. With one job and an empty line, [release][release] is identical at limits of one and four. Offer a [compact drive that shares the grinder][recipes] and show its next pickup. Suggest a limit change when jobs actually compete.

**An early rescue result is hard to judge.** The [simulation][base] keeps the baseline's final totals. The [history panel][history] puts them beside the player's running totals. Compare both plants through the same shift using the same events. Show the difference in shipments and queue time alongside the policy in effect.

## Playtest without coaching

Give separate groups of new players the preview and the revised opening. Use the same order and deadline. Record where each player first needs help.

1. Ask what happened at minute 80. Record whether they can locate the two unfinished pumps and predict the effect of one change.
2. End the required task. Count how many start another attempt voluntarily. Afterward ask what improved and what stayed the same. Count accurate explanations separately from wins.
3. In a separate busy-plant trial, ask after shift one whether the policy helped. Record which numbers players compare and what they choose for shift two.
4. With consent, count players who reopen a plant within seven days without a reminder. Report counts and group sizes separately for immediate retries and later returns.

[sites]: https://github.com/jpconstantineau/go-plant-game/blob/7d931675eb47f7fcf893c1a72a0cb14a4c7798fe/dist/index.html#L23-L63
[truck]: https://github.com/jpconstantineau/go-plant-game/blob/7d931675eb47f7fcf893c1a72a0cb14a4c7798fe/plant/line_test.go#L205-L228
[catalog]: https://github.com/jpconstantineau/go-plant-game/blob/7d931675eb47f7fcf893c1a72a0cb14a4c7798fe/ui/catalog.js#L1-L11
[recipes]: https://github.com/jpconstantineau/go-plant-game/blob/7d931675eb47f7fcf893c1a72a0cb14a4c7798fe/plant/catalog.go#L24-L26
[orders]: https://github.com/jpconstantineau/go-plant-game/blob/7d931675eb47f7fcf893c1a72a0cb14a4c7798fe/plant/portfolio.go#L114-L202
[guide]: https://github.com/jpconstantineau/go-plant-game/blob/7d931675eb47f7fcf893c1a72a0cb14a4c7798fe/ui/guide.js#L101-L118
[release]: https://github.com/jpconstantineau/go-plant-game/blob/7d931675eb47f7fcf893c1a72a0cb14a4c7798fe/plant/supply.go#L78-L96
[base]: https://github.com/jpconstantineau/go-plant-game/blob/7d931675eb47f7fcf893c1a72a0cb14a4c7798fe/plant/challenge.go#L33-L82
[history]: https://github.com/jpconstantineau/go-plant-game/blob/7d931675eb47f7fcf893c1a72a0cb14a4c7798fe/ui/challenge.js#L39-L63
