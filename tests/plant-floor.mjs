import assert from "node:assert/strict";
export async function siteTest(
  { p, click, create, shot, delay },
  loop = false,
) {
  await create(loop ? "Return loop" : "Empty site", "Greenfield");
  await click("#speed0");
  await click("#plan");
  const { width, height } = await p.locator("#scene canvas").boundingBox();
  let turn = 0;
  async function build(button, x, z, r) {
    while (turn !== r) {
      await click("#rotateTool");
      turn = (turn + 1) % 4;
    }
    await click(button);
    const u = width / 2 + ((x - 7.5) * height) / 20,
      v = height / 2 + ((z - 4) * height) / 20;
    await p.mouse.move(u, v);
    await p.waitForFunction(
      (at) => document.querySelector("#buildHint").innerText.includes(at),
      x + ", " + z,
    );
    assert(
      !(await p
        .locator("#buildHint")
        .evaluate((e) => e.classList.contains("invalid"))),
      await p.innerText("#buildHint"),
    );
    await p.mouse.click(u, v);
    await p.waitForSelector("#buildHint", { state: "hidden" });
  }
  if (loop) {
    for (const [x, z, r, n] of [
      [0, 4, 3, 10],
      [10, 4, 3, 1],
      [10, 5, 0, 3],
      [9, 7, 1, 10],
    ]) {
      await p.selectOption(
        "#aisleWidth",
        z === 4 && x === 10 ? "single" : "two",
      );
      await p.fill("#runSize", String(n));
      await build("#addAisle", x, z, r);
    }
    for (const [name, x, z, r] of [
      ["Truckdock", 0, 3, 0],
      ["Receiving", 0, 5, 2],
      ["Shipping", 0, 6, 0],
      ["Forklift", 2, 5, 2],
      ["Cart", 4, 6, 0],
      ["Raw", 9, 8, 2],
      ["Manualassembly", 7, 8, 2],
      ["Finished", 2, 8, 2],
    ]) {
      await build("#build" + name, x, z, r);
    }
    await p.selectOption("#shopTool", "Test");
    await build("#placeMachine", 4, 8, 2);
    const advance = async (time) =>
      p.evaluate(async (time) => {
        const { Call } = await import("/wails/runtime.js");
        const api = "github.com/jpconstantineau/go-plant-game/plant.Session.";
        const {
          World: { ID, Revision },
        } = await Call.ByName(api + "Snapshot");
        const v = await Call.ByName(api + "Apply", {
          ID,
          Revision,
          Kind: "Advance",
          Value: time,
        });
        return [v.World.Site.Fleet[1].Reason, v.World.Market.Jobs[0]?.Depart];
      }, time);
    assert.match((await advance(3400))[0], /widen corner/);
    await delay(450);
    await shot("loop-blocked");
    await p.fill("#runSize", "1");
    await p.selectOption("#aisleWidth", "widen");
    await build("#addAisle", 10, 4, 2);
    assert((await advance(9800))[1]);
    await delay(500);
    await shot("loop-shipped");
    await click("#leave");
    console.log("PASS U-shaped floor, stopped load, corner upgrade, shipment");
    return;
  }
  await p.fill("#runSize", "16");
  await build("#addAisle", 0, 4, 3);
  await build("#buildTruckdock", 0, 3, 0);
  await build("#buildManualassembly", 6, 3, 0);
  await p.selectOption("#shopTool", "Test");
  await build("#placeMachine", 10, 3, 0);
  await build("#buildWall", 4, 3, 0);
  for (const [name, x] of [
    ["Receiving", 0],
    ["Raw", 2],
    ["Cart", 3],
    ["WIPrack", 5],
    ["Forklift", 8],
    ["Finished", 13],
    ["Shipping", 15],
  ])
    await build("#build" + name, x, 5, 2);
  await shot("empty-plan");
  const result = await p.evaluate(async () => {
    const { Call } = await import("/wails/runtime.js");
    const api = "github.com/jpconstantineau/go-plant-game/plant.Session.";
    const {
      World: { ID, Revision, Time },
    } = await Call.ByName(api + "Snapshot");
    const v = await Call.ByName(api + "Apply", {
      ID,
      Revision,
      Kind: "Advance",
      Value: Time + 7200,
    });
    return v.World.Market.Jobs[0]?.Depart;
  });
  assert(result, "No shipment");
  await delay(500);
  await p.mouse.click(width / 2 - height / 20, height / 2 - height / 20);
  await p.waitForSelector("#assetCard");
  assert.match(await p.innerText("#assetName"), /Assembly/i);
  await shot("site-stats");
  await click("#home");
  await click("#speed10");
  await delay(1200);
  await click("#speed0");
  await shot("site-ready");
  await click("#leave");
  console.log(
    "PASS bare floor through truck, manual assembly, WIP, test, warehouse and shipment",
  );
}
export async function spillTest({ p, create, click, shot, delay }) {
  await p.waitForSelector("#library");
  await create("Aisle pressure", "Factory");
  await click("#speed0");
  const sample = await p.evaluate(async () => {
    const { Call } = await import("/wails/runtime.js");
    const api = "github.com/jpconstantineau/go-plant-game/plant.Session.";
    let v = await Call.ByName(api + "Snapshot");
    async function command(Kind, Value, Tool) {
      const { ID, Revision } = v.World;
      v = await Call.ByName(api + "Apply", { ID, Revision, Kind, Value, Tool });
    }
    for (const tool of [
      "WIP rack",
      "Tank crimper",
      "Leak test",
      "Wire stripper",
      "Terminal crimper",
      "Electrical test",
      "Assembly",
      "Test",
    ])
      await command("Build", 0, tool);
    while (v.World.Time < 54000) {
      await command("Advance", v.World.Time + 300, "");
      const a = v.World.Site.Layout.find((a) => a.SpillQty > 0);
      if (a) return [v.World.Time, a.SpillLot, a.SpillQty];
    }
  });
  assert(sample, "did not observe spill");
  await p.waitForSelector('#batchFlow [data-step="spill"]');
  await click('#batchFlow [data-step="spill"]');
  await delay(500);
  assert.match(await p.innerText("#trafficTitle"), /spill/i);
  await shot("aisle-spill");
  await click("#leave");
  console.log("PASS visible WIP spill", sample);
}
export async function inspectFloor({ p, click, delay, shot }) {
  await click("#plan");
  const { width, height } = await p.locator("#scene canvas").boundingBox();
  const positions = () =>
    p.evaluate(() =>
      [
        "#trafficTitle",
        "#shopNews",
        "#shopCause",
        "#shopOrders",
        "#flowPanel",
      ].map((k) => document.querySelector(k).getBoundingClientRect().top),
    );
  await delay(300);
  await p.mouse.click(width / 2 + (3 * height) / 20, height / 2 - height / 20);
  await p.waitForSelector("#assetCard");
  assert.match(await p.innerText("#assetName"), /Assembly/i);
  assert.match(await p.innerText("#assetStats"), /blocked/);
  const stations = await p.evaluate(async () => {
    const { Call } = await import("/wails/runtime.js");
    const { World: w } = await Call.ByName(
      "github.com/jpconstantineau/go-plant-game/plant.Session.Snapshot",
    );
    return w.Site.Layout.filter((a) =>
      w.Portfolio.Tools.includes(a.Unit || a.Kind),
    );
  });
  let checked = 0;
  for (const a of stations) {
    const x = width / 2 + ((a.X + a.Width / 2 - 8) * height) / 20,
      y = height / 2 + ((a.Z + a.Depth / 2 - 4.5) * height) / 20;
    if (
      !(await p.evaluate(
        ([x, y]) => document.elementFromPoint(x, y)?.tagName === "CANVAS",
        [x, y],
      ))
    )
      continue;
    await p.mouse.click(x, y);
    assert.equal(
      await p.locator("#assetName").textContent(),
      (a.Unit || a.Kind) + " · " + a.X + ", " + a.Z,
    );
    checked++;
  }
  assert(checked >= 5);
  console.log("Atlas Works serials inspected", checked);
  const before = await positions();
  await click("#speed10");
  await delay(1900);
  await click("#speed0");
  assert.deepEqual(await positions(), before);
  await shot("atlas-stats");
  await click("#closeAsset");
  await click("#home");
  console.log("PASS Atlas machine ray pick and steady right rail");
}
