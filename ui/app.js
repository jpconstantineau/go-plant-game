import "./style.css";
import { Call, Events } from "/wails/runtime.js";
const $ = (s) => document.querySelector(s);
const call = (method, ...args) =>
  Call.ByName(
    "github.com/jpconstantineau/go-plant-game/plant.Session." + method,
    ...args,
  );
import { factory } from "./factory.js";
let view,
  scene,
  selected = 0,
  generation = 0,
  busy = false;
function resetScene(site) {
  try {
    scene ??= factory($("#scene"), pick);
    scene.load(site);
    scene.products({});
  } catch (e) {
    message(
      "WebGL 2 unavailable. Check graphics drivers and restart. Your saves are intact. " +
        e,
    );
  }
}
let showLine = false;
$("#switch").onclick = () => {
  workshop.cancel();
  showLine = !showLine;
  paint(view);
};
for (const id of [
  "Missing",
  "Kit",
  "WIP",
  "Stock",
  "Interval",
  "Priority",
  "Window",
  "SpareHold",
  "Rework",
])
  $("#" + id).onchange = guard((e) => act(id, Number(e.target.value)));
for (const id of ["Research", "Focus"])
  $("#" + id).onchange = guard(() => act(id, Number($("#" + id).value)));
$("#closure").onclick = guard(() =>
  act("Closure", Number(!view.World.AisleClosed)),
);
$("#drain").onclick = guard(() => act("DrainBelt", 1));
$("#upgrade").onclick = guard(() => act("Upgrade", 1));
$("#lanes").onchange = guard((e) => act("Lanes", Number(e.target.value)));
let turn = 0;
const itemTool = $("#tool");
for (const k of [
  "Inspect",
  "Move Saw",
  "Move Grinder",
  "Move Assembly",
  "Move Test",
  "Aisle",
  "Services",
  "Saw",
  "Grinder",
  "Assembly",
  "Test",
  "Receiving",
  "Shipping",
  "Raw",
  "WIP",
  "Hold",
  "Finished",
  "Cart",
  "Forklift",
])
  itemTool.add(new Option(k, k));
$("#rotate").onclick = (e) => {
  turn = (turn + 1) % 4;
  e.target.textContent = "Rotate " + turn * 90 + "°";
};
for (const k of [
  "Template",
  "Undo",
  "Clear",
  "Approve",
  "Cancel",
  "Conveyor",
  "Expand",
  "Bypass",
])
  $("#" + k.toLowerCase()).onclick = guard(() => act(k, 0));
$("#place").onclick = () =>
  pick("Cell", undefined, {
    x: 2 * Number($("#x").value),
    z: 2 * Number($("#z").value),
  });
import { inspectAsset, readout } from "./readout.js";
function pick(label, person, point) {
  if (view?.World.Mode === "Workshop" && workshop.place(point)) return;
  if (view?.World.Site && itemTool.value !== "Inspect" && point) {
    guard(() =>
      act(itemTool.value.startsWith("Move ") ? "Relocate" : "Place", turn, {
        Tool: itemTool.value.replace(/^Move /, ""),
        X: Math.floor(point.x / 2),
        Z: Math.floor(point.z / 2),
      }),
    )();
    return;
  }
  $("#picked").textContent = label;
  if (view?.World.Mode === "Workshop") inspectAsset(label.split(" · ")[0]);
  if (person !== undefined) {
    selected = person;
    $("#follow").value = String(selected);
    paint(view);
  }
}
import { marketReport, marketControls } from "./market.js";
import { report } from "./report.js";
import { inspector } from "./inspector.js";
const inspectorUI = inspector(
  $,
  call,
  () => view,
  () => scene,
);
import { rescueUI } from "./challenge.js";
import { guide } from "./guide.js";
import { customers } from "./customers.js";
const showCustomers = customers($, act, guard, () => scene);
import { workshopUI } from "./workshop.js";
const workshop = workshopUI($, act, guard, () => scene, call);
const teach = guide($);
const rescue = rescueUI($, act, guard);
function paint(v) {
  view = v;
  $("#save").textContent = v.SaveError ? "Retry save" : "Save";
  if (v.SaveError)
    message("Paused · " + v.SaveError + " · Retry save or save a copy");
  const w = v.World,
    p = w.People[selected] || w.People[0];
  if (
    $("#follow").options.length !== w.People.length ||
    (w.Factory &&
      w.People.some((p, i) => $("#follow").options[i]?.text !== p.Name))
  ) {
    $("#follow").replaceChildren(
      ...w.People.map((p, i) => new Option(p.Name, i)),
    );
    if (selected >= w.People.length) selected = 0;
    $("#follow").value = String(selected);
    $("#follow").hidden = w.People.length < 2;
  }
  $("#person").textContent = p.Name;
  $("#duty").textContent =
    p.Role +
    " · " +
    p.Duty +
    (p.Trade ? " · Qualified for " + p.Trade : "") +
    (w.Factory
      ? " · " +
        (p.Post === -3
          ? "Entrance waiting area"
          : p.Role.includes("technician")
            ? "Reduce downtime"
            : p.Role === "Expediter" || p.Role === "Sales"
              ? "Protect delivery dates"
              : p.Role === "Planner"
                ? "Keep stations supplied"
                : p.Role === "Manager"
                  ? "Protect operating profit"
                  : p.Role === "Tool setter"
                    ? "Avoid extra changeovers"
                    : w.Portfolio.Tools?.includes(p.Role)
                      ? "Keep the station productive"
                      : "Complete assigned work")
      : "") +
    (w.Factory && w.Time % 86400 >= 28800 ? " · 16–00 h" : " · 08–16 h") +
    (p.Skills || [])
      .filter((s) => s.Job)
      .map(
        (s) =>
          " · " +
          s.Job +
          " " +
          s.Minutes +
          " min (" +
          Math.round(100 / (1 + Math.max(0, 60 - s.Minutes) / 120)) +
          "% pace)",
      )
      .join("") +
    (p.Overtime ? " · " + Math.floor(p.Overtime / 60) + " min overtime" : "") +
    (p.TrafficWait ? " · " + p.TrafficWait + " s waiting to walk" : "") +
    (w.PendingBreak ? " · Planned break " + w.PendingBreak + " min" : "");
  $("#breaks").value = String(w.PendingBreak || w.BreakMinutes);
  $("#clock").textContent =
    "Day " +
    (1 + Math.floor(w.Time / 86400)) +
    " · " +
    new Date((28800 + w.Time) * 1000).toISOString().slice(11, 19) +
    " · " +
    (v.Speed ? v.Speed + "×" : "Paused");
  document
    .querySelectorAll("nav button")
    .forEach((b) => b.classList.toggle("active", b.id === "speed" + v.Speed));
  $("#cash").textContent = (w.Cash / 100).toLocaleString("en-US", {
    style: "currency",
    currency: "USD",
  });
  report($("#line"), w.Site && !showLine ? { ...w, Line: null } : w);
  $("#switch").hidden = !(w.Site && (w.Line || w.Market));
  $("#switch").textContent = showLine ? "Build" : "Production";
  $("#build").hidden = !w.Site || showLine;
  if (w.Site) {
    const s = w.Site;
    $("#price").textContent = "$" + (s.Quote / 100).toFixed(2) + " to build";
    $("#remaining").textContent =
      "$" +
      ((w.Cash - s.Quote) / 100).toFixed(2) +
      " after plan · $" +
      s.Reserved / 100 +
      " reserved";
    $("#bayLimit").value = s.BayLimit;
    $("#Research").value = s.Lab.Budget / 100;
    $("#Focus").value = s.Lab.Focus;
    $("#Focus").disabled = s.Lab.Effort > 0;
    $("#lab").textContent =
      (s.Lab.Status || "Choose a budget") +
      " · " +
      s.Lab.Effort +
      "/1080 s · $" +
      s.Lab.Spent / 100;
    $("#upgrade").disabled = !s.Lab.Qualified || s.Lab.Requested;
    $("#drain").hidden = !s.Belt.Live;
    for (const id of ["Interval", "Priority", "Window", "SpareHold"])
      $("#" + id).value = Number(s[id]);
    $("#Rework").value = s.ReworkLimit;
    $("#maintenance").textContent = [
      "Spares " + s.Spares + " · " + s.Lost + " s relocation",
      ...s.Machines.map(
        (m, i) =>
          ["Saw", "Grinder", "Assembly", "Test"][i] +
          " · " +
          (m.Service
            ? m.Service + " " + m.Remaining + "s"
            : m.Age + "/" + m.Limit + "s") +
          " · " +
          m.Down +
          "s down · " +
          m.Debt +
          "s overdue",
      ),
    ].join("\n");
    $("#yield").textContent =
      s.FirstPass +
      "/" +
      s.Inspected +
      " first pass · " +
      s.Reworked +
      " reworked · " +
      (s.Loss + s.QualityLoss) +
      " scrapped";
    $("#belt").textContent = s.Belt.Live
      ? (s.Belt.Blocked ? "Jammed" : s.Belt.Powered ? "Powered" : "Unpowered") +
        " · slots " +
        s.Belt.Slots.join(" / ") +
        " · " +
        s.Belt.Moved +
        " moved"
      : s.Belt.Planned
        ? "Belt planned"
        : "";
    scene?.access(s);

    $("#lanes").value = s.Crossing.Lanes;
    $("#fleet").textContent =
      (s.Fleet || [])
        .map(
          (v) =>
            v.Kind +
            " · " +
            v.Stage +
            (v.Lot ? " #" + v.Lot : "") +
            " " +
            v.Reason +
            " · " +
            v.Wait +
            "s queued",
        )
        .join("\n") +
      " " +
      s.Jam;
    $("#duty").textContent +=
      " · $" +
      (p.Wages / 100).toFixed(2) +
      " paid · " +
      Math.round(p.Fatigue / 180) +
      "% fatigue";
    scene?.traffic(s.Fleet || [], w.Mode === "Workshop" ? w.Market : null);
    s.Supply.forEach((v, i) => ($("#supply" + i).value = v));
    $("#stores").textContent = [
      s.Status,
      "Receiving " +
        s.Bay +
        "/" +
        s.BayLimit +
        " · raw " +
        s.Stored +
        "/" +
        ((s.Greenfield ? 6 : s.Extended ? 96 : 48) +
          12 *
            (s.Layout || []).filter(
              (a) => a.Kind === "Parts rack" && a.State === "Live",
            ).length) +
        " · " +
        s.Bay +
        " reserved",
      "Use · " +
        s.Usage.join(" / ") +
        "  ($" +
        (s.UtilityCost / 100).toFixed(2) +
        ")",
    ].join("\n");
    $("#warning").textContent = s.Warning;
    $("#progress").textContent =
      s.Progress +
      (s.Finish > w.Time ? " · " + (s.Finish - w.Time) + " s left" : "") +
      (s.Approved ? " · Approved" : "");
    $("#expenses").textContent =
      (s.Credit.Principal
        ? "Debt $" +
          s.Credit.Principal / 100 +
          " · fees $" +
          s.Credit.Fees / 100 +
          "\n"
        : "") +
      s.Ledger.slice(-4)
        .map((e) => e.Reason + "  $" + e.Cents / 100)
        .join("\n");
    scene?.layout(s.Layout || [], s.Greenfield);
  }
  $("#staff").hidden = !w.Site;
  if (w.Site) {
    $("#staffing").textContent = w.Site.Staffing || "Manager available";
    $("#team").value = w.Site.Target;
  }
  $("#marketPolicy").hidden = !w.Market;
  if (w.Market) {
    $("#Missing").hidden = w.Mode !== "Fleet";
    $("#Missing").value = Number(w.Market.Missing);
    $("#Kit").value = Number(w.Market.Kit);
    $("#Stock").options[1].textContent = w.Portfolio
      ? "Stock 1 · " + w.Portfolio.Selected[0]
      : "One spare pump";
    $("#Stock").value = w.Market.Stock;
    $("#WIP").value = w.Market.Limit;
  }
  if (w.Market) {
    if (!w.Site || showLine) marketReport($("#line"), w);
    marketControls(w, act, guard);
  }
  portfolio.paint(w);
  rescue(v);
  teach(w);
  showCustomers(v);
  $("#closure").hidden = w.Mode !== "Works";
  $("#closure").textContent = w.AisleClosed
    ? "Reopen audit aisle"
    : "Close audit aisle";
  scene?.products(w);
  inspectorUI.paint(v);
  scene?.indicators(w.Line);
  scene?.signs(w, v.Speed);
  $("#jump").hidden = !!w.Attempt?.Scored || (!w.Line && !w.Site && !w.Market);
  for (const b of document.querySelectorAll("#jump button")) {
    b.hidden =
      (Number(b.textContent) === 25 && w.Mode !== "Trip") ||
      (Number(b.textContent) === 29 && w.Mode !== "Order42") ||
      (!w.Market && [17, 28, 50, 110, 220].includes(Number(b.textContent))) ||
      (!w.Site && !w.Market && Number(b.textContent) > 120);
    b.disabled =
      !!v.Speed ||
      w.Time >= Number(b.textContent) * 60 ||
      Number(b.textContent) * 60 > w.Time + 7200;
  }
  workshop.paint(v, showLine);
  readout(w);
  scene?.update(
    w.People,
    selected,
    w.Mode === "Workshop" ? w.Site : null,
    w,
    v.Speed,
    v.Travel,
  );
}
async function act(Kind, Value, fields = {}) {
  const { ID, Revision } = view.World,
    token = ++generation;
  const v = await call("Apply", { ID, Revision, Kind, Value, ...fields });
  if (generation === token) paint(v);
}
for (const minute of [
  1, 10, 17, 25, 28, 29, 30, 50, 60, 80, 90, 110, 120, 150, 200, 220, 240, 300,
  360, 420, 480,
])
  button("#jump", minute, () => act("Advance", minute * 60)).id = "to" + minute;
for (const k of [0, 1, 10, 60])
  button("nav", k ? k + "×" : "Ⅱ", () => act("Speed", k)).id = "speed" + k;
for (const [i, k] of ["Power", "Water", "Air", "Waste"].entries()) {
  const el = document.createElement("select");
  el.id = "supply" + i;
  el.setAttribute("aria-label", k);
  for (const n of [0, 10, 30, 45, 50, 60, 70, 100, 140, 150])
    el.add(new Option(k + " · " + n, n));
  el.onchange = guard(() => act(k, Number(el.value)));
  $("#utilities").append(el);
}
$("#bayLimit").onchange = guard((e) => act("BayLimit", Number(e.target.value)));
$("#team").onchange = guard((e) => act("Staff", Number(e.target.value)));
$("#breaks").onchange = guard((e) => act("Break", Number(e.target.value)));
$("#plan").onclick = () => {
  $("#plan").classList.toggle("active", scene?.plan());
};
$("#home").onclick = () => {
  scene?.home();
  $("#plan").classList.remove("active");
};
$("#walls").onclick = () => scene?.walls();
setInterval(async () => {
  if (!view || busy) return;
  busy = true;
  const token = generation;
  try {
    const v = await call("Snapshot");
    if (token === generation && view && v.World.ID === view.World.ID) paint(v);
  } catch (e) {
    message(e);
  } finally {
    busy = false;
  }
}, 150);

function message(text) {
  $("output").hidden = false;
  $("output").textContent = String(text);
}
Events.On("failure", (e) => message(e.data));
function guard(fn) {
  return async (e) => {
    e?.preventDefault();
    $("output").hidden = true;
    try {
      await fn(e);
    } catch (err) {
      message(err);
    }
  };
}
function button(parent, label, fn) {
  const b = document.createElement("button");
  b.textContent = label;
  b.onclick = guard(fn);
  $(parent).append(b);
  return b;
}
async function library() {
  generation++;
  view = null;
  resetScene("Bay");
  $("#floor").hidden = true;
  $("#library").hidden = false;
  $("#list").replaceChildren();
  const entries = await call("List");
  for (const item of entries)
    button("#list", item.Name, async () => {
      try {
        enter(await call("Open", item.ID));
      } catch (e) {
        if (!String(e).includes("Recover checkpoint")) throw e;
        message(e);
        button("output", "Recover", async () =>
          enter(await call("Recover", item.ID)),
        );
      }
    });
  if (!entries.length) $("#list").textContent = "No saves yet";
}
function enter(v) {
  generation++;
  selected = 0;
  view = v;
  $("#floor").hidden = false;
  $("#library").hidden = true;
  const w = v.World;
  showLine = false;
  inspectorUI.reset();
  itemTool.value = "Inspect";
  turn = 0;
  $("#rotate").textContent = "Rotate 0°";
  $("#title").textContent = w.Name;
  $("#mode").textContent = w.Mode;
  $("#cash").textContent = (w.Cash / 100).toLocaleString("en-US", {
    style: "currency",
    currency: "USD",
  });
  $("#person").textContent = w.People[0].Name;
  $("#duty").textContent = w.People[0].Role;
  const follow = $("#follow");
  follow.hidden = w.People.length === 1;
  follow.replaceChildren(...w.People.map((p, i) => new Option(p.Name, i)));
  follow.onchange = () => {
    selected = Number(follow.value);
    scene?.follow();
    paint(view);
  };
  $("#services").textContent = w.Services.join(" · ");
  $("#picked").textContent = "Select a cell";
  $("#plan").classList.remove("active");
  resetScene(w.Mode);
  paint(v);
}
$("form").onsubmit = guard(async () =>
  enter(await call("Create", $("#name").value, $("#site").value)),
);
$("#leave").onclick = guard(async () => {
  await call("Close");
  await library();
});
$("#save").onclick = guard(async () => {
  await call("Save");
  message("Checkpoint saved");
});
$("#export").onclick = guard(async () => {
  const id = await call("Export");
  message("Independent copy saved · " + id + ".sqlite");
});
import { catalog } from "./catalog.js";
const portfolio = catalog($, act, guard);
guard(library)();
