<script lang="ts">
  import DarkGlassControls from './DarkGlassControls.svelte';
  import { emby, errorMessage } from '../../lib/api';
  import { playerStore } from '../../lib/stores/player.svelte';

  let { title, onLoaded }: { title: string; onLoaded: () => void } = $props();
  let query = $state('');
  let source = $state('');
  let results = $state<Awaited<ReturnType<typeof emby.searchDanmaku>>>([]);
  let message = $state('');
  let busy = $state(false);
  let request = 0;
  async function search() {
    const generation = ++request;
    const term = query.trim() || title;
    busy = true; results = []; message = '';
    try {
      const found = await emby.searchDanmaku(term, source);
      if (generation !== request) return;
      results = found ?? [];
      if (!results.length) message = '没有找到匹配的剧集';
    } catch (err) {
      if (generation === request) message = errorMessage(err);
    } finally { if (generation === request) busy = false; }
  }
  async function load(id: number, sourceId: string) {
    try { await playerStore.loadDanmaku(id, sourceId); onLoaded(); }
    catch (err) { message = errorMessage(err); }
  }
</script>

<form onsubmit={e => { e.preventDefault(); void search(); }}>
  <h3>手动匹配</h3>
  <div class="inspector-group">
    <div class="input-action"><input aria-label="作品或剧集名称" type="search" placeholder={title} bind:value={query} />
      <button type="submit" disabled={busy}>{busy ? '搜索中…' : '搜索'}</button></div>
    {#if playerStore.danmakuSources.length}
      <DarkGlassControls kind="select" label="弹幕源" value={source}
        options={[['','所有弹幕源'], ...playerStore.danmakuSources.map(row => [row.id, row.name] as const)]}
        onSelect={value => { ++request; source = value; busy = false; results = []; message = ''; }} />
    {/if}
    {#each results as match}
      <button class="choice" type="button" disabled={playerStore.danmakuBusy} onclick={() => load(match.episodeId, match.sourceId)}>
        <span class="result-label"><strong>{match.animeTitle}</strong><small>{match.episodeTitle}</small></span>
      </button>
    {/each}
    {#if message}<small class="detail" role="status">{message}</small>{/if}
  </div>
</form>
