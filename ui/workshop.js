import { inspectAsset } from "./readout.js";
import { monitor } from "./batches.js";
import { stage } from "./customers.js";
const money = (cents) => "$" + (cents / 100).toLocaleString("en-US");
const unit = (a) => a.Unit || a.Kind;
const automatic = (tool) => ["Assembly", "Test"].includes(tool);
const use = {
  Assembly:
    "Automatic assembly · halves bench time. Releases the hand assembler for other work.",
  Test: "Automatic test rig · halves bench time. Releases the tester for other work.",
  Saw: "Cuts blanks and rails.",
  Grinder: "Finishes cut or turned shafts.",
  Lathe: "Turns metal blanks.",
  "Gear cutter": "Shapes gear blanks.",
  Shear: "Cuts sheets and frames.",
  Bender: "Forms sheet and frame parts.",
  Coater: "Paints formed parts.",
  "Panel saw": "Cuts furniture panels.",
  "Edge bander": "Seals panel edges.",
  Drill: "Bores finished panels.",
  Press: "Forms enclosures and fan guards.",
  "Electrical test": "Checks wiring.",
  Packer: "Protects finished goods for transit.",
  Balancer: "Balances rotors.",
  Mill: "Machines mounting parts.",
  Wiring: "Fits control harnesses.",
  Calibration: "Calibrates assembled equipment.",
  Roller: "Forms wheel rims.",
  Truing: "Aligns spoked wheels.",
  "Rail punch": "Punches rails.",
  "Dispatch rack": "Six more spaces for loads waiting on trucks.",
  "Transfer belt":
    "One powered overhead shuttle between machine ports. Uses 5 kW and frees drivers for dock work.",
  "Maintenance bay": "Faster repairs. Running the bay uses 20 kW.",
};
import { toolbox } from "./toolbox.js";
export function workshopUI($, act, guard, scene, call) {
  const tools = $("#shopTool"),
    buy = $("#buyMachine"),
    pick = $("#placeMachine");
  let industrial = false,
    requests = [],
    offers = [],
    lastReport = "",
    last,
    point,
    layout;
  const watch = monitor($, scene, act, guard);
  const box = toolbox($, scene, call, act, guard);
  const mark = (active) => (active ? box.arm(tools.value) : box.cancel());
  tools.onchange = (event) => {
    if (event) mark(false);
    $("#shopDescription").textContent =
      use[tools.value] || "Specialist work cell.";
    showFit();
  };
  function showFit() {
    const offer = offers.find((o) => o.Tool === tools.value);
    $("#capacity").textContent =
      offer && requests.some((q) => q.Tools.includes(offer.Tool))
        ? offer.Running +
          " running · " +
          offer.Waiting +
          " ready in queue" +
          (offer.Feeding ? " · " + offer.Feeding + " awaiting delivery" : "") +
          (offer.Changing ? " · " + offer.Changing + " in setup" : "")
        : "";
    const fit = requests.filter((r) => r.Tools.includes(tools.value));
    const groups = new Map();
    for (const r of fit) {
      if (!groups.has(r.Family)) groups.set(r.Family, []);
      const missing = (r.Missing || []).filter((t) => t !== tools.value);
      groups
        .get(r.Family)
        .push(
          r.Product +
            (r.Developing ? " (engineering)" : "") +
            (industrial && missing.length ? " → " + missing.join(" + ") : ""),
        );
    }
    const rows = [...groups].map(
      ([name, products]) => name + " · " + products.join(", "),
    );
    const box = $("#shopFit");
    const text = rows.join("\n");
    if (box.textContent !== text) box.textContent = text;
    box.hidden = !rows.length;
  }
  function showSales(w) {
    const summary = (q) =>
      q.Order
        ? "Booked #" + q.Order
        : q.Missing?.length
          ? "Needs " + q.Missing.join(" + ")
          : q.Developing
            ? "Awaiting engineering"
            : "Ready for sales review";
    const ranked = [...requests].sort(
      (a, b) => (a.Missing?.length || 0) - (b.Missing?.length || 0),
    );
    const next = ranked.find((q) => !q.Order && q.Missing?.length);
    const sales = w.People.find((person) => person.Role === "Sales");
    $("#salesDesk").textContent = (sales ? sales.Name + " · " : "") + "Sales";
    $("#salesSignal").textContent = next
      ? next.Buyer +
        " wants " +
        next.Quantity +
        " × " +
        next.Product +
        ". " +
        summary(next) +
        "."
      : "All requested products have a route.";
    const sig = JSON.stringify(requests);
    if (sig !== lastReport) {
      lastReport = sig;
      $("#inquiries").replaceChildren(
        ...ranked.map((q) => {
          const row = document.createElement("p"),
            label = document.createElement("strong");
          label.textContent = q.Buyer + " · " + q.Quantity + " × " + q.Product;
          const parts = q.Materials.map((part) =>
            part.replace(q.Code + " ", ""),
          ).join(", ");
          row.append(
            label,
            document.createElement("br"),
            summary(q),
            document.createElement("br"),
            "Parts · " + parts + " · Buyer confidence " + q.Trust + "%",
          );
          return row;
        }),
      );
    }
  }
  buy.onclick = guard(async () => {
    mark(false);
    await act("Build", 0, { Tool: tools.value });
  });
  pick.onclick = () => mark(!box.active());
  $("#extendShop").onclick = guard(() =>
    act("Build", 0, { Tool: "East hall" }),
  );
  $("#shopLocate").onclick = () => {
    if (point) scene()?.locate(2 * point.X + 1, 2 * point.Z + 1);
  };
  const place = box.place;
  for (const [id, step] of [
    ["#prevHall", -1],
    ["#nextHall", 1],
  ]) {
    $(id).onclick = guard(() =>
      act("ViewHall", Number($("#hallPicker").value) + step),
    );
  }
  $("#hallPicker").onchange = guard(() =>
    act("ViewHall", Number($("#hallPicker").value)),
  );
  $("#leaseHall").onclick = guard(() => act("Lease", 0));
  $("#copyHall").onclick = guard(() => act("Replicate", 0));
  function campus(v) {
    const w = v.World,
      f = w.Factory,
      h = v.Campus;
    $("#campus").hidden = !f;
    if (!f) return;
    const sum = (k) => h.reduce((n, row) => n + row[k], 0);
    $("#hallTitle").textContent =
      "Hall " + ((w.Focus || 0) + 1) + " of " + h.length;
    $("#campusTotals").textContent =
      sum("OnDuty").toLocaleString("en-US") +
      " on duty · " +
      sum("Running") +
      " active incl. setup · " +
      sum("Shipped") +
      " shipped · " +
      sum("Late") +
      " late";
    const pick = $("#hallPicker");
    if (pick.options.length !== h.length)
      pick.replaceChildren(...h.map((a) => new Option("", a.Number)));
    for (const a of h) {
      const label =
        "H" +
        (a.Number + 1) +
        " · " +
        (a.Processing?.length ? a.Processing : a.Products || []).join(" / ") +
        " · " +
        a.Running +
        " active · " +
        a.Shipped +
        " shipped";
      if (pick.options[a.Number].text !== label)
        pick.options[a.Number].text = label;
    }
    pick.value = String(w.Focus || 0);
    $("#prevHall").disabled = pick.selectedIndex <= 0;
    $("#nextHall").disabled = pick.selectedIndex >= h.length - 1;
    $("#departmentStatus").textContent = [
      f.Design
        ? "Designing " + f.Design + " · " + f.Engineering + "/120 min"
        : "Designs released · " + (f.Developed?.length || 0),
      "Office review · " + f.Office + "/9 min",
      f.Promoted ? "Expedite job " + f.Promoted : "Due dates under review",
      f.Inspected +
        " kits checked · " +
        f.Rejected +
        " returned · " +
        f.Recounts +
        " recounts",
      f.Manifests + " packed · " + f.Detours + " bypass trips",
      f.Handoffs +
        " handoffs · " +
        f.Absences +
        " absences · " +
        f.Turnover +
        " replacements",
      "Hall 1 budget · " + money(h[0].Cash),
    ].join("\n");
  }
  function paint(v, showLine) {
    campus(v);
    const w = v.World,
      p = w.Portfolio,
      m = w.Market,
      s = w.Site,
      active = w.Mode === "Workshop";
    watch(v, active && !showLine);
    $("#shop").hidden = !active || showLine;
    $("#life").hidden = !active;
    $("#rule").hidden = active;
    if (!active) {
      if (last) box.cancel();
      last = null;
      return;
    }
    for (const selector of [
      "#staff",
      "#build",
      "#marketPolicy",
      "#jump",
      "#tools",
    ])
      $(selector).hidden = true;
    const context = w.Factory ? w.ID + "/" + (w.Focus || 0) : w.ID;
    if (last !== context) {
      last = context;
      $("#siteKit").open = !!s.Greenfield;
      for (const b of $("#facilityTools").children)
        b.hidden = [
          "Truck dock",
          "Receiving",
          "Shipping",
          "Raw",
          "Finished",
          "Cart",
          "Forklift",
        ].includes(b.dataset.tool)
          ? !s.Greenfield
          : b.dataset.tool === "Kanban board" && !w.Factory;
      mark(false);
      point = null;
      layout = "";
    }
    industrial = !!w.Factory;
    const needed = [
      "Truck dock",
      "Receiving",
      "Raw",
      "Cart",
      "Forklift",
      "Finished",
      "Shipping",
    ].filter((k) => !s.Layout.some((a) => a.Kind === k));
    $("#firstSteps").textContent =
      s.Greenfield && !s.Layout.length
        ? "Start at the yellow entrance (0, 4). Rotate an aisle east and set 16 squares. Place the dock at (0, 3) facing south."
        : s.Greenfield && needed.length
          ? "Still needed · " + needed.join(", ")
          : "A WIP rack adds a separate trip. A kanban board limits work release.";
    for (const b of $("#facilityTools").children)
      b.disabled =
        !["Wall", "Manual assembly", "WIP rack"].includes(b.dataset.tool) &&
        s.Layout.some((a) => a.Kind === b.dataset.tool);
    requests = v.Inquiries || [];
    offers = v.Machines;
    showFit();
    showSales(w);
    const ops = w.People.slice(10).filter((p) => !p.Specialist);
    const hands = ops.filter((p) => automatic(p.Role)).length;
    const spare = ops.filter((p) => p.Role === "Workshop relief").length;
    $("#crewUse").textContent =
      hands +
      " hand bench" +
      (hands === 1 ? "" : "es") +
      " staffed · " +
      spare +
      " on relief";
    for (const p of ops) {
      if (p.MentorID)
        $("#crewUse").textContent +=
          "\n" +
          p.Name +
          " · " +
          p.Learning +
          " practice " +
          Math.floor((p.Study || 0) / 60) +
          "/30 min";
      else if (p.SecondTrade)
        $("#crewUse").textContent +=
          "\n" + p.Name + " · also qualified for " + p.SecondTrade;
    }
    const assets = s.Layout.filter(
      (a) => a.Cost > 0 && v.Machines.some((x) => x.Tool === a.Kind),
    );
    const draining = p.Retiring || [];
    const sig =
      assets.map((a) => unit(a) + a.State).join(",") + ":" + draining.join(",");
    if (layout !== sig) {
      layout = sig;
      const selected = tools.value;
      tools.replaceChildren(
        ...v.Machines.filter(
          (o) =>
            !["Dispatch rack", "Maintenance bay", "Transfer belt"].includes(
              o.Tool,
            ) || !assets.some((a) => a.Kind === o.Tool),
        ).map(
          (o) =>
            new Option(
              (automatic(o.Tool) ? "Auto " : "") +
                o.Tool +
                " · " +
                money(o.Cost),
              o.Tool,
            ),
        ),
      );
      if ([...tools.options].some((o) => o.value === selected))
        tools.value = selected;
      tools.onchange();
      const list = $("#shopAssets");
      list.replaceChildren();
      for (const a of assets) {
        const row = document.createElement("div"),
          link = document.createElement("button");
        link.textContent =
          (a.ManualBench ? "Hand " : automatic(a.Kind) ? "Auto " : "") +
          unit(a);
        row.dataset.station = unit(a);
        link.onclick = () => {
          scene()?.locate(2 * a.X + a.Width, 2 * a.Z + a.Depth);
          inspectAsset(unit(a));
        };
        row.append(link);
        if (a.State !== "Live" || draining.includes(unit(a)))
          row.append(
            a.State === "Live"
              ? "Draining"
              : a.State === "Draft"
                ? "Queued"
                : a.State,
          );
        else {
          const remove = document.createElement("button");
          remove.textContent = "Remove";
          remove.title =
            "Finish current orders and salvage " +
            money(Math.floor(a.Cost / 4));
          remove.setAttribute("aria-label", "Remove " + unit(a));
          remove.onclick = guard(() => act("Demolish", 0, { Tool: unit(a) }));
          row.append(remove);
        }
        list.append(row);
      }
    }
    for (const row of $("#shopAssets").children) {
      const key = row.dataset.station;
      const person = ops.find((p) => p.Role === key);
      const activeJob = m.Jobs.find((j) =>
        j.Operations.some((op) => op.Station === key && !op.Output),
      );
      const a = assets.find((a) => unit(a) === key);
      const task = activeJob?.Operations.find(
        (o) => o.Station === key && !o.Output,
      );
      const state = a.OutputLot
        ? "Blocked · lot " + a.OutputLot
        : a.Kind === "Transfer belt"
          ? s.Transfer?.Stage || "Waiting for power"
          : a.RepairLeft
            ? a.Preventive
              ? "Service"
              : !a.PartIssued && !s.Spares
                ? "Awaiting spare"
                : "Repair"
            : activeJob
              ? task.Hold ||
                (task.SetupLeft
                  ? "Setup · " + task.SetupLeft + " min"
                  : !task.End
                    ? "Staging #" + activeJob.ID
                    : (task.Rework ? "Correcting job " : "Job ") + activeJob.ID)
              : person?.Name || "";
      row.firstChild.dataset.status = state;
    }
    box.paint(v, context);
    buy.disabled = pick.disabled = s.Expanding || !tools.value;
    $("#extendShop").hidden = s.Extended || s.Expanding;
    $("#extendShop").disabled = !!s.Quote;
    $("#buildingNote").textContent = box.active()
      ? "Choose a square on the floor. Esc cancels."
      : s.Quote
        ? s.Progress + " · " + money(s.Quote) + " reserved"
        : "Select a tile to place it. Auto-place uses the first free port.";
    const t = Math.floor(w.Time / 60),
      open = m.Orders.findIndex((o) => o.Received < o.Qty);
    const jobs = m.Jobs.filter((j) => !j.Depart);
    const stall = s.Layout.find((a) => a.RepairLeft > 0);
    const worn = s.Layout.find(
      (a) => a.ServiceAt && a.Wear >= a.ServiceAt * 0.8,
    );
    const staged = jobs.reduce((n, j) => n + (j.Loaded ? j.Slots : 0), 0);
    const processing =
      jobs.find((j) => j.Operations.some((op) => op.End > t && !op.Output)) ||
      jobs.find((j) => !j.Loaded);
    const current = processing
        ? processing.Order - 1
        : open < 0
          ? m.Orders.length - 1
          : open,
      order = m.Orders[current];
    const job =
      processing ||
      m.Jobs.find(
        (j) => j.Order === current + 1 && (!j.Arrival || j.Arrival > t),
      );
    const [status, at] = stage(w, job);
    const activity = s.Ledger.filter((e) =>
      /^(Install |Salvage |Prepay |Dispatch |Repair parts)/.test(e.Reason),
    )
      .slice(-4)
      .reverse();
    $("#shopNews").textContent = w.OffShift
      ? "Between shifts"
      : stall
        ? unit(stall) + " down"
        : p.Wait ||
          m.Backlog ||
          (order
            ? open < 0
              ? "Delivery complete"
              : "On the floor"
            : "The crew is arriving");
    $("#shopCause").textContent = w.OffShift
      ? "The morning crew returns at 08:00. Nights run faster at 60×."
      : stall
        ? (w.People.find(
            (p) =>
              p.Duty.endsWith(" · " + unit(stall)) ||
              p.Duty === "Repair " + unit(stall),
          )?.Name || "Service") +
          " · " +
          stall.RepairLeft +
          " min left"
        : worn
          ? unit(worn) + " is showing wear."
          : s.Status || s.Staffing;
    const others = m.Orders.filter(
      (o, i) => i !== current && o.Received < o.Qty,
    );
    const full = s.Layout.filter((a) => a.OutputLot);
    if (full.length)
      $("#shopCause").textContent +=
        "\n" +
        full
          .map(
            (a) => unit(a) + " · output #" + a.OutputLot + " awaiting pickup",
          )
          .join("\n");
    if (others.length)
      $("#shopCause").textContent +=
        "\nAlso open · " + others.map((o) => o.Customer).join(", ");
    if (s.Credit.Principal)
      $("#shopCause").textContent +=
        "\nDebt " +
        money(s.Credit.Principal) +
        " · fees " +
        money(s.Credit.Fees);
    $("#shopOrders").textContent =
      (order
        ? (order.Buyer ? order.Buyer + "\n" : "") +
          (order.Priority ? "Priority · " : "") +
          order.Customer +
          " · " +
          order.Received +
          "/" +
          order.Qty +
          " received\n" +
          status +
          (order.Missed ? " · overdue" : "")
        : s.Greenfield
          ? "Waiting for a complete route."
          : "Assembly and test benches are ready.") +
      "\n" +
      staged +
      "/" +
      p.Staging +
      " shipping spaces · " +
      s.Usage[0] +
      "/" +
      s.Supply[0] +
      " kW";
    const reserved = (s.Fleet || [])
      .filter((v) => v.Lot && v.Destination === "Carrier staging")
      .reduce((sum, v) => sum + m.Jobs[m.Lots[v.Lot - 1].Claim - 1].Slots, 0);
    $("#shopOrders").textContent +=
      (reserved ? " · " + reserved + " reserved" : "") +
      "\nHourly truck · 4 shared spaces";
    if (s.SpareDue) {
      const spare = m.SpareRuns?.at(-1);
      $("#shopCause").textContent +=
        "\nReplacement spare · " +
        (spare?.Stage || "Ordered") +
        " · " +
        Math.max(
          0,
          Math.ceil(((spare?.ETA * 60 || s.SpareDue) - w.Time) / 60),
        ) +
        " min";
    }
    const receiving = m.Jobs.filter(
      (j) => j.Purchase?.Road && !j.Purchase.Received,
    );
    if (receiving.length)
      $("#shopCause").textContent +=
        "\nInbound · " +
        receiving.map((j) => "#" + j.ID + " " + j.Purchase.Stage).join(", ");
    const waiting = (s.Fleet || []).filter((v) => v.Reason && v.Lot);
    for (const vehicle of waiting)
      $("#shopCause").textContent +=
        "\n" +
        vehicle.Kind +
        " · Lane " +
        ((vehicle.Lane || 0) + 1) +
        " · " +
        vehicle.Reason;
    if (order?.AlternativeFor)
      $("#shopOrders").textContent +=
        "\nBuyer switched from " + order.AlternativeFor;
    const extra = w.People.filter((p) => p.Finishing);
    if (extra.length) {
      $("#shopNews").textContent = "Finishing on overtime";
      $("#shopCause").textContent =
        extra.map((p) => p.Name).join(", ") + " · completing the last cycle";
    }
    if (p.ReworkMinutes)
      $("#shopCause").textContent +=
        "\n" + p.ReworkMinutes + " min of extra work assigned";
    point = stall?.Port || at;
    $("#shopLocate").hidden = false;
    $("#shopLocate").disabled = !point;
    $("#shopLog").textContent =
      activity
        .map(
          (e) =>
            "D" +
            (Math.floor(e.At / 86400) + 1) +
            " " +
            new Date((28800 + e.At) * 1000).toISOString().slice(11, 16) +
            "  " +
            e.Reason +
            " " +
            (e.Cents > 0 ? "+" : "−") +
            money(Math.abs(e.Cents)),
        )
        .join("\n") || "Elena is bringing in the first crew.";
  }
  return { place, paint, cancel: box.cancel };
}
