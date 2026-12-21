const money = (n) =>
  (n / 100).toLocaleString("en-US", { style: "currency", currency: "USD" });
let tab = "Flow",
  key = "",
  selected = 0;
export function report(panel, w) {
  const l = w.Line;
  panel.hidden = !l;
  if (!l) return;
  if (panel.dataset.id !== w.ID) {
    panel.dataset.id = w.ID;
    key = "";
    tab = "Flow";
    selected = 0;
  }
  const revision = [
    w.ID,
    w.Site ? w.Time : Math.floor(w.Time / 60),
    w.Revision,
    tab,
    selected,
  ].join("-");
  if (key === revision) return;
  key = revision;
  const offset = panel.scrollTop;
  panel.replaceChildren();
  function add(tag, text) {
    const el = document.createElement(tag);
    el.textContent = text;
    panel.append(el);
    return el;
  }
  add("small", l.Product + " · " + l.Customer);
  add("h2", l.Delivered + " / " + l.Requested + " delivered");
  add(
    "div",
    l.Accepted
      ? "Due " +
          l.Due +
          " min · " +
          (l.Late
            ? l.Shortfall + " late"
            : l.Delivered === l.Accepted
              ? "On time"
              : "Forecast " + l.Forecast + " min")
      : "Sales review on resume",
  );
  for (const name of ["Flow", "Lots", "Orders", "Cash"]) {
    const b = add("button", name);
    b.classList.toggle("active", name === tab);
    b.onclick = () => {
      tab = name;
      panel.scrollTop = 0;
      report(panel, w);
    };
  }
  const lots = l.Lots || [];
  if (tab === "Flow") {
    add(
      "h3",
      "WIP · " +
        (l.Released - l.Shipped - l.Ready) +
        "    /    Ready · " +
        l.Ready +
        "    /    Held · " +
        l.Held,
    );
    for (const c of l.Cells) {
      add("strong", c.Name + "  ");
      add(
        "span",
        c.Reason ||
          (c.Active
            ? "#" +
              c.Active +
              (w.Site ? " · " + c.End + "s left" : " until " + c.End)
            : "Idle"),
      );
      add(
        "div",
        c.Busy +
          " running · " +
          c.Starved +
          " idle · " +
          c.Blocked +
          " blocked" +
          (w.Site ? " (s)" : " (min)"),
      );
    }
    add("h3", "Grinding queue");
    add(
      "div",
      lots.filter((x) => x.Item === "Cut shaft" && x.Place === "Queue").length +
        " waiting · " +
        l.GrindingWait +
        (w.Site ? " piece-seconds waited" : " piece-minutes waited"),
    );
    add("h3", "Ready times · min");
    add("div", l.ReadyTimes?.join(" · ") || "Awaiting first piece");
    if (l.Shortage) add("span", l.Shortage);
  } else if (tab === "Orders") {
    add("h3", "Sales policy " + l.Policy);
    add(
      "div",
      l.Declined ||
        (l.AcceptedAt === -1 ? "Inherited promise" : "Standard terms"),
    );
    add(
      "div",
      l.Accepted +
        " units at " +
        money(l.Price) +
        " · " +
        (l.Whole ? "Full load" : "Partial loads allowed"),
    );
    add("div", "First feasible final pickup · " + l.Forecast + " min");
    add("h3", l.Supplier + " · ETA " + l.ETA);
    add(
      "div",
      l.OnOrder +
        " on order · " +
        l.Receiving +
        " receiving · " +
        lots
          .filter((x) => x.Place === "Stores")
          .reduce((n, x) => n + x.Qty, 0) +
        " stored",
    );
    add("span", l.Shortage);
    add("h3", "Carrier · " + l.Pickups.join(" / ") + " min");
    for (const s of l.Shipments || [])
      add(
        "div",
        s.IDs.length +
          " departed " +
          s.Depart +
          " · " +
          (s.Received ? "delivered " : "expected ") +
          s.Arrive,
      );
  } else if (tab === "Cash") {
    let sum = 0;
    const payments = w.Site?.Ledger || l.Ledger;
    if (w.Site) {
      const totals = new Map();
      for (const e of payments)
        totals.set(e.Reason, (totals.get(e.Reason) || 0) + e.Cents);
      for (const [reason, value] of totals) {
        add("h3", reason);
        add("div", money(value));
      }
      add("h3", "Closing balance");
      add("div", money(w.Cash));
      return;
    }
    for (const e of payments) {
      sum += e.Cents;
      add("h3", Math.floor(e.At / 60) + " min · " + e.Reason);
      add("div", money(e.Cents) + "  →  " + money(sum));
    }
  } else {
    if (!lots.length) add("div", "Awaiting first receipt");
    else {
      selected = selected || lots.at(-1).ID;
      const menu = add("select", "");
      for (const x of lots)
        menu.add(new Option("#" + x.ID + " · " + x.Item + " × " + x.Qty, x.ID));
      menu.value = selected;
      menu.onchange = () => {
        selected = Number(menu.value);
        report(panel, w);
      };
      const lot = lots[selected - 1];
      add("h3", lot.Place + " · " + money(lot.Cost));
      const ancestors = new Set();
      function trace(x) {
        for (const id of x.Sources || []) {
          if (!ancestors.has(id)) {
            ancestors.add(id);
            trace(lots[id - 1]);
          }
        }
      }
      trace(lot);
      add("div", "Sources · " + (lot.Sources?.join(", ") || l.Supplier));
      const children = new Set([selected]);
      for (const x of lots)
        if (x.Sources?.some((id) => children.has(id))) children.add(x.ID);
      add(
        "div",
        "Affected outputs · " +
          (lots
            .filter((x) => children.has(x.ID) && x.Item === "Tested pump")
            .map((x) => "#" + x.ID)
            .join(", ") || "None"),
      );
      add("h3", "Input history");
      for (const id of ancestors) {
        const x = lots[id - 1];
        add("div", "#" + id + " " + x.Item + " × " + x.Qty + " · " + x.Place);
      }
    }
  }
  panel.scrollTop = offset;
}
