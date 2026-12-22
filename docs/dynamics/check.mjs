// Run on Windows with Microsoft Edge. Export the overview and check every view.
import { chromium } from "playwright";
import { writeFile } from "node:fs/promises";
import assert from "node:assert/strict";
const browser = await chromium.launch({ channel: "msedge" });
try {
  const p = await browser.newPage({ viewport: { width: 1280, height: 960 } });
  const errors = [];
  p.on("pageerror", (e) => errors.push(String(e)));
  await p.goto(new URL("./index.html", import.meta.url).href);
  assert.deepEqual(errors, []);
  const diagram = p.locator("svg");
  assert.equal(await diagram.count(), 1);
  const image = await diagram.evaluate((el) => el.outerHTML);
  await writeFile(
    new URL("./overview.svg", import.meta.url),
    image.replaceAll("><", ">\n<") + "\n",
  );
  const capture = async (name) => {
    if (process.env.SNAPSHOT)
      await p.screenshot({
        path: "test-results/" + name + ".png",
        fullPage: true,
      });
  };
  await capture("system");
  for (let i = 1; i <= 3; i++) {
    await p.locator("nav button").nth(i).click();
    const sel = p.locator(i === 3 ? "#s2" : "select");
    const n = await sel.locator("option").count();
    assert.equal(n, [0, 18, 21, 35][i]);
    for (let j = 0; j < n; j++) {
      await sel.selectOption(String(j));
      assert.equal(await diagram.count(), 1);
      const outside = await diagram.evaluate((el) =>
        [...el.querySelectorAll("text")]
          .filter((t) => {
            const b = t.getBBox();
            return (
              b.x < 0 ||
              b.x + b.width > 1120 ||
              b.y < 0 ||
              b.y + b.height > el.viewBox.baseVal.height
            );
          })
          .map((t) => t.textContent),
      );
      assert.deepEqual(outside, []);
      if (i === 2)
        assert.equal(
          await diagram.locator("rect").count(),
          await p.evaluate(
            (j) =>
              j === 20
                ? 3
                : JSON.parse(
                    document.querySelector("#observations").textContent,
                  ).catalog[j].Recipe.Steps.length + 1,
            j,
          ),
        );
      if ((i === 1 && j === 2) || (i === 2 && j === 2) || (i === 3 && j === 9))
        await capture(["", "feedback", "route", "shifts"][i]);
    }
  }
  await p.locator("#s0").selectOption("2");
  await p.locator("#s1").selectOption("3");
  await p.locator("#s2").selectOption("6");
  await p.locator("input").fill("480");
  assert.match(await p.innerText("#read"), /10.*11/);
  await p.locator('[data-pair="3"]').click();
  assert.match(await p.innerText("#read"), /11.*11/);
  await p.locator("nav button").nth(4).click();
  for (let mask = 0; mask < 32; mask++) {
    for (let k = 0; k < 5; k++)
      await p.locator("#t" + k).selectOption(String((mask >> k) & 1));
    const score = await p.innerText("#result");
    if (mask === 0) {
      assert.match(score, /515 s/);
      await capture("crew");
      await writeFile(
        new URL("./crew.svg", import.meta.url),
        (await diagram.evaluate((el) => el.outerHTML)).replaceAll(
          "><",
          ">\n<",
        ) + "\n",
      );
    }
    if (mask === 1) assert.match(score, /515 s/);
    if (mask === 3) assert.match(score, /498 s/);
    if (mask === 4) assert.match(score, /612 s/);
    if (mask === 8) assert.match(score, /425 s/);
    if (mask === 16) assert.match(score, /587 s/);
    assert.equal((await p.locator("#log tr").count()) > 24, true);
  }
  await p.setViewportSize({ width: 390, height: 844 });
  for (let i = 0; i < 5; i++) {
    await p.locator("nav button").nth(i).click();
    assert.equal(
      await p.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
      true,
    );
  }
  assert.deepEqual(errors, []);
  console.log(
    "PASS · overview, 18 loops, 21 routes, 35 metrics, 32 crew layouts, minute 480, narrow screen",
  );
} finally {
  await browser.close();
}
