// Match the simulation's two-second linear ramps. Integrate speed to
// distance before following the centreline, including while paused.
export function progress(leg, time) {
  const duration = leg.End - leg.Start;
  const t = Math.min(duration, Math.max(0, time - leg.Start));
  const a = Number(!!leg.Accelerate),
    b = Number(!!leg.Brake);
  const length = duration - a - b;
  if (a && t < 2) return (t * t) / (4 * length);
  if (b && duration - t < 2) return 1 - (duration - t) ** 2 / (4 * length);
  return (t - a) / length;
}

export const laneOffset = (v) => (v.Lane ? -0.01 : -0.56);

// Round both halves of a corner about the same quadratic. At the
// grid handoff the tangents and load positions must agree exactly.
export function pose(v, leg, time) {
  const r = 0.32;
  let { X: x, Z: z } = leg?.From ?? v.At;
  const d = leg
    ? { X: leg.To.X - x, Z: leg.To.Z - z }
    : (v.Heading ?? { X: 1, Z: 0 });
  let dx = d.X,
    dz = d.Z;
  let offset = 1 + laneOffset(leg ?? v);
  if (!leg && v.Yielded) {
    const t = Math.min(1, Math.max(0, (time - v.Due + 6) / 6));
    offset +=
      (laneOffset({ Lane: !v.Lane }) - laneOffset(v)) * t * t * (3 - 2 * t);
  }
  x = x * 2 + offset;
  z = z * 2 + offset;
  const s = leg ? 2 * progress(leg, time) : 0;
  const out = leg ? leg.Out : v.Bend;
  const round = (a, b, t) => {
    x += r * (t * t * b.X - (1 - t) ** 2 * a.X);
    z += r * (t * t * b.Z - (1 - t) ** 2 * a.Z);
    dx = (1 - t) * a.X + t * b.X;
    dz = (1 - t) * a.Z + t * b.Z;
  };
  if (leg?.In && s < r) round(leg.In, d, 0.5 + s / (2 * r));
  else if (out && (!leg || s > 2 - r)) {
    if (leg) {
      x += 2 * dx;
      z += 2 * dz;
    }
    round(d, out, leg ? 0.5 - (2 - s) / (2 * r) : 0.5);
  } else {
    x += s * dx;
    z += s * dz;
  }
  return {
    x,
    z,
    yaw: -Math.atan2(dz, dx) + ((leg ?? v).Reverse ? Math.PI : 0),
  };
}
