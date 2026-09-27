"use client";

import { useEffect, useRef } from "react";

type ThreeNS = typeof import("three");

export function HeroField() {
  const mountRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const mount = mountRef.current;
    if (!mount) return;

    let alive = true;
    let stop = () => {};

    void import("three").then((THREE) => {
      if (!alive || !mount.isConnected) return;
      stop = startField(THREE, mount);
    });

    return () => {
      alive = false;
      stop();
    };
  }, []);

  return <div ref={mountRef} className="hero-field" aria-hidden="true" />;
}

export function DepthFrame({ children }: { children: React.ReactNode }) {
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const motion = window.matchMedia("(prefers-reduced-motion: reduce)");
    const narrow = window.matchMedia("(max-width: 1023px)");
    if (motion.matches || narrow.matches) return;

    const onMove = (event: PointerEvent) => {
      const rect = el.getBoundingClientRect();
      const x = (event.clientX - rect.left) / rect.width - 0.5;
      const y = (event.clientY - rect.top) / rect.height - 0.5;
      el.style.transform = `rotateX(${(-y * 8).toFixed(2)}deg) rotateY(${(x * 10).toFixed(2)}deg)`;
    };
    const reset = () => {
      el.style.transform = "rotateX(4deg) rotateY(-8deg)";
    };

    el.addEventListener("pointermove", onMove);
    el.addEventListener("pointerleave", reset);
    reset();
    return () => {
      el.removeEventListener("pointermove", onMove);
      el.removeEventListener("pointerleave", reset);
    };
  }, []);

  return (
    <div className="hero-stage min-w-0">
      <div ref={ref} className="hero-stage-tilt">
        {children}
      </div>
    </div>
  );
}

function startField(THREE: ThreeNS, mount: HTMLDivElement) {
  const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  let renderer: {
    domElement: HTMLCanvasElement;
    outputColorSpace: string;
    setPixelRatio: (value: number) => void;
    setClearColor: (color: number, alpha: number) => void;
    setSize: (width: number, height: number, updateStyle?: boolean) => void;
    render: (scene: object, camera: object) => void;
    dispose: () => void;
    forceContextLoss: () => void;
  };
  try {
    renderer = new THREE.WebGLRenderer({
      antialias: true,
      alpha: true,
      powerPreference: "low-power",
    });
  } catch {
    return () => {};
  }

  renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 1.5));
  renderer.setClearColor(0x000000, 0);
  renderer.outputColorSpace = THREE.SRGBColorSpace;
  renderer.domElement.className = "hero-field-canvas";
  mount.appendChild(renderer.domElement);

  const scene = new THREE.Scene();
  const camera = new THREE.PerspectiveCamera(32, 1, 0.1, 40);
  camera.position.set(0, 0.15, 7.4);

  scene.add(new THREE.AmbientLight(0xf4f7f8, 1.15));
  const key = new THREE.DirectionalLight(0xffffff, 1.35);
  key.position.set(3.2, 4.4, 5);
  scene.add(key);
  const fill = new THREE.DirectionalLight(0x0e7490, 0.55);
  fill.position.set(-4, -1, 2);
  scene.add(fill);
  const rim = new THREE.PointLight(0xbe123c, 6, 14);
  rim.position.set(2.2, -1.4, 1.5);
  scene.add(rim);

  const group = new THREE.Group();
  scene.add(group);

  const slab = new THREE.BoxGeometry(2.55, 1.68, 0.045);
  const edgeGeo = new THREE.EdgesGeometry(slab);
  const glass = new THREE.MeshStandardMaterial({
    color: 0xf8fbfc,
    transparent: true,
    opacity: 0.34,
    roughness: 0.22,
    metalness: 0.06,
    side: THREE.DoubleSide,
    depthWrite: false,
  });

  const layers: Layer[] = [];
  const depths = [-1.05, -0.35, 0.35, 1.05];
  depths.forEach((z, index) => {
    const face = new THREE.Mesh(slab, glass.clone());
    const baseY = (index - 1.5) * 0.05;
    face.position.set(index % 2 === 0 ? -0.08 : 0.12, baseY, z);
    face.rotation.set(0.16, (index - 1.5) * 0.22, (index - 1.5) * -0.04);
    const edgeMat = new THREE.LineBasicMaterial({
      color: index === 2 ? 0xbe123c : 0x0e7490,
      transparent: true,
      opacity: 0.7,
    });
    const edges = new THREE.LineSegments(edgeGeo, edgeMat);
    face.add(edges);
    group.add(face);
    layers.push({ face, edgeMat, baseZ: z, baseY });
  });

  const humanCurve = new THREE.CatmullRomCurve3([
    new THREE.Vector3(-1.85, -0.2, -1.25),
    new THREE.Vector3(-0.85, 0.62, -0.55),
    new THREE.Vector3(0.05, 0.08, 0.05),
    new THREE.Vector3(0.95, 0.7, 0.62),
    new THREE.Vector3(1.9, 0.02, 1.28),
  ]);
  const human = new THREE.Mesh(
    new THREE.TubeGeometry(humanCurve, 80, 0.028, 10, false),
    new THREE.MeshStandardMaterial({ color: 0x0e7490, roughness: 0.28, metalness: 0.42 })
  );
  group.add(human);

  const riskCurve = new THREE.CatmullRomCurve3([
    new THREE.Vector3(-1.7, -0.72, -0.9),
    new THREE.Vector3(-0.9, 0.15, -0.2),
    new THREE.Vector3(-0.15, -0.55, 0.15),
    new THREE.Vector3(0.7, 0.2, 0.35),
    new THREE.Vector3(1.65, -0.48, 1.05),
  ]);
  const risk = new THREE.Mesh(
    new THREE.TubeGeometry(riskCurve, 48, 0.016, 8, false),
    new THREE.MeshStandardMaterial({ color: 0xbe123c, roughness: 0.35, metalness: 0.25 })
  );
  group.add(risk);

  const humanNode = new THREE.Mesh(
    new THREE.SphereGeometry(0.085, 20, 20),
    new THREE.MeshStandardMaterial({
      color: 0x0e7490,
      emissive: 0x0e7490,
      emissiveIntensity: 0.55,
      roughness: 0.25,
      metalness: 0.35,
    })
  );
  group.add(humanNode);

  const trailGeo = new THREE.SphereGeometry(0.035, 10, 10);
  const trail: { mesh: { position: { copy: (v: object) => void }; scale: { setScalar: (n: number) => void } }; slot: { copy: (v: object) => object } }[] = [];
  const trailSlots = Array.from({ length: 14 }, () => new THREE.Vector3());
  for (let i = 0; i < trailSlots.length; i += 1) {
    const mesh = new THREE.Mesh(
      trailGeo,
      new THREE.MeshBasicMaterial({ color: 0x0e7490, transparent: true, opacity: 0.55 - i * 0.03, depthWrite: false })
    );
    group.add(mesh);
    trail.push({ mesh, slot: trailSlots[i] });
  }
  const trailStart = humanCurve.getPoint(0.46);
  trailSlots.forEach((slot) => slot.copy(trailStart));

  const cloneGeo = new THREE.OctahedronGeometry(0.09, 0);
  const clones: { mesh: { position: { copy: (v: object) => void }; scale: { setScalar: (n: number) => void } }; offset: number }[] = [];
  [0, 0.11, 0.22].forEach((offset) => {
    const mesh = new THREE.Mesh(
      cloneGeo,
      new THREE.MeshStandardMaterial({
        color: 0xbe123c,
        emissive: 0xbe123c,
        emissiveIntensity: 0.35,
        wireframe: true,
      })
    );
    group.add(mesh);
    clones.push({ mesh, offset });
  });

  const scanRing = new THREE.Mesh(
    new THREE.TorusGeometry(1.38, 0.016, 10, 90),
    new THREE.MeshBasicMaterial({ color: 0x0e7490, transparent: true, opacity: 0.9 })
  );
  scanRing.rotation.x = Math.PI / 2;
  group.add(scanRing);

  const aperture = new THREE.Mesh(
    new THREE.TorusGeometry(1.62, 0.02, 12, 80),
    new THREE.MeshBasicMaterial({ color: 0x0c1218, transparent: true, opacity: 0.55 })
  );
  group.add(aperture);
  const apertureGate = new THREE.Mesh(
    new THREE.TorusGeometry(1.28, 0.012, 10, 70),
    new THREE.MeshBasicMaterial({ color: 0xb45309, transparent: true, opacity: 0.8 })
  );
  apertureGate.rotation.x = 0.55;
  group.add(apertureGate);

  const count = 160;
  const positions = new Float32Array(count * 3);
  for (let i = 0; i < count; i += 1) {
    const radius = 1.8 + Math.random() * 2.1;
    const theta = Math.random() * Math.PI * 2;
    const phi = Math.acos(2 * Math.random() - 1);
    positions[i * 3] = radius * Math.sin(phi) * Math.cos(theta);
    positions[i * 3 + 1] = radius * Math.sin(phi) * Math.sin(theta) * 0.62;
    positions[i * 3 + 2] = radius * Math.cos(phi);
  }
  const dustGeo = new THREE.BufferGeometry();
  dustGeo.setAttribute("position", new THREE.BufferAttribute(positions, 3));
  const dust = new THREE.Points(
    dustGeo,
    new THREE.PointsMaterial({ color: 0x4c5d6c, size: 0.028, transparent: true, opacity: 0.55, depthWrite: false })
  );
  group.add(dust);

  const shadow = new THREE.Mesh(
    new THREE.CircleGeometry(1.7, 40),
    new THREE.MeshBasicMaterial({ color: 0x0c1218, transparent: true, opacity: 0.07, depthWrite: false })
  );
  shadow.rotation.x = -Math.PI / 2;
  shadow.position.y = -1.35;
  group.add(shadow);

  const pointer = { x: 0, y: 0 };
  let spin = 0.35;
  let elapsed = 0.4;
  let last = performance.now();
  let trailCursor = 0;
  let scrollShift = 0;
  let visible = true;
  let frame = 0;
  let baseX = 1.45;
  let baseY = 0;

  const place = () => {
    const width = mount.clientWidth;
    const height = mount.clientHeight;
    if (width < 2 || height < 2) return;
    camera.aspect = width / height;
    camera.updateProjectionMatrix();
    renderer.setSize(width, height, false);
    const wide = width >= 960;
    baseX = wide ? 1.45 : 0.15;
    baseY = wide ? 0 : -0.2;
  };

  const onPointer = (event: PointerEvent) => {
    const rect = mount.getBoundingClientRect();
    pointer.x = ((event.clientX - rect.left) / rect.width) * 2 - 1;
    pointer.y = ((event.clientY - rect.top) / rect.height) * 2 - 1;
  };
  const onScroll = () => {
    scrollShift = Math.max(-1.4, Math.min(1.4, -mount.getBoundingClientRect().top / 640));
  };

  const draw = () => {
    if (!visible) {
      frame = 0;
      return;
    }
    const now = performance.now();
    const dt = Math.min(0.034, (now - last) / 1000);
    last = now;
    if (!reduce) {
      elapsed += dt;
      spin += dt * 0.12;
      dust.rotation.y += dt * 0.05;
    }

    const humanT = reduce ? 0.46 : (elapsed * 0.11) % 1;
    humanNode.position.copy(humanCurve.getPoint(humanT));
    trailSlots[trailCursor].copy(humanNode.position);
    trailCursor = (trailCursor + 1) % trailSlots.length;
    trail.forEach((item, index) => {
      const slot = (trailCursor - 1 - index + trailSlots.length * 4) % trailSlots.length;
      item.mesh.position.copy(trailSlots[slot]);
      item.mesh.scale.setScalar(Math.max(0.15, 1 - index / trail.length));
    });

    let held = 0;
    clones.forEach((clone) => {
      const raw = reduce ? 0.4 + clone.offset : (elapsed * 0.16 + clone.offset) % 1;
      const t = holdAtGate(raw);
      clone.mesh.position.copy(riskCurve.getPoint(t));
      const turning = raw > 0.64;
      if (turning) held += 1;
      const retreat = turning ? (raw - 0.64) / 0.36 : 0;
      clone.mesh.scale.setScalar(turning ? 1 - retreat * 0.45 : 1);
    });

    const sweep = reduce ? 0.15 : Math.sin(elapsed * 0.95);
    scanRing.position.y = sweep * 0.92;
    scanRing.rotation.z = elapsed * 0.6;
    layers.forEach((layer, index) => {
      const breath = reduce ? 0 : Math.sin(elapsed * 0.7 + index * 0.8) * 0.11;
      layer.face.position.z = layer.baseZ + breath;
      layer.face.position.y = layer.baseY + (reduce ? 0 : Math.cos(elapsed * 0.45 + index) * 0.03);
      const dist = Math.abs(layer.face.position.y - scanRing.position.y);
      const hit = Math.max(0, 1 - dist / 0.38);
      layer.edgeMat.opacity = 0.38 + hit * 0.62;
      layer.face.scale.setScalar(1 + hit * 0.045);
    });

    const pass = 1 - Math.abs(humanT - 0.5) * 1.4;
    const open = 0.86 + Math.max(0, pass) * 0.16 - held * 0.035;
    aperture.scale.setScalar(open);
    aperture.rotation.z = elapsed * 0.22;
    apertureGate.rotation.z = -elapsed * 0.38;
    apertureGate.scale.setScalar(0.94 + (held > 0 ? 0.06 : 0));

    group.position.set(baseX, baseY + scrollShift * 0.28, 0);
    const aimY = spin + pointer.x * 0.28;
    const aimX = 0.18 + pointer.y * -0.16;
    group.rotation.y += (aimY - group.rotation.y) * 0.045;
    group.rotation.x += (aimX - group.rotation.x) * 0.045;
    camera.position.x += (pointer.x * 0.28 - camera.position.x) * 0.04;
    camera.lookAt(baseX * 0.35, 0, 0);
    renderer.render(scene, camera);
    frame = window.requestAnimationFrame(draw);
  };

  const observer = new IntersectionObserver(([entry]) => {
    visible = entry.isIntersecting;
    if (visible && frame === 0) draw();
  });
  observer.observe(mount);
  window.addEventListener("pointermove", onPointer, { passive: true });
  window.addEventListener("scroll", onScroll, { passive: true });
  const resize = new ResizeObserver(place);
  resize.observe(mount);
  place();
  onScroll();
  draw();
  renderer.domElement.classList.add("is-ready");

  return () => {
    visible = false;
    if (frame) window.cancelAnimationFrame(frame);
    resize.disconnect();
    observer.disconnect();
    window.removeEventListener("pointermove", onPointer);
    window.removeEventListener("scroll", onScroll);
    disposeObject(group);
    glass.dispose();
    renderer.dispose();
    renderer.forceContextLoss();
    if (renderer.domElement.parentElement === mount) mount.removeChild(renderer.domElement);
  };
}

function disposeObject(object: { traverse: (fn: (child: DisposableChild) => void) => void }) {
  const seen = new Set<object>();
  const once = (resource?: { dispose: () => void } | null) => {
    if (!resource || seen.has(resource)) return;
    seen.add(resource);
    resource.dispose();
  };
  object.traverse((child) => {
    once(child.geometry);
    if (Array.isArray(child.material)) child.material.forEach((material) => once(material));
    else once(child.material);
  });
}

type DisposableChild = {
  geometry?: { dispose: () => void };
  material?: { dispose: () => void } | Array<{ dispose: () => void }>;
};

type Layer = {
  face: {
    position: { y: number; z: number };
    scale: { setScalar: (value: number) => void };
  };
  edgeMat: { opacity: number };
  baseZ: number;
  baseY: number;
};

function holdAtGate(raw: number) {
  if (raw < 0.64) return (raw / 0.64) * 0.72;
  return 0.72 - ((raw - 0.64) / 0.36) * 0.3;
}
