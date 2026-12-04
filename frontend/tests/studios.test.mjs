import assert from 'node:assert/strict';
import test from 'node:test';
import { createServer } from 'vite';

test('name-only studios with a single representable name link to works', async (t) => {
  const vite = await createServer({ server: { middlewareMode: true, hmr: false, ws: false, watch: null }, logLevel: 'error' });
  t.after(() => vite.close());
  const { render } = await vite.ssrLoadModule('svelte/server');
  const { default: DetailExtras } = await vite.ssrLoadModule('/src/components/detail/DetailExtras.svelte');
  const detail = { item: { type: 'Person' }, studios: [
    { id: '', name: 'Example, Inc.' }, { id: '', name: 'A|B' }, { id: '1', name: 'C|D' },
  ] };
  const { body } = render(DetailExtras, { props: { detail, overview: null, serverId: 'fixture' } });
  assert.match(body, /<button\b[^>]*>Example, Inc\.<\/button>/);
  assert.match(body, /<span\b[^>]*>A\|B<\/span>/);
  assert.match(body, /<button\b[^>]*>C\|D<\/button>/);
});
