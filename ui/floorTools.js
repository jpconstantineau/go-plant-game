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
  function ghost(pt, tool, assets) {
    ghosts.clear();
    if (!assets) {
      const span = tool === "Production bay" ? 4 : 1;
      box(
        ghosts,
        pt.X * 2 + span,
        0.18,
        pt.Z * 2 + 1,
        span * 2 - 0.08,
        0.22,
        1.92,
        0,
      ).material = bad;
      return;
    }
    for (const a of assets) {
      if (a.Kind === "Services") continue;
      const x = a.X * 2 + a.Width,
        z = a.Z * 2 + 1;
      box(ghosts, x, 0.14, z, 2 * a.Width - 0.08, 0.12, 1.92, 0).material =
        glass;
      if (a.Bay)
        box(ghosts, x, 0.14, z - 2, 1.88, 0.16, 1.88, 0).material = glass;
      if (a.Kind === "Aisle") continue;
      const { root } = machine(a.Kind, box, mat);
      root.position.set(x, 0.23, z);
      root.scale.x = a.Width === 2 ? 1.64 : 1;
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
    guides.clear();
    guides.visible = !!handler;
  }
  function pad(site, a, assets) {
    const x = a.X * 2 + 1,
      z = a.Z * 2 - 1;
    if (
      a.Z < 4 ||
      assets.some(
        (b) =>
          b.Kind !== "Services" &&
          b.X <= a.X &&
          b.X + b.Width > a.X &&
          b.Z <= a.Z - 1 &&
          b.Z + b.Depth > a.Z - 1,
      )
    )
      return;
    if (a.Bay) {
      box(site, x, 0.029, z, 1.94, 0.045, 1.94, 0x586f78, "Open bay");
      for (const s of [-1, 1])
        box(site, x + 0.89 * s, 0.08, z, 0.07, 0.05, 1.87, 0xffcf54);
      box(site, x, 0.08, z - 0.91, 1.86, 0.06, 0.07, 0xffcf54);
    }
    box(guides, x, 0.096, z, 1.82, 0.06, 1.82, 0x319a8a, "Free pad");
  }
  function install(site, a) {
    const id = a.Unit || a.Kind;
    const item = machine(a.Kind, box, mat, !a.Cost);
    const { root } = item;
    root.position.set(a.X * 2 + a.Width, 0.14, a.Z * 2 + 1);
    root.scale.x = a.Width === 2 ? 1.64 : 1;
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
    const crate = box(root, 0.16, 0.59, 0.68, 0.82, 0.86, 0.59, 0xc57c34, id);
    const strap = box(root, 0.16, 0.59, 0.68, 0.13, 0.89, 0.62, 0xffdb72, id);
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
      crate,
      strap,
      wait,
      draft,
      state: "idle",
      clock: 0,
    });
  }
  function status(w, ops, speed) {
    on = !!speed;
    if (!w) return;
    for (const a of w.Site?.Layout || []) {
      const id = a.Unit || a.Kind,
        p = installed.get(id);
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
      p.crate.visible = p.strap.visible = state === "blocked";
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
