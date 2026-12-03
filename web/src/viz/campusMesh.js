import * as THREE from 'three';

function colorFor(loc) {
  switch (loc) {
    case 'dorm':
      return '#4f7cac';
    case 'cafe':
      return '#e2b05c';
    case 'social':
      return '#d17bb5';
    case 'academic':
    default:
      return '#3dba8a';
  }
}

export function buildCampus(root, map) {
  while (root.children.length) {
    const c = root.children.pop();
    c.geometry?.dispose?.();
    c.material?.dispose?.();
  }

  const nodeIndex = Object.fromEntries(map.nodes.map((n) => [n.id, n]));

  for (const edge of map.edges) {
    const a = nodeIndex[edge.from];
    const b = nodeIndex[edge.to];
    if (!a || !b) continue;
    const pts = [new THREE.Vector3(a.x, 0.2, a.y), new THREE.Vector3(b.x, 0.2, b.y)];
    const geo = new THREE.BufferGeometry().setFromPoints(pts);
    const line = new THREE.Line(
      geo,
      new THREE.LineBasicMaterial({ color: '#6f9f88', transparent: true, opacity: 0.85 }),
    );
    root.add(line);
  }

  for (const n of map.nodes) {
    if (n.type === 'building') {
      const h = 4 + (n.id.length % 4);
      const mesh = new THREE.Mesh(
        new THREE.BoxGeometry(6, h, 6),
        new THREE.MeshStandardMaterial({ color: colorFor(n.locationType), roughness: 0.7 }),
      );
      mesh.position.set(n.x, h / 2, n.y);
      mesh.userData.nodeId = n.id;
      root.add(mesh);

      const label = makeLabel(n.name || n.id);
      label.position.set(n.x, h + 1.2, n.y);
      root.add(label);
    } else {
      const dot = new THREE.Mesh(
        new THREE.SphereGeometry(0.7, 12, 12),
        new THREE.MeshStandardMaterial({ color: '#9ec9b4' }),
      );
      dot.position.set(n.x, 0.7, n.y);
      root.add(dot);
    }
  }

  return nodeIndex;
}

function makeLabel(text) {
  const canvas = document.createElement('canvas');
  canvas.width = 256;
  canvas.height = 64;
  const ctx = canvas.getContext('2d');
  ctx.fillStyle = 'rgba(10,20,16,0.0)';
  ctx.fillRect(0, 0, 256, 64);
  ctx.font = '700 28px Space Grotesk, sans-serif';
  ctx.fillStyle = '#e7f2ec';
  ctx.textAlign = 'center';
  ctx.fillText(text, 128, 40);
  const tex = new THREE.CanvasTexture(canvas);
  const mat = new THREE.SpriteMaterial({ map: tex, transparent: true });
  const sprite = new THREE.Sprite(mat);
  sprite.scale.set(10, 2.5, 1);
  return sprite;
}

export function pathLine(root, nodeIndex, pathIds, key = 'activePath') {
  const old = root.getObjectByName(key);
  if (old) {
    root.remove(old);
    old.geometry?.dispose?.();
    old.material?.dispose?.();
  }
  if (!pathIds?.length) return;
  const pts = pathIds
    .map((id) => nodeIndex[id])
    .filter(Boolean)
    .map((n) => new THREE.Vector3(n.x, 0.5, n.y));
  if (pts.length < 2) return;
  const geo = new THREE.BufferGeometry().setFromPoints(pts);
  const line = new THREE.Line(
    geo,
    new THREE.LineBasicMaterial({ color: '#e2b05c', linewidth: 2 }),
  );
  line.name = key;
  root.add(line);
}
