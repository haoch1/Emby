<script module lang="ts">
  import type { MediaItem } from '../lib/api';

  const FAVORITES_TTL_MS = 60_000;
  const favoritesCache = new Map<string, { items: MediaItem[]; storedAt: number }>();

  export function getCachedFavorites(serverId: string) {
    const entry = favoritesCache.get(serverId);
    if (!entry) return null;
    return {
      items: entry.items,
      fresh: Date.now() - entry.storedAt <= FAVORITES_TTL_MS,
    };
  }
</script>

<script lang="ts">
  import { emby, errorMessage } from '../lib/api';
  import { router } from '../lib/stores/router.svelte';
  import { sessionStore } from '../lib/stores/session.svelte';
  import { mediaKey } from '../lib/utils/format';
  import PosterCard from '../components/media/PosterCard.svelte';
  import Badge from '../components/ui/Badge.svelte';
  import ErrorBanner from '../components/ui/ErrorBanner.svelte';
  import StateView from '../components/ui/StateView.svelte';

  let server = $derived(sessionStore.activeServer);
  let serverId = $derived(server?.id ?? '');
  let items = $state<MediaItem[]>([]);
  let loading = $state(false);
  let error = $state('');
  let retry = $state(0);

  function dedupeItems(list: MediaItem[]): MediaItem[] {
    const seen = new Set<string>();
    const result: MediaItem[] = [];
    for (const item of list) {
      const key = mediaKey(item);
      if (seen.has(key)) continue;
      seen.add(key);
      result.push(item);
    }
    return result;
  }

  $effect(() => {
    const id = serverId;
    void sessionStore.dataRevision;
    void retry;
    if (!id) {
      items = [];
      loading = false;
      error = '';
      return;
    }

    const cached = getCachedFavorites(id);
    if (cached) {
      items = cached.items;
      loading = false;
    } else {
      items = [];
      loading = true;
    }
    error = '';

    let current = true;
    emby
      .getFavorites('', 200)
      .then((next) => {
        if (!current) return;
        const clean = dedupeItems(next ?? []);
        favoritesCache.set(id, { items: clean, storedAt: Date.now() });
        items = clean;
      })
      .catch((err) => {
        if (current) error = errorMessage(err);
      })
      .finally(() => {
        if (current) loading = false;
      });

    return () => {
      current = false;
    };
  });

  let movies = $derived(items.filter((i) => i.type === 'Movie'));
  let series = $derived(items.filter((i) => i.type === 'Series'));
  let others = $derived(items.filter((i) => i.type !== 'Movie' && i.type !== 'Series'));

  let sections = $derived(
    [
      { key: 'movies', title: '收藏的电影', items: movies },
      { key: 'series', title: '收藏的剧', items: series },
      { key: 'others', title: '其他收藏', items: others },
    ].filter((s) => s.items.length > 0),
  );
</script>

<div class="page-shell">
  <div class="favorites-body app-scroll">
    {#if !server}
      <StateView
        kind="empty"
        icon="server"
        title="还没有连接服务器"
        description="添加或选择一个媒体服务器即可查看收藏"
        actionLabel="管理服务器"
        onAction={() => router.selectTab('servers')}
      />
    {:else if loading && !items.length}
      <div class="fav-skeleton" aria-label="正在加载收藏">
        <div class="skeleton head-skel"></div>
        <div class="grid-skel">
          {#each Array(8) as _, idx (idx)}
            <div class="skeleton card-skel"></div>
          {/each}
        </div>
      </div>
    {:else if error && !items.length}
      <StateView
        kind="error"
        title="无法读取收藏内容"
        description={error}
        actionLabel="重试"
        onAction={() => retry++}
      />
    {:else if !sections.length}
      <StateView
        kind="empty"
        icon="heart"
        title="还没有收藏的影片"
        description="在影片或剧集详情页点击收藏后，会出现在这里"
      />
    {:else}
      {#if error}
        <ErrorBanner message={error} onRetry={() => retry++} />
      {/if}

      {#each sections as section, sectionIdx (section.key)}
        <section class="fav-section">
          <header class="fav-head">
            <h2>{section.title}</h2>
            <Badge size="xs">{section.items.length}</Badge>
          </header>

          <div class="fav-grid">
            {#each section.items as item, idx (mediaKey(item))}
              <PosterCard
                {item}
                fluid
                eager={sectionIdx === 0 && idx < 8}
                onOpen={(i) => router.openDetail(i)}
              />
            {/each}
          </div>
        </section>
      {/each}
    {/if}
  </div>
</div>

<style>
  .favorites-body {
    min-height: 0;
    flex: 1;
    padding: calc(var(--top-nav-height, 60px) + 10px) var(--page-pad-x) 48px;
    display: flex;
    flex-direction: column;
    gap: 28px;
  }

  .favorites-body > :global(*) {
    flex-shrink: 0;
  }

  .fav-section {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .fav-head {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .fav-head h2 {
    font-size: 17px;
    font-weight: 700;
    letter-spacing: -0.02em;
    color: var(--ink-1);
    line-height: 1.25;
  }

  .fav-grid {
    display: grid;
    grid-template-columns: repeat(
      auto-fill,
      minmax(min(100%, calc(148px * var(--poster-scale, 1))), 1fr)
    );
    gap: 20px 16px;
  }

  .fav-skeleton {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .head-skel {
    width: 120px;
    height: 22px;
    border-radius: var(--r-sm);
  }

  .grid-skel {
    display: grid;
    grid-template-columns: repeat(6, minmax(0, 1fr));
    gap: 16px;
  }

  .card-skel {
    aspect-ratio: 2 / 3;
    border-radius: var(--r-md);
  }

  @media (max-width: 760px) {
    .grid-skel {
      grid-template-columns: repeat(3, minmax(0, 1fr));
    }
  }
</style>
