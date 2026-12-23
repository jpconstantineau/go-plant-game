import { batches, capacity } from "./batches.js";
const el = (id) => document.getElementById(id);
const money = (n) =>
  (n / 100).toLocaleString("en-US", {
    style: "currency",
    currency: "USD",
    maximumFractionDigits: 2,
  });
let key = "",
  hall = "",
  last;
export function inspectAsset(name) {
  key = name;
  if (last) readout(last);
  if (!el("assetCard").hidden) el("assetCard").closest("aside").scrollTop = 0;
}
el("closeAsset").onclick = () => inspectAsset("");
export function readout(w) {
  last = w;
  const here = w.ID + "/" + (w.Focus || 0);
  if (here !== hall) {
    hall = here;
    key = "";
  }
  if (w.Mode !== "Workshop") return;
  const s = w.Site,
    f = w.Factory,
    m = w.Market;
  const fleet = s.Fleet || [];
  const walkers = w.People.filter((p) => p.Duty === "Waiting for aisle");
  const queues = fleet.filter(
    (v) => v.Lot && v.Reason && v.Reason !== "Crossing",
  );
  const spills = s.Layout.filter((a) => a.SpillQty);
  const wait = fleet.reduce((n, v) => n + v.Wait, 0);
  const jam = spills.length || walkers.length || queues.length;
  el("dispatch").classList.toggle("congested", !!jam);
  el("trafficTitle").textContent = spills.length
    ? "Aisle spill · " + spills.map((a) => a.Unit || a.Kind).join(", ")
    : jam
      ? "Traffic queue · " + (walkers.length + queues.length) + " waiting"
      : "Traffic clear";
  el("trafficDetail").textContent = queues
    .map((v) => v.Kind + " · " + v.Reason)
    .concat(walkers.length ? [walkers.length + " waiting to walk"] : [], [
      wait + " s vehicle waits · " + (f?.NarrowWait || 0) + " s narrowing",
    ])
    .join("\n");
  el("targets").hidden = !f;
  if (f) {
    const shipped = m.Jobs.filter((j) => j.Depart);
    const units = shipped.reduce((n, j) => n + (j.Batch || 1), 0);
    const lead = shipped.reduce(
      (n, j) =>
        n + (j.Depart - m.Orders[j.Order - 1].AcceptedAt) * (j.Batch || 1),
      0,
    );
    const margin = s.Ledger.reduce(
      (n, e) =>
        /^(Founding grant|Emergency credit|Principal repayment|Operating transfer|Fund Hall|Remit surplus|Support Hall|Expansion grant|Install |East hall|Salvage |Surplus|Support from|Hall )/.test(
          e.Reason,
        )
          ? n
          : n + e.Cents,
      0,
    );
    // Recognize purchased materials with departed units, not on the purchase date.
    const prepaid = m.Jobs.reduce(
      (n, j) => n + (j.Paid ? j.Recipe.Cost * (j.Batch || 1) : 0),
      0,
    );
    const costs = shipped.reduce(
      (n, j) => n + j.Recipe.Cost * (j.Batch || 1),
      0,
    );
    const sales = shipped.reduce(
      (n, j) => n + j.Recipe.Price * (j.Batch || 1),
      0,
    );
    const profit = margin + prepaid - costs;
    const pull = s.Layout.some(
      (a) => a.Kind === "Kanban board" && a.State === "Live",
    );
    el("targetInfo").textContent = [
      pull
        ? "Pull · four units · earliest due"
        : "Push · eight units · favor setup reuse",
      f.Decision || "Sales wants speed. Production favors long runs.",
      (f.Conflicts || 0) + " priority changes · " + f.Expedites + " expedites",
      units
        ? Math.round(lead / units) + " min order to ship · " + units + " units"
        : "No departures yet",
      money(profit) + " operating profit · est.",
      units
        ? money((sales - profit) / units) + " cost / shipped unit"
        : money(margin) + " operating cash",
    ].join("\n");
  }
  const a = key && s.Layout.find((a) => (a.Unit || a.Kind) === key);
  el("assetCard").hidden = !a || ["Aisle", "Services"].includes(key);
  if (el("assetCard").hidden) return;
  const bin = batches(w).bins.get(key) || {};
  const cap = capacity(a, w);
  let current = "",
    queued = 0;
  for (const j of m.Jobs) {
    for (const op of j.Operations) {
      if (op.Station !== key || op.Output) continue;
      if (!op.Start) queued += j.Batch || 1;
      else
        current =
          (op.Hold || (op.SetupLeft ? "Setup" : "Running")) +
          " · #" +
          j.ID +
          " " +
          j.Recipe.Name;
    }
  }
  const operator = w.People.find((p) => p.Role === key);
  const state =
    a.State !== "Live"
      ? a.State
      : a.RepairLeft
        ? "Repair · " + a.RepairLeft + " min left"
        : a.OutputLot
          ? "Blocked · lot " + a.OutputLot
          : current || (queued ? "Awaiting inputs" : "Idle");
  const time = a.Monitored || 0,
    run = a.RunMinutes || 0;
  const v = fleet.find((v) => v.Kind === key);
  el("assetName").textContent =
    (a.ManualBench ? "Hand " : "") + key + " · " + a.X + ", " + a.Z;
  el("assetStats").textContent = (
    cap
      ? [
          a.State,
          (bin.stock || 0) + "/" + cap + " occupied",
          a.SpillQty ? "Aisle overflow · " + a.SpillQty : "No overflow",
        ]
      : v
        ? [
            v.Stage || "Parked",
            v.Trips + " trips · " + v.Wait + " s waiting",
            v.Reason || "Lane " + (1 + (v.Lane || 0)),
          ]
        : [
            state,
            operator?.Name ||
              (["Test", "Assembly"].includes(a.Kind) && a.Cost && !a.ManualBench
                ? "Automatic"
                : "No assigned operator"),
            (bin.input || 0) +
              " in · " +
              (bin.output || 0) +
              " out · " +
              queued +
              " queued",
            (a.Completed || 0) +
              " units · " +
              (time
                ? ((100 * run) / time).toFixed(1) + "% running"
                : "measuring"),
            run +
              " run · " +
              (a.ChangeMinutes || 0) +
              " setup · " +
              (a.HoldMinutes || 0) +
              " held (min)",
            (a.BlockedSeconds || 0) +
              " s blocked · " +
              a.DownMinutes +
              " min down",
            a.Failures + " faults · " + (a.Services || 0) + " services",
            "Wear " + a.Wear + " / " + (a.ServiceAt || "—"),
          ]
  ).join("\n");
}
