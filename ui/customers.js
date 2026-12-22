const money = (cents) => "$" + (cents / 100).toFixed(2);
const units = (n) => n + (n === 1 ? " unit" : " units");

// Focus an actual port or vehicle. A customer trip has no position in the hall.
export function stage(w, job) {
  const m = w.Market;
  if (!job) return ["Delivered"];
  if (job.Depart) return ["In transit · arrival min " + job.Arrival];
  const vehicle = [...(w.Site.Fleet || []), w.Site.Transfer].find(
    (v) => v?.Lot && m.Lots[v.Lot - 1]?.Claim === job.ID,
  );
  if (vehicle)
    return [
      vehicle.Kind +
        " · " +
        vehicle.Stage +
        (vehicle.Feed?.To
          ? " · " + vehicle.Feed.From + " → " + vehicle.Feed.To
          : ""),
      vehicle.At,
      vehicle.Kind,
    ];
  const port = (status, tool) => [
    status,
    w.Site.Layout.find((a) => (a.Unit || a.Kind) === tool && a.State === "Live")
      ?.Port,
    tool,
  ];
  if (job.Loaded) return port("Staged for pickup", "Shipping");
  if (job.StoredAt && !job.RetrievedAt)
    return port("Stored · " + job.GoodsBin, job.GoodsBin);
  if (job.Count < 0 && job.PartsBin)
    return port("Verifying · " + job.PartsBin, job.PartsBin);
  if (job.Ready)
    return port(
      "Awaiting transfer",
      job.Operations.at(-1).Station || job.Recipe.Steps.at(-1).Tool,
    );
  const run = job.Purchase;
  if (run?.Road && !run.Received)
    return port(
      (run.Truck || run.Supplier) +
        " · " +
        (w.Time < run.Start * 60 ? "Production queue" : run.Stage) +
        " · ETA " +
        run.ETA,
      "Receiving",
    );
  if (m.Lots.some((l) => l.Claim === job.ID && l.Place === "Inbound"))
    return port(
      job.Purchase
        ? job.Purchase.Supplier +
            " · " +
            (w.Time < job.Purchase.Start * 60
              ? "Queued"
              : w.Time < job.Purchase.Finish * 60
                ? "Making parts"
                : w.Time < job.Purchase.ETA * 60
                  ? "In transit"
                  : "At receiving") +
            " · ETA " +
            job.Purchase.ETA
        : "Awaiting inputs",
      "Receiving",
    );
  const i = job.Operations.findIndex((op) => !op.Output);
  if (i === -1) return ["Awaiting transfer"];
  const op = job.Operations[i],
    tool = op.Station || job.Recipe.Steps[i].Tool;
  return port(
    !job.Released
      ? "Awaiting release"
      : op.Hold
        ? tool + " · " + op.Hold
        : op.SetupLeft
          ? tool + " · Setup " + op.SetupLeft + " min"
          : op.Station && !op.End
            ? "Staging inputs · " + tool
            : op.Suspended
              ? w.Site.Layout.find((a) => (a.Unit || a.Kind) === tool)
                  ?.RepairLeft
                ? "Under repair"
                : "Utility hold"
              : (op.End ? "Working · " : "Next · ") + tool,
    tool,
  );
}

export function customers($, act, guard, scene) {
  const menu = $("#RepeatPolicy"),
    jump = $("#nextChange"),
    locate = $("#locateOrder");
  let position,
    advancing = false;
  menu.onchange = guard(() => act("RepeatPolicy", Number(menu.value)));
  jump.onclick = guard(async () => {
    if (advancing) return;
    advancing = true;
    jump.disabled = true;
    try {
      await act("NextChange", 0);
    } finally {
      advancing = false;
      jump.disabled = false;
    }
  });
  locate.onclick = () => {
    if (position) scene()?.locate(position.X * 2 + 1, position.Z * 2 + 1);
  };
  return (v) => {
    const w = v.World,
      p = w.Portfolio,
      m = w.Market,
      offers = v.Outlook;
    const box = $("#customers");
    box.hidden =
      w.Mode !== "Portfolio" ||
      (!w.Site.Approved && !w.Site.Layout?.some((a) => a.State === "Live"));
    if (box.hidden) return;
    menu.value = p.RepeatPolicy;
    jump.disabled = advancing || !!v.Speed || !!v.SaveError;
    jump.title =
      "Run until an order, dispatch, arrival, missed deadline or shift change. Pause and save there.";
    const orders = m?.Orders || [];
    let index = orders.findIndex((o) => o.Received < o.Qty);
    if (index < 0) index = orders.length - 1;
    const order = orders[index],
      t = Math.floor(w.Time / 60);
    $("#customerTitle").textContent = order
      ? "ORDER " + (index + 1) + " · " + order.Customer
      : "SALES DESK";
    const job = m?.Jobs.find(
      (j) => j.Order === index + 1 && (!j.Arrival || j.Arrival > t),
    );
    const [status, at, place] = stage(w, job);
    position = at;
    locate.hidden = !order || !at;
    locate.textContent = "Find " + (place || "station");
    $("#promise").textContent = order
      ? order.Received +
        "/" +
        order.Qty +
        " received · " +
        (order.Missed ? "Late" : job ? "due min " + order.Due : "On time") +
        "\n" +
        status +
        (order.SetupPaid ? " · $800 fee earned" : "")
      : "Waiting for a staffed line";
    if (order && order.Received < order.Qty) {
      const pickup = (m.Pickups || [])
        .filter((n) => n > t)
        .sort((a, b) => a - b)[0];
      if (job && !job.Depart && pickup)
        $("#promise").textContent += "\nNext pickup · min " + pickup;
    }
    const sum = (key) => offers?.reduce((s, o) => s + o[key], 0) || 0;
    const potential = sum("Earned");
    const next = Math.max(t, p.NextOrder);
    const review = next % 1440 >= 480 ? next + 1440 - (next % 1440) : next;
    $("#nextOffer").textContent = offers?.length
      ? "Next review from min " +
        review +
        "\n" +
        units(sum("Qty")) +
        " · " +
        money(sum("Prepay")) +
        " upfront\n" +
        (potential > sum("Qty")
          ? "Demand for " + units(potential) + " at current service."
          : "Enough cash for current demand.")
      : "Preview available after staffing.";
    $("#offerMix").textContent = (offers || [])
      .map(
        (o) =>
          o.Name + " · " + o.Qty + " of " + o.Earned + " · " + money(o.Prepay),
      )
      .join("\n");
  };
}
