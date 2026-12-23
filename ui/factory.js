import { pose, laneOffset as laneZ } from "./drive.js";
import { floorTools } from "./floorTools.js";
import { workpieces } from "./products.js";
import * as T from "three";
import { OrbitControls } from "three/addons/controls/OrbitControls.js";

// Dimensions are in metres. All meshes are built here, including the reference CNC.
export function factory(host, pick) {
  const renderer = new T.WebGLRenderer({ antialias: true });
  const canvas = renderer.domElement;
  host.append(canvas);
  renderer.setPixelRatio(Math.min(devicePixelRatio, 1.5));
  renderer.shadowMap.enabled = true;
  renderer.shadowMap.type = T.PCFShadowMap;
  const scene = new T.Scene();
  scene.background = new T.Color(0x53636a);
  const sky = new T.HemisphereLight(0xfffaff, 0x8fa8ac, 2.1);
  const sun = new T.DirectionalLight(0xffefd4, 3.1);
  sun.position.set(5, 28, 16);
  sun.target.position.set(13, 0, 8);
  sun.castShadow = true;
  sun.shadow.mapSize.set(2048, 2048);
  Object.assign(sun.shadow.camera, {
    left: -20,
    right: 20,
    top: 20,
    bottom: -20,
    near: 0.1,
    far: 80,
  });
  sun.shadow.normalBias = 0.018;
  scene.add(sky, sun, sun.target);
  const cam = new T.OrthographicCamera(-14, 14, 9, -9, 0.1, 500);
  const controls = new OrbitControls(cam, canvas);
  controls.maxPolarAngle = Math.PI * 0.46;
  controls.minZoom = 0.12;
  controls.maxZoom = 4;
  function resize() {
    if (renderer.getPixelRatio() !== Math.min(devicePixelRatio, 1.5))
      renderer.setPixelRatio(Math.min(devicePixelRatio, 1.5));
    renderer.setSize(innerWidth, innerHeight);
    cam.right = (9 * innerWidth) / innerHeight;
    cam.left = -cam.right;
    cam.updateProjectionMatrix();
  }
  resize();
  window.addEventListener("resize", resize);
  const floor = new T.Group(),
    walls = new T.Group(),
    bay = new T.Group();
  scene.add(floor, walls, bay);
  const cube = new T.BoxGeometry(),
    materials = new Map();
  function mat(color) {
    if (!materials.has(color))
      materials.set(
        color,
        new T.MeshStandardMaterial({ color, metalness: 0.24, roughness: 0.62 }),
      );
    return materials.get(color);
  }
  function box(parent, x, y, z, w, h, d, color, name = "") {
    const m = new T.Mesh(cube, mat(color));
    m.scale.set(w, h, d);
    m.position.set(x, y, z);
    m.name = name;
    m.castShadow = h > 0.08;
    m.receiveShadow = true;
    parent.add(m);
    return m;
  }
  const steel = 0x304552,
    yellow = 0xffb334,
    light = 0xbac9d0,
    teal = 0x16777e,
    black = 0x172631;
  box(floor, 60, -0.15, 40, 120, 0.3, 80, 0x899398, "Slab");
  const grid = new T.GridHelper(120, 60, 0x76858a, 0x76858a);
  grid.position.set(60, 0.01, 60);
  floor.add(grid);
  for (let x = 0; x < 120; x += 6) {
    box(walls, x + 3, 2.8, -0.18, 6, 5.6, 0.25, light);
    box(walls, x + 0.15, 2.9, 0.1, 0.3, 5.8, 0.35, steel);
    for (let i = 0; i < 5; i++)
      box(walls, x + 1 + i, 4.3, 0.02, 0.96, 1.55, 0.1, 0x6996a4);
    box(walls, x + 3, 1, 0.03, 6, 0.12, 0.12, teal);
  }
  const westPanels = [];
  let receivingWall;
  for (let z = 0; z < 80; z += 8) {
    const panel = box(walls, 0, 2.5, z + 4, 0.15, 5, 7.9, light);
    westPanels.push(panel);
    if (z === 8) receivingWall = panel;
  }
  const inbound = new T.Group(),
    truck = new T.Group();
  scene.add(inbound);
  const apron = new T.Group();
  inbound.add(apron);
  apron.add(truck);
  const officeStaff = [0, 3, 4, 5, 9];
  for (const i of officeStaff.keys()) {
    const x = 2 + i * 1.45;
    box(inbound, x, 0.43, 1.7, 1.3, 0.82, 0.7, steel, "Office");
    box(inbound, x, 0.89, 1.7, 1.4, 0.1, 0.78, light);
    box(inbound, x, 1.21, 1.55, 0.68, 0.45, 0.08, black);
    box(inbound, x, 1.21, 1.6, 0.61, 0.38, 0.04, teal);
  }
  box(apron, -4, -0.12, 11, 8, 0.22, 4, steel, "Receiving apron");
  for (const z of [9.55, 12.45]) {
    box(apron, -4, 0.015, z, 8, 0.03, 0.12, yellow);
    box(apron, 0, 2, z, 0.24, 4, 0.28, yellow);
  }
  box(apron, 0, 4, 11, 0.3, 0.3, 3.25, steel, "Receiving");
  const infill = box(apron, 0, 2.5, 14.25, 0.15, 5, 3.4, light);
  box(truck, -2.85, 1.8, 11, 5.3, 2.45, 2.32, light, "Supplier truck");
  box(truck, -2.85, 1.4, 11, 5.32, 0.35, 2.35, teal);
  box(truck, -6.49, 1.35, 11, 1.86, 1.86, 2.3, teal);
  box(truck, -6.68, 1.98, 11, 1.52, 0.6, 2.36, steel);
  box(truck, -3.8, 0.59, 11, 7.3, 0.4, 2.12, black);
  for (const x of [-6.55, -2, -1])
    for (const z of [9.94, 12.06]) {
      const tire = new T.Mesh(
        new T.CylinderGeometry(0.45, 0.45, 0.33, 16),
        mat(black),
      );
      tire.rotation.x = Math.PI / 2;
      tire.position.set(x, 0.45, z);
      truck.add(tire);
    }
  for (let i = 0; i < 4; i++)
    box(
      floor,
      0.55,
      1,
      1 + i * 1.1,
      0.8,
      2,
      0.94,
      [yellow, 0x358cc1, teal, steel][i],
      "Service cabinet",
    );
  const racks = new T.Group();
  scene.add(racks);
  for (let k = 0; k < 10; k++) {
    const x = 1 + k * 11;
    for (const h of [0.4, 1.3, 2.2])
      box(racks, x, h, 43, 0.85, 0.15, 54, yellow, "Stock lanes");
    for (let z = 17; z < 70; z += 6) {
      box(racks, x, 1.3, z, 0.77, 2.6, 0.14, steel, "Audit rack");
      box(racks, x, 0.86, z + 1.8, 0.67, 0.75, 3.4, 0xb78351, "Receiving bins");
    }
  }
  const barrier = box(
    racks,
    104,
    0.18,
    43,
    9,
    0.12,
    52,
    0xc65726,
    "Closed aisle",
  );
  const lamps = [];
  const heads = new Map();
  function carriage(group, tool) {
    const head = new T.Group();
    group.add(head);
    head.position.set(0, 1.56, 1.41);
    box(head, 0, 0.14, 0, 0.24, 0.41, 0.13, light, tool);
    box(head, 0, -0.15, 0, 0.07, 0.18, 0.1, yellow, tool);
    box(group, -0.05, 1.24, 1.415, 1.5, 0.1, 0.12, teal, tool);
    box(group, -0.05, 1.34, 1.415, 0.93, 0.12, 0.12, light, tool);
    heads.set(tool, head);
  }
  for (let i = 0; i < 4; i++) {
    const g = new T.Group();
    bay.add(g);
    g.position.set(7 + i * 6, 0, 9);
    const name = ["Saw", "Surface grinder", "Assembly", "Inspection cell"][i];
    const b = (...a) => box(g, ...a, name);
    carriage(g, ["Saw", "Grinder", "Assembly", "Test"][i]);
    b(0, 0.19, 0, 4.3, 0.38, 2.6, black);
    b(0, 1.4, 0, 4.15, 2.1, 2.48, light);
    b(-1.51, 1.46, 0.06, 0.95, 2.18, 2.55, teal);
    b(-0.02, 1.51, 1.28, 1.93, 1.91, 0.14, steel);
    b(-0.02, 1.59, 1.36, 1.68, 1.04, 0.05, 0x10333e);
    b(0.91, 1.4, 1.41, 0.07, 0.84, 0.12, yellow);
    b(1.53, 1.45, 1.42, 0.7, 1.1, 0.4, black);
    b(1.53, 1.65, 1.64, 0.54, 0.39, 0.05, 0x69c5d0);
    for (let j = 0; j < 4; j++)
      b(
        1.32 + j * 0.14,
        1.2,
        1.64,
        0.08,
        0.08,
        0.05,
        j === 0 ? 0xe34826 : light,
      );
    b(1.65, 2.65, 0.8, 0.08, 0.5, 0.08, black);
    lamps.push(b(1.65, 2.94, 0.8, 0.2, 0.26, 0.2, 0x6ad977));
    for (let j = 0; j < 6; j++)
      b(-1.5, 0.62 + j * 0.08, 1.35, 0.64, 0.03, 0.03, black);
    for (const side of [-1, 1]) {
      b(0, 0.023, side * 2, 5.3, 0.025, 0.07, yellow);
      b(side * 2.65, 0.023, 0, 0.07, 0.025, 4, yellow);
      box(
        g,
        side * 2.23,
        0.82,
        0,
        0.38,
        0.35,
        0.6,
        side < 0 ? 0x33baff : yellow,
        side < 0 ? "Infeed" : "Outfeed",
      );
    }
  }
  for (const z of [3, 5.6])
    box(bay, 15, 0.024, z, 28, 0.024, 0.09, yellow, "Aisle");
  for (let i = 0; i < 5; i++) {
    box(bay, 4 + i * 3, 0.6, 14, 2.5, 1.2, 1.4, steel, "Work bench");
    box(bay, 4 + i * 3, 1.22, 14, 2.7, 0.1, 1.6, 0xcd9759, "Work bench");
    for (let j = 0; j < 3; j++)
      box(
        bay,
        3.4 + i * 3 + j * 0.56,
        1.46,
        14,
        0.5,
        0.4,
        0.72,
        teal,
        "Parts bin",
      );
  }
  const tools = floorTools(renderer, scene, cam, box, mat);
  const site = new T.Group();
  scene.add(site);
  let lastLayout = "";
  const belt = new T.Group();
  scene.add(belt);
  const parcels = [];
  for (let i = 0; i < 3; i++) {
    box(belt, i * 2, 1.04, 0, 1.99, 0.25, 0.8, steel);
    for (let j = 0; j < 5; j++)
      box(belt, i * 2 + j * 0.4 - 0.8, 1.18, 0, 0.28, 0.04, 0.72, light);
    parcels.push(box(belt, i * 2, 1.4, 0, 0.4, 0.45, 0.5, yellow));
  }
  const annex = box(scene, 136, -0.15, 40, 32, 0.3, 80, 0x93a6b1);
  const preview = box(scene, 0, 0.5, 0, 1, 1, 1, 0x6dbfff);
  const rail = box(scene, 0, 3.35, 9, 1, 0.12, 0.16, steel);
  const branches = new T.Group();
  scene.add(branches);
  const shuttle = box(scene, 0, 3.14, 9, 0.95, 0.23, 0.8, yellow);
  const overhead = box(scene, 0, 2.81, 9, 0.65, 0.45, 0.65, 0xca9464);
  function access(s) {
    const carrier = s?.Transfer;
    branches.visible = rail.visible = shuttle.visible = !!carrier?.Kind;
    overhead.visible =
      shuttle.visible && ["Travel", "Unload"].includes(carrier.Stage);
    if (shuttle.visible) {
      const width = s.Extended ? 124 : 32;
      rail.scale.x = width;
      rail.position.x = width / 2;
      shuttle.position.x = overhead.position.x = carrier.At.X * 2 + 1;
      shuttle.position.z = overhead.position.z = carrier.At.Z * 2 + 1;
    }
    const b = s?.Belt;
    belt.visible = !!b && (b.Planned || b.Live);
    if (b) {
      belt.position.set(b.Start.X * 2 + 3, 0, b.Start.Z * 2 + 1.7);
      parcels.forEach((m, i) => (m.visible = !!b.Slots[i]));
    }
    annex.visible = !!(s?.Expanding || s?.Extended);
    preview.visible = !!s?.Relocation;
    if (preview.visible) {
      const t = s.Relocation.Target;
      preview.position.set(t.X * 2 + t.Width, 0.8, t.Z * 2 + t.Depth);
      preview.scale.set(t.Width * 2, 1.6, t.Depth * 2);
    }
  }
  function layout(assets, greenfield = false) {
    const door = assets.find((a) => a.Kind === "Truck dock");
    infill.visible = !greenfield;
    apron.visible = !greenfield || !!door;
    apron.position.z = greenfield && door ? door.Z * 2 + 1 - 11 : 0;
    westPanels.forEach(
      (p, i) =>
        (p.visible =
          mode !== "Workshop" ||
          (greenfield ? !door || i !== Math.floor(door.Z / 4) : i !== 1)),
    );
    const key =
      String(greenfield) +
      JSON.stringify(assets, [
        "ManualBench",
        "Narrow",
        "Bay",
        "PadFace",
        "Unit",
        "Kind",
        "X",
        "Z",
        "State",
        "Width",
        "Depth",
        "Turn",
      ]);
    if (key === lastLayout) return;
    lastLayout = key;
    site.clear();
    if (
      greenfield &&
      !assets.some((a) => a.Kind === "Aisle" && a.X === 0 && a.Z === 4)
    )
      box(site, 1, 0.09, 9, 1.86, 0.13, 1.86, yellow, "Entrance");
    tools.reset();
    branches.clear();
    heads.clear();
    for (let i = 0; i < 4; i++)
      heads.set(
        ["Saw", "Grinder", "Assembly", "Test"][i],
        bay.children[i].children[0],
      );
    for (const a of assets) {
      if (a.State === "Drained") continue;
      const x = a.X * 2 + a.Width,
        z = a.Z * 2 + a.Depth;
      const live = a.State === "Live";
      const name = (a.Unit || a.Kind) + " · " + a.State;
      if (a.Kind === "Aisle") {
        if (mode === "Workshop") {
          tools.pad(site, a, assets);
          if (live) {
            for (const [dx, dz] of [
              [0, 1],
              [1, 0],
            ]) {
              if (a.Z === 4 && dx && a.X < 61) continue;
              if (
                assets.some(
                  (p) =>
                    p.Kind === "Aisle" &&
                    p.State === "Live" &&
                    p.X === a.X + dx &&
                    p.Z === a.Z + dz,
                )
              )
                box(
                  branches,
                  x + dx,
                  3.35,
                  z + dz,
                  dx ? 2 : 0.16,
                  0.12,
                  dz ? 2 : 0.16,
                  steel,
                );
            }
          }
        }
        box(
          site,
          x,
          0.035,
          z,
          2,
          0.04,
          2,
          live ? (a.Narrow ? 0x86512d : steel) : 0x548193,
          name,
        );
        if (mode === "Workshop" && live) {
          if (!a.Narrow) {
            box(site, x, 0.066, z - 0.31, 0.96, 0.02, 0.045, 0xc5d7dd, name);
            box(site, x - 0.31, 0.066, z, 0.045, 0.02, 0.96, 0xc5d7dd, name);
          }
          box(site, x, 0.066, z + 0.22, 1.96, 0.02, 0.04, 0xe8b850, name);
          box(site, x + 0.22, 0.066, z, 0.04, 0.02, 1.96, 0xe8b850, name);
        }
        continue;
      }
      if (a.Kind === "Services") {
        box(
          site,
          x,
          0.1,
          z - 0.72,
          1.96,
          0.11,
          0.14,
          live ? 0x4ddb93 : 0xa2e7fc,
          name,
        );
        continue;
      }
      if (
        mode === "Workshop" &&
        !["Hold", "WIP", "Annex store", "Feeder"].includes(a.Kind)
      ) {
        tools.install(site, a);
        continue;
      }
      if (
        live &&
        [
          "Raw",
          "Finished",
          "WIP",
          "Hold",
          "Annex store",
          "Dispatch rack",
        ].includes(a.Kind)
      ) {
        for (const side of [-1, 1])
          box(site, x + side * 0.85, 1.15, z, 0.09, 2.3, 1.65, steel, name);
        for (const h of [0.16, 1.05, 1.94]) {
          box(site, x, h, z, 1.8, 0.1, 1.58, yellow, name);
          for (const side of [-1, 1])
            box(
              site,
              x + side * 0.4,
              h + 0.33,
              z,
              0.71,
              0.56,
              1.31,
              a.Kind === "Hold" ? 0xbb6944 : 0xb08458,
              name,
            );
        }
        continue;
      }
      if (live && ["Shipping", "Receiving"].includes(a.Kind)) {
        box(site, x, 0.24, z, 1.84, 0.42, 1.86, steel, name);
        for (let i = -3; i <= 3; i++)
          box(site, x + i * 0.25, 0.48, z, 0.19, 0.1, 1.64, light, name);
        for (const i of [-1, 1])
          box(site, x + i * 0.92, 0.56, z, 0.08, 1.1, 1.83, yellow, name);
        continue;
      }
      const c = live ? teal : a.State === "Draft" ? 0x347fad : yellow;
      if (live && ["Saw", "Grinder", "Assembly", "Test"].includes(a.Kind)) {
        const model =
          bay.children[
            ["Saw", "Grinder", "Assembly", "Test"].indexOf(a.Kind)
          ].clone();
        heads.set(a.Unit || a.Kind, model.children[0]);
        model.position.set(x, 0, z);
        model.scale.set(0.8, 0.8, 0.68);
        model.rotation.y = (-Math.PI / 2) * a.Turn;
        site.add(model);
        box(
          site,
          a.Port.X * 2 + 1,
          0.12,
          a.Port.Z * 2 + 1,
          0.6,
          0.15,
          0.6,
          yellow,
          (a.Unit || a.Kind) + " port",
        );
        continue;
      }
      box(
        site,
        x,
        0.15,
        z,
        2 * a.Width - 0.1,
        0.3,
        2 * a.Depth - 0.1,
        steel,
        name,
      );
      box(
        site,
        x,
        0.94,
        z,
        2 * a.Width - 0.3,
        1.44,
        2 * a.Depth - 0.3,
        c,
        name,
      );
      box(
        site,
        x,
        1.75,
        z,
        2 * a.Width - 0.45,
        0.19,
        2 * a.Depth - 0.45,
        light,
        name,
      );
      box(
        site,
        a.Port.X * 2 + 1,
        0.12,
        a.Port.Z * 2 + 1,
        0.6,
        0.15,
        0.6,
        yellow,
        (a.Unit || a.Kind) + " port",
      );
    }
  }
  // Local +X is the load end. The seat stays behind the controls and cargo.
  const seatX = -0.49,
    deckTop = 0.55;
  const movers = [0, 1].map((i) => {
    const g = new T.Group();
    scene.add(g);
    box(g, 0, 0.35, 0, 1.5, 0.4, 1, i ? yellow : teal);
    box(g, seatX, 0.64, 0, 0.35, 0.18, 0.62, steel);
    box(g, seatX, 0.76, 0, 0.42, 0.08, 0.72, black);
    box(g, -0.73, 0.98, 0, 0.09, 0.55, 0.72, black);
    box(g, -0.055, 0.91, 0, 0.07, 0.72, 0.08, steel);
    box(g, -0.055, 1.26, 0, 0.09, 0.07, 0.8, black);
    box(g, -0.055, 1.31, 0, 0.1, 0.04, 0.23, light);
    for (const x of [-0.55, 0.55])
      for (const z of [-0.45, 0.45])
        box(g, x, 0.22, z, 0.32, 0.44, 0.22, black);
    if (i) {
      for (const side of [-1, 1]) {
        box(g, 0.71, 1.21, side * 0.4, 0.09, 1.8, 0.09, steel);
        box(g, 0.4, 0.565, side * 0.26, 0.67, 0.04, 0.08, black);
      }
      box(g, 0.71, 2.1, 0, 0.09, 0.11, 0.9, yellow);
    }
    const thighs = new T.Group();
    thighs.visible = false;
    g.add(thighs);
    for (const side of [-1, 1])
      box(thighs, seatX + 0.11, 0.9, side * 0.175, 0.45, 0.2, 0.23, black);
    const beacon = box(g, seatX, 2.76, 0, 0.43, 0.13, 0.43, 0xff6635);
    beacon.visible = false;
    const cargo = new T.Group();
    g.add(cargo);
    for (let k = 0; k < 12; k++)
      box(
        cargo,
        i ? 0.84 : 0.33,
        (i ? 0.705 : 0.67) + Math.floor(k / 4) * 0.26,
        ((k % 4) - 1.5) * 0.24,
        i ? 0.6 : 0.61,
        0.24,
        0.21,
        0xe8a455,
      );
    return { g, cargo, thighs, beacon };
  });
  // Diagonally offset lane centres preserve separation on both axes.
  const walkOffset = 0.49;
  // Straight runs have a waiting strip along the edge. At junctions
  // both axes carry traffic, so use six compact posts in the refuge.
  function post(p, shop) {
    const n = (p.Post || 1) - 1;
    const x = (p.X - 1) / 2,
      z = (p.Z - 1) / 2;
    let across = false,
      down = false;
    for (const a of shop.Layout || []) {
      if (a.Kind !== "Aisle" || a.State !== "Live") continue;
      if (a.Z === z && Math.abs(a.X - x) === 1) across = true;
      if (a.X === x && Math.abs(a.Z - z) === 1) down = true;
    }
    if (across && down)
      return {
        ...p,
        X: p.X + 0.7 + 0.19 * (n % 2),
        Z: p.Z + 0.69 + 0.12 * Math.floor(n / 2),
        size: 0.22,
      };
    if (down)
      return {
        ...p,
        X: p.X + 0.84,
        Z: p.Z - 0.55 + 0.29 * n,
        size: 0.34,
        yaw: Math.PI / 2,
      };
    return { ...p, X: p.X - 0.825 + 0.33 * n, Z: p.Z + 0.84, size: 0.39 };
  }

  function traffic(fleet, workshop) {
    inbound.visible = !!workshop;
    if (!workshop) receivingWall.visible = true;
    truck.visible =
      !!workshop &&
      (workshop.Jobs.some((j) => j.Purchase?.Stage === "Unloading") ||
        workshop.SpareRuns?.some((q) => q.Stage === "Unloading"));
    movers.forEach(({ g, cargo, beacon }, i) => {
      const v = fleet[i];
      g.visible = !!v;
      beacon.visible = !!(v?.Lot && v.Reason && v.Reason !== "Crossing");
      if (v) {
        g.rotation.y = 0;
        if (workshop) g.scale.set(0.32, 0.56, 0.41);
        else g.scale.setScalar(1);
        g.position.set(
          v.At.X * 2 + 1 + (workshop ? laneZ(v) : 0),
          0.08,
          v.At.Z * 2 + 1 + (workshop ? laneZ(v) : 0),
        );
        cargo.visible = v.Stage === "Travel" || v.Stage === "Unload";
        if (cargo.visible) {
          const lot = workshop?.Lots[v.Lot - 1];
          const size =
            v.Destination === "Store" && lot
              ? workshop.Lots.filter(
                  (l) =>
                    l.Claim === lot.Claim &&
                    (l.Place === v.Kind || l.Place === "Pallet"),
                ).reduce((n, l) => n + l.Qty, 0)
              : (v.Feed?.Lots?.length || 1) * (lot?.Qty || 1);
          cargo.children.forEach((p, k) => {
            p.visible = k < size;
            p.position.z = ((k % 4) - (Math.min(size, 4) - 1) / 2) * 0.24;
          });
        }
      }
    });
  }
  const parts = [];
  const limb = new T.CylinderGeometry(0.47, 0.5, 1, 9);
  const dome = new T.SphereGeometry(0.5, 12, 8);
  const torso = new T.CylinderGeometry(0.53, 0.48, 1, 10);
  for (const [x, y, z, w, h, d, c] of [
    [0, 1.1, 0, 0.48, 0.69, 0.32, 0xf67a22],
    [0, 0.91, 0, 0.49, 0.06, 0.33, 0xcdd4d6],
    [-0.135, 0.085, 0.035, 0.21, 0.17, 0.32, black],
    [0.135, 0.085, 0.035, 0.21, 0.17, 0.32, black],
    [-0.32, 0.81, 0, 0.16, 0.19, 0.19, 0xa59572],
    [0.32, 0.81, 0, 0.16, 0.19, 0.19, 0xa59572],
    [0, 1.72, 0.046, 0.41, 0.044, 0.43, yellow],
    [0, 1.58, 0.098, 0.28, 0.082, 0.106, steel],
    [0, 1.2, 0, 0.5, 0.09, 0.34, 0xffea82],
    [0, 1.56, 0, 0.29, 0.31, 0.29, 0xbb8666],
    [0, 1.76, 0, 0.38, 0.17, 0.4, yellow],
    [-0.14, 0.4, 0, 0.21, 0.8, 0.25, black],
    [0.14, 0.4, 0, 0.21, 0.8, 0.25, black],
    [-0.32, 1.11, 0, 0.13, 0.62, 0.22, steel],
    [0.32, 1.11, 0, 0.13, 0.62, 0.22, steel],
  ]) {
    const geometry =
      y === 1.56 || y === 1.76 || y === 0.81
        ? dome
        : y === 1.58 || y === 0.085
          ? cube
          : y === 1.1
            ? torso
            : limb;
    const m = new T.InstancedMesh(geometry, mat(c), 500);
    m.count = 0;
    m.castShadow = true;
    m.frustumCulled = false;
    scene.add(m);
    parts.push({ m, x, y, z, w, h, d });
  }
  const ring = new T.Mesh(
    new T.RingGeometry(0.55, 0.66, 32),
    new T.MeshBasicMaterial({ color: 0xffcc32 }),
  );
  ring.rotation.x = -Math.PI / 2;
  scene.add(ring);
  let people = [],
    top = false,
    angle,
    mode,
    following = false;
  const matrix = new T.Matrix4();
  let playback = null;
  function update(list, idx, shop, w, speed, legs = []) {
    const previous = playback;
    playback = null;
    if (shop || w?.Site?.Fleet?.length)
      list = list.map((p, i) => {
        const vehicle = (shop || w.Site).Fleet?.[i - 6];
        if (
          vehicle &&
          p.Role === vehicle.Kind + " driver" &&
          !p.Walking &&
          p.X === vehicle.At.X * 2 + 1 &&
          p.Z === vehicle.At.Z * 2 + 1
        )
          return { ...p, ride: i - 6 };
        if (!shop) return p;
        if (p.Walking)
          return { ...p, X: p.X + walkOffset, Z: p.Z + walkOffset };
        if (p.Role === "Product engineer" || p.Role === "Expediter")
          return { ...p, X: p.Role === "Expediter" ? 4 : 2, Z: 4.2 };
        const desk = officeStaff.indexOf(i);
        if (desk >= 0) return { ...p, X: 2 + desk * 1.45, Z: 2.6 };
        if (p.Post === -3) return { ...p, queued: true };
        return post(p, shop);
      });
    if (shop && w) {
      const key =
        w.ID + "/" + (w.Focus || 0) + "/" + (w.Factory?.Handoffs || 0);
      const same = previous?.key === key && previous.speed === speed;
      const gap = same ? w.Time - previous.time : 0;
      const duration =
        speed && gap > 0 && gap <= 24 ? Math.min(0.24, gap / speed) : 0;
      if (same && !gap) {
        // traffic() reset the vehicle groups even if the clock is paused.
        // Preserve the time origin but reapply the same pose and driver.
        playback = {
          ...previous,
          idx,
          list,
          shop,
          legs: legs || [],
          drawn: null,
        };
      } else
        playback = {
          key,
          time: w.Time,
          speed,
          idx,
          start: performance.now(),
          duration,
          from: duration ? w.Time - gap : w.Time,
          legs: legs || [],
          list,
          shop,
        };
      animateWalk(performance.now());
    } else drawPeople(list, idx);
  }
  function animateWalk(now) {
    if (!playback) return;
    const { speed, time, start, duration, from, legs, list, idx, shop } =
      playback;
    const elapsed = Math.max(0, (now - start) / 1000);
    const t =
      speed === 1
        ? time + Math.min(1, elapsed)
        : duration
          ? from + (time - from) * Math.min(1, elapsed / duration)
          : time;
    if (playback.drawn === t && playback.selected === idx) return;
    playback.drawn = t;
    playback.selected = idx;
    const poses = list.slice();
    for (const leg of legs) {
      if (leg.End <= from || leg.Start > time) continue;
      const i = leg.Worker - 1;
      const p = list[i];
      const dist = Math.min(
        1,
        Math.max(0, (t - leg.Start) / (leg.End - leg.Start)),
      );
      const dx = leg.To.X - leg.From.X,
        dz = leg.To.Z - leg.From.Z;
      if (!p || poses[i]?.interpolating) continue;
      if (t >= leg.End) continue;
      if (leg.Vehicle) {
        if (p.Role === leg.Vehicle + " driver")
          poses[i] = { ...p, ride: i - 6, interpolating: true };
        continue;
      }
      const x = 1 + (leg.From.X + dx * dist) * 2 + walkOffset,
        z = 1 + (leg.From.Z + dz * dist) * 2 + walkOffset;
      poses[i] = {
        ...p,
        ride: undefined,
        queued: false,
        X: x,
        Z: z,
        interpolating: true,
        stride:
          !leg.Vehicle && t >= leg.Start ? Math.sin(dist * 4 * Math.PI) : 0,
        yaw: Math.atan2(dx, dz),
      };
    }
    const transfer = legs.find(
      (a) => a.Vehicle === "Transfer belt" && a.End > t && a.Start <= time,
    );
    if (transfer) {
      const f = Math.max(
        0,
        (t - transfer.Start) / (transfer.End - transfer.Start),
      );
      const x =
          1 + 2 * (transfer.From.X + f * (transfer.To.X - transfer.From.X)),
        z = 1 + 2 * (transfer.From.Z + f * (transfer.To.Z - transfer.From.Z));
      shuttle.position.set(x, 3.14, z);
      overhead.position.set(x, 2.81, z);
    }
    // The carrier and driver share one pose during every interpolated leg.
    for (let k = 0; k < 2; k++) {
      const v = shop.Fleet?.[k];
      if (!v) continue;
      const moving = legs.find(
        (a) => a.Vehicle === v.Kind && a.End > t && a.Start <= time,
      );
      const { x, z, yaw } = pose(v, moving, t);
      movers[k].g.position.set(x, 0.08, z);
      movers[k].g.rotation.y = yaw;
    }
    drawPeople(poses, idx, shop);
  }
  const rotation = new T.Matrix4();
  function drawPeople(list, idx, shop) {
    // Mount after interpolation. Paused, moving and parked drivers all use
    // the exact same vehicle transform, including its current lane.
    for (const m of movers) m.thighs.visible = false;
    if (movers.some((m) => m.g.visible))
      list = list.map((p) => {
        const g = movers[p.ride]?.g;
        if (!g?.visible) return p;
        movers[p.ride].thighs.visible = true;
        return {
          ...p,
          X: g.position.x + seatX * g.scale.x * Math.cos(g.rotation.y),
          scale: g.scale,
          Z: g.position.z - seatX * g.scale.x * Math.sin(g.rotation.y),
          deck: g.position.y + deckTop * g.scale.y,
          yaw: Math.PI / 2 + g.rotation.y,
        };
      });
    people = list;
    for (const { m, x, y, z, w, h, d } of parts) {
      m.count = list.length;
      list.forEach((p, i) => {
        if (p.deck) {
          // Bend the legs over the cushion, plant the boots on the footboard
          // and extend the forearms to the steering bar.
          let up = y - 0.395,
            forward = z,
            length = h,
            depth = d,
            pitch = 0;
          if (y === 0.085) {
            up = y + 0.001;
            forward = 0.27;
            depth = 0.25;
          }
          if (y === 0.4) {
            up = 0.245;
            forward = 0.24;
            length = 0.26;
            depth = 0.18;
          }
          if (y === 1.11) {
            up = 0.815;
            forward = 0.2;
            length = 0.51;
            pitch = -1.16;
          }
          if (y === 0.81) {
            up = 0.72;
            forward = 0.42;
          }
          matrix
            .makeRotationY(p.yaw)
            .multiply(rotation.makeRotationX(pitch))
            .scale(
              vec.set(w * p.scale.z, length * p.scale.y, depth * p.scale.x),
            );
          matrix.setPosition(
            p.X +
              forward * p.scale.x * Math.sin(p.yaw) +
              x * p.scale.z * Math.cos(p.yaw),
            p.deck + up * p.scale.y,
            p.Z +
              forward * p.scale.x * Math.cos(p.yaw) -
              x * p.scale.z * Math.sin(p.yaw),
          );
          m.setMatrixAt(i, matrix);
          return;
        }
        if (p.queued) {
          m.setMatrixAt(i, matrix.makeScale(0, 0, 0));
          return;
        }
        const size = shop ? (p.Post === -2 ? 0.74 : p.size || 0.32) : 1;
        const stride = (p.stride || 0) * Math.sign(x),
          yaw = p.yaw || 0;
        const foot = y === 0.085,
          arm = Math.abs(x) > 0.25;
        const swing = foot
          ? 0.28
          : y === 0.4
            ? 0.145
            : arm
              ? y < 1
                ? -0.22
                : -0.12
              : 0;
        const z1 = z + swing * stride;
        const tilt =
          y === 0.4 ? -0.36 * stride : y === 1.11 ? 0.34 * stride : 0;
        matrix
          .makeRotationY(yaw)
          .multiply(rotation.makeRotationX(tilt))
          .scale(vec.set(w * size, h * (size === 1 ? 1 : 0.68), d * size));
        matrix.setPosition(
          p.X + size * (x * Math.cos(yaw) + z1 * Math.sin(yaw)),
          (y + (foot ? 0.07 * Math.max(0, stride) : 0)) *
            (size === 1 ? 1 : 0.68),
          p.Z + size * (z1 * Math.cos(yaw) - x * Math.sin(yaw)),
        );
        m.setMatrixAt(i, matrix);
      });
      m.instanceMatrix.needsUpdate = true;
      m.boundingSphere = null;
    }
    if (following && list[idx]) {
      const delta = new T.Vector3(list[idx].X, 0, list[idx].Z).sub(
        controls.target,
      );
      controls.target.add(delta);
      cam.position.add(delta);
      controls.update();
    }
    ring.visible = !!list[idx];
    if (list[idx]) ring.position.set(list[idx].X, 0.06, list[idx].Z);
  }
  function home() {
    following = false;
    top = false;
    controls.enableRotate = true;
    controls.target.set(13, 0, 8);
    cam.position.set(27, 16, 28);
    cam.zoom = 1;
    if (!["Hall", "Shell", "Bay"].includes(mode)) {
      controls.target.set(16, 0, 9);
      cam.position.set(30, 16, 29);
      cam.zoom = 0.65;
    }
    if (
      [
        "Shell",
        "Resume",
        "Restart",
        "Scrap",
        "Defects",
        "Portfolio",
        "Workshop",
      ].includes(mode)
    ) {
      controls.target.set(16, 0, 9);
      cam.position.set(25, 21, 29);
      cam.zoom = mode === "Workshop" ? 0.49 : 0.45;
    }
    if (mode === "Hall" || mode === "Works") {
      controls.target.set(58, 0, 34);
      cam.position.set(72, 28, 58);
      cam.zoom = 0.18;
    }
    cam.updateProjectionMatrix();
    controls.update();
  }
  function plan() {
    top = !top;
    controls.enableRotate = !top;
    if (top) {
      angle = cam.position.clone().sub(controls.target);
      if (mode === "Workshop") cam.zoom = 0.45;
    }
    cam.updateProjectionMatrix();
    cam.position
      .copy(controls.target)
      .add(top ? new T.Vector3(0, 30, 0.001) : angle);
    controls.update();
    return top;
  }
  let start;
  canvas.addEventListener(
    "pointerdown",
    (e) => (start = [e.clientX, e.clientY]),
  );
  canvas.addEventListener("pointerup", (e) => {
    if (
      e.button !== 0 ||
      !start ||
      Math.hypot(e.clientX - start[0], e.clientY - start[1]) > 4
    )
      return;
    const ray = new T.Raycaster();
    ray.setFromCamera(
      {
        x: (2 * e.clientX) / innerWidth - 1,
        y: 1 - (2 * e.clientY) / innerHeight,
      },
      cam,
    );
    const hit = ray
      .intersectObjects([
        floor,
        ...(annex.visible ? [annex] : []),
        site,
        ...(bay.visible ? [bay] : []),
        ...parts.map((p) => p.m),
      ])
      .find((h) => h.object.name || h.instanceId !== undefined);
    if (!hit) return;
    const i = hit.instanceId;
    pick(
      (i !== undefined ? people[i].Name : hit.object.name) +
        " · " +
        Math.floor(hit.point.x / 2) +
        ", " +
        Math.floor(hit.point.z / 2),
      i,
      ray.ray.intersectPlane(
        new T.Plane(new T.Vector3(0, 1, 0), 0),
        new T.Vector3(),
      ),
    );
  });
  const labels = document.createElement("div");
  labels.id = "signs";
  host.append(labels);
  const badges = Array.from({ length: 38 }, () => {
    const span = document.createElement("span");
    labels.append(span);
    return span;
  });
  let reading = null;
  function signs(w, speed) {
    reading = w;
    barrier.visible = !!w?.AisleClosed;
    for (const head of heads.values()) head.userData.busy = false;
    for (const b of badges) {
      b.hidden = true;
      b.at = null;
    }
    if (!w) return;
    const sites = w.Site?.Layout || [];
    const ops = new Map();
    for (const job of w.Market?.Jobs || []) {
      for (const [i, op] of job.Operations.entries())
        if (op.Station && !op.End) {
          if (!ops.has(op.Station))
            ops.set(op.Station, { Reason: "Staging inputs" });
        } else if (op.Start * 60 <= w.Time && op.End * 60 > w.Time) {
          ops.set(op.Station || job.Recipe.Steps[i].Tool, {
            Active: job.ID,
            End: op.End,
            Reason:
              op.Hold ||
              (op.SetupLeft
                ? "Setup · " + op.SetupLeft + " min"
                : op.Suspended
                  ? "Utility hold"
                  : ""),
          });
        }
    }
    tools.status(w, ops, speed);
    const names = w.Portfolio?.Tools || ["Saw", "Grinder", "Assembly", "Test"];
    names.forEach((k, i) => {
      const b = badges[i],
        asset = sites.find(
          (a) => (a.Unit || a.Kind) === k && a.State === "Live",
        );
      if (!b || (w.Site && !asset)) return;
      const c = asset?.OutputLot
        ? { Reason: "Blocked · #" + asset.OutputLot }
        : asset?.RepairLeft
          ? { Reason: "Repair · " + asset.RepairLeft + " min" }
          : w.Line?.Cells[i] || ops.get(k);
      b.classList.toggle("fault", !!asset?.RepairLeft);
      const head = heads.get(k);
      if (head) head.userData.busy = !!c?.Active && !c?.Reason;
      if (!w.Line && !w.Portfolio && !c) return;
      b.at = asset
        ? new T.Vector3(asset.X * 2 + asset.Width, 2.7, asset.Z * 2 + 1)
        : new T.Vector3(7 + i * 6, 3.1, 9);
      const ready =
        w.Line?.Ready ??
        (w.Market?.Jobs || []).filter((j) => j.Ready && !j.Depart).length;
      const operator = (
        w.Line
          ? w.People[i + (w.Site ? 2 : 1)]
          : w.People.find((p) => p.Role === k)
      )?.Name;
      const remaining = w.Line && w.Site ? c?.End : (c?.End || 0) * 60 - w.Time;
      const name =
        w.Mode === "Workshop" &&
        asset &&
        ["Assembly", "Test"].includes(asset.Kind)
          ? (asset.Cost && !asset.ManualBench ? "Auto " : "Manual ") + k
          : k;
      b.short =
        name +
        " · " +
        (c?.Reason ||
          (c?.Active ? "Run" : "Free") +
            (asset?.Wear >= asset?.ServiceAt * 0.8 &&
            asset?.ServiceAt > 0 &&
            !asset.RepairLeft
              ? " · worn"
              : "")) +
        (k === "Test" ? " · " + ready + " ready" : "");
      b.full =
        b.short +
        (asset?.Port ? " · port " + asset.Port.X + "," + asset.Port.Z : "") +
        (c?.Active
          ? " · #" +
            c.Active +
            " · " +
            remaining +
            "s · " +
            (operator ||
              (asset?.Unit && ["Assembly", "Test"].includes(asset.Kind)
                ? "Automatic"
                : "Crew"))
          : "");
      b.priority = c?.Reason ? 3 : c?.Active ? 2 : k === "Test" ? 1 : 0;
    });
    badges.sort((a, b) => (b.priority || 0) - (a.priority || 0));
  }
  const vec = new T.Vector3();
  let frame = 0;
  renderer.setAnimationLoop((now) => {
    const dt = Math.min(0.08, (now - frame) / 1000);
    frame = now;
    tools.animate(dt);
    animateWalk(now);
    for (const head of heads.values()) {
      head.position.x = head.userData.busy
        ? Math.sin(reading.Time * 0.7) * 0.52
        : 0;
    }
    renderer.render(scene, cam);
    if (!reading || labels.hidden) return;
    const used = [];
    for (const b of badges) {
      if (!b.at) continue;
      vec.copy(b.at).project(cam);
      const x = ((vec.x + 1) * innerWidth) / 2;
      let y = ((1 - vec.y) * innerHeight) / 2;
      const caption = cam.zoom > 0.89 ? b.full : b.short;
      const half = caption.length * 3.1 + 6;
      b.hidden =
        x < 0 ||
        x > innerWidth ||
        y < 0 ||
        y > innerHeight ||
        (cam.zoom < 0.4 && !b.priority);
      if (b.hidden) continue;
      while (
        used.some(
          (q) => Math.abs(q.y - y) < 23 && Math.abs(q.x - x) < q.half + half,
        )
      )
        y -= 24;
      used.push({ x, y, half });
      if (b.textContent !== caption) b.textContent = caption;
      b.style.left = x + "px";
      b.style.top = y + "px";
    }
  });
  return {
    thumbnail: tools.thumbnail,
    pointTool: tools.pointTool,
    ghost: tools.ghost,
    labels(show) {
      labels.hidden = !show;
    },
    plan,
    layout,
    access,
    products: workpieces(scene, box, mat),
    traffic,
    home,
    update,
    signs,
    position() {
      return {
        p: cam.position.clone(),
        target: controls.target.clone(),
        zoom: cam.zoom,
      };
    },
    locate(x, z) {
      following = false;
      const delta = new T.Vector3(x, 0, z).sub(controls.target);
      cam.position.add(delta);
      controls.target.add(delta);
      cam.zoom = 1.1;
      cam.updateProjectionMatrix();
      controls.update();
    },
    restore(v) {
      cam.position.copy(v.p);
      cam.zoom = v.zoom;
      controls.target.copy(v.target);
      cam.updateProjectionMatrix();
      controls.update();
    },
    indicators(line) {
      lamps.forEach((lamp, i) => {
        const cell = line?.Cells[i];
        lamp.material = mat(
          cell?.BlockedLot ? 0xe33518 : cell?.Active ? 0x4ee533 : 0xffba16,
        );
      });
    },
    follow() {
      following = true;
      cam.zoom = 1;
      cam.updateProjectionMatrix();
    },
    walls() {
      walls.visible = !walls.visible;
    },
    load(site) {
      mode = site;
      tools.pointTool(null);
      labels.hidden = site === "Workshop";
      racks.visible = site === "Works";
      signs(null);
      access(null);
      layout([]);
      traffic([]);
      walls.visible = true;
      bay.visible = ![
        "Hall",
        "Shell",
        "Resume",
        "Restart",
        "Scrap",
        "Defects",
        "Works",
        "Portfolio",
        "Workshop",
      ].includes(mode);
      update([], 0);
      home();
    },
  };
}
