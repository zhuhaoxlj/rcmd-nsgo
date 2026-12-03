import * as THREE from './vendor/three.module.min.js';

const ink = 0x192333;

const headExponent = 0.70;
const headPower = 2 / headExponent;
const bearHead = { x: 0.537, y: 0.505, z: 0.426, centerY: 0.105, centerZ: -0.041 };

function bearFaceDepth(x, y) {
  const across = Math.abs(x / bearHead.x) ** headPower;
  const up = Math.abs((y - bearHead.centerY) / bearHead.y) ** headPower;
  return bearHead.centerZ + bearHead.z * Math.max(0, 1 - across - up) ** (1 / headPower);
}

function roundedHeadGeometry() {
  const geometry = new THREE.SphereGeometry(1, 72, 56);
  const points = geometry.getAttribute('position');
  const normals = geometry.getAttribute('normal');
  const colors = new Float32Array(points.count * 3);
  const fur = new THREE.Color(0xffe4ae);
  const cheeks = new THREE.Color(0xfff2d2);
  const color = new THREE.Color();
  const normal = new THREE.Vector3();

  for (let i = 0; i < points.count; i++) {
    const x = points.getX(i), y = points.getY(i), z = points.getZ(i);
    const px = Math.sign(x) * Math.abs(x) ** headExponent;
    const py = Math.sign(y) * Math.abs(y) ** headExponent;
    const pz = Math.sign(z) * Math.abs(z) ** headExponent;
    points.setXYZ(i, px, py, pz);
    normal.set(
      Math.sign(x) * Math.abs(x) ** (2 - headExponent),
      Math.sign(y) * Math.abs(y) ** (2 - headExponent),
      Math.sign(z) * Math.abs(z) ** (2 - headExponent),
    ).normalize();
    normals.setXYZ(i, normal.x, normal.y, normal.z);
    // Color the cheeks on the curved surface so the lighter area follows the skull.
    const patch = (Math.abs(px) / 0.79) ** 4 + (Math.abs(py + 0.11) / 0.79) ** 4;
    const coverage = (1 - THREE.MathUtils.smoothstep(patch, 0.84, 1.14)) * THREE.MathUtils.smoothstep(pz, 0.35, 0.64);
    color.copy(fur).lerp(cheeks, coverage).toArray(colors, i * 3);
  }
  geometry.setAttribute('color', new THREE.BufferAttribute(colors, 3));
  return geometry;
}

function cuppedEarGeometry() {
  const outline = new THREE.Path();
  outline.moveTo(0, -0.128);
  outline.bezierCurveTo(0.085, -0.128, 0.15, -0.081, 0.164, -0.008);
  outline.bezierCurveTo(0.178, 0.063, 0.153, 0.132, 0.12, 0.133);
  const profile = outline.getPoints(16);

  const recess = new THREE.Path();
  recess.moveTo(0.12, 0.133);
  recess.bezierCurveTo(0.095, 0.133, 0.102, 0.076, 0.065, 0.045);
  recess.bezierCurveTo(0.048, 0.031, 0.022, 0.026, 0, 0.026);
  const startOfRecess = profile.length - 1;
  profile.push(...recess.getPoints(16).slice(1));

  const geometry = new THREE.LatheGeometry(profile, 64);
  const positions = geometry.getAttribute('position');
  const colors = new Float32Array(positions.count * 3);
  const fur = new THREE.Color(0xffe9b8);
  const innerWall = new THREE.Color(0x637fb5);
  const innerBase = new THREE.Color(0x97b1dc);
  const color = new THREE.Color();

  for (let i = 0; i < positions.count; i++) {
    const profileIndex = i % profile.length;
    const { x: radius } = profile[profileIndex];
    color.copy(fur);
    if (profileIndex > startOfRecess) {
      const inner = 1 - THREE.MathUtils.smoothstep(radius, 0.083, 0.109);
      const floor = 1 - THREE.MathUtils.smoothstep(radius, 0.025, 0.079);
      color.lerp(innerWall, inner).lerp(innerBase, inner * floor);
    }
    color.toArray(colors, i * 3);
  }
  geometry.setAttribute('color', new THREE.BufferAttribute(colors, 3));
  return geometry;
}

export function makeModels(scene) {
  const gradient = new THREE.DataTexture(
    new Uint8Array([91, 91, 91, 255, 148, 148, 148, 255, 219, 219, 219, 255, 255, 255, 255, 255]),
    4, 1,
  );
  gradient.minFilter = gradient.magFilter = THREE.NearestFilter;
  gradient.needsUpdate = true;

  const outline = new THREE.MeshBasicMaterial({ color: ink, side: THREE.BackSide });
  const flat = (color) => new THREE.MeshBasicMaterial({ color });
  const toon = (color) => new THREE.MeshToonMaterial({ color, gradientMap: gradient });
  const sphere = new THREE.SphereGeometry(1, 40, 28);
  const hull = toon(0xfffdf9);
  const scarlet = toon(0xff3f66);
  const metal = toon(0xa6b6c7);
  const charcoal = toon(0x424d60);

  function place(parent, geometry, surface, position, scale = [1, 1, 1], edge = 0, edgeMaterial = outline) {
    const mesh = new THREE.Mesh(geometry, surface);
    mesh.position.set(...position);
    mesh.scale.set(...scale);
    if (edge) {
      const shell = new THREE.Mesh(geometry, edgeMaterial);
      if (!geometry.boundingBox) geometry.computeBoundingBox();
      const bounds = geometry.boundingBox;
      const size = bounds.getSize(new THREE.Vector3());
      shell.scale.set(...scale.map((value, index) => 1 + 2 * edge / (size.getComponent(index) * value)));
      const center = bounds.getCenter(new THREE.Vector3());
      shell.position.copy(center).sub(center.clone().multiply(shell.scale));
      mesh.add(shell);
    }
    parent.add(mesh);
    return mesh;
  }

  function lathe(parent, points, surface, x = 0, edge = 0.021) {
    const geometry = new THREE.LatheGeometry(points.map(([r, y]) => new THREE.Vector2(r, y)), 48);
    const mesh = place(parent, geometry, surface, [x, 0, 0], undefined, edge);
    mesh.rotation.z = -Math.PI / 2;
    return mesh;
  }

  const flight = new THREE.Group();
  scene.add(flight);
  const ship = new THREE.Group();
  ship.position.y = -0.29;
  flight.add(ship);

  lathe(ship, [[0,-1.13],[0.36,-1.13],[0.43,-1.03],[0.48,-0.76],[0.49,-0.46],[0.47,0.66],[0,0.66]], hull);
  lathe(ship, [[0,-1.42],[0.32,-1.42],[0.40,-1.27],[0.38,-1.10],[0,-1.10]], charcoal);
  lathe(ship, [[0,-1.01],[0.45,-1.01],[0.48,-0.86],[0,-0.86]], scarlet, 0, 0);
  lathe(ship, [[0,0.64],[0.46,0.64],[0.49,0.70],[0.47,0.76],[0,0.76]], metal, 0, 0.014);
  lathe(ship, [[0,0.75],[0.43,0.75],[0.40,0.91],[0.34,1.14],[0.24,1.38],[0.14,1.55],[0.07,1.64],[0,1.67]], scarlet);

  const finShape = new THREE.Shape();
  finShape.moveTo(-0.63, 0.38);
  finShape.quadraticCurveTo(-0.77, 0.65, -1.38, 0.88);
  finShape.quadraticCurveTo(-1.51, 0.92, -1.4, 0.78);
  finShape.lineTo(-1.16, 0.36);
  finShape.closePath();
  const finGeometry = new THREE.ExtrudeGeometry(finShape, {
    depth: 0.045, bevelEnabled: true, bevelSize: 0.015, bevelThickness: 0.012, bevelSegments: 2,
  });
  for (const angle of [0.22, Math.PI - 0.19]) {
    const fin = place(ship, finGeometry, scarlet, [0, 0, 0.08], undefined, 0.014);
    fin.rotation.x = angle;
  }

  const ring = new THREE.TorusGeometry(0.18, 0.047, 16, 48);
  place(ship, ring, metal, [0.17, 0.033, 0.478], undefined, 0.012);
  place(ship, sphere, flat(0xe9f5fa), [0.17, 0.033, 0.488], [0.167, 0.167, 0.041]);
  place(ship, sphere, flat(0xffffff), [0.125, 0.091, 0.52], [0.06, 0.026, 0.012]);

  const pilot = new THREE.Group();
  pilot.position.set(-0.49, 0.63, 0.16);
  pilot.rotation.z = -0.54;
  flight.add(pilot);
  const blue = flat(0x23489c);
  const bearOutline = new THREE.MeshBasicMaterial({ color: 0x21428d, side: THREE.BackSide });
  const scarf = toon(0x315abb);
  const cream = toon(0xffe9b8);
  const coloredFur = new THREE.MeshToonMaterial({ gradientMap: gradient, vertexColors: true });
  const earGeometry = cuppedEarGeometry();

  place(pilot, sphere, cream, [-0.03, -0.41, -0.06], [0.40, 0.32, 0.31], 0.014, bearOutline);
  place(pilot, sphere, scarf, [0, -0.365, 0.005], [0.52, 0.154, 0.30], 0.012, bearOutline);
  place(pilot, roundedHeadGeometry(), coloredFur, [0, bearHead.centerY, bearHead.centerZ], [bearHead.x, bearHead.y, bearHead.z], 0.023, bearOutline);

  for (const side of [-1, 1]) {
    const ear = new THREE.Group();
    ear.position.set(side * 0.455, 0.493, -0.085);
    ear.rotation.set(-0.16, side * 0.21, side * -0.30);
    pilot.add(ear);
    place(ear, earGeometry, coloredFur, [0, 0, 0], [1, 1, 1.06], 0.018, bearOutline).rotation.x = Math.PI / 2;

    const eyeX = 0.039 + side * 0.184;
    const eyeY = 0.106;
    const eye = place(pilot, sphere, blue, [eyeX, eyeY, bearFaceDepth(eyeX, eyeY) + 0.001], [0.048, 0.078, 0.019]);
    eye.rotation.y = Math.atan2(bearFaceDepth(eyeX - 0.01, eyeY) - bearFaceDepth(eyeX + 0.01, eyeY), 0.02);
  }

  place(pilot, sphere, blue, [-0.455, -0.386, 0.30], [0.119, 0.11, 0.10]);
  place(pilot, sphere, cream, [-0.455, -0.379, 0.321], [0.101, 0.091, 0.094]);

  const shoulder = new THREE.Group();
  shoulder.position.set(0.485, -0.223, 0.259);
  pilot.add(shoulder);
  const wavingArm = new THREE.Group();
  shoulder.add(wavingArm);
  place(wavingArm, sphere, blue, [-0.022, -0.073, 0.012], [0.079, 0.11, 0.069]);
  place(wavingArm, sphere, cream, [-0.022, -0.073, 0.024], [0.064, 0.10, 0.060]);

  const wavingPaw = new THREE.Group();
  wavingPaw.position.set(-0.030, -0.163, 0.041);
  wavingArm.add(wavingPaw);
  place(wavingPaw, sphere, blue, [0, 0, 0], [0.119, 0.11, 0.10]);
  place(wavingPaw, sphere, cream, [0, 0.007, 0.021], [0.101, 0.091, 0.094]);

  const smile = new THREE.QuadraticBezierCurve3(
    new THREE.Vector3(-0.018, -0.003, bearFaceDepth(-0.018, -0.003) + 0.011),
    new THREE.Vector3(0.037, -0.052, bearFaceDepth(0.037, -0.052) + 0.011),
    new THREE.Vector3(0.094, -0.003, bearFaceDepth(0.094, -0.003) + 0.011),
  );
  place(pilot, new THREE.TubeGeometry(smile, 20, 0.017, 12), blue, [0, 0, 0]);
  for (const tip of [smile.v0, smile.v2]) {
    place(pilot, sphere, blue, tip.toArray(), [0.017, 0.017, 0.017]);
  }

  const flame = new THREE.Group();
  flame.position.x = -1.39;
  ship.add(flame);
  lathe(flame, [[0,-1.0],[0.10,-0.69],[0.18,-0.44],[0.235,-0.11],[0.22,0.06],[0,0.06]], flat(0xff5637), 0, 0);
  for (const [length, width, color, z] of [[0.88, 0.155, 0xffa031, 0.233], [0.58, 0.082, 0xffec96, 0.234]]) {
    const core = new THREE.Shape();
    core.moveTo(0.045, -width);
    core.quadraticCurveTo(-length * 0.48, -width * 0.86, -length, 0);
    core.quadraticCurveTo(-length * 0.48, width * 0.86, 0.045, width);
    core.closePath();
    place(flame, new THREE.ShapeGeometry(core), flat(color), [0, 0, z]);
  }

  return { flight, ship, flame, wavingArm, wavingPaw, gradient };
}
