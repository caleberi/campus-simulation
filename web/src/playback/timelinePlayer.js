export class TimelinePlayer {
  constructor() {
    this.timeline = null;
    this.index = 0;
    this.playing = false;
    this.speed = 8; // sim minutes per real second
    this.accum = 0;
    this.listeners = new Set();
  }

  load(timeline) {
    this.timeline = timeline;
    this.index = 0;
    this.accum = 0;
    this.emit();
  }

  onChange(fn) {
    this.listeners.add(fn);
    return () => this.listeners.delete(fn);
  }

  emit() {
    const tick = this.currentTick();
    for (const fn of this.listeners) fn(tick, this);
  }

  currentTick() {
    if (!this.timeline?.ticks?.length) return null;
    return this.timeline.ticks[Math.min(this.index, this.timeline.ticks.length - 1)];
  }

  play() {
    this.playing = true;
  }

  pause() {
    this.playing = false;
  }

  setSpeed(v) {
    this.speed = v;
  }

  seek(index) {
    if (!this.timeline) return;
    this.index = Math.max(0, Math.min(index, this.timeline.ticks.length - 1));
    this.emit();
  }

  seekFraction(f) {
    if (!this.timeline) return;
    this.seek(Math.floor(f * (this.timeline.ticks.length - 1)));
  }

  update(dt) {
    if (!this.playing || !this.timeline) return;
    this.accum += dt * this.speed;
    while (this.accum >= 1) {
      this.accum -= 1;
      if (this.index < this.timeline.ticks.length - 1) {
        this.index += 1;
        this.emit();
      } else {
        this.playing = false;
        this.emit();
        break;
      }
    }
  }

  formatClock() {
    const tick = this.currentTick();
    if (!tick) return '--:--';
    const h = Math.floor(tick.t / 60);
    const m = tick.t % 60;
    return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}`;
  }
}
