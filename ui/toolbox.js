const categories = {
  Cut: "Saw|Panel saw|Shear|Fabric cutter|Wire stripper|Gear cutter",
  Machine: "Lathe|Grinder|Mill|Drill|Jig borer|Deburr",
  Form: "Press|Punch|Rail punch|Bender|Tube bender|Roller|Rim joiner",
  Join: "Weld jig|Assembly|Bushing press|Rivet press|Tank crimper|Terminal crimper|Wiring",
  Finish: "Coater|Cure oven|Edge bander|Sewing|Upholstery|Lacing|Truing|Packer",
  Test: "Test|Leak test|Hydraulic test|Electrical test|Circuit test|Run stand|Lock test|Roll test",
  Measure:
    "Balancer|Calibration|Pitch bay|Frame alignment|Tension gauge|Fit gauge",
  Plant: "Transfer belt|Maintenance bay|Dispatch rack",
};
const money = (c) => "$" + (c / 100).toLocaleString("en-US");
const groups = Object.entries(categories).map(([name, items]) => [
  name,
  items.split("|"),
]);
const bay = "Production bay";
export function toolbox($, scene, call, act, guard) {
  const tools = $("#shopTool"),
    demand = $("#demandProduct"),
    palette = $("#palette"),
    hint = $("#buildHint");
  const extras = new Map([
    ["Aisle", "#addAisle"],
    ["Parts rack", "#addParts"],
    ["Goods rack", "#addGoods"],
  ]);
  const facilities = [
    ["Manual assembly", "Hand assembly", 200],
    ["WIP rack", "WIP rack", 400],
    ["Wall", "Partition", 50],
    ["Kanban board", "Kanban board", 200],
    ["Truck dock", "Truck dock", 600],
    ["Receiving", "Receiving", 400],
    ["Shipping", "Shipping", 400],
    ["Raw", "Raw stock", 200],
    ["Finished", "Finished stock", 200],
    ["Cart", "Cart", 200],
    ["Forklift", "Forklift", 400],
  ];
  for (const [name, label, cost] of facilities) {
    const b = document.createElement("button");
    b.id = "build" + name.replaceAll(" ", "");
    b.dataset.tool = name;
    b.textContent = label + " · $" + cost;
    b.title =
      name === "Truck dock"
        ? "Place against the west wall, facing a powered aisle"
        : name === "Kanban board"
          ? "Limit releases to four units and favor shipment dates"
          : name === "WIP rack"
            ? "Two pieces plus one temporary aisle pallet"
            : label;
    $("#facilityTools").append(b);
    extras.set(name, "#" + b.id);
  }
  let turn = 0,
    pointer;
  const run = () =>
    Math.max(1, Math.min(60, Math.trunc(Number($("#runSize").value) || 1)));
  const settings = () => ({
    Turn: turn,
    Length: run(),
    Narrow: $("#aisleWidth").value === "single",
    Widen: $("#aisleWidth").value === "widen",
    Manual: $("#manualLink").checked,
  });
  function refresh() {
    $("#rotateTool").textContent =
      "↻ " + ["South ↓", "West ←", "North ↑", "East →"][turn];
    $("#padCount").textContent =
      run() + (run() === 1 ? " pad" : " pads") + " + aisle";
    $("#runMetres").textContent = run() * 2 + " m";
    lastCell = null;
    if (armed && pointer) hover(pointer);
  }
  $("#rotateTool").onclick = () => {
    turn = (turn + 1) % 4;
    refresh();
  };
  $("#aisleWidth").onchange = refresh;
  $("#manualLink").onchange = refresh;
  $("#runSize").oninput = refresh;
  $("#runSize").onchange = () => {
    $("#runSize").value = run();
    refresh();
  };
  for (const [name, id] of extras)
    $(id).onclick = () => (armed === name ? cancel() : arm(name));
  let view,
    context,
    armed = "",
    category = "Cut",
    signature = "",
    catalog = "",
    cards = "",
    token = 0,
    lastCell,
    labels = false,
    pending = false;
  const active = () => !!armed;
  function highlight() {
    for (const b of document.querySelectorAll("#palette button,#needs button"))
      b.classList.toggle("chosen", b.dataset.tool === armed);
    for (const [name, id] of extras)
      $(id).classList.toggle("chosen", armed === name);
    $("#addBay").classList.toggle("chosen", armed === bay);
    $("#placeMachine").textContent = armed ? "Cancel" : "Place machine";
  }
  function cancel() {
    armed = "";
    pointer = null;
    lastCell = null;
    token++;
    hint.hidden = true;
    scene()?.pointTool(null);
    highlight();
  }
  function arm(tool) {
    if (!scene() || !tool) return;
    cancel();
    armed = tool;
    if (tool !== bay && !extras.has(tool)) {
      tools.value = tool;
      tools.onchange();
    }
    hint.classList.remove("invalid");
    hint.hidden = false;
    hint.textContent =
      tool +
      "  ·  " +
      (tool === bay
        ? "Pick the first pad · R rotates"
        : tool === "Aisle"
          ? "Pick the start of a connected run · R rotates"
          : "Pick a square beside the powered aisle") +
      "  ·  Esc cancels";
    scene().pointTool(hover);
    highlight();
  }
  function cell(hit) {
    return { X: Math.floor(hit.x / 2), Z: Math.floor(hit.z / 2) };
  }
  async function hover(hit) {
    if (!armed || !hit || pending) return;
    pointer = hit;
    const at = cell(hit),
      id = at.X + ", " + at.Z;
    if (id === lastCell) return;
    lastCell = id;
    const serial = ++token;
    const w = view.World;
    let preview,
      why = "";
    try {
      if (at.X === 0 && at.Z === 0) throw Error("Office space");
      preview = await call("PreviewBuild", {
        ID: w.ID,
        Tool: armed,
        ...settings(),
        Value: w.Focus || 0,
        ...at,
      });
    } catch (e) {
      why = String(e.message || e).replace(/^Error: /, "");
    }
    if (serial !== token) return;
    scene().ghost(at, armed, preview?.Assets, settings());
    hint.classList.toggle("invalid", !preview);
    hint.textContent =
      armed +
      " · " +
      id +
      " · " +
      (preview ? money(preview.Cost) + "  ·  Click to build" : why) +
      "  ·  Esc cancels";
  }
  function place(hit) {
    if (!armed) return false;
    if (!hit || pending) return true;
    const at = cell(hit);
    if (at.X === 0 && at.Z === 0) return true;
    const tool = armed;
    pending = true;
    guard(async () => {
      try {
        await act("Build", 0, { Tool: tool, ...at, ...settings() });
        cancel();
      } finally {
        pending = false;
        lastCell = null;
      }
    })();
    return true;
  }
  $("#addBay").onclick = () => (armed === bay ? cancel() : arm(bay));
  $("#toggleLabels").onclick = () => {
    labels = !labels;
    scene()?.labels(labels);
    $("#toggleLabels").setAttribute("aria-pressed", String(labels));
  };
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && armed) cancel();
    if (
      e.key.toLowerCase() === "r" &&
      armed &&
      !e.ctrlKey &&
      !e.altKey &&
      !e.metaKey &&
      !e.repeat &&
      e.target.tagName !== "INPUT"
    )
      $("#rotateTool").click();
  });
  const button = (parent, name, fn) => {
    const b = document.createElement("button");
    b.textContent = name;
    b.onclick = fn;
    parent.append(b);
    return b;
  };
  for (const [name] of groups)
    button($("#categories"), name, () => {
      cancel();
      category = name;
      draw();
    });
  function choose(tool) {
    if (armed === tool) {
      cancel();
      return;
    }
    category =
      groups.find(([, items]) => items.includes(tool))?.[0] || category;
    draw();
    arm(tool);
  }
  function draw() {
    const items = groups.find(([name]) => name === category)[1];
    const offers = items
      .map((k) => view.Machines.find((o) => o.Tool === k))
      .filter((o) => o && [...tools.options].some((e) => e.value === o.Tool));
    const key = category + offers.map((o) => o.Tool + o.Cost).join();
    if (key === cards) return;
    cards = key;
    for (const b of $("#categories").children)
      b.classList.toggle("active", b.textContent === category);
    palette.replaceChildren();
    palette.scrollTop = 0;
    for (const o of offers) {
      const b = button(palette, "", () => choose(o.Tool));
      b.dataset.tool = o.Tool;
      const img = new Image();
      img.alt = "";
      img.src = scene()?.thumbnail(o.Tool) || "";
      const caption = document.createElement("span"),
        price = document.createElement("b");
      caption.textContent = o.Tool;
      price.textContent = money(o.Cost);
      b.append(img, caption, price);
      b.title = o.Tool + " · " + price.textContent;
    }
    if (!offers.length)
      palette.textContent = "No additional equipment in this group.";
    highlight();
  }
  demand.onchange = () => {
    signature = "";
    showDemand();
  };
  function showDemand() {
    const qs = view.Inquiries || [];
    const w = view.World;
    const available = qs.filter((q) => !q.Developing);
    const key = available
      .map((q) => q.Code + ":" + q.Order + ":" + q.Quantity)
      .join();
    if (key !== catalog) {
      catalog = key;
      const selected = demand.value;
      const sorted = [...available].sort(
        (a, b) =>
          Number(!!b.Order) - Number(!!a.Order) ||
          (a.Missing?.length || 0) - (b.Missing?.length || 0),
      );
      demand.replaceChildren(
        ...sorted.map(
          (q) =>
            new Option(
              (q.Order ? "#" + q.Order + " · " : "") +
                q.Product +
                " × " +
                q.Quantity,
              q.Code,
            ),
        ),
      );
      demand.value =
        sorted.find((q) => q.Code === selected)?.Code ||
        sorted.find((q) => q.Missing?.length)?.Code ||
        sorted[0]?.Code ||
        "";
    }
    const q = qs.find((q) => q.Code === demand.value);
    if (!q) return;
    const constructing = w.Site.Layout.filter((a) => a.State !== "Live").map(
      (a) => a.Kind,
    );
    const need = q.Missing || [];
    const remaining = need.filter((t) => !constructing.includes(t)).length;
    const id = JSON.stringify([
      q,
      constructing,
      view.Machines.filter((o) => q.Tools.includes(o.Tool) && o.Waiting),
    ]);
    if (signature === id) return;
    signature = id;
    const box = $("#needs");
    box.replaceChildren();
    $("#demandInfo").textContent =
      q.Buyer +
      " · " +
      (q.Order ? "Booked" : "Inquiry") +
      " · " +
      (remaining
        ? remaining + " missing"
        : need.length
          ? "Installing"
          : "Route equipped");
    for (const tool of q.Tools) {
      const missing = need.includes(tool),
        coming = missing && constructing.includes(tool);
      const offer = view.Machines.find((o) => o.Tool === tool);
      const name = coming
        ? "◷ " + tool
        : missing
          ? "+ " + tool + " " + money(offer.Cost)
          : "✓ " +
            tool +
            (offer.Waiting ? " · " + offer.Waiting + " waiting" : "");
      const b = button(box, name, () => choose(tool));
      b.dataset.tool = tool;
      b.className = missing && !coming ? "needed" : "";
      b.title = coming
        ? "Installation scheduled"
        : missing
          ? "Place this machine"
          : "Add parallel capacity";
    }
    highlight();
  }
  function paint(v, key) {
    view = v;
    if (context !== key) {
      cancel();
      context = key;
      turn = 0;
      $("#runSize").value = 4;
      $("#manualLink").checked = false;
      refresh();
      cards = signature = catalog = "";
      demand.replaceChildren();
      category = "Cut";
      labels = false;
      scene()?.labels(false);
      $("#toggleLabels").setAttribute("aria-pressed", "false");
    }
    draw();
    showDemand();
  }
  return { paint, place, active, arm, cancel };
}
