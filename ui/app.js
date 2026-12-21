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
  } catch (e) {
    message(
      "WebGL 2 unavailable. Check graphics drivers and restart. Your saves are intact. " +
        e,
    );
  }
}
function pick(label, person) {
  $("#picked").textContent = label;
  if (person !== undefined) {
    selected = person;
    $("#follow").value = String(selected);
    paint(view);
  }
}
import { report } from "./report.js";
function paint(v) {
  view = v;
  $("#save").textContent = v.SaveError ? "Retry save" : "Save";
  if (v.SaveError)
    message("Paused · " + v.SaveError + " · Retry save or save a copy");
  const w = v.World,
    p = w.People[selected] || w.People[0];
  $("#person").textContent = p.Name;
  $("#duty").textContent =
    p.Role +
    " · " +
    p.Duty +
    " · 08–16 h" +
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
  report($("#line"), w);
  scene?.indicators(w.Line);
  $("#jump").hidden = !w.Line;
  for (const b of document.querySelectorAll("#jump button"))
    b.disabled = !!v.Speed || w.Time >= Number(b.textContent) * 60;
  scene?.update(w.People, selected);
}
async function act(Kind, Value) {
  const { ID, Revision } = view.World,
    token = ++generation;
  const v = await call("Apply", { ID, Revision, Kind, Value });
  if (generation === token) paint(v);
}
for (const minute of [1, 10, 30, 60, 80, 90, 120])
  button("#jump", minute, () => act("Advance", minute * 60)).id = "to" + minute;
for (const k of [0, 1, 10, 60])
  button("nav", k ? k + "×" : "Ⅱ", () => act("Speed", k)).id = "speed" + k;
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
guard(library)();
