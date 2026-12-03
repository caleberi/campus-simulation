import * as THREE from 'three';

export function createScene(container) {
  const scene = new THREE.Scene();
  scene.background = new THREE.Color('#0c1914');
  scene.fog = new THREE.Fog('#0c1914', 120, 220);

  const camera = new THREE.PerspectiveCamera(45, 1, 0.1, 500);
  camera.position.set(40, 95, 95);
  camera.lookAt(40, 0, 30);

  const renderer = new THREE.WebGLRenderer({ antialias: true });
  renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2));
  container.appendChild(renderer.domElement);

  const hemi = new THREE.HemisphereLight(0xb7ffe0, 0x1a2a22, 1.1);
  scene.add(hemi);
  const dir = new THREE.DirectionalLight(0xfff0c8, 0.85);
  dir.position.set(40, 80, 20);
  scene.add(dir);

  const ground = new THREE.Mesh(
    new THREE.PlaneGeometry(200, 200),
    new THREE.MeshStandardMaterial({ color: '#163028', roughness: 0.95 }),
  );
  ground.rotation.x = -Math.PI / 2;
  ground.position.set(40, -0.05, 30);
  scene.add(ground);

  const grid = new THREE.GridHelper(160, 32, 0x2f5a48, 0x1d3b30);
  grid.position.set(40, 0.01, 30);
  scene.add(grid);

  const root = new THREE.Group();
  scene.add(root);

  function resize() {
    const w = container.clientWidth || window.innerWidth;
    const h = container.clientHeight || window.innerHeight;
    camera.aspect = w / h;
    camera.updateProjectionMatrix();
    renderer.setSize(w, h, false);
  }

  window.addEventListener('resize', resize);
  resize();

  return { scene, camera, renderer, root, resize };
}
