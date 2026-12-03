import * as THREE from './vendor/three.module.min.js';
import { makeModels } from './models.js';
import { makeAtmosphere } from './atmosphere.js';
import { updateFlightPose } from './motion.js';

const flightDuration = 5;

function mount(container) {
  const canvas = document.createElement('canvas');
  const context = canvas.getContext('webgl2', { alpha: true, antialias: true });
  if (!context) return;

  const renderer = new THREE.WebGLRenderer({ canvas, context, alpha: true, antialias: true });
  const scene = new THREE.Scene();
  const camera = new THREE.OrthographicCamera(-2.6, 2.6, 2.6, -2.6, 0.1, 24);
  camera.position.z = 10;
  scene.add(new THREE.AmbientLight(0xffffff, 1.25));
  const light = new THREE.DirectionalLight(0xffffff, 2.4);
  light.position.set(-3, 5, 7);
  scene.add(light);

  const { flight, ship, flame, wavingArm, wavingPaw } = makeModels(scene);
  flight.scale.setScalar(0.93);
  const atmosphere = makeAtmosphere(scene);
  const exhaust = new THREE.Vector3();
  const reducedMotion = matchMedia('(prefers-reduced-motion: reduce)');
  let inView = false;
  let contextLost = false;
  let frame = 0;
  let elapsed = 0;
  let previous = 0;

  function render(time) {
    updateFlightPose(time, flight, wavingArm, wavingPaw);
    flame.scale.set(1 + Math.sin(time * 24) * 0.16 + Math.sin(time * 37) * 0.10, 1 + Math.sin(time * 19) * 0.073, 1);
    ship.updateWorldMatrix(true, false);
    ship.localToWorld(exhaust.set(-2.16, 0, 0));
    atmosphere.update(time, exhaust);
    renderer.render(scene, camera);
    container.setAttribute('data-rendered', '');
  }

  function resize() {
    const { width, height } = container.getBoundingClientRect();
    if (contextLost || !width || !height) return;
    const ratio = Math.min(window.devicePixelRatio || 1, 3);
    renderer.setDrawingBufferSize(width, height, ratio);
    const halfHeight = 2.6 * height / width;
    camera.top = halfHeight;
    camera.bottom = -halfHeight;
    camera.updateProjectionMatrix();
    render(reducedMotion.matches ? 0 : elapsed);
  }

  function tick(now) {
    if (previous) elapsed = Math.min(flightDuration, elapsed + Math.min((now - previous) / 1000, 0.05));
    previous = now;
    render(elapsed);
    if (elapsed < flightDuration) frame = requestAnimationFrame(tick);
  }

  function syncPlayback() {
    cancelAnimationFrame(frame);
    previous = 0;
    if (contextLost || document.hidden || !inView) return;
    if (reducedMotion.matches) render(0);
    else if (elapsed < flightDuration) frame = requestAnimationFrame(tick);
    else render(elapsed);
  }

  canvas.addEventListener('webglcontextlost', (event) => {
    event.preventDefault();
    contextLost = true;
    container.removeAttribute('data-rendered');
    syncPlayback();
  });
  canvas.addEventListener('webglcontextrestored', () => {
    contextLost = false;
    resize();
    syncPlayback();
  });
  container.append(canvas);
  new ResizeObserver(resize).observe(container);
  new IntersectionObserver(([entry]) => {
    inView = entry.isIntersecting;
    syncPlayback();
  }).observe(container);
  reducedMotion.addEventListener('change', syncPlayback);
  window.addEventListener('resize', resize);
  document.addEventListener('visibilitychange', syncPlayback);
  resize();
}

mount(document.querySelector('.hero-rocket'));
