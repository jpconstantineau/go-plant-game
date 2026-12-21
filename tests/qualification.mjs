import { createServer } from "node:http";
import { execFileSync } from "node:child_process";
import { writeFileSync } from "node:fs";
import assert from "node:assert/strict";

export async function measure({
  p,
  create,
  click,
  delay,
  shot,
  proc,
  browser,
}) {
  const cdp = await p.context().newCDPSession(p);
  await cdp.send("Emulation.setDeviceMetricsOverride", {
    width: 1920,
    height: 1080,
    deviceScaleFactor: 1,
    mobile: false,
  });
  await delay(450);
  const snapshot = () =>
    p.evaluate(async () => {
      const { Call } = await import("/wails/runtime.js");
      return Call.ByName(
        "github.com/jpconstantineau/go-plant-game/plant.Session.Snapshot",
      );
    });
  const rows = [];
  for (const site of ["Shell", "Works"]) {
    const stress = site === "Works";
    await create("Qualification " + site, site);
    if (stress) {
      await click("#closure");
      await p.waitForFunction(() =>
        document.querySelector("#closure").innerText.startsWith("Reopen"),
      );
    } else {
      await click("#template");
      await p.waitForFunction(() =>
        document.querySelector("#price").textContent.includes("6200"),
      );
      await p.selectOption("#team", "9");
      await delay(260);
      await click("#approve");
      await delay(260);
      await click("#to30");
      await p.waitForFunction(() => document.querySelector("#to30").disabled);
    }
    const s = await snapshot();
    assert.equal(s.World.Time, 1800);
    const size = await p.evaluate(() => {
      const canvas = document.querySelector("canvas"),
        gl = canvas.getContext("webgl2"),
        info = gl.getExtension("WEBGL_debug_renderer_info");
      return {
        width: canvas.width,
        height: canvas.height,
        device: info && gl.getParameter(info.UNMASKED_RENDERER_WEBGL),
        runtime: navigator.userAgent,
      };
    });
    console.log(size);
    assert.equal(size.width, 1920);
    assert.equal(size.height, 1080);
    const slow = createServer((req, res) =>
      setTimeout(() => res.end("{}"), 2100),
    );
    await new Promise((done) => slow.listen(0, "127.0.0.1", done));
    try {
      await click("#insights");
      await p.locator("#diagnostics summary").click();
      await p.fill(
        "#endpoint",
        "http://127.0.0.1:" + slow.address().port + "/v1",
      );
      await p.fill("#model", "timeout");
      await click("#speed60");
      await click("#testVoice");
      await p.evaluate(() => {
        const data = (window.q = { frames: [], picks: [] });
        let t = 0;
        function sample(n) {
          if (window.q !== data) return;
          if (t) data.frames.push(n - t);
          t = n;
          requestAnimationFrame(sample);
        }
        requestAnimationFrame(sample);
        document
          .querySelector("canvas")
          .addEventListener(
            "pointerup",
            (e) =>
              requestAnimationFrame(() =>
                data.picks.push(performance.now() - e.timeStamp),
              ),
            true,
          );
      });
      await p.mouse.move(820, 426);
      await p.mouse.down();
      await p.mouse.move(980, 510, { steps: 22 });
      await p.mouse.up();
      await delay(1300);
      await p.waitForFunction(() =>
        document
          .querySelector("#voiceStatus")
          .innerText.includes("Offline wording"),
      );
      await click("#diagnostics summary");
      await click("#back");
      await p.selectOption("#follow", stress ? "499" : "3");
      await delay(600);
      await shot("near-" + site);
      await click("#home");
      for (let i = 0; i < 20; i++) await p.mouse.click(895 + i * 6, 544);
      await delay(900);
      await click("#save");
      await delay(400);
      await click("#speed0");
      await delay(180);
      const v = await snapshot(),
        q = await p.evaluate(() => window.q);
      const pct = (list, f) =>
        Number(
          list
            .slice()
            .sort((a, b) => a - b)
            [Math.floor(list.length * f)].toFixed(2),
        );
      const ms = q.frames.reduce((a, b) => a + b, 0),
        rss = Number(
          execFileSync("powershell", [
            "-NoProfile",
            "-Command",
            "(Get-Process -Id " + proc.pid + ").WorkingSet64",
          ]),
        );
      const info = {
        site,
        ...size,
        workers: v.World.People.length,
        samples: q.frames.length,
        fps: Math.round((q.frames.length * 10000) / ms) / 10,
        p50: pct(q.frames, 0.5),
        p95: pct(q.frames, 0.95),
        pick95: pct(q.picks, 0.95),
        workingMiB: Math.round(rss / 1048576),
        jsMiB: Math.round(
          (await p.evaluate(() => performance.memory.usedJSHeapSize)) / 1048576,
        ),
        overdue: (v.World.Events || []).filter((e) => e.At <= v.World.Time)
          .length,
        speed: Math.round(((v.World.Time - s.World.Time) * 10000) / ms) / 10,
      };
      console.log(info);
      rows.push(info);
      assert.equal(v.Speed, 0);
      assert.equal(info.overdue, 0);
      if (stress) {
        const path = process.cwd() + "/test-results/works.json";
        writeFileSync(path, JSON.stringify(v));
        execFileSync(
          "go",
          ["test", "./plant", "-run", "TestRenderedWorks", "-count=1"],
          { stdio: "inherit", env: { ...process.env, WORKS_STATE: path } },
        );
      }
      await shot("wide-" + site);
      await click("#leave");
      await p.waitForSelector("#library");
      await p
        .locator("#list")
        .getByText("Qualification " + site, { exact: true })
        .click();
      await p.waitForSelector("#title");
      const restored = await snapshot();
      assert.equal(restored.Speed, 0);
      assert.deepEqual(restored.World, v.World);
      if (stress) {
        await click("#closure");
        await delay(240);
        for (const n of [120, 240, 360, 480]) {
          await click("#to" + n);
          await p.waitForFunction(
            (i) => document.querySelector("#to" + i).disabled,
            n,
            { timeout: 18000 },
          );
        }
        const shift = await snapshot();
        assert(
          shift.World.OffShift &&
            shift.World.People.every((worker) => worker.Duty === "Off shift"),
        );
        const endFile = process.cwd() + "/test-results/shift.json";
        writeFileSync(endFile, JSON.stringify(shift));
        execFileSync(
          "go",
          ["test", "./plant", "-run", "TestRenderedWorks", "-count=1"],
          {
            stdio: "inherit",
            env: {
              ...process.env,
              WORKS_STATE: endFile,
              CLOSURE_END: String(v.World.Time),
            },
          },
        );
        await shot("end-shift");
      }
      await click("#leave");
      await p.waitForSelector("#library");
    } finally {
      slow.close();
    }
  }
  writeFileSync(
    "test-results/qualification.json",
    JSON.stringify(rows, null, 2),
  );
}
