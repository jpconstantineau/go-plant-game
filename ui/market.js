const options = {
  Trip: {
    TripPolicy: [
      "Shafts first",
      "Housings first",
      "Housings first · full rack",
      "Wrong grade · shafts first",
      "Wrong grade · housings first",
    ],
  },
  Order42: {
    Terms: ["Partial loads", "Late power restoration", "Whole loads only"],
  },
  Priority: {
    FIFO: ["Earliest deadline", "Receipt sequence"],
    Relief: { 0: "Continuous repair", 2: "Relief after 2 min" },
    CartDelay: { 0: "Normal route", 2: "2 min cart hold" },
  },
  Packs: {
    Pack: { 2: "Packs of 2", 12: "Packs of 12" },
    Delay: ["On schedule", "Slip by 8 min", "Two slips · 8 min each"],
    Reserve: { 0: "No reserve", 2: "Hold 2 extra" },
    Express: ["Standard freight", "Express freight"],
  },
  Growth: {
    Growth: { 0: "Ordinary sales", 60: "Allow 60 min late" },
    Exposure: { 200: "$200 exposure", 100: "$100 exposure" },
  },
  Cover: { Vendor: ["No alternate", "Premium supplier"] },
};
export function marketControls(w, act, guard) {
  const m = w.Market,
    box = document.querySelector("#decisions");
  if (box.dataset.id !== w.ID) {
    box.dataset.id = w.ID;
    box.replaceChildren();
    for (const [key, choices] of Object.entries(options[w.Mode] || {})) {
      const el = document.createElement("select");
      el.id = key;
      el.setAttribute("aria-label", key);
      for (const [value, title] of Object.entries(choices))
        el.add(new Option(title, value));
      el.onchange = guard(() => act(key, Number(el.value)));
      box.append(el);
    }
  }
  for (const el of box.children) {
    const k = el.id;
    const v =
      {
        Growth: m.Project.Allow,
        Exposure: m.Project.Cap / 100,
        CartDelay: m.Trial.Delay,
        Delay: m.Buyer.Delays || Number(m.Buyer.Delay),
      }[k] ??
      m.Trial[k] ??
      m.Buyer[k] ??
      m.Project[k];
    el.value = Number(v);
    el.disabled =
      w.Time > 0 &&
      ["Priority", "Growth", "Cover", "Trip", "Order42"].includes(w.Mode);
  }
  for (const k of ["WIP", "Stock", "Kit"])
    document.getElementById(k).hidden = [
      "Priority",
      "Cover",
      "Rescue",
      "Trip",
      "Order42",
    ].includes(w.Mode);
}
const money = (n) => "$" + (n / 100).toFixed(2);
export function marketReport(panel, w) {
  panel.hidden = false;
  const m = w.Market;
  const key = [w.ID, w.Revision, m.Next].join("-");
  if (panel.dataset.market === key) return;
  panel.dataset.market = key;
  const scroll = panel.scrollTop;
  panel.replaceChildren();
  function add(tag, text) {
    const el = document.createElement(tag);
    el.textContent = text;
    panel.append(el);
  }
  add("small", w.Mode + " · " + m.Setups + " setups");
  add(
    "h2",
    m.Orders.filter((o) => o.Received === o.Qty && !o.Missed).length +
      " / " +
      m.Orders.length +
      " on time",
  );
  add(
    "div",
    w.Mode === "Portfolio" || w.Mode === "Workshop"
      ? "Setup fees earned · " +
          money(80000 * m.Orders.filter((o) => o.SetupPaid).length) +
          " " +
          m.Backlog
      : "Repeat demand " + m.Repeat + "% · " + m.Backlog,
  );
  const p = m.Project,
    f = m.Finance,
    b = m.Buyer;
  if (w.Mode === "Trip") {
    add("h3", "Assembled · " + m.Jobs.filter((j) => j.Ready).length + " / 3");
    add("div", m.Trial.Trips + " trips · " + (m.Trial.Log || []).join(" · "));
  }
  if (w.Mode === "Order42") {
    const x = m.Trial;
    add("h3", "Test · " + x.Remaining + " min left");
    add("div", "Mira · " + w.People[5].Duty + " · Leon · " + w.People[2].Duty);
    add(
      "div",
      "Labor wait " + x.LaborWait + " min · power wait " + x.PowerWait + " min",
    );
    add(
      "div",
      "P → P1 + P2 · two units each · " +
        m.Jobs.filter((j) => j.Depart).length +
        " dispatched",
    );
  }
  if (w.Mode === "Priority") {
    add(
      "h3",
      "Repair " + m.Trial.Repair + " min · " + m.Trial.Spare + " spare",
    );
    add("div", (m.Trial.Log || []).join("\n"));
  }
  if (w.Mode === "Rescue") {
    add("h3", "Protected cycle · $948");
    add(
      "div",
      f.Draws +
        " draws · " +
        money(f.Principal) +
        " principal · " +
        money(f.Fees) +
        " fee due · " +
        money(f.Charged) +
        " charged",
    );
  }
  if (p.Reason) {
    add(
      "h3",
      p.Suspended
        ? "Suspended"
        : p.Protected
          ? "Protected build"
          : "Sales review",
    );
    add(
      "div",
      p.Reason +
        " · " +
        money(p.Exposure) +
        " exposed · " +
        p.External +
        " external · policy " +
        p.Revision,
    );
  }
  if (w.Mode === "Packs") {
    add("h3", "Seal receipts · ETA " + b.ETA);
    add(
      "div",
      b.Stock +
        " available · " +
        b.Held +
        " held · " +
        b.Open +
        " incoming · " +
        money(b.Freight) +
        " freight · peak " +
        money(b.Peak * 1000),
    );
    add(
      "div",
      "Bought " +
        (b.Orders || []).join(" / ") +
        "\nUsed " +
        (b.Consumption || []).join(" / ") +
        "\nVariance ratio · " +
        (b.Ratio || "constant demand"),
    );
  }
  for (const n of m.Claims || [])
    add(
      "div",
      "Seal #" +
        n.ID +
        " · due " +
        n.Due +
        " · " +
        n.Stock +
        " allocated · " +
        n.Future +
        " incoming · " +
        n.Short +
        " short · " +
        n.Locked +
        " locked",
    );
  for (const o of w.Mode === "Workshop" ? [...m.Orders].reverse() : m.Orders) {
    add(
      "h3",
      (o.Buyer ? o.Buyer + " · " : "") +
        o.Customer +
        (o.Missed ? " · late" : "") +
        " · " +
        o.Received +
        "/" +
        o.Qty,
    );
    add(
      "div",
      "Due " +
        o.Due +
        " · requested " +
        o.Requested +
        " · quoted " +
        (o.Quoted < 0 ? "unavailable" : o.Quoted) +
        " · current " +
        (o.Current < 0 ? "blocked" : o.Current) +
        " " +
        o.Refusal,
    );
  }
  add("h3", "Cash activity");
  for (const e of m.Ledger.slice(-5))
    add("div", e.At / 60 + " · " + e.Reason + " " + money(e.Cents));
  add(
    "h3",
    m.Jobs.filter((j) => j.Released && !j.Ready).length +
      " WIP · " +
      m.Jobs.filter((j) => !j.Released).length +
      " unreleased",
  );
  for (const j of m.Jobs) {
    add("strong", j.Recipe.Name + " · r" + j.Recipe.Revision);
    const alt = m.Orders[j.Order - 1]?.AlternativeFor;
    if (alt)
      add("div", "Buyer chose this for the next order after a late " + alt);
    if (j.Purchase) {
      const q = j.Purchase;
      add(
        "div",
        (q.Truck || q.Supplier) +
          (q.Stage ? " · " + q.Stage : "") +
          (q.Depart ? " · dep " + q.Depart + " · gate " + q.Gate : "") +
          (q.Received
            ? " · received " + q.Received + " · return " + q.Return
            : "") +
          " · " +
          (q.Start - q.Placed) +
          " min queued · promised " +
          q.Promise +
          " · ETA " +
          q.ETA +
          " · expected " +
          q.Expected,
      );
    }
    for (const [i, o] of j.Operations.entries()) {
      add(
        "div",
        (o.Station || j.Recipe.Steps[i].Tool) +
          " · " +
          (o.Output
            ? "#" + o.Output + " from " + (o.Inputs || []).join(", ")
            : o.Hold ||
              (o.SetupLeft
                ? "Setup · " + o.SetupLeft + " min"
                : o.End
                  ? "until " + o.End
                  : o.Station
                    ? "Staging inputs"
                    : "waiting")) +
          (o.Setup ? " · changeover " + o.Setup + " min" : "") +
          (o.Rework ? " · inspect and correct " + o.Rework + " min" : "") +
          (o.Operator ? " · " + w.People[o.Operator - 1].Name : ""),
      );
      for (const trip of o.Moves || [])
        add(
          "small",
          trip.Vehicle +
            " · " +
            (trip.Driver ? w.People[trip.Driver - 1].Name : "Powered") +
            " · " +
            trip.From +
            " → " +
            trip.To +
            " · " +
            (trip.Delivered - trip.Booked) +
            " s · lots " +
            trip.Lots.join(", "),
        );
    }
  }
  panel.scrollTop = scroll;
}
