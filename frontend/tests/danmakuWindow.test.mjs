import { test } from 'node:test';
import assert from 'node:assert/strict';
import { danmakuWindow } from '../src/lib/utils/danmakuWindow.ts';

test('168k comments are laid out by time window on play, pause and seek', () => {
  const rows = Array.from({length: 168159}, (_, i) => ({ timeSeconds: i / 24 }));
  let examined = 0, resets = 0;
  const at = danmakuWindow(rows, 8, () => resets++, batch => {
    examined += batch.length;
    return batch.map(row => ({time: row.timeSeconds}));
  });
  at(0);
  const startup = examined;
  assert.equal(startup, 120);
  for (let frame = 0; frame < 60; frame++) at(frame / 60);
  assert.equal(examined, startup);
  for (let frame = 0; frame < 60; frame++) at(1);
  assert.equal(examined, startup);
  let items = at(2500);
  assert(items.some(p => p.time === 2500) && items[0].time >= 2484);
  assert.equal(resets, 2);
  items = at(80);
  assert(items.some(p => p.time === 80) && items.at(-1).time < 85);
  assert(examined < 1200);
});
