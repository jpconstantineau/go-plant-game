import { siteTest, spillTest, inspectFloor } from "./plant-floor.mjs";
import { builder } from "./builder.mjs";
import { measure } from "./qualification.mjs";
import { createServer } from "node:http";
import { chromium } from "playwright";
import { spawn, execFileSync } from "node:child_process";
import { copyFileSync, writeFileSync, mkdtempSync, mkdirSync } from "node:fs";
import { tmpdir } from "node:os";
import { basename, join } from "node:path";
import assert from "node:assert/strict";
const dir = mkdtempSync(join(tmpdir(), "plant-play-"));
mkdirSync("test-results", { recursive: true });
if (process.env.SHOWCASE)
  copyFileSync(process.env.SHOWCASE, join(dir, basename(process.env.SHOWCASE)));
const port = 10000 + Math.floor(Math.random() * 40000);
const proc = spawn("bin/Playtest.exe", [], {
  env: {
    ...process.env,
    PLANT_SAVES: dir,
    PLAY_PROFILE: join(dir, "profile"),
    PLAY_PORT: String(port),
  },
  windowsHide: true,
});
proc.on("exit", (code) => console.log("exit", code));
proc.stderr.pipe(process.stderr);
proc.stdout.pipe(process.stdout);
let browser,
  p,
  errors = [];
const delay = (ms) => new Promise((r) => setTimeout(r, ms));
const shot = (name) => p.screenshot({ path: "test-results/" + name + ".png" });
try {
  for (let i = 0; i < 20 && !browser && proc.exitCode === null; i++) {
    await delay(200);
    try {
      browser = await chromium.connectOverCDP("http://127.0.0.1:" + port);
    } catch (e) {
      if (i === 10) console.log(e.message);
    }
  }
  assert(browser, "WebView2 debugging connection failed");
  for (let i = 0; i < 50 && !p; i++) {
    p = browser.contexts()[0]?.pages()[0];
    await delay(100);
  }
  p.on("response", (r) => {
    if (r.status() > 399) console.log(r.url());
  });
  p.on("pageerror", (e) => errors.push(e.message));
  p.on("console", (m) => {
    if (m.type() === "error") console.log(m.text());
  });
  p.setDefaultTimeout(5000);
  const click = (s) => p.locator(s).click();
  async function create(name, site = "Shell") {
    await p.fill("#name", name);
    await p.selectOption("#site", site);
    await click("form .primary");
    await p.waitForSelector("#title");
    assert.equal(await p.innerText("#title"), name);
    if (site === "Shell")
      assert.doesNotMatch(await p.innerText("output"), /TypeError/);
  }
  await p.waitForSelector("#name");
  if (process.env.SHOWCASE) {
    const saved = p
      .locator(".saveRow")
      .filter({ hasText: "Atlas Works · 120 halls" });
    await saved.getByText("Map", { exact: true }).click();
    await p.waitForSelector("#mapCanvas rect");
    assert.equal(await p.locator("#mapHall option").count(), 120);
    await p.selectOption("#mapHall", "119");
    assert((await p.locator("#mapCanvas rect").count()) > 10);
    await shot("atlas-preview");
    await click("#mapView .dismiss");
    await saved.getByText("Delete", { exact: true }).click();
    await click("#removeView button:first-child");
    assert.equal(await saved.count(), 1);
    await saved.getByText("Delete", { exact: true }).click();
    await click("#removeSave");
    await click("#archive summary");
    assert.equal(await saved.count(), 0);
    await click("#deletedPlants button");
    await saved.getByText("Map", { exact: true }).click();
    await click("#openMap");
    await p.waitForSelector("#hallPicker");
    await p.selectOption("#hallPicker", "0");
    await click("#nextHall");
    await p.waitForFunction(
      () =>
        document.querySelector("#hallTitle").textContent === "Hall 2 of 120",
    );
    await click("#prevHall");
    await p.waitForFunction(
      () =>
        document.querySelector("#hallTitle").textContent === "Hall 1 of 120",
    );
    console.log(
      "PASS Atlas Works map, cancel, delete, restore and both hall directions",
    );
    await p.waitForSelector("#allLines");
    assert.match(await p.innerText("#clock"), /Paused/);
    await delay(350);
    await shot("atlas-floor");
    await click("#allLines");
    assert((await p.locator("#lineCards button.running").count()) >= 65);
    console.log(await p.innerText("#boardTitle"));
    await delay(400);
    await shot("atlas-board");
    await p.locator("#lineCards button.running").first().click();
    await p.waitForSelector("#lineBoard", { state: "hidden" });
    await delay(300);
    await shot("atlas-batch");
    await click("#home");
    await p.selectOption("#hallPicker", "0");
    await p.waitForFunction(
      () => document.querySelector("#hallTitle").innerText === "Hall 1 of 120",
    );
    await delay(350);
    await shot("atlas-hub");
    await inspectFloor({ p, click, delay, shot });
    await click("#speed10");
    await delay(2300);
    await click("#speed0");
    assert.deepEqual(errors, []);
    await click("#leave");
    await p.waitForSelector("#library");
    console.log("PASS Atlas Works load, inspect, run, close");
  } else if (process.env.LOOP) {
    await siteTest({ p, click, create, shot, delay }, true);
    assert.deepEqual(errors, []);
  } else if (process.env.BARE) {
    await siteTest({ p, click, create, shot, delay });
    await spillTest({ p, create, click, delay, shot });
    assert.deepEqual(errors, []);
  } else if (process.env.BUILDER) {
    await builder({ p, create, click, delay, shot });
    assert.deepEqual(errors, []);
  } else if (process.env.QUALIFY) {
    await measure({ p, create, click, delay, shot, proc, browser });
    assert.deepEqual(errors, []);
  } else {
    for (const [site, length] of Object.entries({
      Busy: 5,
      Kits: 3,
      Cheap: 2,
      Holiday: 5,
      Second: 5,
    })) {
      for (const policy of [0, 2, 1]) {
        const name = site + " rescue " + policy;
        await create(name, site);
        await p.selectOption("#Strategy", String(policy));
        await delay(180);
        for (let shift = 1; shift <= length; shift++) {
          await click("#nextShift");
          await p.waitForSelector('#period[data-count="' + shift + '"]');
          assert.match(
            await p.innerText("#comparison"),
            new RegExp("Through shift " + shift + " · vs original"),
          );
          if (policy === 0)
            assert.match(
              await p.innerText("#comparison"),
              /0 shipped · 0 queue min/,
            );
          if (shift === 1 && site === "Kits" && policy === 0) {
            await click("#leave");
            await p.waitForSelector("#library");
            await p.locator("#list").getByText(name, { exact: true }).click();
            await p.waitForSelector("#title");
          }
        }
        const result = await p.innerText("#verdict");
        console.log(site, policy, result.split("\n")[0]);
        assert(result.startsWith(policy === 1 ? "Passed" : "Failed"), result);
        if (policy === 1) await shot("rescue-" + site);
        if (site === "Busy" && policy === 1) {
          await click("#export");
          await p.waitForSelector("output");
        }
        await click("#leave");
        await p.waitForSelector("#library");
        if (site === "Busy" && policy === 1) {
          await p.getByText(name + " · Sandbox", { exact: true }).click();
          await p.waitForSelector("#title");
          await click("#nextShift");
          await p.waitForFunction(() =>
            document.querySelector("#clock").innerText.includes("Day 6"),
          );
          assert.equal(await p.innerText("#verdict"), result);
          await click("#leave");
          await p.waitForSelector("#library");
        }
      }
    }
    assert.equal(
      await p
        .locator('#site option[value="Portfolio"], #catalog, #choose')
        .count(),
      0,
    );
    await builder({ p, create, click, delay, shot });
    await create("Forge", "Factory");
    await click("#speed0");
    await p.selectOption("#shopTool", "Tank crimper");
    assert.match(await p.innerText("#shopFit"), /Radiators.*Leak test/);
    await click("#buyMachine");
    await p.selectOption("#shopTool", "Leak test");
    await click("#buyMachine");
    await click("#campus summary");
    await click("#copyHall");
    await p.waitForFunction(
      () => document.querySelector("#hallPicker").options.length === 2,
    );
    await p.selectOption("#hallPicker", "1");
    await p.waitForFunction(
      () => document.querySelector("#hallTitle").textContent === "Hall 2 of 2",
    );
    assert.match(await p.innerText("#shopAssets"), /Tank crimper/);
    await click("#leave");
    await p.waitForSelector("#library");
    await create("District", "Campus");
    await p.waitForFunction(
      () => document.querySelector("#hallPicker").options.length === 120,
    );
    await p.waitForFunction(
      () =>
        /3,0\d+ on duty/.test(
          document.querySelector("#campusTotals").textContent,
        ),
      undefined,
      { timeout: 32000 },
    );
    await p.selectOption("#hallPicker", "19");
    await p.waitForFunction(
      () =>
        document.querySelector("#hallTitle").textContent === "Hall 20 of 120",
    );
    await p.waitForFunction(
      () =>
        / [1-9]\d* shipped/.test(
          document.querySelector("#campusTotals").textContent,
        ),
      undefined,
      { timeout: 180000 },
    );
    await click("#speed0");
    console.log("Campus", await p.innerText("#campusTotals"));
    await shot("campus");
    await click("#leave");
    await p.waitForSelector("#library");
    await create("Foundry", "Workshop");
    await p.waitForSelector("#salesSignal");
    assert.match(await p.innerText("#salesSignal"), /Brookside Water/);
    await p.selectOption("#shopTool", "Grinder");
    assert.match(await p.innerText("#shopFit"), /Pumps/);
    assert.match(await p.innerText("#shopFit"), /Geared drives/);
    await click("#inbox summary");
    assert.match(await p.innerText("#inquiries"), /Saw.*Grinder/);
    await click("#inbox summary");
    await p.waitForFunction(() =>
      document.querySelector("#clock").textContent.includes("60×"),
    );
    for (const sel of [
      "#team",
      "#choose",
      "#marketPolicy",
      "#jump",
      "#breaks",
      "#approve",
      "#RepeatPolicy",
      "#lesson",
    ])
      assert.equal(await p.isVisible(sel), false, sel);
    await p.waitForFunction(
      () =>
        document.querySelector("#shopOrders").innerText.includes("Seal kit") &&
        document.querySelector("#shopCause").innerText.includes("Unloading"),
      null,
      { timeout: 12000 },
    );
    await click("#speed0");
    await p.waitForFunction(() =>
      document.querySelector("#clock").innerText.includes("Paused"),
    );
    await shot("receiving-door");
    for (const tool of [
      "Saw",
      "Saw",
      "Grinder",
      "Grinder",
      "Dispatch rack",
      "Maintenance bay",
      "Assembly",
      "Transfer belt",
    ]) {
      const count = await p.locator("#shopAssets>div").count();
      await p.selectOption("#shopTool", tool);
      await click("#buyMachine");
      await p.waitForFunction(
        (n) => document.querySelectorAll("#shopAssets>div").length === n + 1,
        count,
      );
    }
    assert.match(await p.innerText("#shopAssets"), /Grinder #2/);
    await shot("parallel-build");
    await click("#speed60");
    await p.waitForFunction(
      () =>
        document.querySelector("#life").innerText.includes("Standard pump") &&
        document.querySelector(
          '#shopAssets button[aria-label="Remove Grinder"]',
        ) !== null,
      null,
      { timeout: 15000 },
    );
    await p.waitForFunction(
      () =>
        document.querySelector("#crewUse").innerText.includes("1 hand bench"),
      null,
      { timeout: 12000 },
    );
    await p.selectOption("#shopTool", "Grinder");
    await p.waitForFunction(
      () =>
        document.querySelector("#capacity").textContent.includes("2 running"),
      null,
      { timeout: 30000 },
    );
    assert.match(await p.innerText("#shopOrders"), /4 shared spaces/);
    await shot("parallel-run");
    await click("#speed0");
    await p.waitForFunction(() =>
      document.querySelector("#clock").innerText.includes("Paused"),
    );
    await click("#switch");
    await p.waitForSelector("#line h2");
    assert.match(await p.innerText("#line"), /Saw(?: #2)? → Grinder/i);
    assert.match(await p.innerText("#line"), /Raw → Saw/i);
    assert.match(await p.innerText("#line"), /Transfer belt · Powered/i);
    assert.match(
      await p.innerText("#line"),
      /Atlas Components [12].*gate.*received.*return/i,
    );
    await shot("physical-moves");
    await click("#switch");
    await p.locator('#shopAssets button[aria-label="Remove Grinder"]').click();
    await p.waitForFunction(() =>
      document.querySelector("#shopAssets").textContent.includes("Draining"),
    );
    assert.match(await p.innerText("#shopAssets"), /Grinder #2/);
    await click("#leave");
    await p.waitForSelector("#library");
    await p.locator("#list").getByText("Foundry", { exact: true }).click();
    await p.waitForSelector("#title");
    assert.match(await p.innerText("#clock"), /Paused/);
    assert.match(await p.innerText("#shopAssets"), /Draining/);
    await click("#leave");
    await p.waitForSelector("#library");
    console.log("PASS autonomous workshop, building and drain across reopen");
    const portfolioCases = [
      "pump",
      "heavy-pump",
      "drive",
      "heavy-drive",
      "wall",
      "floor",
      "service",
      "bench",
      "desk",
      "workstation",
      "strip",
      "panel",
      "table",
      "pedestal",
      "sealer",
      "labeler",
      "commuter",
      "cargo",
      "shelf",
      "rack",
    ];
    // Exercise legacy managed saves without exposing the retired product picker.
    const managed = [...portfolioCases, "mix"];
    await p.evaluate(async (codes) => {
      const { Call } = await import("/wails/runtime.js");
      const api = "github.com/jpconstantineau/go-plant-game/plant.Session.";
      for (const code of codes) {
        await Call.ByName(
          api + "Create",
          "Plant " + code,
          "Plant:" + (code === "mix" ? "Pumps,drive" : code),
        );
        await Call.ByName(api + "Close");
      }
    }, managed);
    await p.reload();
    await p.waitForSelector("#library");
    for (const code of managed) {
      await p
        .locator("#list")
        .getByText("Plant " + code, { exact: true })
        .click();
      await p.waitForSelector("#title");
      await click("#template");
      await p.waitForFunction(
        () => !document.querySelector("#price").textContent.startsWith("$0.00"),
      );
      await p.selectOption("#team", "9");
      await p.waitForTimeout(180);
      await click("#approve");
      await p.waitForFunction(() =>
        document.querySelector("#progress").textContent.includes("Approved"),
      );
      const opts = {
        pump: { Vehicle: 1, Staging: 1, Retire: 1, Focus: 1, Research: 30 },
        drive: { Vehicle: 4, Staging: 4, Retire: 2 },
        table: { Balance: 1 },
        panel: { Driver: 30, Technicians: 2 },
        rack: { Staging: 24 },
      };
      for (const [name, val] of Object.entries(opts[code] || {})) {
        await p.selectOption("#" + name, String(val));
        await delay(210);
        assert.equal(await p.inputValue("#" + name), String(val));
      }
      for (const n of [60, 150]) {
        await click("#to" + n);
        await p.waitForFunction(
          (i) => document.querySelector("#to" + i).disabled,
          n,
        );
        if (n === 60 && code === "pump") {
          await click("#insights");
          await click("#rule");
          await p.selectOption("#WIP", "8");
          await delay(240);
          assert.equal(await p.inputValue("#WIP"), "8");
        }
        if (n === 60 && ["wall", "table", "rack"].includes(code))
          await shot(code);
      }
      await click("#switch");
      await p.waitForSelector("#line h2");
      console.log(code, await p.innerText("#line h2"));
      if (code === "mix") {
        await shot("portfolio-mix");
        assert.match(await p.innerText("#line h2"), /3 \/ 3 on time/);
        await click("#switch");
        await p.evaluate(async () => {
          const { Call } = await import("/wails/runtime.js");
          const api = "github.com/jpconstantineau/go-plant-game/plant.Session.";
          const {
            World: { ID, Revision },
          } = await Call.ByName(api + "Snapshot");
          await Call.ByName(api + "Apply", {
            ID,
            Revision,
            Kind: "Products",
            Tool: "Pumps,drive,wall",
          });
        });
        await p.waitForFunction(() =>
          document
            .querySelector("#grant")
            .textContent.includes("3600 restricted"),
        );
        await click("#approve");
        await p.waitForFunction(() =>
          document.querySelector("#progress").textContent.includes("Approved"),
        );
        await click("#to200");
        await p.waitForFunction(() =>
          document.querySelector("#grant").textContent.includes("3600 applied"),
        );
      } else assert.match(await p.innerText("#line h2"), /1 \/ 1 on time/);
      if (code === "pump") {
        assert.match(await p.innerText("#nextOffer"), /1 unit .*\$64.00/);
        for (const val of ["1", "2"]) {
          await p.selectOption("#RepeatPolicy", val);
          await p.waitForFunction(
            (v) => document.querySelector("#RepeatPolicy").value === v,
            val,
          );
          await delay(210);
          assert.match(await p.innerText("#nextOffer"), /2 units .*\$128.00/);
        }
        await click("#nextChange");
        await p.waitForFunction(() =>
          document.querySelector("#promise").innerText.includes("0/2"),
        );
        await click("#locateOrder");
        await shot("repeat-order");
        await click("#leave");
        await p.waitForSelector("#library");
        await p
          .locator("#list")
          .getByText("Plant pump", { exact: true })
          .click();
        await p.waitForSelector("#title");
        assert.equal(await p.inputValue("#RepeatPolicy"), "2");
        assert.match(await p.innerText("#promise"), /0\/2/);
        await click("#nextChange");
        await p.waitForFunction(() =>
          document.querySelector("#promise").innerText.includes("In transit"),
        );
        await click("#nextChange");
        await p.waitForFunction(() =>
          document.querySelector("#promise").innerText.includes("1/2"),
        );
        assert.match(await p.innerText("#nextOffer"), /2 units/);
        assert.doesNotMatch(await p.innerText("#promise"), /fee earned/);
        await click("#nextChange");
        await p.waitForFunction(() =>
          document.querySelector("#promise").innerText.includes("In transit"),
        );
        await click("#nextChange");
        await p.waitForFunction(() =>
          document.querySelector("#promise").innerText.includes("2/2"),
        );
        assert.match(await p.innerText("#nextOffer"), /4 units .*\$256.00/);
        assert.match(await p.innerText("#promise"), /fee earned/);
        await shot("repeat-delivery");
      }
      await click("#leave");
      await p.waitForSelector("#library");
    }
    for (const name of ["Orion", "River & Co."]) {
      await create(name);
      await click("#leave");
      await p.waitForSelector("#library");
    }
    await p.getByText("Orion", { exact: true }).click();
    await p.waitForSelector("#title");
    assert.match(await p.innerText("#clock"), /Paused/);
    assert.equal(await p.innerText("#person"), "Elena Silva");
    await click("#save");
    await p.waitForSelector("output");
    assert.match(await p.innerText("output"), /saved/);
    await click("#export");
    await p.waitForFunction(() =>
      document.querySelector("output").textContent.includes(".sqlite"),
    );
    await shot("plant");
    await click("#leave");
    await p.waitForSelector("#library");
    console.log("PASS two saves and paused reopen");
    await create("Tooling", "Bay");
    await p.waitForSelector("canvas");
    await click("#plan");
    await click("#walls");
    await p.mouse.click(600, 410);
    const selection = await p.innerText("#picked");
    assert(selection);
    await click("#plan");
    assert.equal(await p.innerText("#picked"), selection);
    await p.mouse.wheel(0, -200);
    await p.mouse.move(540, 310);
    await p.mouse.down();
    await p.mouse.move(610, 338, { steps: 6 });
    await p.mouse.up();
    await p.mouse.down({ button: "right" });
    await p.mouse.move(630, 338, { steps: 4 });
    await p.mouse.up({ button: "right" });
    await click("#home");
    await shot("bay");
    await p.selectOption("#breaks", "15");
    await p.waitForFunction(() =>
      document.querySelector("#duty").textContent.includes("Planned"),
    );
    for (const speed of [1, 10, 60]) {
      await click("#speed" + speed);
      await delay(1250);
      await click("#speed0");
      await p.waitForFunction(() =>
        document.querySelector("#clock").textContent.includes("Paused"),
      );
    }
    await click("#leave");
    await p.waitForSelector("#library");
    console.log("PASS camera and shift controls");
    await create("East Annex", "Hall");
    await p.waitForSelector("#follow");
    assert.equal(await p.locator("#follow option").count(), 500);
    await p.evaluate(() => {
      window.samples = [];
      let start = performance.now();
      function frame(t) {
        if (t > start) window.samples.push(t - start);
        start = t;
        requestAnimationFrame(frame);
      }
      requestAnimationFrame(frame);
    });
    await click("#speed60");
    await delay(2600);
    await p.selectOption("#follow", "499");
    assert.equal(await p.innerText("#person"), "Operator 500");
    await delay(800);
    await shot("following");
    await click("#home");
    await p.evaluate(() => {
      window.delays = [];
      document.querySelector("canvas").addEventListener(
        "pointerup",
        (e) => {
          requestAnimationFrame(() =>
            window.delays.push(performance.now() - e.timeStamp),
          );
        },
        true,
      );
    });
    for (let i = 0; i < 20; i++) await p.mouse.click(620 + i, 420);
    await delay(900);
    const picks = await p.evaluate(() => window.delays);
    assert.equal(picks.length, 20);
    await click("#speed0");
    await p.waitForFunction(() =>
      document.querySelector("#clock").textContent.includes("Paused"),
    );
    const state = await p.evaluate(async () => {
      const { Call } = await import("/wails/runtime.js");
      return Call.ByName(
        "github.com/jpconstantineau/go-plant-game/plant.Session.Snapshot",
      );
    });
    const times = await p.evaluate(() => window.samples);
    const pct = (a, q) =>
      a.sort((a, b) => a - b)[Math.floor(a.length * q)].toFixed(2);
    console.log({
      seconds: state.World.Time,
      bytes: JSON.stringify(state).length,
      frames: times.length,
      frameP50: pct(times, 0.5),
      frameP95: pct(times, 0.95),
      pickP95: pct(picks, 0.95),
      rate: (state.World.Time * 1000) / times.reduce((a, b) => a + b),
    });
    assert.equal(state.Speed, 0);
    const file = join(dir, "play.json");
    writeFileSync(file, JSON.stringify(state));
    execFileSync(
      "go",
      ["test", "./plant", "-count=1", "-run", "TestHall", "-v"],
      { stdio: "inherit", env: { ...process.env, PLAY_STATE: file } },
    );
    await shot("hall");
    await click("#leave");
    await p.waitForSelector("#library");
    console.log("PASS full hall resume and headless comparison");
    const advance = async (n) => {
      await click("#to" + n);
      await p.waitForFunction(
        (i) => document.querySelector("#to" + i).disabled,
        n,
      );
    };
    await create("Harbor Works");
    await p.waitForSelector("#lesson");
    await click("#help");
    assert(!(await p.isVisible("#lesson")));
    await click("#help");
    await click("#focusLesson");
    assert.match(await p.innerText("#exposure"), /768.00/);
    await click("#plan");
    await p.selectOption("#tool", "Saw");
    await click("#rotate");
    await p.mouse.click(680, 427);
    await p.waitForFunction(() =>
      document.querySelector("#price").textContent.includes("600.00"),
    );
    await click("#undo");
    await p.waitForFunction(() =>
      document.querySelector("#price").textContent.startsWith("$0.00"),
    );
    await p.selectOption("#tool", "Inspect");
    await click("#template");
    await p.waitForFunction(() =>
      document.querySelector("#price").textContent.includes("6200.00"),
    );
    await shot("draft");
    await click("#clear");
    await p.waitForFunction(() =>
      document.querySelector("#price").textContent.startsWith("$0.00"),
    );
    await click("#template");
    await p.waitForFunction(() =>
      document.querySelector("#price").textContent.includes("6200.00"),
    );
    await click("#approve");
    await p.waitForFunction(() =>
      document.querySelector("#progress").textContent.includes("Approved"),
    );
    await advance(1);
    assert.match(await p.innerText("#warning"), /installer/);
    await p.selectOption("#team", "9");
    await p.waitForTimeout(300);
    await advance(10);
    await click("#leave");
    await p.locator("#list").getByText("Harbor Works", { exact: true }).click();
    await p.waitForSelector("#title");
    await advance(30);
    await shot("commissioned");
    await advance(60);
    await click("#switch");
    await shot("flow");
    await advance(120);
    await advance(200);
    await p.waitForFunction(
      () =>
        document.querySelector("#line h2")?.textContent === "12 / 12 delivered",
    );
    await p.locator("#line button").getByText("Cash").click();
    assert.match(await p.innerText("#line"), /Dispatch/i);
    await click("#switch");
    await click("#leave");
    await p.waitForSelector("#library");
    console.log(
      "PASS empty shell through commissioning, restore, payroll and delivery",
    );
    await create("Lab Trial");
    await click("#template");
    await p.waitForFunction(() =>
      document.querySelector("#price").textContent.includes("6200"),
    );
    await p.selectOption("#team", "9");
    await delay(180);
    await click("#approve");
    await p.waitForFunction(() =>
      document.querySelector("#progress").textContent.includes("Approved"),
    );
    await advance(30);
    await p.selectOption("#Research", "5");
    await delay(200);
    await advance(60);
    assert.match(await p.innerText("#lab"), /Budget exhausted/);
    await p.selectOption("#Research", "30");
    await delay(200);
    await advance(90);
    await click("#upgrade");
    await delay(200);
    await advance(150);
    assert.match(await p.innerText("#lab"), /Revision 2/);
    await click("#leave");
    await p.waitForSelector("#library");
    await create("Dock Trial");
    const policy = async (id, n) => {
      const revision = () =>
        p.evaluate(async () => {
          const { Call } = await import("/wails/runtime.js");
          return (
            await Call.ByName(
              "github.com/jpconstantineau/go-plant-game/plant.Session.Snapshot",
            )
          ).World.Revision;
        });
      const start = await revision();
      await p.selectOption(id, String(n));
      for (let i = 0; i < 50; i++) {
        if ((await revision()) > start) return;
        await delay(40);
      }
      assert.fail("Policy failed " + id);
    };
    await policy("#team", 1);
    await policy("#bayLimit", 10);
    await click("#template");
    await p.waitForFunction(() =>
      document.querySelector("#price").textContent.includes("6200.00"),
    );
    await click("#approve");
    await p.waitForFunction(() =>
      document.querySelector("#progress").textContent.includes("Approved"),
    );
    await advance(10);
    await policy("#team", 8);
    await advance(30);
    assert.match(await p.innerText("#stores"), /queued/);
    await policy("#bayLimit", 36);
    await policy("#supply0", 0);
    await advance(60);
    await click("#switch");
    assert.match(await p.innerText("#line"), /Electricity capacity/);
    await click("#switch");
    await policy("#supply0", 100);
    await policy("#supply1", 30);
    await policy("#supply2", 30);
    await policy("#supply3", 30);
    await policy("#lanes", 2);
    await advance(120);
    await advance(200);
    await click("#switch");
    assert.match(await p.innerText("#line h2"), /12 \/ 12 delivered/);
    await click("#leave");
    await p.waitForSelector("#library");
    console.log(
      "PASS limited bay, restored service, larger crossing and staffed line",
    );
    for (const choice of [0, 1, 2, 3, 4]) {
      await create("Trip " + choice, "Trip");
      if (choice) await policy("#TripPolicy", choice);
      await advance(25);
      assert(
        (await p.textContent("#line")).includes(
          "Assembled · " + (choice >= 3 ? 0 : choice === 1 ? 1 : 3) + " / 3",
        ),
      );
      await click("#leave");
      await p.waitForSelector("#library");
      if (choice >= 3) continue;
      const name = "Power and relief " + choice;
      await create(name, "Order42");
      if (choice) await policy("#Terms", choice);
      await advance(29);
      assert.equal(
        await p.innerText("#cash"),
        choice === 2 ? "$500.00" : "$700.00",
      );
      await click("#leave");
      await p.waitForSelector("#library");
      await p.locator("#list").getByText(name, { exact: true }).click();
      await p.waitForSelector("#title");
      assert.match(await p.innerText("#line"), /6 min left/i);
      await advance(60);
      assert.equal(
        await p.innerText("#cash"),
        choice === 1 ? "$900.00" : "$1,080.00",
      );
      assert.equal(
        await p.innerText("#line h2"),
        (choice === 1 ? 0 : 1) + " / 1 on time",
      );
      if (!choice) await shot("order42");
      await click("#leave");
      await p.waitForSelector("#library");
    }
    for (const [mode, options, total] of [
      ["Mixed", {}, 2],
      ["Scarcity", {}, 2],
      ["Release", { Kit: 1, WIP: 1 }, 2],
      ["Fleet", { Missing: 1 }, 6],
      ["Fleet", {}, 6],
      ["Packs", { Pack: 12, Delay: 1 }, 2],
      ["Packs", { Delay: 2 }, 2],
      ["Packs", { Reserve: 2, Express: 1 }, 2],
      ["Growth", { Growth: 60 }, 2],
      ["Growth", {}, 0],
      ["Growth", { Growth: 60, Exposure: 100 }, 0],
      ["Release", { WIP: 12, Stock: 1 }, 2],
      ["Cover", {}, 10],
      ["Cover", { Vendor: 0 }, 6],
      ["Priority", {}, 2],
      ["Priority", { FIFO: 1 }, 2],
      ["Priority", { Relief: 2 }, 2],
      ["Priority", { CartDelay: 2 }, 2],
      ["Rescue", {}, 24],
    ]) {
      await create("Business " + mode, mode);
      for (const [k, v] of Object.entries(options)) await policy("#" + k, v);
      await advance(17);
      if (mode === "Priority") {
        await advance(28);
        assert.equal(
          await p.innerText("#cash"),
          options.FIFO || options.CartDelay ? "$96.00" : "$196.00",
        );
        await advance(50);
        assert.equal(await p.innerText("#cash"), "$376.00");
        assert.equal(
          await p.innerText("#line h2"),
          (options.FIFO || options.CartDelay ? "1" : "2") + " / 2 on time",
        );
      } else {
        await advance(110);
        if (mode === "Rescue") {
          assert.equal(await p.innerText("#cash"), "$948.00");
          await advance(220);
          assert.equal(await p.innerText("#cash"), "$1,191.60");
          await advance(240);
        } else await advance(150);
      }
      const received = await p.evaluate(async () => {
        const { Call } = await import("/wails/runtime.js");
        const v = await Call.ByName(
          "github.com/jpconstantineau/go-plant-game/plant.Session.Snapshot",
        );
        return v.World.Market.Orders.reduce((n, o) => n + o.Received, 0);
      });
      console.log(mode, options, received);
      assert.equal(received, total);
      await click("#leave");
      await p.waitForSelector("#library");
    }
    for (const mode of ["Resume", "Restart", "Scrap", "Defects", "Shell"]) {
      await create("Disruption " + mode, mode);
      await policy("#team", 9);
      if (mode === "Resume") await policy("#SpareHold", 1);
      if (mode === "Restart") {
        await policy("#Interval", 180);
        await policy("#Priority", 1);
      }
      if (mode === "Defects") await policy("#Rework", 0);
      await click("#template");
      await p.waitForFunction(() =>
        document.querySelector("#price").textContent.includes("6200.00"),
      );
      if (mode === "Shell") {
        await click("#conveyor");
        await p.waitForFunction(() =>
          document.querySelector("#belt").textContent.includes("planned"),
        );
      }
      await click("#approve");
      await p.waitForFunction(() =>
        document.querySelector("#progress").textContent.includes("Approved"),
      );
      await advance(60);
      if (mode === "Resume") {
        assert.match(await p.innerText("#maintenance"), /Await spare/);
        await policy("#SpareHold", 0);
        await policy("#Interval", 60);
        await policy("#Window", 60);
      }
      if (mode === "Shell") {
        await click("#expand");
        await p.waitForFunction(() =>
          document.querySelector("#progress").textContent.includes("Land"),
        );
        await click("#approve");
        await p.waitForFunction(() =>
          document.querySelector("#progress").textContent.includes("Approved"),
        );
      }
      await advance(120);
      if (mode === "Restart") {
        await p.selectOption("#tool", "Move Saw");
        await click("#place");
        await p.waitForFunction(() =>
          document.querySelector("#progress").textContent.includes("drain"),
        );
        await click("#cancel");
        await p.waitForFunction(() =>
          document.querySelector("#price").textContent.startsWith("$0.00"),
        );
        await click("#place");
        await p.waitForFunction(() =>
          document.querySelector("#progress").textContent.includes("drain"),
        );
        await click("#approve");
        await p.waitForFunction(() =>
          document.querySelector("#progress").textContent.includes("Approved"),
        );
      }
      if (mode === "Shell") {
        assert.match(await p.innerText("#stores"), /96/);
        await click("#bypass");
        await p.waitForFunction(() =>
          document.querySelector("#progress").textContent.includes("Divert"),
        );
        await click("#approve");
        await p.waitForFunction(() =>
          document.querySelector("#progress").textContent.includes("Approved"),
        );
      }
      await advance(200);
      if (mode === "Scrap" || mode === "Defects")
        assert.match(await p.innerText("#yield"), /[1-9] scrapped/);
      if (mode === "Shell")
        assert.match(await p.innerText("#belt"), /12 moved/);
      await click("#switch");
      console.log(mode, await p.innerText("#line h2"));
      assert.match(await p.innerText("#line h2"), /12 \/ 12 delivered/);
      await click("#leave");
      await p.waitForSelector("#library");
    }
    for (const [mode, n] of Object.entries({
      Truck: 10,
      FastSaw: 10,
      Paced: 10,
      FastGrinder: 12,
      Whole: 0,
      Quote: 8,
      Delayed: 7,
      Grade: 0,
      Hold: 1,
      Tight: 8,
    })) {
      await create("Line " + mode, mode);
      await advance(10);
      await p.locator("#line button").getByText("Orders").click();
      if (mode === "Delayed") assert.match(await p.innerText("#line"), /Delay/);
      if (mode === "Quote")
        assert.match(await p.innerText("#line"), /declined/);
      await advance(30);
      await p.locator("#line button").getByText("Flow").click();
      await advance(80);
      console.log(mode, await p.innerText("#line h2"));
      assert.equal(await p.innerText("#line h2"), n + " / 12 delivered");
      if (mode === "Truck") {
        assert.equal(await p.innerText("#cash"), "$3,852.00");
        await shot("missed");
        await click("#insights");
        await p.waitForSelector("#incident");
        assert.match(await p.innerText("#memo"), /10\/12 received by 80 min/);
        await click("#locate");
        await shot("diagnosis");
        await click("#diagnostics summary");
        const endpoint = createServer((req, res) => {
          res.setHeader("Content-Type", "application/json");
          res.end(
            JSON.stringify({ choices: [{ message: { content: "steady" } }] }),
          );
        });
        await new Promise((done) => endpoint.listen(0, "127.0.0.1", done));
        try {
          await p.fill(
            "#endpoint",
            "http://127.0.0.1:" + endpoint.address().port + "/v1",
          );
          await p.fill("#model", "playtest");
          await click("#testVoice");
          await p.waitForFunction(() =>
            document.querySelector("#memo").innerText.includes("One thing"),
          );
          await click("#mute");
          assert.doesNotMatch(await p.innerText("#memo"), /One thing/);
        } finally {
          endpoint.close();
        }
        await click("#testVoice");
        await p.waitForFunction(() =>
          document
            .querySelector("#voiceStatus")
            .innerText.includes("Offline wording"),
        );
        await click("#back");
        await click("#leave");
        await p
          .locator("#list")
          .getByText("Line Truck", { exact: true })
          .click();
        await p.waitForSelector("#title");
      }
      await advance(120);
      await p.locator("#line button").getByText("Cash").click();
      if (!["Hold", "Grade"].includes(mode))
        assert.match(await p.innerText("#line"), /4,052/);
      await p.locator("#line button").getByText("Lots").click();
      await p.selectOption("#line select", "1");
      if (mode === "Truck")
        assert.match(await p.innerText("#line"), /Affected outputs · #/);
      await click("#leave");
      await p.waitForSelector("#library");
    }
    console.log("PASS ten line variants");
    await p.addInitScript(() => {
      HTMLCanvasElement.prototype.getContext = () => null;
    });
    await p.reload();
    await p.waitForFunction(() =>
      document
        .querySelector("output")
        .textContent.includes("WebGL 2 unavailable"),
    );
    await p.getByText("East Annex", { exact: true }).click();
    await p.waitForSelector("#title");
    assert.equal(await p.innerText("#title"), "East Annex");
    assert.match(await p.innerText("#clock"), /Paused/);
    assert.deepEqual(errors, []);
    console.log("PASS graphics failure leaves the saved hall accessible");
  }
} catch (e) {
  if (p) {
    console.log((await p.innerText("body")).slice(0, 600));
    await shot("failure");
  }
  throw e;
} finally {
  await browser?.close();
  proc.kill();
}
