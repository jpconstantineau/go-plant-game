import assert from "node:assert/strict";
import { writeFileSync } from "node:fs";
export async function builder({ p, create, click, delay, shot }) {
  await create("Forge Quarter", "Factory");
  await click("#speed0");
  const icons = new Map();
  const groups = [];
  for (const group of await p.locator("#categories button").all()) {
    await group.click();
    const row = { title: await group.textContent(), tools: [] };
    groups.push(row);
    for (const entry of await p
      .locator("#palette button")
      .evaluateAll((list) =>
        list.map((b) => [b.dataset.tool, b.querySelector("img").src]),
      )) {
      assert(entry[1].startsWith("data:image/png"));
      icons.set(...entry);
      row.tools.push(entry);
    }
  }
  assert.equal(icons.size, 51);
  assert.equal(new Set(icons.values()).size, 51);
  writeFileSync("test-results/toolbox.json", JSON.stringify(groups));
  await p.locator("#categories button").first().click();
  await shot("toolbox-catalog");
  await click("#plan");
  await click("#addBay");
  const { width, height } = await p.locator("#scene canvas").boundingBox();
  const cell = height / 20;
  async function tile(x, z) {
    const u = width / 2 + (x + 0.5 - 8) * cell,
      v = height / 2 + (z + 0.5 - 4.5) * cell;
    await p.mouse.move(u, v);
    await p.waitForFunction(
      (at) => document.querySelector("#buildHint").innerText.includes(at),
      x + ", " + z,
    );
    await p.mouse.click(u, v);
  }
  await tile(7, 8);
  await p.waitForFunction(() =>
    document.querySelector("#buildingNote").textContent.includes("reserved"),
  );
  await p.selectOption("#demandProduct", "compact-rad");
  assert.match(await p.innerText("#needs"), /Tank crimper/);
  await click('#needs [data-tool="Tank crimper"]');
  await tile(7, 8);
  await p.waitForSelector('[data-station="Tank crimper"]');
  await click('#needs [data-tool="Leak test"]');
  await tile(9, 8);
  await p.waitForSelector('[data-station="Leak test"]');
  assert.equal(await p.locator("#signs span:visible").count(), 0);
  await shot("toolbox-plan");
  await click("#home");
  await click("#speed60");
  await p.waitForFunction(
    () =>
      document.querySelector("#shopOrders").textContent.includes("radiator"),
    undefined,
    { timeout: 30000 },
  );
  await click("#speed10");
  await shot("toolbox-floor");
  await click("#speed0");
  // Advance using the same public session as the game. Catch both normal
  // operation and a maintenance stop in a deterministic two-shift run.
  const seen = await p.evaluate(async () => {
    const { Call } = await import("/wails/runtime.js");
    const api = "github.com/jpconstantineau/go-plant-game/plant.Session.";
    let v = await Call.ByName(api + "Snapshot");
    const seen = {};
    for (let i = 0; i < 110; i++) {
      const { ID, Revision, Time } = v.World;
      v = await Call.ByName(api + "Apply", {
        ID,
        Revision,
        Kind: "Advance",
        Value: Time + 300,
      });
      const state = v.World.Site.Layout.some((a) => a.RepairLeft > 0)
        ? "repair"
        : v.Machines.some((a) => a.Running > 0)
          ? "running"
          : "idle";
      if (!seen[state]) seen[state] = v.World.Time;
      if (seen.repair && seen.running && state === "repair") break;
    }
    return seen;
  });
  assert(seen.running && seen.repair, JSON.stringify(seen));
  await delay(380);
  await shot("toolbox-maintenance");
  await click("#toggleLabels");
  await p.waitForSelector("#signs span:visible");
  await click("#toggleLabels");
  await click("#leave");
  await p.waitForSelector("#library");
  console.log(
    "PASS powered bay, demand picks, exact placement, orders and optional labels",
  );
}
