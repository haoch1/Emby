import assert from 'node:assert/strict';
import test from 'node:test';
import { createServer } from 'vite';

test('preference edits use the saved configuration and preserve write order across failures and resets', async (t) => {
  const vite = await createServer({ server: { middlewareMode: true, hmr: false, ws: false, watch: null }, logLevel: 'error' });
  t.after(() => vite.close());
  const { mockAdapter } = await vite.ssrLoadModule('/src/lib/api/mock.ts');
  const { defaultPreferences } = await vite.ssrLoadModule('/src/lib/api/types/preferences.ts');
  const { preferencesStore } = await vite.ssrLoadModule('/src/lib/stores/preferences.svelte.ts');
  let stored = structuredClone(defaultPreferences);
  stored.network.proxyMode = 'direct';
  stored.danmaku.sources = [{ id: 'custom', name: 'Custom', address: 'https://example.test/api/v2' }];
  stored.hiddenLibraryIds = ['other:movies'];
  const read = Promise.withResolvers();
  let reads = 0;
  mockAdapter.getPreferences = async () => { reads++; return read.promise; };
  let failNext = false;
  mockAdapter.savePreferences = async (prefs) => {
    if (failNext) {
      failNext = false;
      throw new Error('disk busy');
    }
    stored = structuredClone(prefs);
    return stored;
  };
  mockAdapter.resetPreferences = async () => (stored = structuredClone(defaultPreferences));

  const startup = preferencesStore.load();
  const edit = preferencesStore.setGroup('danmaku', { enabled: true });
  const hideMovies = preferencesStore.setLibraryHidden('active', 'movies', true);
  const hideSeries = preferencesStore.setLibraryHidden('active', 'series', true);
  read.resolve(structuredClone(stored));
  await Promise.all([startup, edit, hideMovies, hideSeries]);
  assert.deepEqual(stored.hiddenLibraryIds, ['other:movies', 'active:movies', 'active:series']);
  assert.equal(reads, 1);
  assert.equal(stored.network.proxyMode, 'direct');
  assert.equal(stored.danmaku.sources[0].id, 'custom');
  assert.equal(stored.danmaku.enabled, true);

  failNext = true;
  const failed = preferencesStore.setGroup('network', { allowInsecureTls: true });
  const next = preferencesStore.setGroup('network', { prefetchConcurrency: 2 });
  await assert.rejects(failed, /disk busy/);
  await next;
  assert.equal(stored.network.allowInsecureTls, false);
  assert.equal(stored.network.prefetchConcurrency, 2);
  assert.deepEqual(preferencesStore.prefs.network, stored.network);

  const reset = preferencesStore.reset();
  const afterReset = preferencesStore.set('theme', 'dark');
  await Promise.all([reset, afterReset]);
  assert.deepEqual(stored, { ...defaultPreferences, theme: 'dark' });
  assert.deepEqual(preferencesStore.prefs, stored);
});
