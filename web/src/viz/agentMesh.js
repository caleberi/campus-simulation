import * as THREE from 'three';

const PALETTE = [
  '#ff6b6b', '#f7b731', '#20bf6b', '#0fb9b1', '#45aaf2',
  '#a55eea', '#fd9644', '#26de81', '#2bcbba', '#4b7bec',
  '#a3cb38', '#e17055', '#00b894', '#0984e3', '#6c5ce7',
];

export class AgentLayer {
  constructor(root) {
    this.root = root;
    this.group = new THREE.Group();
    this.root.add(this.group);
    this.meshes = new Map();
    this.selectedId = null;
  }

  ensure(count) {
    while (this.group.children.length) {
      const c = this.group.children.pop();
      c.geometry?.dispose?.();
      if (Array.isArray(c.material)) c.material.forEach((m) => m.dispose?.());
      else c.material?.dispose?.();
    }
    this.meshes.clear();
    for (let i = 0; i < count; i++) {
      const body = new THREE.Mesh(
        new THREE.CapsuleGeometry(0.7, 1.4, 4, 8),
        new THREE.MeshStandardMaterial({ color: PALETTE[i % PALETTE.length], roughness: 0.45 }),
      );
      body.position.y = 1.4;
      body.userData.agentId = i;
      this.group.add(body);
      this.meshes.set(i, body);
    }
  }

  updateFromTick(tick) {
    if (!tick?.agents) return;
    for (const a of tick.agents) {
      const mesh = this.meshes.get(a.id);
      if (!mesh) continue;
      mesh.position.x = a.x;
      mesh.position.z = a.y;
      mesh.position.y = 1.4;
      const selected = this.selectedId === a.id;
      mesh.scale.setScalar(selected ? 1.35 : 1);
      mesh.material.emissive = new THREE.Color(selected ? '#224433' : '#000000');
    }
  }

  pick(raycaster) {
    const hits = raycaster.intersectObjects([...this.meshes.values()], false);
    if (!hits.length) return null;
    return hits[0].object.userData.agentId;
  }
}
