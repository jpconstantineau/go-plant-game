# Why would I open this plant again?

A player should be able to leave with a plan of their own. In the revised pump plant that plan might be “I can ship two, but can I get both onto the first pickup without buying a second machine?”

[Play the revised design](../engagement.md) · [Player motivation and study design](player-motivation.md) · [Windows evidence](../../PLAYTESTS.md)

## What the video suggests

I reviewed the timestamped English auto-captions for chalkbound’s [Why City Builder Games Are So Addictive](https://www.youtube.com/watch?v=bDIZCEOTh_c), from the opening through the final captions at 1:27:04. Times below link to the argument in context. Automated captions can miss names and visual detail. The examples support design hypotheses. They do not establish how long people will play this particular game.

| Moment | Interpretation | Application to Plant Floor |
|---|---|---|
| [Opening](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=0s) and [gardening](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=271s) | A place can be valuable before the player has won anything. | Keep an efficient one-product factory viable. A player who prefers dependable service can stay small. |
| [Milestones](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=414s) and [Townscaper](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=633s) | A simple choice can give rise to surprising details without requiring control over every object. | Players set the order limit. Sales, purchasing, workers, vehicles and carriers produce the detailed result. Keep all products available. |
| [Footbridge](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=914s) and [pause](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=1058s) | Watching the consequence of a small change rewards close observation. A pause gives time to study it. | Find the relevant station or vehicle and stop at the actual event. Compare one staging slot with two. |
| [Experimentation](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=1273s) and [mental models](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=1552s) | Before they grow attached, people test what the model will allow. Hidden rules frustrate prediction. | Show demand, policy, prepayments and the next pickup before commitment. Keep a safe copy for experiments. |
| [Following a commuter](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=2054s) and [credibility](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=2124s) | A visible journey lets the player check a theory. An animation that contradicts the model breaks trust. | Derive order status from the actual job, lot claim and vehicle. Label a next station as a destination. Give an arrival time when the truck is offsite. |
| [A solved routine](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=2188s), [new pressure](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=2263s) and [nested feedback](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=2405s) | Success creates a reason to revisit a previously adequate solution. | Deliver one pump on time, earn demand for two, then decide whether the same dock, crew and cash can serve four. Keep the deadline unchanged. |
| [The Settlers](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=2682s) and [performance](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=2836s) | Relieving one constraint can expose the next. The game must stay observable at scale. | Track the move from machining to staging to transport. Keep [the 500-worker test](https://github.com/jpconstantineau/go-plant-game/issues/69) open against target hardware. |
| [Ending well](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=2910s), [pride](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=2981s) and [creative constraints](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=3542s) | Some players want a clean finish. Others enjoy caring for a place. | End scored rescues with an explicit comparison and preserve the score when continuing in a copy. Investigate named work areas and saved viewpoints separately. |
| [Watching people](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=3825s) and [attachment](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=4114s) | Attention to one inhabitant can make a complex system personal. | The follow-up in [#78](https://github.com/jpconstantineau/go-plant-game/issues/78) starts from actual walking, waiting and relief time. NPC briefings must remain factual when offline. |
| [Values and metrics](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=4256s), [model assumptions](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=4547s) and [Oakland](https://www.youtube.com/watch?v=bDIZCEOTh_c&t=7443s) | A player may care about something the score overlooks. A model encodes assumptions worth testing. | Show queue, shipments, punctuality and profit together. Preserve a player's right to favor reliable service, less congestion or a favorite product. Publish the pricing assumptions. |

## What changed the recommendation

The original pump trial already contains a strong lesson. Speeding up the saw doubles grinder waiting while leaving the same two pumps late. The sandbox lacked a similar question after its first delivery. A limit of one and a limit of four behave identically with a single job. Recommending that control too early teaches the player to ignore advice.

A second problem surfaced in the simulation. With the original standard pump terms, each shipment contributed $36 before payroll and utilities. Fourteen staff including the manager cost up to $258 an hour on duty. A new order every three hours could never fund that crew. Previews and a nicer progress display alone would still lead to a cash-starved plant. The shared setup fee is a balance experiment. A longer run with different product mixes must check whether it makes the next investment too easy.

A useful result came from the Windows run. With a one-slot staging area the second order arrived in two parts. The first arrival earned no increase in demand. Now the player can see why the second pickup matters. This is the manufacturing equivalent of following the commuter.

## What would change our minds?

If participants raise the limit because the guide implies it is required, give the steady option equal prominence. If they cannot identify the second unit at the dock, improve the on-floor evidence before adding complexity. If they solve the plant and voluntarily stop, ask what felt complete. An enjoyable ending and a later return are separate outcomes. [#76](https://github.com/jpconstantineau/go-plant-game/issues/76) records that distinction. No streak, mandatory daily task, real-time expiry or undisclosed tracking is part of this design.
