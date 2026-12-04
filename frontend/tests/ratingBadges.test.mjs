import assert from 'node:assert/strict';
import test from 'node:test';
import { createServer } from 'vite';

test('rating badges only name providers that supplied a score', async (t) => {
  const vite = await createServer({ server: { middlewareMode: true, hmr: false, ws: false, watch: null }, logLevel: 'error' });
  t.after(() => vite.close());
  const { render } = await vite.ssrLoadModule('svelte/server');
  const { default: RatingBadges } = await vite.ssrLoadModule('/src/components/ui/RatingBadges.svelte');
  const badges = (item) => render(RatingBadges, { props: { item } }).body;
  const neutral = badges({ communityRating: 7.6 });
  assert.match(neutral, /社区评分/);
  assert.match(neutral, /7\.6/);
  assert.doesNotMatch(neutral, /TMDB 评分|IMDb 评分/);
  const providers = badges({ tmdbRating: 8.3, imdbRating: 8.1 });
  assert.match(providers, /TMDB 评分/);
  assert.match(providers, /IMDb 评分/);
  assert.doesNotMatch(providers, /社区评分/);
  assert.doesNotMatch(badges({}), /rating-strip/);
});
