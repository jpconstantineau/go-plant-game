import { chromium } from "playwright";
import { spawn, execFileSync } from "node:child_process";
import { writeFileSync, mkdtempSync, mkdirSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import assert from "node:assert/strict";
const dir = mkdtempSync(join(tmpdir(), "plant-play-"));
mkdirSync("test-results", { recursive: true });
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
    await click("form button");
    await p.waitForSelector("#title");
    assert.equal(await p.innerText("#title"), name);
  }
  await p.waitForSelector("#name");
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
    if (mode === "Quote") assert.match(await p.innerText("#line"), /declined/);
    await advance(30);
    await p.locator("#line button").getByText("Flow").click();
    await advance(80);
    console.log(mode, await p.innerText("#line h2"));
    assert.equal(await p.innerText("#line h2"), n + " / 12 delivered");
    if (mode === "Truck") {
      assert.equal(await p.innerText("#cash"), "$3,852.00");
      await shot("missed");
      await click("#leave");
      await p.locator("#list").getByText("Line Truck", { exact: true }).click();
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
