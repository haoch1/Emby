import assert from 'node:assert/strict';
import test from 'node:test';
import { createServer } from 'vite';

test('router preserves openedServerId across top-level tabs and restores last browse tab on search back', async (t) => {
  const vite = await createServer({ server: { middlewareMode: true, hmr: false, ws: false, watch: null }, logLevel: 'error' });
  t.after(() => vite.close());
  const { router } = await vite.ssrLoadModule('/src/lib/stores/router.svelte.ts');

  router.openServerHome('demo-1');
  assert.equal(router.openedServerId, 'demo-1');
  assert.equal(router.selectedTab, 'home');

  router.selectTab('favorites');
  assert.equal(router.openedServerId, 'demo-1');
  assert.equal(router.selectedTab, 'favorites');

  router.selectTab('aggregate');
  assert.equal(router.openedServerId, 'demo-1');
  assert.equal(router.selectedTab, 'aggregate');

  router.selectTab('search');
  assert.equal(router.selectedTab, 'search');
  router.back();
  assert.equal(router.selectedTab, 'aggregate');
  assert.equal(router.openedServerId, 'demo-1');

  router.back();
  assert.equal(router.selectedTab, 'home');
  assert.equal(router.openedServerId, 'demo-1');
});

test('sessionStore.visibleServers filters private servers and sorts by lastWatched', async (t) => {
  const vite = await createServer({ server: { middlewareMode: true, hmr: false, ws: false, watch: null }, logLevel: 'error' });
  t.after(() => vite.close());
  const { sessionStore } = await vite.ssrLoadModule('/src/lib/stores/session.svelte.ts');
  const { preferencesStore } = await vite.ssrLoadModule('/src/lib/stores/preferences.svelte.ts');

  sessionStore.servers = [
    { id: 's1', name: 'Public A', address: 'https://a.invalid', username: 'u', private: false },
    { id: 's2', name: 'Private B', address: 'https://b.invalid', username: 'u', private: true },
    { id: 's3', name: 'Public C', address: 'https://c.invalid', username: 'u', private: false },
  ];
  preferencesStore.setShowPrivateServers(false);
  preferencesStore.setServerSortMode('manual');
  assert.deepEqual(sessionStore.visibleServers.map((s) => s.id), ['s1', 's3']);

  preferencesStore.setShowPrivateServers(true);
  preferencesStore.setServerLastUsedAt({ s1: 100, s2: 500, s3: 300 });
  preferencesStore.setServerSortMode('lastWatched');
  assert.deepEqual(sessionStore.visibleServers.map((s) => s.id), ['s2', 's3', 's1']);
});
