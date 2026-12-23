import { batches, capacity } from "./batches.js";
import * as T from "three";
import { machine } from "./machines.js";

export function floorTools(renderer, scene, camera, box, mat) {
  const installed = new Map(),
    icons = new Map();
  const tileScene = new T.Scene(),
    eye = new T.OrthographicCamera(-2.05, 2.05, 1.65, -1.65, 0.1, 40);
  eye.position.set(3.1, 4.2, 6);
  eye.lookAt(0, 1.12, 0);
  const key = new T.DirectionalLight(0xfff4df, 3.6);
  key.position.set(4, 7, 6);
  tileScene.add(new T.HemisphereLight(0xe6faff, 0xc2c7ee, 2.15), key);
  const width = 160,
    height = 128,
    target = new T.WebGLRenderTarget(width, height, { samples: 4 });
  target.texture.colorSpace = T.SRGBColorSpace;
  function thumbnail(tool) {
    if (icons.has(tool)) return icons.get(tool);
    const { root } = machine(tool, box, mat);
    tileScene.add(root);
    const pixels = new Uint8Array(width * height * 4);
    const saved = renderer.getRenderTarget(),
      alpha = renderer.getClearAlpha();
    renderer.setClearAlpha(0);
    renderer.setRenderTarget(target);
    renderer.render(tileScene, eye);
    renderer.readRenderTargetPixels(target, 0, 0, width, height, pixels);
    renderer.setRenderTarget(saved);
    renderer.setClearAlpha(alpha);
    tileScene.remove(root);
    const canvas = document.createElement("canvas");
    canvas.width = width;
    canvas.height = height;
    const context = canvas.getContext("2d"),
      img = context.createImageData(width, height);
    for (let y = 0; y < height; y++)
      img.data.set(
        pixels.subarray(y * width * 4, (y + 1) * width * 4),
        (height - 1 - y) * width * 4,
      );
    context.putImageData(img, 0, 0);
    const uri = canvas.toDataURL();
    icons.set(tool, uri);
    return uri;
  }
  const opaque = (c) => new T.MeshBasicMaterial({ color: c });
  const lamps = {
    idle: opaque(0xe6ecf2),
    run: opaque(0x49ff84),
    wait: opaque(0xffad23),
    repair: opaque(0xff2515),
    blocked: opaque(0xff7627),
    install: opaque(0x5db4ff),
  };
  const guides = new T.Group(),
    ghosts = new T.Group();
  scene.add(guides, ghosts);
  let handler = null,
    on = false;
  const floor = new T.Plane(new T.Vector3(0, 1, 0), 0),
    ray = new T.Raycaster();
  const canvas = renderer.domElement;
  canvas.addEventListener("pointermove", (e) => {
    if (!handler || e.buttons) return;
    ray.setFromCamera(
      {
        x: (2 * e.clientX) / innerWidth - 1,
        y: 1 - (2 * e.clientY) / innerHeight,
      },
      camera,
    );
    handler(ray.ray.intersectPlane(floor, new T.Vector3()));
  });
  function pointTool(fn) {
    handler = fn;
    guides.visible = !!fn;
    ghosts.clear();
    canvas.style.cursor = fn ? "crosshair" : "";
  }
  const glass = new T.MeshBasicMaterial({
    transparent: true,
    opacity: 0.55,
    color: 0x5bffe2,
    depthWrite: false,
  });
  const bad = new T.MeshBasicMaterial({
    transparent: true,
    opacity: 0.75,
    color: 0xff4141,
  });
  const dir = [
    [0, 1],
    [-1, 0],
    [0, -1],
    [1, 0],
  ];
  const stores = new Map(),
    spills = new Map();
  const isRack = (a) =>
    ["Parts rack", "Goods rack", "WIP rack", "Raw", "Finished"].includes(
      a.Kind,
    );
  function rack(a) {
    const root = new T.Group(),
      c = ["Raw", "Parts rack"].includes(a.Kind)
        ? 0x35c7d1
        : a.Kind === "WIP rack"
          ? 0xab93ff
          : 0xffac49;
    for (const x of [-0.87, 0.87])
      for (const z of [-0.62, 0.62])
        box(root, x, 1.16, z, 0.1, 2.32, 0.1, 0x1e4051);
    for (let i = 0; i < 5; i++) {
      box(root, 0, 0.12 + i * 0.54, 0, 1.86, 0.09, 1.32, 0x314253);
      box(root, 0, 0.11 + i * 0.54, 0.68, 1.9, 0.12, 0.12, c);
    }
    return root;
  }
  function orientation(root, a) {
    root.rotation.y = (-Math.PI * a.Turn) / 2;
    if (!isRack(a)) root.scale.x = Math.max(a.Width, a.Depth) === 2 ? 1.64 : 1;
  }
  function ghost(pt, tool, assets, opts) {
    ghosts.clear();
    if (!assets) {
      const [dx, dz] = dir[opts.Turn];
      const n = tool === "Production bay" || tool === "Aisle" ? opts.Length : 1;
      for (let i = 0; i < n; i++) {
        const step = tool === "Aisle" ? [dx, dz] : [Math.abs(dz), Math.abs(dx)];
        box(
          ghosts,
          pt.X * 2 + 1 + i * step[0] * 2,
          0.18,
          pt.Z * 2 + 1 + i * step[1] * 2,
          1.92,
          0.22,
          1.92,
          0,
        ).material = bad;
      }
      return;
    }
    for (const a of assets) {
      if (a.Kind === "Services" && !a.Widen) continue;
      const x = a.X * 2 + a.Width,
        z = a.Z * 2 + a.Depth;
      box(
        ghosts,
        x,
        0.14,
        z,
        2 * a.Width - 0.08,
        0.12,
        a.Depth * 2 - 0.08,
        0,
      ).material = glass;
      if (a.Bay)
        box(
          ghosts,
          x - dir[a.PadFace || 0][0] * 2,
          0.14,
          z - dir[a.PadFace || 0][1] * 2,
          1.88,
          0.16,
          1.88,
          0,
        ).material = glass;
      if (a.Kind === "Aisle" || a.Widen) continue;
      const root = isRack(a)
        ? rack(a)
        : machine(a.Kind, box, mat, a.ManualBench).root;
      root.position.set(x, 0.23, z);
      orientation(root, a);
      box(
        ghosts,
        a.Port.X * 2 + 1,
        0.22,
        a.Port.Z * 2 + 1,
        0.62,
        0.21,
        0.62,
        0xffbd3b,
      );
      root.traverse((p) => {
        if (p.isMesh) {
          p.material = glass;
          p.castShadow = false;
        }
      });
      ghosts.add(root);
    }
  }
  function reset() {
    installed.clear();
    stores.clear();
    spills.clear();
    guides.clear();
    guides.visible = !!handler;
  }
  function pad(site, a, assets) {
    const face = a.PadFace || 0,
      [dx, dz] = dir[face];
    const px = a.X - dx,
      pz = a.Z - dz,
      x = px * 2 + 1,
      z = pz * 2 + 1;
    if (
      pz < 3 ||
      assets.some(
        (b) =>
          b.Kind !== "Services" &&
          b.X <= px &&
          b.X + b.Width > px &&
          b.Z <= pz &&
          b.Z + b.Depth > pz,
      )
    )
      return;
    if (a.Bay) {
      const group = new T.Group();
      group.position.set(x, 0, z);
      group.rotation.y = (-face * Math.PI) / 2;
      site.add(group);
      box(group, 0, 0.029, 0, 1.94, 0.045, 1.94, 0x586f78, "Open bay");
      for (const s of [-1, 1])
        box(group, s * 0.89, 0.08, 0, 0.07, 0.05, 1.87, 0xffcf54);
      box(group, 0, 0.08, -0.91, 1.86, 0.06, 0.07, 0xffcf54);
    }
    box(guides, x, 0.096, z, 1.82, 0.06, 1.82, 0x319a8a, "Free pad");
  }
  function install(site, a) {
    const id = a.Unit || a.Kind;
    if (isRack(a)) {
      const root = rack(a);
      root.position.set(a.X * 2 + 1, 0.12, a.Z * 2 + 1);
      orientation(root, a);
      const goods = ["Goods rack", "Finished"].includes(a.Kind),
        n = goods ? 2 : 3;
      const slots = [];
      for (let i = 0; i < 4 * n; i++)
        slots.push(
          box(
            root,
            (((i % n) - (n - 1) / 2) * 1.64) / n,
            0.38 + Math.floor(i / n) * 0.54,
            0,
            1.5 / n,
            0.41,
            1.03,
            goods ? 0xc8874c : 0x3b94a5,
          ),
        );
      root.traverse((p) => (p.name = id));
      if (a.State !== "Live") root.scale.y = 0.45;
      const light = box(root, 0, 2.38, 0, 1.85, 0.15, 0.8, 0xffb334, id);
      stores.set(id, { slots, light });
      const obstruction = new T.Group();
      obstruction.position.set(a.Port.X * 2 + 1.86, 0.08, a.Port.Z * 2 + 0.105);
      box(obstruction, 0, 0.11, 0, 0.37, 0.22, 0.37, 0xf04d21, id);
      box(obstruction, 0, 0.45, 0, 0.35, 0.52, 0.35, 0xe08944, id);
      box(obstruction, 0, 0.61, 0, 0.37, 0.08, 0.37, 0xfff3ba, id);
      obstruction.scale.set(0.55, 1, 0.55);
      obstruction.visible = false;
      spills.set(id, obstruction);
      site.add(obstruction);
      site.add(root);
      return;
    }
    const item = machine(a.Kind, box, mat, !a.Cost || a.ManualBench);
    const { root } = item;
    root.position.set(a.X * 2 + a.Width, 0.14, a.Z * 2 + a.Depth);
    orientation(root, a);
    if (
      [
        "Cart",
        "Forklift",
        "Truck dock",
        "Kanban board",
        "Wall",
        "Receiving",
        "Shipping",
      ].includes(a.Kind)
    ) {
      root.traverse((p) => (p.name = id));
      if (a.State !== "Live") root.scale.y = 0.4;
      site.add(root);
      return;
    }
    root.scale.z = 0.78;
    root.traverse((mesh) => {
      if (mesh.isMesh) mesh.name = id;
    });
    site.add(root);
    box(root, 0, -0.06, 0, 1.91, 0.14, 1.77, 0x344750, id);
    box(root, 0.81, 1.34, -0.64, 0.066, 2.61, 0.065, 0x27313e, id);
    const lamp = box(root, 0.81, 2.76, -0.64, 0.25, 0.37, 0.25, 0xffffff, id);
    const strip = box(root, 0, 0.06, 0.87, 1.79, 0.12, 0.08, 0xffffff, id);
    const cross = new T.Group();
    root.add(cross);
    for (const s of [-1, 1]) {
      const arm = box(cross, 0, 1.31, 0.88, 1.85, 0.2, 0.15, 0xff3325, id);
      arm.rotation.z = s * 0.74;
    }
    // Horizontal signal blades remain readable with the camera overhead.
    const rotor = new T.Group();
    root.add(rotor);
    rotor.position.set(0.69, 2.99, -0.56);
    const top = box(rotor, 0, 0, 0, 0.61, 0.12, 0.17, 0x45ff91, id);
    top.material = lamps.run;
    for (const s of [-1, 1]) {
      const arm = box(cross, 0, 2.71, 0, 1.72, 0.13, 0.17, 0xf03924, id);
      arm.rotation.y = s * 0.75;
    }
    // Recessed infeed and pickup trays stand on opposite sides of the port.
    function tray(side, color, capacity) {
      const base = new T.Group();
      root.add(base);
      base.position.set(side * 0.51, 0, 0.94);
      box(base, 0, 0.32, 0, 0.76, 0.6, 0.36, 0x263841, id);
      box(base, 0, 0.66, 0, 0.9, 0.1, 0.5, color, id);
      box(base, 0, 0.77, 0.25, 0.9, 0.13, 0.06, color, id);
      const pieces = [];
      for (let i = 0; i < capacity; i++) {
        const g = new T.Group();
        base.add(g);
        g.position.set(i % 2 ? 0.2 : -0.2, 0.86 + Math.floor(i / 2) * 0.32, 0);
        box(g, 0, 0, 0, 0.34, 0.27, 0.36, side < 0 ? 0x49c4dd : 0xef9f37, id);
        box(g, 0, 0.14, 0, 0.075, 0.024, 0.36, 0xffefbb, id);
        pieces.push(g);
      }
      return pieces;
    }
    const input = tray(-1, 0x2bafc8, 10),
      output = tray(1, 0xffad31, 2);
    const wait = new T.Group();
    root.add(wait);
    for (const x of [-0.6, 0.6])
      box(wait, x, 0.37, 0.86, 0.15, 0.72, 0.13, 0xffb220, id);
    box(wait, 0, 0.7, 0.86, 1.32, 0.14, 0.13, 0xffb220, id);
    const draft = a.State !== "Live";
    if (draft) {
      root.scale.y = 0.68;
      for (let i = -3; i <= 3; i++)
        box(
          root,
          0.25 * i,
          0.47,
          0.85,
          0.135,
          0.97,
          0.12,
          i % 2 ? 0x1c3237 : 0xffbc31,
          id,
        ).rotation.z = -0.3;
    }
    installed.set(id, {
      ...item,
      lamp,
      strip,
      cross,
      rotor,
      input,
      output,
      wait,
      draft,
      state: "idle",
      clock: 0,
    });
  }
  function status(w, ops, speed) {
    on = !!speed;
    if (!w) return;
    const { bins } = batches(w);
    for (const a of w.Site?.Layout || []) {
      const id = a.Unit || a.Kind,
        p = installed.get(id);
      const store = stores.get(id);
      if (store) {
        const cap = capacity(a, w) || 1,
          stock = bins.get(id)?.stock || 0;
        const visible = Math.ceil(
          stock * Math.min(1, store.slots.length / cap),
        );
        store.slots.forEach((m, i) => (m.visible = i < visible));
        store.light.material = a.SpillQty
          ? lamps.repair
          : stock >= cap
            ? lamps.blocked
            : stock <= cap / 4
              ? lamps.wait
              : lamps.run;
        spills.get(id).visible = !!a.SpillQty;
      }
      if (!p) continue;
      const op = ops.get(id);
      const supporting =
        (id === "Transfer belt" &&
          w.Site.BeltPowered &&
          w.Site.Transfer?.Lot > 0) ||
        (id === "Maintenance bay" &&
          w.Site.Layout.some((a) => a.RepairLeft && a.PartIssued)) ||
        (id === "Dispatch rack" && w.Market.Jobs.some((j) => j.Manifest < 0));
      const state = p.draft
        ? "install"
        : a.RepairLeft
          ? "repair"
          : a.OutputLot
            ? "blocked"
            : op?.Reason
              ? "wait"
              : op?.Active || supporting
                ? "run"
                : "idle";
      p.state = state;
      p.rotor.visible = state === "run";
      p.cross.visible = state === "repair";
      const b = bins.get(id);
      p.input.forEach((g, i) => (g.visible = i < (b?.input || 0)));
      p.output.forEach((g, i) => (g.visible = i < (b?.output || 0)));
      p.wait.visible = state === "wait";
      p.lamp.material = p.strip.material = lamps[state];
    }
  }
  function animate(dt) {
    if (!on) return;
    for (const p of installed.values()) {
      p.clock += dt;
      if (p.state === "run") {
        p.step(p.clock);
        p.rotor.rotation.y = p.clock * 3;
      }
      p.lamp.scale.y =
        p.state === "repair" && Math.sin(p.clock * 7) > 0 ? 0.13 : 0.37;
    }
  }
  return { thumbnail, pointTool, ghost, reset, pad, install, status, animate };
}
