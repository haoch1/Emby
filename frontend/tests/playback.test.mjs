import assert from 'node:assert/strict';
import test from 'node:test';
import { createServer } from 'vite';

test('player timeline and danmaku use the current native playback state', async (t) => {
  const vite = await createServer({ server: { middlewareMode: true, hmr: false, ws: false, watch: null }, logLevel: 'error' });
  t.after(() => vite.close());

  await t.test('buffered endpoint is an absolute media position', async () => {
    const { render } = await vite.ssrLoadModule('svelte/server');
    const { default: Timeline } = await vite.ssrLoadModule('/src/components/player/TimelineScrubber.svelte');
    for (const [position, buffered, expected] of [[70, 80, 80], [70, 70, 70], [70, 120, 100], [0, 0, 0]]) {
      const { body } = render(Timeline, {
        props: { currentTime: position, duration: 100, bufferedSeconds: buffered, onSeekCommit() {} },
      });
      const rail = body.match(/<span[^>]*class="scrubber-buffered[^>]+>/)?.[0];
      assert.ok(rail);
      assert.match(rail, new RegExp('width:\\s*' + expected + '%'));
    }
  });

  await t.test('superseded danmaku loads cannot replace comments or surface stale errors', async () => {
    const { playerStore } = await vite.ssrLoadModule('/src/lib/stores/player.svelte.ts');
    const { mockAdapter } = await vite.ssrLoadModule('/src/lib/api/mock.ts');
    const old = Promise.withResolvers();
    mockAdapter.loadDanmakuComments = (_item, episodeId) => episodeId === 1 ? old.promise : Promise.resolve({
      status: { episodeId, matched: true }, comments: [{ timeSeconds: 2, text: 'second' }], heatmap: [1],
    });
    playerStore.active = { session: { sessionId: 'play' }, item: { id: 'episode' } };
    const first = playerStore.loadDanmaku(1, 'source');
    await playerStore.loadDanmaku(2, 'source');
    old.reject(new Error('cancelled'));
    await first;
    assert.equal(playerStore.danmaku.episodeId, 2);
    assert.equal(playerStore.comments[0].text, 'second');
    assert.equal(playerStore.danmakuBusy, false);
  });
});
