import assert from "node:assert/strict";
import { pose, progress } from "../ui/drive.js";

const stopped = { Start: 0, End: 5, Accelerate: true, Brake: true };
const steps = Array.from(
  { length: 5 },
  (_, t) => progress(stopped, t + 1) - progress(stopped, t),
);
assert(
  steps[0] < steps[1] &&
    steps[1] < steps[2] &&
    steps[2] > steps[3] &&
    steps[3] > steps[4],
);
const directions = [
  { X: 0, Z: 1 },
  { X: -1, Z: 0 },
  { X: 0, Z: -1 },
  { X: 1, Z: 0 },
];
const corner = { X: 2, Z: 2 };
let tested = 0;
for (const a of directions)
  for (const b of directions) {
    if (a.X * b.X + a.Z * b.Z) continue;
    for (const Lane of [0, 1])
      for (const Reverse of [false, true]) {
        const entry = {
          Lane,
          Reverse,
          Start: 0,
          End: 5,
          Accelerate: true,
          From: { X: 2 - a.X, Z: 2 - a.Z },
          To: corner,
          Out: b,
        };
        const exit = {
          Lane,
          Reverse,
          Start: 5,
          End: 10,
          Brake: true,
          From: corner,
          To: { X: 2 + b.X, Z: 2 + b.Z },
          In: a,
        };
        const v = { At: corner, Lane, Reverse, Heading: a, Bend: b };
        const mid = pose(v, entry, 5);
        for (const p of [pose(v, exit, 5), pose(v, null, 5)])
          for (const k of ["x", "z", "yaw"])
            assert(Math.abs(mid[k] - p[k]) < 1e-8);
        const road = [entry.From, corner, exit.To];
        for (let i = 0; i <= 400; i++) {
          const { x, z, yaw } = pose(v, i < 200 ? entry : exit, i / 40);
          for (const length of [-0.25, 0.365])
            for (const width of [-0.23, 0.23]) {
              const X = x + Math.cos(yaw) * length + Math.sin(yaw) * width;
              const Z = z - Math.sin(yaw) * length + Math.cos(yaw) * width;
              assert(
                road.some(
                  (tile) =>
                    Math.floor(X / 2) === tile.X &&
                    Math.floor(Z / 2) === tile.Z,
                ),
                JSON.stringify({ X, Z, entry, i }),
              );
            }
        }
        tested++;
      }
  }
console.log(
  "PASS acceleration, braking and loaded envelope on",
  tested,
  "turns",
);
