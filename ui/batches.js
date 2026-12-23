// Physical counts, shared by the floor and the live inspection list.
// A reserved pickup stays visible at its source until loading finishes.
export function capacity(a, w) {
  return (
    {
      "Parts rack": 12,
      "Goods rack": 8,
      "WIP rack": 2,
      Raw: w.Site.Greenfield ? 6 : w.Site.Extended ? 96 : 48,
      Finished: w.Site.Greenfield ? 2 : 0,
    }[a.Kind] || 0
  );
}
export function batches(w) {
  const m = w.Market,
    s = w.Site;
  const bins = new Map(),
    rows = [];
  if (!m || w.Mode !== "Workshop") return { bins, rows };
  const bin = (key) => {
    if (!bins.has(key))
      bins.set(key, { input: 0, output: 0, active: 0, stock: 0 });
    return bins.get(key);
  };
  const row = (step, key, text) => rows.push({ step, key, text });
  for (const j of m.Jobs) {
    if (j.Cancelled || j.Depart) continue;
    const desc = "#" + j.ID + " · " + j.Recipe.Name + " × " + (j.Batch || 1);
    for (const op of j.Operations) {
      if (!op.Station) continue;
      const b = bin(op.Station);
      if (op.Output) {
        const lot = m.Lots[op.Output - 1];
        if (op.Putaway?.Delivered && !op.Lifted) {
          bin(op.Putaway.To).stock += lot.Qty;
        } else if (
          !op.Putaway?.Delivered &&
          (lot.Place.startsWith("Output · ") ||
            (lot.Place === "Reserved" && !j.StoredAt))
        ) {
          b.output += lot.Qty;
          row("out", op.Station, "Outbox · " + op.Station + "\n" + desc);
        }
      } else if (op.Start) {
        b.active = j.Batch || 1;
        row(
          "run",
          op.Station,
          (op.Hold ||
            (op.SetupLeft ? "Setup" : op.Rework ? "Rework" : "Processing")) +
            " · " +
            op.Station +
            "\n" +
            desc,
        );
      } else {
        for (const id of op.Inputs || []) {
          const l = m.Lots[id - 1];
          if (l.Place === "Input · " + op.Station) b.input += l.Qty;
        }
        const total = op.Inputs.length * (j.Batch || 1);
        row(
          "in",
          op.Station,
          "Inbox · " +
            op.Station +
            " · " +
            b.input +
            "/" +
            total +
            " parts\n" +
            desc,
        );
      }
    }
    if (j.StoredAt && !j.RetrievedAt) bin(j.GoodsBin).stock += j.Slots;
  }
  const receiving = new Set();
  for (const v of [...(s.Fleet || []), s.Transfer]) {
    if (!v?.Lot) continue;
    const lot = m.Lots[v.Lot - 1],
      j = m.Jobs[lot.Claim - 1];
    if (
      v.Destination === "Store" ||
      v.Destination === "Inspection" ||
      v.Destination === "Quarantine"
    )
      receiving.add(lot.Claim);
    if (!["Travel", "Unload"].includes(v.Stage)) continue;
    const dest =
      v.Feed?.To ||
      (v.Destination === "Store"
        ? j.PartsBin || "Raw"
        : v.Destination === "Warehoused"
          ? j.GoodsBin
          : "Shipping");
    row(
      "move",
      dest,
      v.Kind + " → " + dest + "\n#" + j.ID + " · " + lot.Item + " × " + lot.Qty,
    );
  }
  for (const l of m.Lots || []) {
    if (l.Sources?.length || !l.Claim || receiving.has(l.Claim)) continue;
    if (["Store", "Reserved", "Unverified"].includes(l.Place))
      bin(m.Jobs[l.Claim - 1].PartsBin || "Raw").stock += l.Qty;
  }
  for (const a of s.Layout) {
    const cap = capacity(a, w);
    if (!cap) continue;
    const key = a.Unit || a.Kind,
      b = bin(key);
    b.stock = Math.max(0, b.stock - (a.SpillQty || 0));
    const state = a.SpillQty
      ? "Spill +" + a.SpillQty
      : b.stock >= cap
        ? "Full"
        : b.stock <= cap / 4
          ? "Low"
          : "Stock";
    if (a.State === "Live" || a.Cost)
      row(
        a.SpillQty ? "spill" : "stock",
        key,
        key +
          " · " +
          (a.State === "Live"
            ? state +
              " · " +
              b.stock +
              "/" +
              cap +
              (a.Kind === "Parts rack"
                ? " parts"
                : a.Kind === "Goods rack"
                  ? " slots"
                  : "")
            : "Installing"),
      );
  }
  return { bins, rows };
}

export function monitor($, scene, act, guard) {
  let latest,
    flowKey = "",
    boardKey = "";
  const board = $("#lineBoard");
  $("#closeBoard").onclick = () => (board.hidden = true);
  $("#allLines").onclick = () => {
    board.hidden = false;
    renderBoard();
  };
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") board.hidden = true;
  });
  function renderBoard() {
    if (board.hidden) return;
    const list = latest.Campus.flatMap((h) =>
      (h.Lines || []).map((l) => ({ ...l, h: h.Number })),
    );
    const key = JSON.stringify(list);
    if (key === boardKey) return;
    boardKey = key;
    const working = list.filter((l) => !l.Setup);
    $("#boardTitle").textContent =
      working.length +
      " running · " +
      new Set(working.map((l) => l.Product)).size +
      " products · " +
      (list.length - working.length) +
      " in setup";
    const cards = $("#lineCards");
    cards.replaceChildren(
      ...list
        .sort(
          (a, b) => Number(!!a.Setup) - Number(!!b.Setup) || b.Units - a.Units,
        )
        .map((l) => {
          const b = document.createElement("button"),
            img = new Image(),
            info = document.createElement("span"),
            title = document.createElement("strong");
          b.className = l.Setup ? "setup" : "running";
          img.src = scene()?.thumbnail(l.Tool) || "";
          title.textContent = "H" + (l.h + 1) + " · " + l.Station;
          info.append(
            title,
            l.Product + " × " + l.Units + (l.Setup ? "\nSetup" : ""),
          );
          b.append(img, info);
          b.onclick = guard(async () => {
            await act("ViewHall", l.h);
            board.hidden = true;
            scene()?.locate(l.X * 2 + 1, l.Z * 2 + 1);
          });
          return b;
        }),
    );
    if (!list.length) cards.textContent = "No machines cycling yet.";
  }
  return (v, active) => {
    latest = v;
    $("#allLines").hidden = !active || !(v.Campus?.length > 1);
    if (!v.Campus?.length) board.hidden = true;
    if (!active) {
      board.hidden = true;
      return;
    }
    renderBoard();
    const w = v.World,
      { rows } = batches(w);
    const key = JSON.stringify([w.ID, w.Focus, rows]);
    if (flowKey === key) return;
    flowKey = key;
    const el = $("#batchFlow");
    el.replaceChildren(
      ...rows.map((r) => {
        const b = document.createElement("button");
        b.textContent = r.text;
        b.dataset.step = r.step;
        const a = w.Site.Layout.find((a) => (a.Unit || a.Kind) === r.key);
        if (a)
          b.onclick = () =>
            scene()?.locate(a.X * 2 + a.Width, a.Z * 2 + a.Depth);
        return b;
      }),
    );
    if (!rows.length) el.textContent = "Waiting for incoming materials";
  };
}
