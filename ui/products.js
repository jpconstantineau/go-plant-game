import * as T from "three";

// Proportional workpieces in metres. Early operations expose the unfinished structure.
export function workpieces(scene, box, mat) {
  const group = new T.Group();
  scene.add(group);
  const tube = new T.CylinderGeometry(1, 1, 1, 24),
    rim = new T.TorusGeometry(0.54, 0.043, 8, 36);
  let last = "";
  return (w) => {
    const m = w.Market,
      s = w.Site;
    const key = [
      w.ID,
      w.Focus,
      m?.Next,
      w.Revision,
      w.Mode === "Workshop"
        ? s.Fleet?.map((v) => v.Stage + v.Lot).join(",")
        : "",
    ].join("/");
    if (key === last) return;
    last = key;
    group.clear();
    if (!m) return;
    for (const job of m.Jobs) {
      if (!job.Released || job.Depart || job.Cancelled) continue;
      const r = job.Recipe,
        large = job.Slots / (job.Batch || 1) === 2;
      const shop = w.Mode === "Workshop";
      const active = shop
        ? job.Operations.flatMap((op, i) =>
            op.Start && !op.Output && op.Station ? [i] : [],
          )
        : [
            Math.max(
              0,
              job.Operations.findLastIndex((o) => o.End),
            ),
          ];
      for (const idx of active) {
        const tool = job.Ready
          ? "Finished"
          : job.Operations[idx].Station || r.Steps[idx].Tool;
        const asset = s?.Layout?.find((a) => (a.Unit || a.Kind) === tool);
        const g = new T.Group();
        const x = asset ? asset.X * 2 + asset.Width : 5 + (job.ID % 6) * 3;
        const z = asset ? asset.Z * 2 + asset.Depth : 14;
        g.position.set(x, asset ? 2.25 + ((job.ID - 1) % 3) * 0.28 : 1.75, z);
        g.scale.setScalar(large ? 1 : 0.75);
        group.add(g);
        if (shop) {
          const fixture = new T.Group();
          fixture.position.set(x, 0.16, z);
          fixture.rotation.y = (-asset.Turn * Math.PI) / 2;
          group.add(fixture);
          fixture.add(g);
          g.position.set(job.Batch ? -0.235 : 0, 1.12, 0.59);
          g.scale.setScalar(job.Batch ? 0.28 : 0.4);
          box(fixture, 0, 1.02, 0.58, 1.05, 0.15, 0.56, 0x2e7268, r.Name);
          box(fixture, 0, 0.68, 0.6, 0.12, 0.6, 0.18, 0x3f535a, r.Name);
        }
        const detail = idx >= r.Steps.length - 2;
        const color = detail ? (large ? 0xf3a536 : 0x3d9bba) : 0x909fa7,
          metal = 0xe6edf1,
          dark = 0x203340;
        function b(x, y, z, dx, dy, dz, c = color) {
          box(g, x, y, z, dx, dy, dz, c, r.Name);
        }
        function cylinder(x, y, z, rad, h, c = metal) {
          const a = new T.Mesh(tube, mat(c));
          a.position.set(x, y, z);
          a.scale.set(rad, h, rad);
          a.castShadow = true;
          a.name = r.Name;
          g.add(a);
          return a;
        }
        switch (r.Family) {
          case "Pumps":
          case "Geared drives":
            cylinder(0, 0.25, 0, 0.11, 1.4).rotation.z = Math.PI / 2;
            if (detail) {
              if (r.Family === "Pumps") {
                cylinder(-0.23, 0.31, 0, 0.36, 0.51, color);
                cylinder(-0.23, 0.72, 0, 0.11, 0.35);
                cylinder(-0.23, 0.9, 0, 0.19, 0.07);
              } else {
                b(-0.2, 0.35, 0, 0.64, 0.7, 0.68);
                cylinder(-0.2, 0.37, 0.38, 0.2, 0.13, dark).rotation.x =
                  Math.PI / 2;
              }
              cylinder(0.4, 0.3, 0, 0.27, 0.57, dark).rotation.z = Math.PI / 2;
            }
            break;
          case "Metal cabinets":
          case "Storage systems": {
            const h = large ? 1.55 : 0.95;
            b(0, 0.05, 0, 1.22, 0.1, 0.62);
            if (idx)
              for (const a of [-0.58, 0.58])
                b(a, h / 2, 0, 0.065, h, 0.62, metal);
            if (detail) {
              for (let y = 0.35; y <= h; y += 0.36)
                b(0, y, 0, 1.15, 0.05, 0.61);
              if (r.Family === "Metal cabinets") {
                b(0, h / 2, 0.32, 1.1, h, 0.04);
                b(0.39, h / 2, 0.38, 0.05, 0.19, 0.06, dark);
              }
              if (r.Code === "rack")
                for (const a of [-0.3, 0.3])
                  b(a, 0.5, 0.08, 0.52, 0.24, 0.44, dark);
            }
            break;
          }
          case "Office furniture":
            b(0, 0.72, 0, 1.7, 0.09, 0.84, 0xc69064);
            if (detail)
              for (const a of [-0.7, 0.7])
                b(a, 0.35, 0, 0.08, 0.7, 0.76, metal);
            if (large) b(0, 1.02, -0.38, 1.7, 0.55, 0.05);
            break;
          case "Light fixtures":
            b(0, 0.09, 0, 1.48, 0.18, large ? 1 : 0.32, dark);
            if (detail) b(0, 0.2, 0, 1.4, 0.05, large ? 0.93 : 0.26, 0xfff9dc);
            break;
          case "Tool carts":
            b(0, 0.5, 0, 1.2, 0.65, 0.68);
            if (detail) {
              for (const x of [-0.46, 0.46])
                for (const z of [-0.28, 0.28])
                  cylinder(x, 0.12, z, 0.12, 0.1, dark).rotation.x =
                    Math.PI / 2;
              for (let y = 0.32; y < 0.8; y += 0.18)
                b(0, y, 0.36, 0.89, 0.04, 0.05, metal);
              if (large) b(0, 0.87, 0, 1.57, 0.08, 0.8, metal);
            }
            break;
          case "Ventilation fans":
          case "Bicycle wheels": {
            const y = large ? 1.13 : 0.64;
            const wheel = new T.Mesh(rim, mat(dark));
            wheel.position.y = y;
            g.add(wheel);
            const fan = r.Family === "Ventilation fans";
            if (detail) {
              for (let i = 0; i < (fan ? 3 : 12); i++) {
                const angle = (i * Math.PI) / (fan ? 3 : 12);
                const bar = box(
                  g,
                  0,
                  y,
                  0,
                  1.03,
                  fan ? 0.15 : 0.02,
                  0.035,
                  fan ? color : metal,
                  r.Name,
                );
                bar.rotation.z = angle;
              }
              cylinder(0, y, 0, 0.1, 0.25).rotation.x = Math.PI / 2;
              if (fan) {
                b(0, 0.07, 0, 0.72, 0.12, 0.5, dark);
                b(0, y / 2, -0.14, 0.06, y, 0.09);
              }
            }
            break;
          }
          case "Packing equipment":
            b(0, 0.25, 0, 1.28, 0.5, 0.7);
            if (detail) {
              b(-0.5, 0.8, 0, 0.18, 0.65, 0.6, metal);
              if (large)
                cylinder(-0.1, 1, 0, 0.29, 0.38, dark).rotation.x = Math.PI / 2;
              else b(0, 1, 0, 1.25, 0.12, 0.27, dark);
            }
            break;
          default:
            b(0, 0.23, 0, 1.1, 0.4, 0.95, 0x65f6b3);
            b(0, 0.48, 0, 0.72, 0.12, 0.57, 0x357564);
        }
        if (shop && job.Batch === 2) {
          const twin = g.clone();
          twin.position.x = 0.235;
          g.parent.add(twin);
        }
      }
    }
  };
}
