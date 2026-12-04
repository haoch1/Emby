import assert from 'node:assert/strict';
import test from 'node:test';
import { createServer } from 'vite';

test('card artwork falls back once per rendition and resizes only explicit local renditions', async (t) => {
  const vite = await createServer({ server: { middlewareMode: true, hmr: false, ws: false, watch: null }, logLevel: 'error' });
  t.after(() => vite.close());
  const { cardArtwork } = await vite.ssrLoadModule('/src/lib/utils/cardArtwork.svelte.ts');
  const original = '/artwork/server/original/backdrop?tag=v';
  const signed = 'https://example.invalid/art?maxWidth=1920&sig=one%2Btwo';
  const primary = '/artwork/server/item/primary?maxWidth=320&tag=v';
  const large = '/artwork/server/item/backdrop?maxWidth=1280&tag=v';
  const small = large.replace('1280', '480');
  const card = cardArtwork(() => [undefined, primary, primary, large, original, signed], 480);
  for (const expected of [primary, small, original, signed]) {
    assert.equal(card.src, expected);
    card.onerror({ currentTarget: { getAttribute: () => expected } });
  }
  assert.equal(card.src, undefined);

  const currentSrc = 'http://localhost' + primary;
  for (const status of [401, 403, 429]) {
    const entries = t.mock.method(performance, 'getEntriesByName', (name, type) => {
      assert.equal(name, currentSrc);
      assert.equal(type, 'resource');
      return [{ responseStatus: status }];
    });
    const refused = cardArtwork(() => [primary, large], 480);
    refused.onerror({ currentTarget: { currentSrc, getAttribute: () => primary } });
    assert.equal(refused.src, undefined);
    entries.mock.restore();
  }
});
