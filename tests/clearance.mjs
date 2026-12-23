// Render the dock stop from Factory minute 50. Check world-space geometry so
// changing the camera cannot hide a person intersecting the vehicle deck.
import { build } from "esbuild";
import { chromium } from "playwright";
import assert from "node:assert/strict";

async function checkClearance(T, factory) {
  let scene;
  T.Scene.prototype.onBeforeRender = function () {
    scene = this;
  };
  const floor = factory(document.body, () => {});
  floor.load("Workshop");

  const fleet = [
    { Kind: "Cart", At: { X: 15, Z: 4 } },
    { Kind: "Forklift", At: { X: 10, Z: 4 }, Lane: 1 },
  ];
  const dock = {
    Kind: "Shipping",
    State: "Live",
    X: 15,
    Z: 5,
    Width: 1,
    Depth: 1,
    Port: { X: 15, Z: 4 },
    Turn: 2,
  };
  const aisle = Array.from({ length: 16 }, (_, X) => ({
    Kind: "Aisle",
    State: "Live",
    X,
    Z: 4,
    Width: 1,
    Depth: 1,
  }));
  const bench = {
    ...dock,
    Kind: "Test",
    X: 13,
    Z: 3,
    Turn: 0,
    Port: { X: 13, Z: 4 },
    Width: 2,
  };
  const s = { Layout: [dock, bench, ...aisle], Fleet: fleet },
    w = {
      ID: "Dock",
      Mode: "Workshop",
      Time: 3000,
      Site: s,
      Market: { Jobs: [], Lots: [] },
    };
  const staff = Array.from({ length: 20 }, (_, i) => ({
    ID: i + 1,
    X: 1,
    Z: 9,
    Role: "Idle",
  }));
  staff[6] = { ID: 7, X: 31, Z: 9, Role: "Cart driver" };
  staff[7] = { ID: 8, X: 21, Z: 9, Role: "Forklift driver" };
  staff[14] = { ID: 15, X: 31, Z: 9, Role: "Shipping clerk", Specialist: true };
  staff[13] = { ID: 14, X: 5, Z: 9, Role: "Inventory clerk", Specialist: true };
  staff[19] = { ID: 20, X: 27, Z: 9, Role: "Test" };
  floor.layout(s.Layout);
  floor.traffic(fleet, w.Market);
  floor.update(staff, 0, s, w, 0);
  floor.locate(31, 9);
  await new Promise((resolve) =>
    requestAnimationFrame(() => requestAnimationFrame(resolve)),
  );
  const vehicles = scene.children.filter(
    (g) =>
      g.isGroup && g.visible && g.position.y === 0.08 && g.children[0]?.isMesh,
  );
  const body = scene.children.filter(
    (m) => m.isInstancedMesh && m.count === staff.length,
  );
  const errors = [];
  function boxes(i) {
    return body.map((m) => {
      const matrix = new T.Matrix4();
      m.getMatrixAt(i, matrix);
      m.geometry.computeBoundingBox();
      return m.geometry.boundingBox.clone().applyMatrix4(matrix);
    });
  }
  function check(label) {
    scene.updateMatrixWorld(true);
    vehicles.forEach((g, k) => {
      const deck = new T.Box3().setFromObject(g.children[0]);
      const person = boxes(6 + k);
      if (person.some((b) => deck.intersectsBox(b)))
        errors.push(label + " · driver through " + fleet[k].Kind);
      const feet = Math.min(...person.map((b) => b.min.y));
      if (Math.abs(feet - deck.max.y) > 0.025)
        errors.push(
          label + " · unsupported boots at " + feet + " vs " + deck.max.y,
        );
      const head = person
        .reduce((a, b) => (a.max.y > b.max.y ? a : b))
        .getCenter(new T.Vector3());
      if (
        !deck.containsPoint(head.setY(deck.max.y)) ||
        g.worldToLocal(head.clone()).x > 0
      )
        errors.push(label + " · driver away from controls");
      for (const i of [13, 14, 19])
        if (boxes(i).some((b) => deck.intersectsBox(b)))
          errors.push(label + " · " + staff[i].Role + " through deck");
    });
  }
  check("parked");
  fleet[0].Stage = "Travel";
  fleet[0].Lot = 1;
  w.Market.Lots = [{ Qty: 1 }];
  floor.traffic(fleet, w.Market);
  floor.update(staff, 0, s, w, 10);
  fleet[0].At = { X: 14, Z: 4 };
  staff[6] = { ...staff[6], X: 29 };
  w.Time++;
  floor.traffic(fleet, w.Market);
  floor.update(staff, 0, s, w, 10, [
    {
      From: { X: 15, Z: 4 },
      To: fleet[0].At,
      Worker: 7,
      Vehicle: "Cart",
      Start: 3000,
      End: 3001,
    },
  ]);
  check("moving");
  floor.update(staff, 0, s, w, 0);
  check("paused after pickup");
  fleet[0].At = { X: 13, Z: 4 };
  staff[6].X = 27;
  fleet[1].At = { X: 2, Z: 4 };
  staff[7].X = 5;
  w.Time += 60;
  floor.traffic(fleet, w.Market);
  floor.update(staff, 0, s, w, 0);
  check("beside operator and inventory clerk");
  w.Time++;
  const bend = [
    {
      Worker: 8,
      Vehicle: "Forklift",
      From: fleet[1].At,
      To: { X: 2, Z: 5 },
      In: { X: 1, Z: 0 },
      Start: w.Time,
      End: w.Time + 5,
      Brake: true,
    },
  ];
  for (let redraw = 0; redraw < 2; redraw++) {
    floor.traffic(fleet, w.Market);
    floor.update(staff, 0, s, w, 0, bend);
    check("paused at bend");
    if (Math.abs(vehicles[1].rotation.y + Math.PI / 4) > 0.001)
      errors.push("lost turn angle on redraw " + redraw);
  }
  return { errors, vehicles: vehicles.length, body: body.length };
}

const { outputFiles } = await build({
  stdin: {
    contents: `
import * as T from "three"
import {factory} from "./ui/factory.js"
window.run=()=>(${checkClearance.toString()})(T,factory)
`,
    resolveDir: process.cwd(),
  },
  bundle: true,
  write: false,
});
const browser = await chromium.launch({ channel: "msedge" });
try {
  const p = await browser.newPage({ viewport: { width: 640, height: 460 } });
  await p.setContent("<style>body{margin:0;overflow:hidden}</style>");
  await p.addScriptTag({ content: outputFiles[0].text });
  const result = await p.evaluate(() => window.run());
  assert.equal(result.vehicles, 2);
  assert(result.body >= 15);
  assert.deepEqual(result.errors, []);
  console.log("PASS driver and dock clearance at rest, moving and paused");
} finally {
  await browser.close();
}
