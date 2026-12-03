import * as THREE from 'three';
import * as api from './api/client.js';
import { createScene } from './viz/scene.js';
import { buildCampus, pathLine } from './viz/campusMesh.js';
import { AgentLayer } from './viz/agentMesh.js';
import { mountHud } from './viz/hud.js';
import { TimelinePlayer } from './playback/timelinePlayer.js';

const viewport = document.getElementById('viewport');
const hudEl = document.getElementById('hud');
const { scene, camera, renderer, root } = createScene(viewport);
const agents = new AgentLayer(root);
const player = new TimelinePlayer();
let nodeIndex = {};
let mapData = null;
let selectedId = null;
let agentMeta = [];

const hud = mountHud(hudEl, {
  play: () => player.play(),
  pause: () => player.pause(),
  setSpeed: (v) => player.setSpeed(v),
  scrub: (f) => player.seekFraction(f),
  async train(cfg) {
    hud.setBusy(true);
    hud.setStatus('Training on Go worker pool…');
    try {
      const result = await api.train(cfg);
      hud.drawChart(result.episodes);
      const s = result.summary;
      hud.setStatus(
        `Done · workers=${s.workers} agents=${s.agents} R=${s.meanReturnLast.toFixed(1)} attend=${(s.attendanceRateLast * 100).toFixed(0)}%`,
      );
    } catch (err) {
      hud.setStatus(`Train error: ${err.message}`);
    } finally {
      hud.setBusy(false);
    }
  },
  async runDay(cfg) {
    hud.setBusy(true);
    hud.setStatus('Rolling out day on Go engine…');
    try {
      const tl = await api.runDay({
        epsilon: Math.min(0.1, cfg.epsilon * 0.2),
        agentCount: cfg.agentCount,
        seed: cfg.seed,
        rewards: cfg.rewards,
      });
      agentMeta = tl.agents || [];
      agents.ensure(tl.agents?.length || 15);
      player.load(tl);
      hud.setStats(tl.summary);
      hud.setStatus(`Day ready · ${tl.ticks.length} ticks`);
      player.play();
    } catch (err) {
      hud.setStatus(`Day error: ${err.message}`);
    } finally {
      hud.setBusy(false);
    }
  },
  async policies() {
    try {
      const data = await api.getPolicies();
      const lines = (data.agents || [])
        .slice(0, 5)
        .map((a) => `#${a.agentId}: ${a.states} states`)
        .join(' · ');
      hud.setStatus(lines || 'No policies yet — train first');
    } catch (err) {
      hud.setStatus(err.message);
    }
  },
  async uploadMap(file) {
    const text = await file.text();
    try {
      mapData = await api.postMap(text);
      nodeIndex = buildCampus(root, mapData);
      hud.setStatus('Map uploaded');
    } catch (err) {
      hud.setStatus(err.message);
    }
  },
  async uploadCsv(file) {
    const text = await file.text();
    try {
      const res = await api.postTimetable(text);
      hud.setStatus(`Timetable loaded (${res.courses} courses)`);
    } catch (err) {
      hud.setStatus(err.message);
    }
  },
});

player.onChange((tick) => {
  hud.setClock(player.formatClock());
  agents.updateFromTick(tick);
  if (!tick) return;
  if (selectedId != null) {
    const a = tick.agents.find((x) => x.id === selectedId);
    const meta = agentMeta.find((m) => m.id === selectedId);
    if (a) {
      hud.setAgent({ ...a, name: meta?.name });
      pathLine(root, nodeIndex, a.pathNodeIds, 'activePath');
    }
  }
});

const raycaster = new THREE.Raycaster();
const pointer = new THREE.Vector2();
renderer.domElement.addEventListener('pointerdown', (ev) => {
  const rect = renderer.domElement.getBoundingClientRect();
  pointer.x = ((ev.clientX - rect.left) / rect.width) * 2 - 1;
  pointer.y = -((ev.clientY - rect.top) / rect.height) * 2 + 1;
  raycaster.setFromCamera(pointer, camera);
  const id = agents.pick(raycaster);
  if (id == null) return;
  selectedId = id;
  agents.selectedId = id;
  const tick = player.currentTick();
  const a = tick?.agents?.find((x) => x.id === id);
  const meta = agentMeta.find((m) => m.id === id);
  if (a) {
    hud.setAgent({ ...a, name: meta?.name });
    pathLine(root, nodeIndex, a.pathNodeIds, 'activePath');
  }
});

let last = performance.now();
function frame(now) {
  const dt = Math.min(0.05, (now - last) / 1000);
  last = now;
  player.update(dt);
  renderer.render(scene, camera);
  requestAnimationFrame(frame);
}
requestAnimationFrame(frame);

async function boot() {
  try {
    await api.getHealth();
    mapData = await api.getMap();
    nodeIndex = buildCampus(root, mapData);
    agents.ensure(15);
    hud.setStatus('Connected to Go sim engine');
  } catch (err) {
    hud.setStatus(`Waiting for Go server on :8080 — ${err.message}`);
  }
}

boot();
