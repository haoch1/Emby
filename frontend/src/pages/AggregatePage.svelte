<script lang="ts">
  import { Popover } from 'bits-ui';
  import {
    emby,
    errorMessage,
    type AggregatedSection,
    type AggregatedServerGroup,
    type LibraryView,
    type MediaItem,
    type ServerProfile,
  } from '../lib/api';
  import { mediaCache } from '../lib/stores/mediaCache';
  import { preferencesStore } from '../lib/stores/preferences.svelte';
  import { router } from '../lib/stores/router.svelte';
  import { sessionStore } from '../lib/stores/session.svelte';
  import { uiStore } from '../lib/stores/ui.svelte';
  import { mediaKey, withMediaSource } from '../lib/utils/format';
  import LandscapeCard from '../components/media/LandscapeCard.svelte';
  import LibraryCard from '../components/media/LibraryCard.svelte';
  import MediaShelf from '../components/media/MediaShelf.svelte';
  import PosterCard from '../components/media/PosterCard.svelte';
  import ErrorBanner from '../components/ui/ErrorBanner.svelte';
  import Icon from '../components/ui/Icon.svelte';
  import ServerBadge from '../components/ui/ServerBadge.svelte';
  import StateView from '../components/ui/StateView.svelte';
  import Switch from '../components/ui/Switch.svelte';

  const sections: { value: AggregatedSection; label: string }[] = [
    { value: 'resume', label: '继续播放' },
    { value: 'favorites', label: '收藏' },
    { value: 'libraries', label: '媒体库' },
  ];

  let section = $state<AggregatedSection>('resume');
  let rawGroups = $state<AggregatedServerGroup[]>([]);
  let loading = $state(false);
  let error = $state('');
  let retry = $state(0);
  let lastRetry = 0;
  let prefsOpen = $state(false);
  let navigating = $state(false);

  function sortByServerOrder<T>(list: T[], getId: (item: T) => string, order: string[]): T[] {
    if (!order.length) return list;
    const indexMap = new Map(order.map((id, idx) => [id, idx]));
    return list
      .map((item, origIdx) => ({
        item,
        origIdx,
        orderIdx: indexMap.get(getId(item)) ?? Number.MAX_SAFE_INTEGER,
      }))
      .sort((a, b) => a.orderIdx - b.orderIdx || a.origIdx - b.origIdx)
      .map((entry) => entry.item);
  }

  function dedupeItems(items: MediaItem[]): MediaItem[] {
    const seen = new Set<string>();
    const out: MediaItem[] = [];
    for (const item of items) {
      const key = mediaKey(item);
      if (seen.has(key)) continue;
      seen.add(key);
      out.push(item);
    }
    return out;
  }

  $effect(() => {
    const activeSection = section;
    const includePrivate = preferencesStore.showPrivateServers;
    void sessionStore.dataRevision;
    const force = retry !== lastRetry;
    lastRetry = retry;

    if (!sessionStore.servers.length) {
      rawGroups = [];
      loading = false;
      error = '';
      return;
    }

    const cacheKey = JSON.stringify([activeSection, includePrivate, eligibleServerIds]);
    const cached = mediaCache.aggregated.peek(cacheKey);
    if (cached) {
      rawGroups = cached.value;
      loading = false;
      if (cached.fresh && !force) {
        error = '';
        return;
      }
    } else {
      rawGroups = [];
      loading = true;
    }
    error = '';

    let current = true;
    mediaCache.aggregated
      .load(
        cacheKey,
        async () => (await emby.getAggregatedView(activeSection, includePrivate)) ?? [],
        force,
      )
      .then((clean) => {
        if (current) rawGroups = clean;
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

  let hiddenSet = $derived(new Set(preferencesStore.aggregateHiddenServerIds));

  let eligibleServerIds = $derived(
    sessionStore.servers
      .filter((s) => preferencesStore.showPrivateServers || !s.private || s.id === sessionStore.activeServer?.id)
      .map((s) => s.id),
  );

  let orderedManageServers = $derived(
    sortByServerOrder(
      sessionStore.servers.filter((s) => eligibleServerIds.includes(s.id)),
      (s: ServerProfile) => s.id,
      preferencesStore.aggregateServerOrder,
    ),
  );

  let visibleGroups = $derived.by(() => {
    const ordered = sortByServerOrder(
      rawGroups.filter((g) => eligibleServerIds.includes(g.serverId) && !hiddenSet.has(g.serverId)),
      (g) => g.serverId,
      preferencesStore.aggregateServerOrder,
    );
    return ordered
      .map((group) => {
        const items = dedupeItems((group.items ?? []).map((item) => withMediaSource(item, { serverId: group.serverId })));
        const libraries = (group.libraries ?? []).map((lib) =>
          lib.serverId ? lib : { ...lib, serverId: group.serverId },
        );
        const favMovies = items.filter((i) => i.type === 'Movie');
        const favSeries = items.filter((i) => i.type === 'Series');
        const favOthers = items.filter((i) => i.type !== 'Movie' && i.type !== 'Series');
        return {
          ...group,
          items,
          libraries,
          favGroups: [
            { key: 'movies', label: '收藏的电影', items: favMovies },
            { key: 'series', label: '收藏的剧', items: favSeries },
            { key: 'others', label: '其他收藏', items: favOthers },
          ].filter((sub) => sub.items.length > 0),
        };
      })
      .filter((group) => {
        if (group.error) return true;
        if (section === 'libraries') return group.libraries.length > 0;
        return group.items.length > 0;
      });
  });

  function toggleServerVisible(serverId: string, visible: boolean) {
    const current = preferencesStore.aggregateHiddenServerIds;
    const next = visible ? current.filter((id) => id !== serverId) : [...current, serverId];
    preferencesStore.setAggregateHiddenServerIds(next);
  }

  function moveServer(serverId: string, delta: -1 | 1) {
    const ids = orderedManageServers.map((s) => s.id);
    const idx = ids.indexOf(serverId);
    const target = idx + delta;
    if (idx < 0 || target < 0 || target >= ids.length) return;
    const next = [...ids];
    const [moved] = next.splice(idx, 1);
    next.splice(target, 0, moved);
    const tail = preferencesStore.aggregateServerOrder.filter((id) => !next.includes(id));
    preferencesStore.setAggregateServerOrder([...next, ...tail]);
  }

  async function openServerHome(serverId: string) {
    if (navigating) return;
    navigating = true;
    try {
      preferencesStore.touchServerUsed(serverId);
      await sessionStore.openServer(serverId);
    } catch (err) {
      uiStore.showToast(errorMessage(err), 'error');
    } finally {
      navigating = false;
    }
  }

  async function openMedia(item: MediaItem, serverId: string) {
    if (navigating) return;
    navigating = true;
    try {
      if (serverId && sessionStore.session?.serverId !== serverId) {
        await sessionStore.openServer(serverId);
        router.selectTab('aggregate');
      }
      router.openDetail(withMediaSource(item, { serverId }));
    } catch (err) {
      uiStore.showToast(errorMessage(err), 'error');
    } finally {
      navigating = false;
    }
  }

  async function openLibrary(lib: LibraryView, serverId: string) {
    if (navigating) return;
    navigating = true;
    try {
      if (serverId && sessionStore.session?.serverId !== serverId) {
        await sessionStore.openServer(serverId);
        router.selectTab('aggregate');
      }
      router.openLibrary(lib.serverId ? lib : { ...lib, serverId });
    } catch (err) {
      uiStore.showToast(errorMessage(err), 'error');
    } finally {
      navigating = false;
    }
  }

  let emptyMeta = $derived(
    section === 'resume'
      ? { icon: 'play-circle' as const, title: '暂无继续播放内容', desc: '各服务器正在观看的影片和剧集都会汇总在这里' }
      : section === 'favorites'
        ? { icon: 'heart' as const, title: '暂无收藏内容', desc: '在各服务器收藏的电影和剧集都会汇总在这里' }
        : { icon: 'folder' as const, title: '暂无可显示的媒体库', desc: '请在显示与排序中检查服务器或媒体库可见设置' },
  );
</script>

<div class="page-shell">
  <div class="agg-body app-scroll">
    <div class="agg-subheader">
      <div class="agg-tabs" role="tablist" aria-label="聚合视界分类">
        {#each sections as tab (tab.value)}
          <button
            type="button"
            role="tab"
            aria-selected={section === tab.value}
            class="agg-tab"
            class:active={section === tab.value}
            onclick={() => (section = tab.value)}
          >
            {tab.label}
          </button>
        {/each}
      </div>

      <Popover.Root bind:open={prefsOpen}>
        <Popover.Trigger class="agg-sort-btn" aria-label="显示与排序">
          <Icon name="sliders" size={14} />
          <span>显示与排序</span>
        </Popover.Trigger>
        <Popover.Portal>
          <Popover.Content class="emby-popover agg-sort-pop" align="end" sideOffset={8}>
            <div class="agg-pop-row">
              <span>显示私密服务器</span>
              <Switch
                label="显示私密服务器"
                checked={preferencesStore.showPrivateServers}
                onchange={(v) => preferencesStore.setShowPrivateServers(v)}
              />
            </div>

            {#if orderedManageServers.length}
              <div class="popover-divider"></div>
              <div class="popover-heading">服务器显示与排序</div>
              <div class="agg-server-list">
                {#each orderedManageServers as srv, idx (srv.id)}
                  <div class="agg-server-item">
                    <div class="agg-server-id">
                      <ServerBadge name={srv.name} type={srv.serverType} size={17} />
                      <span class="agg-server-name" title={srv.name}>{srv.name}</span>
                      {#if srv.private}
                        <span class="agg-private-icon" title="私密服务器">
                          <Icon name="lock" size={11} />
                        </span>
                      {/if}
                    </div>

                    <div class="agg-server-actions">
                      <button
                        type="button"
                        class="order-btn"
                        aria-label={'上移 ' + srv.name}
                        title="上移"
                        disabled={idx === 0}
                        onclick={() => moveServer(srv.id, -1)}
                      >
                        <span class="rot-up"><Icon name="chevron-down" size={13} /></span>
                      </button>
                      <button
                        type="button"
                        class="order-btn"
                        aria-label={'下移 ' + srv.name}
                        title="下移"
                        disabled={idx === orderedManageServers.length - 1}
                        onclick={() => moveServer(srv.id, 1)}
                      >
                        <Icon name="chevron-down" size={13} />
                      </button>
                      <Switch
                        label={'显示 ' + srv.name}
                        checked={!hiddenSet.has(srv.id)}
                        onchange={(v) => toggleServerVisible(srv.id, v)}
                      />
                    </div>
                  </div>
                {/each}
              </div>
            {/if}
          </Popover.Content>
        </Popover.Portal>
      </Popover.Root>
    </div>

    {#if !sessionStore.servers.length}
      <StateView
        kind="empty"
        icon="server"
        title="还没有添加服务器"
        description="添加至少一个媒体服务器即可使用聚合视界"
        actionLabel="管理服务器"
        onAction={() => router.selectTab('servers')}
      />
    {:else if loading && !rawGroups.length}
      <div class="agg-skeleton" aria-label="正在加载聚合视界">
        {#each Array(2) as _, gIdx (gIdx)}
          <div class="skel-group">
            <div class="skeleton skel-head"></div>
            <div class="skel-row">
              {#each Array(4) as __, cIdx (cIdx)}
                <div class="skeleton skel-card" class:poster={section === 'favorites'}></div>
              {/each}
            </div>
          </div>
        {/each}
      </div>
    {:else if error && !rawGroups.length}
      <StateView
        kind="error"
        title="无法读取聚合视图"
        description={error}
        actionLabel="重试"
        onAction={() => retry++}
      />
    {:else if !visibleGroups.length}
      <StateView
        kind="empty"
        icon={emptyMeta.icon}
        title={emptyMeta.title}
        description={emptyMeta.desc}
      />
    {:else}
      {#if error}
        <ErrorBanner message={error} onRetry={() => retry++} />
      {/if}

      <div class="agg-groups">
        {#each visibleGroups as group, groupIdx (group.serverId)}
          <section class="agg-group">
            <div class="agg-group-header">
              <button
                type="button"
                class="server-group-btn"
                onclick={() => void openServerHome(group.serverId)}
              >
                <ServerBadge name={group.serverName} type={group.serverType} size={20} />
                <span class="server-group-name">{group.serverName}</span>
                <span class="server-group-chevron" aria-hidden="true">
                  <Icon name="chevron-right" size={15} strokeWidth={2.2} />
                </span>
              </button>
            </div>

            {#if group.error}
              <ErrorBanner message={group.error} onRetry={() => retry++} />
            {/if}

            {#if section === 'resume' && group.items.length}
              <MediaShelf>
                {#each group.items as item, idx (mediaKey(item))}
                  <LandscapeCard
                    {item}
                    eager={groupIdx === 0 && idx < 4}
                    onOpen={(i) => void openMedia(i, group.serverId)}
                  />
                {/each}
              </MediaShelf>
            {:else if section === 'favorites' && group.favGroups.length}
              <div class="fav-subgroups">
                {#each group.favGroups as sub, subIdx (sub.key)}
                  <div class="fav-subgroup">
                    <h3 class="fav-subhead">{sub.label}</h3>
                    <MediaShelf>
                      {#each sub.items as item, idx (mediaKey(item))}
                        <PosterCard
                          {item}
                          eager={groupIdx === 0 && subIdx === 0 && idx < 6}
                          onOpen={(i) => void openMedia(i, group.serverId)}
                        />
                      {/each}
                    </MediaShelf>
                  </div>
                {/each}
              </div>
            {:else if section === 'libraries' && group.libraries.length}
              <MediaShelf>
                {#each group.libraries as library, idx (library.id)}
                  <LibraryCard
                    {library}
                    eager={groupIdx === 0 && idx < 5}
                    onclick={() => void openLibrary(library, group.serverId)}
                  />
                {/each}
              </MediaShelf>
            {/if}
          </section>
        {/each}
      </div>
    {/if}
  </div>
</div>

<style>
  .agg-body {
    min-height: 0;
    flex: 1;
    padding: calc(var(--top-nav-height, 60px) + 8px) var(--page-pad-x) 48px;
    display: flex;
    flex-direction: column;
    gap: 22px;
  }

  .agg-body > :global(*) {
    flex-shrink: 0;
  }

  .agg-subheader {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    flex-wrap: wrap;
  }

  .agg-tabs {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    padding: 3px;
    border-radius: var(--r-pill);
    background: var(--glass-sheen), var(--glass-bg);
    border: 1px solid var(--glass-border);
    box-shadow: var(--glass-shadow);
    backdrop-filter: blur(22px) saturate(185%);
    -webkit-backdrop-filter: blur(22px) saturate(185%);
  }

  .agg-tab {
    height: 30px;
    padding: 0 16px;
    border-radius: var(--r-pill);
    font-size: 13px;
    font-weight: 600;
    color: var(--ink-2);
    white-space: nowrap;
    transition:
      background-color var(--dur-fast) var(--ease-out),
      color var(--dur-fast) var(--ease-out),
      box-shadow var(--dur-fast) var(--ease-out);
  }

  .agg-tab:hover:not(.active) {
    color: var(--ink-1);
    background: var(--surface-hover);
  }

  .agg-tab.active {
    background: var(--glass-pill-active-bg);
    color: var(--glass-pill-active-fg);
    font-weight: 650;
    box-shadow: var(--glass-pill-active-shadow);
  }

  :global(.agg-sort-btn) {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    height: 36px;
    padding: 0 14px;
    border-radius: var(--r-pill);
    background: var(--glass-sheen), var(--glass-bg);
    border: 1px solid var(--glass-border);
    box-shadow: var(--glass-shadow);
    backdrop-filter: blur(22px) saturate(185%);
    -webkit-backdrop-filter: blur(22px) saturate(185%);
    color: var(--ink-1);
    font-size: 13px;
    font-weight: 600;
    white-space: nowrap;
    transition:
      background-color var(--dur-fast) var(--ease-out),
      border-color var(--dur-fast) var(--ease-out);
  }

  :global(.agg-sort-btn:hover) {
    background: var(--glass-sheen), var(--glass-bg-hover);
    border-color: var(--glass-border);
  }

  :global(.agg-sort-pop) {
    min-width: 280px;
    max-width: min(340px, calc(100vw - 24px));
  }

  .agg-pop-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 7px 10px;
    font-size: 13px;
    font-weight: 600;
  }

  .agg-server-list {
    display: flex;
    flex-direction: column;
    gap: 2px;
    max-height: 280px;
    overflow-y: auto;
  }

  .agg-server-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    padding: 6px 8px;
    border-radius: var(--r-sm);
  }

  .agg-server-item:hover {
    background: var(--surface-hover);
  }

  .agg-server-id {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
    flex: 1;
  }

  .agg-server-name {
    font-size: 13px;
    font-weight: 600;
    color: var(--ink-1);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .agg-private-icon {
    color: var(--ink-3);
    display: inline-grid;
    place-items: center;
    flex-shrink: 0;
  }

  .agg-server-actions {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    flex-shrink: 0;
  }

  .order-btn {
    display: inline-grid;
    place-items: center;
    width: 24px;
    height: 24px;
    border-radius: var(--r-pill);
    color: var(--ink-2);
    transition: background-color var(--dur-fast) var(--ease-out), color var(--dur-fast) var(--ease-out);
  }

  .order-btn:hover:not(:disabled) {
    background: var(--surface-active);
    color: var(--ink-1);
  }

  .order-btn:disabled {
    opacity: 0.3;
    cursor: default;
  }

  .rot-up {
    display: inline-grid;
    place-items: center;
    transform: rotate(180deg);
  }

  .agg-groups {
    display: flex;
    flex-direction: column;
    gap: 26px;
  }

  .agg-group {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .agg-group-header {
    display: flex;
    align-items: center;
  }

  .server-group-btn {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    padding: 2px 4px 2px 0;
    border-radius: var(--r-sm);
    color: var(--ink-1);
    text-align: left;
  }

  .server-group-btn:focus-visible {
    outline: 1.5px solid var(--focus-border);
    outline-offset: 2px;
  }

  .server-group-name {
    font-size: 16.5px;
    font-weight: 700;
    letter-spacing: -0.02em;
    color: var(--ink-1);
  }

  .server-group-chevron {
    display: inline-grid;
    place-items: center;
    color: var(--ink-2);
    transition: transform var(--dur-fast) var(--ease-spring), color var(--dur-fast) var(--ease-out);
  }

  .server-group-btn:hover .server-group-chevron {
    color: var(--ink-1);
    transform: translateX(3px);
  }

  .fav-subgroups {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .fav-subgroup {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .fav-subhead {
    font-size: 13.5px;
    font-weight: 600;
    color: var(--ink-2);
    line-height: 1.3;
  }

  .agg-skeleton {
    display: flex;
    flex-direction: column;
    gap: 28px;
  }

  .skel-group {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .skel-head {
    width: 140px;
    height: 22px;
    border-radius: var(--r-sm);
  }

  .skel-row {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 14px;
  }

  .skel-card {
    aspect-ratio: 16 / 9;
    border-radius: var(--r-md);
  }

  .skel-card.poster {
    aspect-ratio: 2 / 3;
  }

  @media (max-width: 760px) {
    .skel-row {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }

    .agg-tab {
      padding: 0 12px;
      font-size: 12.5px;
    }

    :global(.agg-sort-btn) {
      height: 34px;
      padding: 0 12px;
      font-size: 12.5px;
    }
  }
</style>
