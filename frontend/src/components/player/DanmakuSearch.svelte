<script lang="ts">
  import { onMount } from 'svelte';
  import InspectorControl from './InspectorControl.svelte';
  import { emby, errorMessage } from '../../lib/api';
  import { playerStore } from '../../lib/stores/player.svelte';

  let { title, onLoaded }: { title: string; onLoaded: () => void } = $props();
  let query = $state('');
  let source = $state('');
  let results = $state<Awaited<ReturnType<typeof emby.searchDanmaku>>>([]);
  let message = $state('');
  let busy = $state(false);
  let request = 0;
  onMount(() => () => { ++request; });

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
    const session = playerStore.active?.session.sessionId;
    try {
      await playerStore.loadDanmaku(id, sourceId);
      if (session && playerStore.active?.session.sessionId === session) onLoaded();
    } catch (err) {
      if (session && playerStore.active?.session.sessionId === session) message = errorMessage(err);
    }
  }
</script>

<form onsubmit={e => { e.preventDefault(); void search(); }}>
  <h3>手动匹配</h3>
  <div class="inspector-group">
    <div class="input-action"><input aria-label="作品或剧集名称" type="search" placeholder={title} bind:value={query} />
      <button type="submit" disabled={busy}>{busy ? '搜索中…' : '搜索'}</button></div>
    {#if playerStore.danmakuSources.length}
      <InspectorControl kind="select" label="弹幕源" value={source}
        options={[['','所有弹幕源'], ...playerStore.danmakuSources.map(row => [row.id, row.name] as const)]}
        onSelect={value => { ++request; source = value; busy = false; results = []; message = ''; }} />
    {/if}
    {#each results as match (match.sourceId + ':' + match.episodeId)}
      <button class="choice" type="button" disabled={playerStore.danmakuBusy} onclick={() => load(match.episodeId, match.sourceId)}>
        <span class="result-label"><strong>{match.animeTitle}</strong><small>{match.episodeTitle}</small></span>
      </button>
    {/each}
    {#if message}<small class="detail" role="status">{message}</small>{/if}
  </div>
</form>
