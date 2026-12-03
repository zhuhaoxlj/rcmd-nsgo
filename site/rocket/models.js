import * as THREE from './vendor/three.module.min.js';

const ink = 0x192333;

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

  function place(parent, geometry, surface, position, scale = [1, 1, 1], edge = 0) {
    const mesh = new THREE.Mesh(geometry, surface);
    mesh.position.set(...position);
    mesh.scale.set(...scale);
    if (edge) {
      const shell = new THREE.Mesh(geometry, outline);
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
  const scarf = toon(0x315abb);
  const cream = toon(0xffe9b8);
  const face = flat(0xfff2d6);
  const earInset = flat(0x9fb7e5);

  place(pilot, sphere, cream, [-0.03, -0.41, -0.12], [0.38, 0.25, 0.24]);
  place(pilot, sphere, scarf, [0, -0.365, -0.025], [0.54, 0.18, 0.24]);

  // The ears and rounded-square cheeks form one continuous silhouette.
  const head = new THREE.Shape();
  head.moveTo(-0.24, 0.46);
  head.bezierCurveTo(-0.34, 0.67, -0.59, 0.69, -0.68, 0.49);
  head.bezierCurveTo(-0.76, 0.32, -0.69, 0.17, -0.55, 0.11);
  head.bezierCurveTo(-0.57, -0.01, -0.57, -0.19, -0.55, -0.32);
  head.bezierCurveTo(-0.53, -0.46, -0.46, -0.54, -0.28, -0.54);
  head.lineTo(0.28, -0.54);
  head.bezierCurveTo(0.46, -0.54, 0.53, -0.46, 0.55, -0.32);
  head.bezierCurveTo(0.57, -0.19, 0.57, -0.01, 0.55, 0.11);
  head.bezierCurveTo(0.69, 0.17, 0.76, 0.32, 0.68, 0.49);
  head.bezierCurveTo(0.59, 0.69, 0.34, 0.67, 0.24, 0.46);
  head.bezierCurveTo(0.11, 0.48, -0.11, 0.48, -0.24, 0.46);

  const headGeometry = new THREE.ExtrudeGeometry(head, {
    depth: 0.19, bevelSize: 0.024, bevelThickness: 0.045, bevelSegments: 4, curveSegments: 20,
  });
  const creamGeometry = new THREE.ExtrudeGeometry(head, {
    depth: 0.09, bevelSize: 0.028, bevelThickness: 0.034, bevelSegments: 4, curveSegments: 20,
  });
  place(pilot, headGeometry, blue, [0, 0.14, -0.10]);
  place(pilot, creamGeometry, cream, [0, 0.14, 0.088], [0.925, 0.915, 1]);

  const cheeks = new THREE.Shape();
  cheeks.moveTo(-0.20, 0.40);
  cheeks.lineTo(0.21, 0.40);
  cheeks.bezierCurveTo(0.39, 0.40, 0.47, 0.28, 0.47, 0.12);
  cheeks.lineTo(0.47, -0.22);
  cheeks.bezierCurveTo(0.47, -0.35, 0.40, -0.42, 0.25, -0.42);
  cheeks.lineTo(-0.22, -0.42);
  cheeks.bezierCurveTo(-0.36, -0.42, -0.43, -0.34, -0.43, -0.21);
  cheeks.lineTo(-0.43, 0.14);
  cheeks.bezierCurveTo(-0.43, 0.31, -0.35, 0.40, -0.20, 0.40);
  place(pilot, new THREE.ShapeGeometry(cheeks), face, [0.017, 0.14, 0.218], [0.96, 0.88, 1]);

  for (const side of [-1, 1]) {
    place(pilot, sphere, blue, [side * 0.455, 0.53, 0.213], [0.088, 0.069, 0.024]).rotation.z = side * 0.72;
    place(pilot, sphere, earInset, [side * 0.46, 0.533, 0.237], [0.043, 0.031, 0.01]).rotation.z = side * 0.72;
    place(pilot, sphere, blue, [0.057 + side * 0.203, 0.124, 0.219], [0.053, 0.091, 0.021]);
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
    new THREE.Vector3(0.015, 0.058, 0.235),
    new THREE.Vector3(0.063, 0.01, 0.235),
    new THREE.Vector3(0.113, 0.058, 0.235),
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
