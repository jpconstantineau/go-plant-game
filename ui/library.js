const $ = (s) => document.querySelector(s);
const colors = ["#64d5bc", "#d8ae70", "#c59bf3", "#87b3dc", "#e37251"];
function category(a) {
  if (a.Kind === "Aisle") return a.Narrow ? 4 : 3;
  if (/Shipping|Receiving|Truck dock/.test(a.Kind)) return 2;
  return /Raw|Finished|rack|store|WIP|Hold/.test(a.Kind) ? 1 : 0;
}
function draw(floor) {
  const tiles = (floor?.Site?.Layout || []).filter(
    (a) => a.Kind !== "Services" && a.State !== "Drained",
  );
  const panel = $("#mapCanvas");
  panel.replaceChildren();
  $("#mapKey").hidden = !tiles.length;
  $("#mapDetail").textContent = "";
  if (!tiles.length) {
    panel.textContent = floor?.Site
      ? "Empty floor"
      : "This scenario has no saved floor plan.";
    return;
  }
  const ns = "http://www.w3.org/2000/svg";
  const svg = document.createElementNS(ns, "svg");
  const width = Math.max(...tiles.map((a) => a.X + a.Width));
  const top = Math.min(...tiles.map((a) => a.Z));
  const depth = Math.max(...tiles.map((a) => a.Z + a.Depth)) - top;
  svg.setAttribute(
    "viewBox",
    [-0.5, top - 0.5, width + 1, depth + 1].join(" "),
  );
  svg.setAttribute("aria-label", "Saved floor plan");
  const summary =
    width +
    " × " +
    depth +
    " square footprint · " +
    tiles.filter((a) => a.Kind !== "Aisle").length +
    " facilities and stations";
  $("#mapDetail").textContent = summary;
  svg.onmouseleave = () => ($("#mapDetail").textContent = summary);
  for (const a of tiles) {
    const rect = document.createElementNS(ns, "rect");
    const label =
      (a.Unit || a.Kind) + " · " + a.State + " · (" + a.X + ", " + a.Z + ")";
    for (const [k, v] of Object.entries({
      x: a.X + 0.03,
      y: a.Z + 0.03,
      width: a.Width - 0.06,
      height: a.Depth - 0.06,
      rx: 0.09,
      fill: a.Kind === "Wall" ? "#889195" : colors[category(a)],
      opacity: a.State === "Live" ? 1 : 0.45,
    }))
      rect.setAttribute(k, v);
    rect.onmouseenter = () => ($("#mapDetail").textContent = label);
    svg.append(rect);
  }
  panel.append(svg);
}
export async function savedPlants(call, guard, reload, open) {
  const entries = await call("List");
  const list = $("#list");
  list.replaceChildren();
  const action = (parent, label, fn) => {
    const b = document.createElement("button");
    b.textContent = label;
    b.onclick = guard(fn);
    parent.append(b);
    return b;
  };
  for (const item of entries) {
    const row = document.createElement("div");
    row.className = "saveRow";
    list.append(row);
    const launch = () => open(item.ID);
    action(row, item.Name, launch).title = "Open saved plant";
    action(row, "Map", async () => {
      const m = await call("Preview", item.ID);
      const floors = [m, ...(m.Halls || [])];
      $("#mapName").textContent = item.Name;
      $("#mapInfo").textContent =
        m.Mode +
        " · Day " +
        (1 + Math.floor(m.Time / 86400)) +
        " · " +
        new Date((28800 + m.Time) * 1000).toISOString().slice(11, 19);
      const pick = $("#mapHall");
      pick.hidden = floors.length === 1;
      pick.replaceChildren(
        ...floors.map(
          (_, i) => new Option("Hall " + (i + 1) + " of " + floors.length, i),
        ),
      );
      pick.value = String(m.Focus || 0);
      pick.onchange = () => draw(floors[pick.selectedIndex]);
      pick.onchange();
      $("#openMap").onclick = guard(() => {
        $("#mapView").close();
        return launch();
      });
      $("#mapView").showModal();
    }).title = "Preview saved map";
    action(row, "Delete", () => {
      $("#removeName").textContent = item.Name;
      $("#removeSave").onclick = guard(async () => {
        $("#removeView").close();
        await call("Delete", item.ID);
        await reload();
      });
      $("#removeView").showModal();
    });
  }
  if (!entries.length) list.textContent = "No saves yet";
  const deleted = await call("Deleted");
  $("#archive").hidden = !deleted.length;
  const restore = $("#deletedPlants");
  restore.replaceChildren();
  for (const item of deleted)
    action(restore, "Restore " + item.Name, async () => {
      await call("Restore", item.ID);
      await reload();
    });
}
Array.from($("#mapKey").children).forEach(
  (b, i) => (b.style.color = colors[i]),
);
