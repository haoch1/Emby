// Keep lane assignments as playback moves forward. A seek rebuilds only the
// visible tail and a short lookahead, even when the file spans several hours.
export function danmakuWindow<T extends { timeSeconds: number }, P extends { time: number }>(
  entries: T[], lifetime: number, resetLanes: () => void, place: (entries: T[]) => P[],
) {
  let until = -Infinity, last = -Infinity, cursor = 0;
  let visible: P[] = [];
  function lowerBound(at: number) {
    let lo = 0, hi = entries.length;
    while (lo < hi) {
      const mid = (lo + hi) >>> 1;
      if (entries[mid].timeSeconds < at) lo = mid + 1;
      else hi = mid;
    }
    return lo;
  }
  return (time: number) => {
    if (time < last - 0.25 || time > until) {
      resetLanes();
      visible = [];
      cursor = lowerBound(time - 2 * lifetime);
      until = -Infinity;
    }
    last = time;
    if (time + 1 > until) {
      until = time + 5;
      const stop = lowerBound(until);
      visible = visible.filter(p => p.time >= time - lifetime - 1);
      visible.push(...place(entries.slice(cursor, stop)));
      cursor = stop;
    }
    return visible;
  };
}
