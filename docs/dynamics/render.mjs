// Update the offline exhibit from the Go session measurements.
import { readFileSync, writeFileSync } from "node:fs";
import assert from "node:assert/strict";
const data = JSON.parse(readFileSync(0, "utf8").replace(/^\uFEFF/, ""));
assert.equal(data.catalog.length, 20);
assert.equal(data.runs.length, 11);
for (const trial of data.runs) {
  assert.equal(trial.Samples.length, 481);
  for (const row of trial.Samples) assert.equal(row.length, 41);
}
const file = new URL("./index.html", import.meta.url);
const html = readFileSync(file, "utf8");
const pattern =
  /(<script id="observations" type="application\/json">)[\s\S]*?(<\/script>)/;
assert.ok(pattern.test(html));
writeFileSync(
  file,
  html.replace(
    pattern,
    (_, start, end) =>
      start + JSON.stringify(data).replaceAll("<", "\\u003c") + end,
  ),
);
