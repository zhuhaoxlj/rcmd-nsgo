import * as THREE from './vendor/three.module.min.js';

const angle = 0.48;

function cloudTexture() {
  const canvas = document.createElement('canvas');
  canvas.width = canvas.height = 256;
  const ctx = canvas.getContext('2d');
  ctx.beginPath();
  ctx.moveTo(42, 166);
  ctx.bezierCurveTo(14, 147, 29, 97, 67, 92);
  ctx.bezierCurveTo(66, 44, 130, 27, 156, 62);
  ctx.bezierCurveTo(190, 48, 216, 79, 211, 106);
  ctx.bezierCurveTo(250, 126, 237, 187, 199, 187);
  ctx.bezierCurveTo(179, 223, 125, 233, 105, 204);
  ctx.bezierCurveTo(74, 211, 47, 190, 42, 166);
  ctx.closePath();
  const fill = ctx.createLinearGradient(140, 65, 98, 222);
  fill.addColorStop(0, '#ffffff');
  fill.addColorStop(0.65, '#fdfdfd');
  fill.addColorStop(1, '#edf0f3');
  ctx.fillStyle = fill;
  ctx.fill();
  const border = ctx.createLinearGradient(222, 80, 22, 202);
  border.addColorStop(0, '#3b4352');
  border.addColorStop(1, '#e6e9ed00');
  ctx.strokeStyle = border;
  ctx.lineWidth = 4;
  ctx.stroke();
  const map = new THREE.CanvasTexture(canvas);
  map.colorSpace = THREE.SRGBColorSpace;
  return map;
}

export function makeAtmosphere(scene) {
  const backdrop = new THREE.Mesh(new THREE.CircleGeometry(1.71, 96), new THREE.MeshBasicMaterial({ color: 0xdbf2f9 }));
  backdrop.position.set(0.27, 0.23, -1.5);
  scene.add(backdrop);

  const fade = new THREE.DataTexture(new Uint8Array([
    0, 0, 0, 255, 0, 19, 0, 255, 0, 135, 0, 255, 0, 254, 0, 255,
    0, 185, 0, 255, 0, 65, 0, 255, 0, 0, 0, 255,
  ]), 7, 1);
  fade.magFilter = fade.minFilter = THREE.LinearFilter;
  fade.needsUpdate = true;

  const lineGeometry = new THREE.PlaneGeometry(1, 1);
  const lines = Array.from({ length: 13 }, (_, index) => {
    const mat = new THREE.MeshBasicMaterial({ color: 0x7fcce3, alphaMap: fade, transparent: true, depthWrite: false });
    const line = new THREE.Mesh(lineGeometry, mat);
    line.rotation.z = angle;
    line.scale.set(1.12 + (index % 4) * 0.37, 0.012 + (index % 3) * 0.007, 1);
    scene.add(line);
    return line;
  });

  const spark = new THREE.Shape();
  spark.moveTo(0, 1);
  spark.quadraticCurveTo(0.17, 0.19, 1, 0);
  spark.quadraticCurveTo(0.17, -0.19, 0, -1);
  spark.quadraticCurveTo(-0.17, -0.19, -1, 0);
  spark.quadraticCurveTo(-0.17, 0.19, 0, 1);
  const sparkGeometry = new THREE.ShapeGeometry(spark);
  const colors = [0xffbd33, 0x80bf95, 0x69b7d1, 0xf590a4, 0x8b91c4, 0x99d4e5];
  const stars = colors.map((color) => {
    const mat = new THREE.MeshBasicMaterial({ color, transparent: true, depthWrite: false });
    const star = new THREE.Mesh(sparkGeometry, mat);
    scene.add(star);
    return star;
  });

  const cloud = cloudTexture();
  const puffs = Array.from({ length: 4 }, (_, index) => {
    const material = new THREE.SpriteMaterial({ map: cloud, rotation: index * 0.74, transparent: true, depthWrite: false });
    const puff = new THREE.Sprite(material);
    scene.add(puff);
    return puff;
  });

  function update(time, exhaust) {
    lines.forEach((line, index) => {
      const along = 3.7 - ((index * 2.431 + time * (1.25 + index % 3 * 0.21)) % 7.4);
      const across = (index - 6) * 0.38;
      line.position.set(along * Math.cos(angle) - across * Math.sin(angle), along * Math.sin(angle) + across * Math.cos(angle), -0.95);
      line.material.opacity = Math.min(1, (3.7 - Math.abs(along)) * 1.4) * (0.10 + (index % 4) * 0.12);
    });

    stars.forEach((star, index) => {
      const life = (time * (0.34 + index * 0.018) + index * 0.39 + 0.24) % 1;
      const x = [0.1, 1.34, 0.78, -1.24, 0.91, 2.08][index];
      const y = [1.48, -1.85, -0.89, 0.41, 0.91, 1.18][index];
      const pulse = Math.sin(Math.PI * life);
      star.position.set(x - life * 0.65, y - life * 0.35, -0.76);
      star.rotation.z = -0.28 + life * 0.58;
      star.scale.setScalar(pulse * [0.134, 0.16, 0.07, 0.063, 0.051, 0.071][index]);
      star.material.opacity = pulse * 0.9;
    });

    puffs.forEach((puff, index) => {
      const life = (time * 0.78 + index / puffs.length + 0.22) % 1;
      const distance = 1.27 * life;
      const sway = Math.sin(index * 2.1 + life * 3) * 0.17 * life;
      const size = 0.31 + life * 1.45;
      puff.position.set(exhaust.x - distance * Math.cos(angle), exhaust.y - distance * Math.sin(angle) + sway, -0.55 - life * 0.2);
      puff.scale.set(size, size, 1);
      puff.material.opacity = Math.min(life * 5, 1) * (1 - life) ** 0.80;
    });
  }

  return { update, textures: [fade, cloud] };
}
