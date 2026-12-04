<script lang="ts">
  import { emby, errorMessage, type MediaDetail, type MediaItem } from '../../lib/api';
  import { openExternal, safeExternalHref } from '../../lib/api/openExternal';
  import { mediaCache } from '../../lib/stores/mediaCache';
  import { uiStore } from '../../lib/stores/ui.svelte';
  import { mediaKey } from '../../lib/utils/format';
  import MediaShelf from '../media/MediaShelf.svelte';
  import PosterCard from '../media/PosterCard.svelte';
  import ErrorBanner from '../ui/ErrorBanner.svelte';
  import StateView from '../ui/StateView.svelte';
  import DetailGallery from './DetailGallery.svelte';

  let { detail, overview, serverId, onOpenItem, onOpenStudio }: {
    detail: MediaDetail;
    overview: MediaDetail | null;
    serverId: string;
    onOpenItem: (item: MediaItem) => void;
    onOpenStudio: (studio: { id: string; name: string }) => void;
  } = $props();

  let retrying = $state(false);
  let retry = $state(0);
  let fetchedSimilar = $state<MediaItem[] | null>(null);
  let similar = $derived(fetchedSimilar ?? detail.similar ?? []);
  let similarError = $state('');
  let studios = $derived((detail.studios ?? []).filter((s) => s.name));
  let links = $derived((detail.externalUrls ?? []).flatMap((link) => {
    const url = safeExternalHref(link.url);
    return url ? [{ name: link.name, url }] : [];
  }));
  let showRelated = $derived(['Movie', 'Series', 'Video', 'Trailer', 'MusicVideo', 'Episode', 'Season'].includes(detail.item.type));

  $effect(() => {
    const data = overview;
    void retry;
    fetchedSimilar = null;
    similarError = '';
    if (!data || !showRelated || data.similar?.length) {
      retrying = false;
      return;
    }
    let current = true;
    retrying = true;
    const key = `${serverId}:${data.item.id}:similar`;
    mediaCache.related.load(key, () => emby.getSimilarItems(data.item.id, 16), retry > 0).then((items) => {
      if (current) fetchedSimilar = items ?? [];
    }).catch((err) => { if (current) similarError = errorMessage(err); })
      .finally(() => { if (current) retrying = false; });
    return () => { current = false; };
  });
</script>

{#if ['Movie', 'Series', 'Season', 'Episode', 'Video', 'MusicVideo', 'Trailer'].includes(detail.item.type) || detail.gallery?.length}
  <DetailGallery item={detail.item} {serverId} initial={detail.gallery ?? []} />
{/if}

{#if similar.length || similarError || showRelated}
  <section aria-label="更多类似">
    {#if similar.length}
      <MediaShelf title="更多类似" gap={15}>
        {#each similar as related (mediaKey(related))}
          <PosterCard item={related} onOpen={onOpenItem} />
        {/each}
      </MediaShelf>
    {:else}
      <h2>更多类似</h2>
    {/if}
    {#if retrying}
      <StateView kind="loading" title="正在读取相关推荐…" compact />
    {:else if similarError}
      <ErrorBanner message={'相关推荐读取失败：' + similarError} onRetry={() => retry++} />
    {:else if !similar.length}
      <p class="empty">服务器暂无相关推荐</p>
    {/if}
  </section>
{/if}

{#if studios.length}
  <section>
    <h2>工作室</h2>
    <div class="entries">
      {#each studios as studio, idx (studio.id || `${studio.name}:${idx}`)}
        {#if studio.id || !studio.name.includes('|')}
          <button type="button" onclick={() => onOpenStudio(studio)}>{studio.name}</button>
        {:else}
          <span>{studio.name}</span>
        {/if}
      {/each}
    </div>
  </section>
{/if}

{#if links.length}
  <section>
    <h2>外部链接</h2>
    <div class="entries">
      {#each links as link, idx (`${link.url}:${idx}`)}
        <a href={link.url} target="_blank" rel="noopener noreferrer" onclick={(event) => {
          event.preventDefault();
          void openExternal(link.url).catch((err) => uiStore.showToast(errorMessage(err), 'error'));
        }}>{link.name || link.url}</a>
      {/each}
    </div>
  </section>
{/if}

<style>
  h2 { font-size: 17px; font-weight: 700; color: var(--ink-1); }
  .empty { margin-top: 8px; font-size: 13px; color: var(--ink-2); }
  .entries { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 10px; }
  .entries :is(button, a, span) {
    padding: 6px 12px; border-radius: var(--r-md); background: var(--surface);
    font-size: 13px; color: var(--ink-1); overflow-wrap: anywhere;
  }
  .entries :is(button, a):hover { background: var(--surface-hover); }
  .entries a { text-decoration: underline; text-underline-offset: 3px; }
</style>
