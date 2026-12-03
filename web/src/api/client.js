async function jsonFetch(url, options = {}) {
  const res = await fetch(url, {
    headers: { 'Content-Type': 'application/json', ...(options.headers || {}) },
    ...options,
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || res.statusText || 'request failed');
  }
  return data;
}

export function getHealth() {
  return jsonFetch('/api/health');
}

export function getMap() {
  return jsonFetch('/api/map');
}

export function postMap(geojsonText) {
  return fetch('/api/map', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: geojsonText,
  }).then(async (res) => {
    const data = await res.json();
    if (!res.ok) throw new Error(data.error || 'map upload failed');
    return data;
  });
}

export function postTimetable(csvText) {
  return fetch('/api/timetable', {
    method: 'POST',
    headers: { 'Content-Type': 'text/csv' },
    body: csvText,
  }).then(async (res) => {
    const data = await res.json();
    if (!res.ok) throw new Error(data.error || 'timetable upload failed');
    return data;
  });
}

export function train(body) {
  return jsonFetch('/api/train', { method: 'POST', body: JSON.stringify(body) });
}

export function getPolicies() {
  return jsonFetch('/api/policies');
}

export function runDay(body) {
  return jsonFetch('/api/day', { method: 'POST', body: JSON.stringify(body) });
}
