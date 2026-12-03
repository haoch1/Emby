import test from 'node:test';
import assert from 'node:assert/strict';

import {
  TICKS_PER_SECOND,
  clockTime,
  durationLabel,
  episodeCode,
  episodeDetail,
  episodeLabel,
  formatBitrate,
  formatBitrateBadge,
  formatBytes,
  formatChannelsLabel,
  formatDynamicRangeBadge,
  formatFpsBadge,
  formatPlayerClock,
  formatResolutionBadge,
  formatVideoCodecBadge,
  formatWireSpeedMBs,
  isPlayable,
  itemKindLabel,
  latencyClass,
  localizePersonRole,
  mediaKey,
  mediaTitle,
  progressPercent,
  remainingDurationLabel,
} from '../src/lib/utils/format.ts';
import { isLibraryHidden, toggleHiddenLibrary } from '../src/lib/utils/libraries.ts';
import { parseDanmakuBlockRules } from '../src/lib/utils/danmakuDisplay.ts';
import { BoundedCache } from '../src/lib/stores/mediaCache.ts';

test('media identity and episode formatters produce expected strings', () => {
  assert.equal(mediaKey({ id: '42', serverId: 'srv-1' }), '["srv-1","42"]');
  assert.equal(mediaTitle({ id: '1', name: 'Pilot', seriesName: 'Severance', type: 'Episode' }), 'Severance');
  assert.equal(mediaTitle({ id: '2', name: 'Arrival', type: 'Movie' }), 'Arrival');

  assert.equal(episodeCode({ seasonNumber: 2, episodeNumber: 4 }), 'S02E04');
  assert.equal(episodeCode({ episodeNumber: 9 }), 'E09');
  assert.equal(episodeLabel({ type: 'Episode', seasonNumber: 1, episodeNumber: 3 }), '第 1 季 · 第 3 集');
  assert.equal(
    episodeDetail({ id: 'e3', type: 'Episode', seasonNumber: 1, episodeNumber: 3, seriesName: 'Andor', name: 'Reckoning' }),
    '第 1 季 · 第 3 集 · Reckoning',
  );
  assert.equal(isPlayable({ type: 'Movie' }), true);
  assert.equal(isPlayable({ type: 'Series' }), false);
});

test('duration, progress, clock, and cinema telemetry formatters stay consistent', () => {
  assert.equal(durationLabel(90 * 60 * TICKS_PER_SECOND), '1小时 30分钟');
  assert.equal(
    remainingDurationLabel({ runtimeTicks: 100 * 60 * TICKS_PER_SECOND, positionTicks: 25 * 60 * TICKS_PER_SECOND }),
    '1小时 15分钟',
  );
  assert.equal(
    progressPercent({ runtimeTicks: 200, positionTicks: 50 }),
    25,
  );

  assert.equal(clockTime(65), '01:05');
  assert.equal(clockTime(3661), '1:01:01');
  assert.equal(formatPlayerClock(65), '01:05');
  assert.equal(formatPlayerClock(-5), '00:00');
  assert.equal(formatPlayerClock(3661), '1:01:01');

  assert.equal(formatBytes(1536), '2 KB');
  assert.equal(formatBytes(5 * 1024 * 1024), '5.00 MB');
  assert.equal(formatBitrate(12_500_000), '12.5 Mbps');
  assert.equal(formatBitrateBadge(850_000), '850 kbps');
  assert.equal(formatBitrateBadge(2400, true), '2.4 Mbps');
  assert.equal(formatWireSpeedMBs(10 * 1024 * 1024), '10.0 MB/s');

  assert.equal(formatVideoCodecBadge('hevc'), 'HEVC');
  assert.equal(formatVideoCodecBadge('H.264 / AVC'), 'AVC');
  assert.equal(formatResolutionBadge(3840, 2160), '2160P');
  assert.equal(formatResolutionBadge(1920, 1080), '1080P');
  assert.equal(formatDynamicRangeBadge(true, true, 'HDR'), 'DOVI');
  assert.equal(formatDynamicRangeBadge(false, true, 'BT2020'), 'HDR10');
  assert.equal(formatFpsBadge(23.976), '23.98FPS');
  assert.equal(formatChannelsLabel(6), '5.1');
  assert.equal(latencyClass(45), 'good');
  assert.equal(latencyClass(140), 'warn');
  assert.equal(latencyClass(320), 'bad');
  assert.equal(latencyClass(null), 'idle');
  assert.equal(itemKindLabel('Series'), '剧集');
  assert.equal(localizePersonRole({ type: 'Director' }), '导演');
});

test('multi-server hidden library scoping isolates entries by serverId', () => {
  let hidden = [];
  hidden = toggleHiddenLibrary(hidden, 'srv-a', 'lib-1', true);
  assert.equal(isLibraryHidden(hidden, 'srv-a', 'lib-1'), true);
  assert.equal(isLibraryHidden(hidden, 'srv-b', 'lib-1'), false);

  hidden = toggleHiddenLibrary(hidden, 'srv-a', 'lib-1', false);
  assert.equal(isLibraryHidden(hidden, 'srv-a', 'lib-1'), false);
  assert.deepEqual(hidden, []);
});

test('danmaku block rule parser detects valid keywords and malformed regex rules', () => {
  const parsed = parseDanmakuBlockRules('剧透\n/foo.*/i\n/[unclosed/');
  assert.equal(parsed.length, 3);
  assert.equal(parsed[0].kind, 'keyword');
  assert.equal(Boolean(parsed[1].regex), true);
  assert.equal(Boolean(parsed[1].error), false);
  assert.ok(parsed[2].error);
});

test('bounded SWR cache enforces capacity eviction and TTL freshness', () => {
  const cache = new BoundedCache(2, 60_000);
  cache.set('s1:a', 1);
  cache.set('s1:b', 2);
  assert.equal(cache.peek('s1:a')?.value, 1);
  assert.equal(cache.peek('s1:a')?.fresh, true);
  // Adding s1:c should evict s1:b since s1:a was just touched.
  cache.set('s1:c', 3);
  assert.equal(cache.peek('s1:b'), null);
  assert.equal(cache.peek('s1:a')?.value, 1);
  assert.equal(cache.peek('s1:c')?.value, 3);

  cache.deletePrefix('s1:');
  assert.equal(cache.peek('s1:a'), null);
  assert.equal(cache.peek('s1:c'), null);
});
