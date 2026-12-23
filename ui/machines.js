import * as T from "three";

// Modules share materials and primitive buffers, including the rotating parts.
// Every station has a work face toward the aisle (+Z).
const drum = new T.CylinderGeometry(1, 1, 1, 24),
  hoop = new T.TorusGeometry(1, 0.085, 8, 32);
const iron = 0x2b424e,
  metal = 0xb7cbcf,
  dark = 0x112431,
  gold = 0xffb52d,
  ice = 0xe1e8df,
  blue = 0x3976ac,
  green = 0x139283,
  red = 0xce4a34,
  clay = 0xae7453,
  violet = 0x78599c;
export function machine(kind, box, mat, manual = false) {
  const root = new T.Group();
  const b = (x, y, z, w, h, d, c = iron) =>
    box(root, x, y, z, w, h, d, c, kind);
  function disc(x, y, z, r, h, c = metal, axis = "y", ring = false) {
    const part = new T.Mesh(ring ? hoop : drum, mat(c));
    part.name = kind;
    part.position.set(x, y, z);
    part.castShadow = true;
    part.receiveShadow = true;
    if (ring) {
      part.scale.setScalar(r);
      if (axis === "y") part.rotation.x = Math.PI / 2;
      if (axis === "x") part.rotation.y = Math.PI / 2;
    } else {
      part.scale.set(r, h, r);
      if (axis === "x") part.rotation.z = Math.PI / 2;
      if (axis === "z") part.rotation.x = Math.PI / 2;
    }
    root.add(part);
    return part;
  }
  function bar(x, y, z, x2, y2, z2, r, c) {
    const p = new T.Vector3(x2 - x, y2 - y, z2 - z);
    const part = b(
      (x + x2) / 2,
      (y + y2) / 2,
      (z + z2) / 2,
      r,
      p.length(),
      r,
      c,
    );
    part.quaternion.setFromUnitVectors(new T.Vector3(0, 1, 0), p.normalize());
    return part;
  }
  function legs(y = 0.83, c = green) {
    for (const x of [-0.7, 0.7])
      for (const z of [-0.52, 0.52]) b(x, y / 2, z, 0.12, y, 0.12, iron);
    b(0, y, 0, 1.76, 0.16, 1.33, c);
  }
  function cabinet(c = green, height = 0.74) {
    b(0, height / 2, 0, 1.56, height, 1.23, c);
    b(0, height + 0.04, 0, 1.73, 0.12, 1.38, iron);
    for (let i = 0; i < 3; i++)
      b(-0.36, 0.2 + i * 0.105, 0.623, 0.52, 0.04, 0.04, dark);
    b(0.45, height * 0.55, 0.633, 0.26, 0.09, 0.05, metal);
  }
  function pillars(y, c = blue) {
    for (const x of [-0.67, 0.67]) b(x, y / 2, -0.27, 0.23, y, 0.36, c);
    b(0, y, -0.27, 1.64, 0.26, 0.47, c);
  }
  function gauge(x, y, z, r = 0.24) {
    disc(x, y, z, r, 0.14, dark, "z");
    disc(x, y, z + 0.08, r * 0.86, 0.04, ice, "z");
    bar(x, y, z + 0.11, x + 0.44 * r, y + 0.5 * r, z + 0.11, 0.038, red);
  }
  function wheel(x, y, z, r, c, spokes = 6) {
    disc(x, y, z, r, 0, c, "z", true);
    for (let i = 0; i < spokes; i++)
      b(x, y, z, r * 1.9, 0.035, 0.046, metal).rotation.z =
        (i * Math.PI) / spokes;
    disc(x, y, z, 0.11, 0.23, gold, "z");
  }
  function monitor(x, y, z) {
    b(x, y, z, 0.66, 0.53, 0.17, iron);
    b(x, y, z + 0.1, 0.55, 0.4, 0.03, 0x63dbdd);
  }
  const motion = new T.Group();
  root.add(motion);
  let action = "slide";
  function move(mode, x, y, z, ...parts) {
    action = mode;
    motion.position.set(x, y, z);
    for (const p of parts) {
      p.position.sub(motion.position);
      motion.add(p);
    }
  }
  const pair = [-1, 1];
  switch (kind) {
    case "Saw":
      legs(0.85, blue);
      b(0, 0.98, 0.12, 1.62, 0.15, 0.17, metal);
      bar(-0.68, 1, -0.32, -0.6, 1.62, -0.32, 0.21, iron);
      move(
        "spin",
        0.12,
        1.36,
        0.01,
        disc(0.12, 1.36, 0.01, 0.58, 0.09, metal, "z"),
        b(0.12, 1.36, 0.08, 0.86, 0.06, 0.04, iron),
      );
      b(0.12, 1.75, 0, 1.24, 0.42, 0.32, gold);
      break;
    case "Panel saw":
      legs(0.77);
      b(-0.62, 1.36, -0.55, 0.15, 1.75, 0.18, iron);
      b(0, 1.59, -0.38, 1.53, 1.49, 0.11, clay);
      b(0, 2.37, -0.32, 1.77, 0.16, 0.23, metal);
      move(
        "sweep",
        0,
        1.62,
        0,
        b(0, 1.54, -0.1, 0.15, 1.65, 0.18, iron),
        disc(0, 1.72, 0.04, 0.33, 0.16, gold, "z"),
      );
      break;
    case "Grinder":
      cabinet(0x497692);
      b(0, 1.38, -0.42, 0.58, 1.31, 0.48, blue);
      disc(0, 1.64, 0.1, 0.32, 1.08, iron, "x");
      for (const side of pair)
        disc(side * 0.62, 1.64, 0.1, 0.49, 0.25, metal, "x");
      move(
        "spinX",
        0.76,
        1.64,
        0.1,
        b(0.77, 1.64, 0.1, 0.08, 0.66, 0.08, gold),
      );
      b(0, 1.09, 0.34, 1.74, 0.11, 0.55, ice);
      break;
    case "Lathe":
      cabinet(green);
      b(-0.61, 1.18, 0, 0.45, 0.78, 1.09, green);
      disc(-0.27, 1.29, 0, 0.33, 0.28, metal, "x");
      disc(0.33, 1.29, 0, 0.12, 0.86, gold, "x");
      b(0.67, 1.08, 0, 0.22, 0.6, 0.56, ice);
      move(
        "slide",
        0,
        1,
        0.31,
        b(0, 1, 0.31, 0.4, 0.29, 0.56, blue),
        disc(0, 1, 0.64, 0.13, 0.12, metal, "z"),
      );
      break;
    case "Mill":
      cabinet(blue);
      b(-0.4, 1.55, -0.41, 0.57, 1.64, 0.56, blue);
      b(-0.1, 2.3, -0.09, 0.99, 0.42, 1, ice);
      disc(0.13, 1.99, 0.18, 0.18, 0.46, iron);
      move(
        "slide",
        0,
        1.11,
        0.19,
        b(0, 1.11, 0.19, 1.16, 0.21, 0.7, metal),
        b(0.12, 1.32, 0.19, 0.44, 0.22, 0.37, gold),
      );
      break;
    case "Drill":
      disc(0, 0.11, 0, 0.69, 0.2, iron);
      disc(0, 1.27, -0.34, 0.13, 2.45, metal);
      b(0, 1.03, 0, 1, 0.13, 0.95, blue);
      b(0, 2.33, 0, 0.66, 0.46, 1.24, blue);
      move(
        "drop",
        0,
        1.81,
        0.33,
        disc(0, 1.81, 0.33, 0.12, 0.68, metal),
        disc(0, 1.41, 0.33, 0.047, 0.26, dark),
      );
      bar(0.35, 2.33, 0.15, 0.7, 1.83, 0.37, 0.06, gold);
      break;
    case "Gear cutter":
      cabinet(blue);
      disc(0, 1.16, 0, 0.2, 0.66, metal);
      move(
        "spinY",
        0,
        1.5,
        0,
        disc(0, 1.5, 0, 0.53, 0.22, gold),
        ...Array.from({ length: 12 }, (_, i) => {
          const a = (i * Math.PI) / 6,
            p = b(
              0.57 * Math.cos(a),
              1.5,
              0.57 * Math.sin(a),
              0.2,
              0.23,
              0.13,
              gold,
            );
          p.rotation.y = -a;
          return p;
        }),
      );
      b(-0.68, 1.37, -0.35, 0.34, 1.5, 0.4, ice);
      break;
    case "Shear":
    case "Bender":
      cabinet(kind === "Shear" ? blue : green);
      pillars(kind === "Shear" ? 1.87 : 2.56, kind === "Shear" ? blue : green);
      if (kind === "Bender") {
        for (const x of [-0.5, 0.5]) disc(x, 2.53, -0.25, 0.17, 0.68, metal);
        bar(0, 1.15, -0.24, 0, 1.49, 0.44, 0.09, gold);
      } else b(0, 1.03, 0.34, 1.57, 0.08, 0.96, metal);
      move(
        "drop",
        0,
        1.54,
        0.05,
        b(0, 1.54, 0.05, 1.43, 0.38, 0.26, gold),
        b(0, 1.29, 0.05, 1.39, 0.14, 0.1, metal),
      );
      break;
    case "Press":
      cabinet(red);
      pillars(2.52, red);
      disc(0, 2.52, -0.25, 0.31, 0.82, iron);
      move(
        "drop",
        0,
        1.72,
        0,
        disc(0, 1.94, 0, 0.17, 0.89, metal),
        b(0, 1.46, 0, 1.16, 0.28, 0.77, red),
      );
      break;
    case "Punch":
      cabinet(green);
      b(0, 1.6, -0.44, 0.77, 1.74, 0.39, green);
      disc(0, 2.32, -0.11, 0.57, 0.49, iron, "z");
      move("spin", 0, 2.32, 0.16, b(0, 2.32, 0.16, 0.85, 0.11, 0.11, gold));
      disc(0, 1.49, 0.03, 0.15, 0.67, metal);
      break;
    case "Rail punch":
      legs();
      b(0, 1, 0.09, 1.86, 0.12, 0.22, metal);
      for (const x of [-0.53, 0.53]) b(x, 1.37, -0.14, 0.42, 0.97, 0.65, red);
      move("drop", 0, 1.65, 0, b(0, 1.65, 0.14, 1.53, 0.14, 0.19, iron));
      break;
    case "Jig borer":
      cabinet(violet);
      pillars(2.32, violet);
      disc(0, 1.02, 0.12, 0.56, 0.24, metal);
      move(
        "drop",
        0,
        1.85,
        0,
        ...[-0.29, 0, 0.29].map((x) => disc(x, 1.85, 0, 0.076, 1.02, gold)),
      );
      break;
    case "Deburr":
      disc(0, 0.51, 0, 0.54, 0.96, iron);
      disc(0, 1.19, 0, 0.81, 0.4, gold);
      move(
        "spinY",
        0,
        1.45,
        0,
        disc(0, 1.45, 0, 0.75, 0.22, metal),
        b(0, 1.6, 0, 1.18, 0.1, 0.12, iron),
      );
      break;
    case "Roller":
    case "Tube bender":
      cabinet(kind === "Roller" ? blue : red);
      for (const s of pair)
        disc(
          0.45 * s,
          1.1,
          0.15,
          0.21,
          0.9,
          metal,
          kind === "Roller" ? "z" : "y",
        );
      if (kind === "Roller") {
        disc(0, 1.56, 0.15, 0.31, 0.97, gold, "z");
        wheel(0, 1.57, -0.28, 0.78, metal, 2);
      } else {
        move("pivot", 0, 1.4, 0.12, b(0.34, 1.4, 0.12, 1.05, 0.19, 0.19, gold));
        disc(0, 1.29, 0, 0.27, 0.85, iron);
      }
      break;
    case "Rim joiner":
      legs(0.91, metal);
      disc(0, 1, 0, 0.76, 0, blue, "y", true);
      for (const s of pair) b(s * 0.64, 1.24, 0, 0.31, 0.57, 0.42, blue);
      move("drop", 0, 1.39, 0.57, b(0, 1.39, 0.57, 0.47, 0.45, 0.31, gold));
      break;
    case "Bushing press":
    case "Rivet press":
    case "Terminal crimper":
    case "Tank crimper": {
      const tank = kind === "Tank crimper",
        rivet = kind === "Rivet press",
        wire = kind === "Terminal crimper";
      const color = tank ? blue : rivet ? red : wire ? violet : green;
      legs(0.83, color);
      if (tank) {
        pillars(2.14, color);
        for (let i = -3; i <= 3; i++)
          b(i * 0.17, 1.26, 0, 0.11, 0.7, 0.54, metal);
      } else {
        b(0, 1.37, -0.3, 0.34, 1.21, 0.38, color);
        b(0, 1.88, -0.05, 0.48, 0.32, 0.76, color);
      }
      if (wire) wheel(-0.57, 1.68, -0.15, 0.37, gold, 3);
      else if (rivet) disc(0, 2.21, -0.18, 0.26, 0.72, iron);
      else if (!tank) bar(0, 1.91, 0.12, 0.71, 2.39, 0.14, 0.09, gold);
      move(
        "drop",
        0,
        1.62,
        0.18,
        b(0, 1.62, 0.18, tank ? 1.32 : 0.19, tank ? 0.24 : 0.77, 0.24, gold),
      );
      break;
    }
    case "Assembly":
    case "Weld jig":
      legs(0.91, kind === "Assembly" ? green : red);
      if (manual) {
        b(0, 1.51, -0.47, 1.62, 1, 0.11, green);
        for (let i = -2; i <= 2; i++)
          b(i * 0.26, 1.6, -0.36, 0.08, 0.48, 0.08, gold);
        move("slide", 0, 1, 0.2, b(0, 1.13, 0.2, 0.54, 0.25, 0.44, metal));
        break;
      }
      disc(-0.47, 1.17, 0, 0.28, 0.37, iron);
      move(
        "pivot",
        -0.47,
        1.25,
        0,
        bar(-0.47, 1.25, 0, -0.18, 2.24, 0, 0.26, gold),
        bar(-0.18, 2.24, 0, 0.49, 1.74, 0.1, 0.22, gold),
        disc(0.49, 1.6, 0.1, 0.105, 0.42, metal),
      );
      if (kind === "Weld jig") {
        b(0, 1.72, -0.6, 1.75, 1.54, 0.09, red);
        b(0.46, 1.27, 0.1, 0.52, 0.28, 0.66, blue);
      }
      break;
    case "Wiring":
    case "Circuit test":
      legs(0.83, blue);
      b(0, 1.48, -0.36, 1.63, 1.18, 0.14, kind === "Wiring" ? clay : dark);
      for (let i = -2; i <= 2; i++) {
        disc(i * 0.27, 1.8, -0.2, 0.064, 0.24, metal, "z");
        bar(
          i * 0.27,
          1.8,
          -0.15,
          i * 0.12,
          1.11,
          0.2,
          0.043,
          i % 2 ? gold : red,
        );
      }
      if (kind === "Circuit test") monitor(0, 2.4, -0.31);
      move("slide", 0, 1, 0.37, b(0, 1, 0.37, 0.55, 0.19, 0.32, ice));
      break;
    case "Wire stripper":
      legs(0.89, violet);
      wheel(-0.45, 1.47, 0, 0.45, red, 4);
      b(0.43, 1.26, 0, 0.61, 0.61, 0.73, ice);
      move("slide", 0.15, 1.51, 0, b(0.15, 1.51, 0, 0.76, 0.06, 0.08, gold));
      break;
    case "Edge bander":
      cabinet(green);
      disc(-0.39, 1.28, -0.12, 0.43, 0.78, clay);
      disc(-0.39, 1.74, -0.12, 0.2, 0.19, metal);
      for (let i = 0; i < 3; i++)
        disc(0.16 + i * 0.25, 1.24, 0.13, 0.11, 0.69, ice);
      move("slide", 0, 1.16, 0.46, b(0, 1.16, 0.46, 1.35, 0.39, 0.12, clay));
      break;
    case "Coater":
    case "Cure oven": {
      const oven = kind === "Cure oven",
        color = oven ? red : blue;
      for (const x of [-0.75, 0.75]) b(x, 1, 0, 0.22, 2, 1.61, color);
      b(0, 2.11, 0, 1.73, 0.24, 1.61, color);
      b(0, 1, -0.75, 1.68, 2, 0.15, dark);
      if (oven) {
        disc(0.4, 2.54, -0.28, 0.2, 0.82, iron);
        disc(0.4, 2.96, -0.28, 0.29, 0.1, metal);
        for (const y of [0.52, 0.98, 1.44])
          b(0, y, 0.47, 1.35, 0.11, 0.23, gold);
      } else {
        disc(0, 2.27, 0, 0.58, 0.27, metal);
        for (const x of [-0.44, 0.44]) disc(x, 1.47, 0.1, 0.07, 0.86, metal);
      }
      move(
        "slide",
        0,
        1,
        0.1,
        b(0, 1, 0.1, 0.73, 1, 0.11, oven ? gold : green),
      );
      break;
    }
    case "Fabric cutter":
      legs(0.82, blue);
      disc(0, 1.3, -0.41, 0.32, 1.77, ice, "x");
      b(0, 1.5, 0.21, 1.82, 0.14, 0.2, iron);
      move("slide", 0, 1.31, 0.22, b(0, 1.31, 0.22, 0.28, 0.52, 0.31, gold));
      break;
    case "Sewing":
      legs(0.86, clay);
      b(0.43, 1.32, 0, 0.36, 0.87, 0.43, ice);
      b(0.04, 1.7, 0, 1.13, 0.29, 0.43, ice);
      disc(0.28, 2.05, 0, 0.11, 0.43, red);
      disc(0.64, 1.65, 0, 0.23, 0.13, iron, "x");
      move("needle", -0.42, 1.34, 0, disc(-0.42, 1.34, 0, 0.05, 0.64, metal));
      break;
    case "Upholstery":
      disc(0, 0.51, 0, 0.24, 1, iron);
      disc(0, 0.09, 0, 0.67, 0.16, iron);
      move(
        "pivot",
        0,
        1,
        0,
        disc(0, 1, 0, 0.78, 0.28, clay),
        disc(0, 1.25, 0, 0.69, 0.27, violet),
      );
      break;
    case "Pitch bay":
      for (const z of [-0.6, 0.6])
        for (const s of pair) bar(s * 0.79, 0.06, z, 0, 1.99, z, 0.1, metal);
      for (const s of pair)
        b(0.38 * s, 1, 0, 0.07, 2.06, 1.13, green).rotation.z = s * 0.39;
      move("slide", 0, 2, 0, b(0, 2, 0, 0.12, 0.13, 1.48, gold));
      break;
    case "Lacing":
    case "Truing":
    case "Tension gauge": {
      const lace = kind === "Lacing";
      legs(0.73, iron);
      if (lace) {
        disc(0, 1, 0, 0.71, 0, gold, "y", true);
        for (let i = 0; i < 8; i++)
          b(0, 1, 0, 1.42, 0.04, 0.03, metal).rotation.y = (i * Math.PI) / 8;
        disc(0, 1.16, 0, 0.12, 0.63, metal);
      } else {
        wheel(0, 1.56, 0.03, 0.67, blue);
        if (kind === "Truing") {
          for (const s of pair) b(0.72 * s, 1.3, 0.04, 0.11, 1.18, 0.16, gold);
        } else {
          b(0.53, 1.7, -0.17, 0.11, 1.95, 0.17, iron);
          gauge(0.53, 2.46, 0, 0.29);
        }
      }
      move(
        lace ? "pivot" : "spin",
        0,
        lace ? 1.05 : 1.56,
        0.12,
        b(0, lace ? 1.05 : 1.56, 0.12, 1.24, 0.046, 0.046, gold),
      );
      break;
    }
    case "Balancer":
      cabinet(blue);
      for (const s of pair) b(0.6 * s, 1.22, 0.03, 0.15, 0.87, 0.32, iron);
      move(
        "spinX",
        0,
        1.62,
        0,
        disc(0, 1.62, 0, 0.09, 1.5, metal, "x"),
        disc(0, 1.62, 0, 0.51, 0.31, green, "x"),
        b(0.19, 1.62, 0, 0.08, 0.91, 0.1, gold),
      );
      break;
    case "Hydraulic test":
    case "Leak test":
    case "Run stand": {
      const wet = kind === "Hydraulic test",
        leak = kind === "Leak test";
      cabinet(wet ? blue : green);
      if (wet) {
        for (const x of [-0.51, 0.51]) disc(x, 1.57, -0.27, 0.24, 1.49, blue);
        gauge(0, 2.22, 0.02, 0.36);
      }
      if (leak) {
        disc(0, 1.18, 0, 0.39, 1.38, metal, "x");
        gauge(-0.47, 1.89, 0.14);
        gauge(0.47, 1.89, 0.14);
      }
      if (!leak && !wet) {
        disc(0, 1.38, 0, 0.54, 1.15, green, "x");
        monitor(-0.34, 2.09, -0.41);
      }
      move("spin", 0, 1.39, 0.58, b(0, 1.39, 0.58, 0.41, 0.08, 0.09, gold));
      break;
    }
    case "Electrical test":
    case "Calibration":
    case "Test": {
      const electrical = kind === "Electrical test",
        cal = kind === "Calibration";
      legs(0.87, cal ? violet : blue);
      if (electrical) {
        for (let i = -1; i <= 1; i++) {
          disc(i * 0.5, 1.55, -0.28, 0.16, 1.27, metal);
          disc(i * 0.5, 2.21, -0.28, 0.19, 0.11, red);
        }
      } else if (cal) {
        disc(0, 1.44, -0.37, 0.09, 1.31, metal);
        gauge(0, 2.24, -0.15, 0.51);
      } else {
        monitor(-0.39, 1.51, -0.41);
        b(-0.39, 1.18, -0.41, 0.11, 0.48, 0.11, iron);
        if (!manual) pillars(2.23, green);
      }
      move("needle", 0, 1.09, 0.23, b(0, 1.09, 0.23, 1.18, 0.2, 0.65, metal));
      break;
    }
    case "Roll test":
    case "Transfer belt":
      legs(0.72, iron);
      for (let i = -3; i <= 3; i++)
        disc(i * 0.24, 0.9, 0, 0.1, 1.16, metal, "z");
      if (kind === "Transfer belt") pillars(2.46, gold);
      move(
        "slide",
        0,
        kind === "Transfer belt" ? 2.11 : 1.11,
        0,
        b(
          0,
          kind === "Transfer belt" ? 2.11 : 1.11,
          0,
          0.45,
          0.35,
          0.49,
          kind === "Transfer belt" ? gold : blue,
        ),
      );
      break;
    case "Frame alignment":
    case "Lock test":
    case "Fit gauge":
      legs(0.71, violet);
      if (kind === "Frame alignment") {
        bar(-0.73, 1, 0, 0.02, 2.45, 0, 0.12, metal);
        bar(0.02, 2.45, 0, 0.7, 1.31, 0, 0.12, metal);
        bar(0.7, 1.31, 0, -0.73, 1, 0, 0.12, gold);
      } else if (kind === "Lock test") {
        disc(0, 1.3, 0, 0.54, 0.32, iron, "z");
        bar(0, 1.3, 0.2, 0.59, 2.17, 0.2, 0.14, red);
      } else {
        for (const s of pair) b(0.55 * s, 1.47, 0, 0.17, 1.41, 0.27, metal);
        b(0, 1.29, 0, 1.1, 0.18, 0.17, gold);
      }
      move("slide", 0, 1, 0.37, b(0, 1, 0.37, 0.42, 0.31, 0.18, blue));
      break;
    case "Packer":
      legs();
      pillars(2.14, gold);
      b(0, 1.18, 0.11, 0.86, 0.55, 0.69, clay);
      move("drop", 0, 1.89, 0.03, b(0, 1.89, 0.03, 1.3, 0.17, 0.55, blue));
      break;
    case "Maintenance bay":
      cabinet(red, 1.16);
      for (let i = 0; i < 4; i++)
        b(0, 0.26 + i * 0.22, 0.65, 1.24, 0.07, 0.06, metal);
      for (const s of pair)
        bar(-0.54 * s, 1.24, 0, 0.54 * s, 2.1, 0, 0.15, metal);
      break;
    case "Wall":
      b(0, 1.65, 0, 1.99, 3.3, 0.22, metal);
      b(0, 1.9, 0, 2, 0.18, 0.24, green);
      break;
    case "Truck dock":
      for (const x of [-0.84, 0.84]) b(x, 1.3, 0, 0.17, 2.6, 1.75, gold);
      b(0, 2.55, 0, 1.82, 0.2, 1.76, iron);
      for (let i = 0; i < 6; i++)
        b(0, 0.22, 0.7 - i * 0.28, 1.5, 0.16, 0.21, metal);
      break;
    case "Kanban board":
      for (const x of [-0.75, 0.75]) b(x, 1.1, 0, 0.1, 2.2, 0.18);
      b(0, 1.5, 0, 1.75, 1.55, 0.16, ice);
      for (let x = 0; x < 4; x++)
        for (let i = 0; i < 3; i++)
          b(
            -0.6 + x * 0.4,
            2 - i * 0.44,
            0.1,
            0.31,
            0.32,
            0.05,
            [red, gold, green, blue][x],
          );
      break;
    case "Shipping":
    case "Receiving":
      b(0, 0.23, 0, 1.82, 0.42, 1.8);
      for (let i = 0; i < 7; i++)
        b(-0.75 + i * 0.25, 0.5, 0, 0.18, 0.1, 1.64, metal);
      for (const x of [-0.91, 0.91])
        b(x, 0.55, 0, 0.08, 1.1, 1.82, kind === "Shipping" ? gold : green);
      break;
    case "Cart":
    case "Forklift":
      b(0, 0.12, 0, 1.8, 0.2, 1.8, iron);
      b(0, 0.84, -0.5, 1.15, 1.5, 0.6, kind === "Cart" ? green : gold);
      b(0, 1, -0.15, 0.76, 0.44, 0.1, dark);
      for (const x of [-0.7, 0.7]) b(x, 0.3, 0.1, 0.08, 0.12, 1.4, ice);
      break;
    case "Dispatch rack":
      for (const s of pair) b(s * 0.76, 1, 0, 0.11, 2, 0.87, iron);
      for (const y of [0.1, 0.93, 1.76]) b(0, y, 0, 1.71, 0.14, 1.3, gold);
      break;
    default:
      throw Error("Missing station model: " + kind);
  }
  const home = motion.position.clone();
  return {
    root,
    step(t) {
      const pulse = Math.sin(t * 4);
      if (action === "spin") motion.rotation.z = t * 4;
      if (action === "spinX") motion.rotation.x = t * 5;
      if (action === "spinY") motion.rotation.y = t * 4;
      if (action === "pivot") motion.rotation.y = pulse * 0.67;
      if (action === "slide") motion.position.x = home.x + pulse * 0.24;
      if (action === "drop") motion.position.y = home.y - (pulse + 1) * 0.13;
      if (action === "needle")
        motion.position.y = home.y + Math.sin(t * 9) * 0.09;
    },
  };
}
