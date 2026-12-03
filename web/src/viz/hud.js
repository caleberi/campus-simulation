export function mountHud(el, handlers) {
  el.innerHTML = `
    <h1>Campus Day Sim</h1>
    <p class="sub">Go parallel Q-learning + Three.js playback</p>
    <div class="clock" id="clock">06:00</div>
    <div class="row">
      <button id="btn-play">Play</button>
      <button id="btn-pause" class="secondary">Pause</button>
      <button id="btn-day">Run live day</button>
    </div>
    <label>Speed <input id="speed" type="range" min="1" max="40" value="8" /></label>
    <label>Scrub <input id="scrub" type="range" min="0" max="1000" value="0" /></label>

    <section>
      <h2>Training (Go workers)</h2>
      <label>Episodes <input id="episodes" type="number" min="1" max="500" value="40" /></label>
      <label>Agents <input id="agents" type="number" min="1" max="30" value="15" /></label>
      <label>Alpha <input id="alpha" type="number" step="0.05" value="0.25" /></label>
      <label>Gamma <input id="gamma" type="number" step="0.05" value="0.95" /></label>
      <label>Epsilon <input id="epsilon" type="number" step="0.05" value="0.35" /></label>
      <div class="row">
        <button id="btn-train">Train</button>
        <button id="btn-policies" class="secondary">Policies</button>
      </div>
      <canvas class="chart" id="chart" width="300" height="72"></canvas>
      <p class="sub" id="train-status">Server idle</p>
    </section>

    <section>
      <h2>Reward weights</h2>
      <label>Attend <input id="r-attend" type="number" step="0.5" value="25" /></label>
      <label>Late <input id="r-late" type="number" step="0.5" value="10" /></label>
      <label>Miss <input id="r-miss" type="number" step="0.5" value="20" /></label>
      <label>Sleep <input id="r-sleep" type="number" step="0.5" value="2" /></label>
      <label>Social <input id="r-social" type="number" step="0.5" value="1.5" /></label>
      <label>Fatigue <input id="r-fatigue" type="number" step="0.5" value="3" /></label>
      <label>Travel <input id="r-travel" type="number" step="0.01" value="0.01" /></label>
    </section>

    <section>
      <h2>Data</h2>
      <label>GeoJSON map</label>
      <input id="file-map" type="file" accept=".json,.geojson,application/json" />
      <label>Timetable CSV</label>
      <input id="file-csv" type="file" accept=".csv,text/csv" />
    </section>

    <section>
      <h2>Day stats</h2>
      <div class="stats" id="stats">
        <div class="stat">On time <b id="s-att">0</b></div>
        <div class="stat">Late <b id="s-late">0</b></div>
        <div class="stat">Missed <b id="s-miss">0</b></div>
        <div class="stat">Mean R <b id="s-ret">0</b></div>
      </div>
    </section>

    <section>
      <h2>Selected agent</h2>
      <div class="agent-card" id="agent-card">Click a student on the map</div>
    </section>
  `;

  const $ = (id) => el.querySelector(id);

  $('#btn-play').onclick = () => handlers.play();
  $('#btn-pause').onclick = () => handlers.pause();
  $('#btn-day').onclick = () => handlers.runDay(readConfig());
  $('#btn-train').onclick = () => handlers.train(readConfig());
  $('#btn-policies').onclick = () => handlers.policies();
  $('#speed').oninput = (e) => handlers.setSpeed(Number(e.target.value));
  $('#scrub').oninput = (e) => handlers.scrub(Number(e.target.value) / 1000);
  $('#file-map').onchange = (e) => {
    const f = e.target.files?.[0];
    if (f) handlers.uploadMap(f);
  };
  $('#file-csv').onchange = (e) => {
    const f = e.target.files?.[0];
    if (f) handlers.uploadCsv(f);
  };

  function readConfig() {
    return {
      episodes: Number($('#episodes').value),
      agentCount: Number($('#agents').value),
      alpha: Number($('#alpha').value),
      gamma: Number($('#gamma').value),
      epsilon: Number($('#epsilon').value),
      epsilonDecay: 0.97,
      minEpsilon: 0.05,
      seed: 42,
      rewards: {
        attend: Number($('#r-attend').value),
        late: Number($('#r-late').value),
        miss: Number($('#r-miss').value),
        sleep: Number($('#r-sleep').value),
        social: Number($('#r-social').value),
        fatigue: Number($('#r-fatigue').value),
        travel: Number($('#r-travel').value),
        dayBonus: 15,
        attendTarget: 0.7,
      },
    };
  }

  return {
    setClock(text) {
      $('#clock').textContent = text;
    },
    setStatus(text) {
      $('#train-status').textContent = text;
    },
    setStats(summary) {
      if (!summary) return;
      $('#s-att').textContent = summary.attended ?? 0;
      $('#s-late').textContent = summary.late ?? 0;
      $('#s-miss').textContent = summary.missed ?? 0;
      $('#s-ret').textContent = Number(summary.meanReturn || 0).toFixed(1);
    },
    setAgent(info) {
      if (!info) {
        $('#agent-card').textContent = 'Click a student on the map';
        return;
      }
      $('#agent-card').innerHTML = `
        <strong>${info.name || 'Agent ' + info.id}</strong>
        <div><span class="badge">${info.status || '-'}</span>
        <span class="badge">${info.action || '-'}</span>
        <span class="badge">${info.event || 'none'}</span></div>
        <div>Node ${info.nodeId} · energy ${(info.energy || 0).toFixed(2)}</div>
        <div>Return ${Number(info.return || 0).toFixed(1)} · A/L/M ${info.attended}/${info.late}/${info.missed}</div>
      `;
    },
    drawChart(episodes) {
      const canvas = $('#chart');
      const ctx = canvas.getContext('2d');
      const w = canvas.width;
      const h = canvas.height;
      ctx.clearRect(0, 0, w, h);
      if (!episodes?.length) return;
      const vals = episodes.map((e) => e.meanReturn);
      const min = Math.min(...vals);
      const max = Math.max(...vals);
      const span = Math.max(1e-6, max - min);
      ctx.strokeStyle = '#3dba8a';
      ctx.lineWidth = 2;
      ctx.beginPath();
      episodes.forEach((e, i) => {
        const x = (i / Math.max(1, episodes.length - 1)) * (w - 8) + 4;
        const y = h - 6 - ((e.meanReturn - min) / span) * (h - 12);
        if (i === 0) ctx.moveTo(x, y);
        else ctx.lineTo(x, y);
      });
      ctx.stroke();
      ctx.strokeStyle = '#e2b05c';
      ctx.beginPath();
      episodes.forEach((e, i) => {
        const x = (i / Math.max(1, episodes.length - 1)) * (w - 8) + 4;
        const y = h - 6 - e.attendanceRate * (h - 12);
        if (i === 0) ctx.moveTo(x, y);
        else ctx.lineTo(x, y);
      });
      ctx.stroke();
    },
    setBusy(busy) {
      $('#btn-train').disabled = busy;
      $('#btn-day').disabled = busy;
    },
  };
}
