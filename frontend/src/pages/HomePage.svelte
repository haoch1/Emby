<script lang="ts">
  import { Popover } from 'bits-ui';
  import { untrack } from 'svelte';
  import {
    emby,
    errorMessage,
    type HomeShelf,
    type MediaItem,
  } from '../lib/api';
  import { playerStore } from '../lib/stores/player.svelte';
  import { mediaCache } from '../lib/stores/mediaCache';
  import { preferencesStore } from '../lib/stores/preferences.svelte';
  import { router } from '../lib/stores/router.svelte';
  import { sessionStore } from '../lib/stores/session.svelte';
  import { uiStore } from '../lib/stores/ui.svelte';
  import { withMediaSource } from '../lib/utils/format';
  import { isLibraryHidden } from '../lib/utils/libraries';
  import HeroCarousel from '../components/media/HeroCarousel.svelte';
  import LandscapeCard from '../components/media/LandscapeCard.svelte';
  import LibraryCard from '../components/media/LibraryCard.svelte';
  import MediaShelf from '../components/media/MediaShelf.svelte';
  import PosterCard from '../components/media/PosterCard.svelte';
  import ErrorBanner from '../components/ui/ErrorBanner.svelte';
  import Icon from '../components/ui/Icon.svelte';
  import StateView from '../components/ui/StateView.svelte';
  import Switch from '../components/ui/Switch.svelte';

  let server = $derived(sessionStore.activeServer);
  let home = $derived(sessionStore.homeData);
  let hidden = $derived(preferencesStore.prefs.hiddenLibraryIds ?? []);
  let libraries = $derived(
    (home?.libraries ?? []).filter((l) => !isLibraryHidden(hidden, server?.id, l.id)),
  );
  let extraShelves = $state<HomeShelf[]>([]);
  let shelfBusy = $state(false);
  let failedShelves = $state<Record<string, string>>({});
  let preparingSeries = false;
  let userScrolled = $state(false);
  let homeBodyEl = $state<HTMLDivElement | null>(null);
  let sentinelEl = $state<HTMLDivElement | null>(null);
  let shelvesByLibrary = $derived(new Map(extraShelves.map(shelf => [shelf.libraryId, shelf])));
  let shelves = $derived(libraries.map(library => shelvesByLibrary.get(library.id)).filter(shelf => shelf !== undefined));
  let nextLibrary = $derived(libraries.find(library => !failedShelves[library.id] && !shelvesByLibrary.has(library.id)));
  let onHome = $derived(router.selectedTab === 'home' && !router.currentDetailItem && !router.selectedLibrary && !playerStore.active);
  let heroItems = $derived.by(() => {
    const seen = new Set<string>();
    return shelves.flatMap(s => s.items).filter(i => i.backdropImageUrl && !seen.has(i.id) && seen.add(i.id)).slice(0, 12);
  });
  let ambientArtwork = $derived(
    heroItems[0]?.backdropImageUrl ||
      home?.continueWatching?.[0]?.backdropImageUrl ||
      libraries[0]?.backdropImageUrl ||
      libraries[0]?.primaryImageUrl ||
      '',
  );

  $effect(() => {
    void sessionStore.homeRevision;
    extraShelves = [];
    shelfBusy = false;
    failedShelves = {};
    userScrolled = false;
  });

  $effect(() => {
    if (!onHome || !nextLibrary || shelfBusy) return;
    if ([sessionStore.homeError, ...Object.values(failedShelves)].some(e => /\b(401|403|429)\b/.test(e))) return;
    if (libraries.indexOf(nextLibrary) < 2) {
      untrack(() => void loadNextShelf());
      return;
    }
    if (!homeBodyEl || !sentinelEl || !userScrolled) return;
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) {
          void loadNextShelf();
        }
      },
      { root: homeBodyEl, rootMargin: '140px 0px' },
    );
    observer.observe(sentinelEl);
    return () => observer.disconnect();
  });

  async function loadNextShelf() {
    const library = nextLibrary;
    const sid = server?.id;
    const revision = sessionStore.homeRevision;
    const current = () => revision === sessionStore.homeRevision && sid === server?.id;
    if (shelfBusy || !library || !sid) return;
    shelfBusy = true;
    try {
      await preferencesStore.load();
      if (!current() || isLibraryHidden(preferencesStore.prefs.hiddenLibraryIds, sid, library.id)) return;
      const items = await mediaCache.latest.load(sid + ':' + library.id, () => emby.getLatestShelf(sid, library.id));
      if (current()) {
        extraShelves.push({ libraryId: library.id, title: library.name, items });
      }
    } catch (err) {
      if (current()) failedShelves[library.id] = errorMessage(err);
    } finally {
      if (current()) shelfBusy = false;
    }
  }

  let optionsOpen = $state(false);
  let displayedLibraries = $derived(home?.libraries ?? []);

  const options = [
    { key: 'showCarousel', label: '精选轮播' },
    { key: 'showRatingBadges', label: '评分标识' },
    { key: 'showUnplayedBadges', label: '未看标识' },
  ] as const;

  async function toggleLibraryVisible(libraryId: string, visible: boolean) {
    if (!server?.id) return;
    try {
      await preferencesStore.setLibraryHidden(server.id, libraryId, !visible);
    } catch (err) {
      report(err);
    }
  }

  function report(err: unknown) {
    uiStore.showToast(errorMessage(err), 'error');
  }

  async function play(item: MediaItem) {
    if (playerStore.isStarting || preparingSeries) return;
    const serverId = server?.id;
    if (!serverId || item.serverId && item.serverId !== serverId) return;
    try {
      if (item.type === 'Series') {
        preparingSeries = true;
        const resume = home?.continueWatching?.find((e) => e.type === 'Episode' && e.seriesId === item.id);
        let seasonId = resume?.seasonId;
        if (!resume) {
          const seasons = await emby.getSeasons(item.id);
          if (sessionStore.session?.serverId !== serverId) return;
          seasonId = (seasons?.find((season) => !season.played) ?? seasons?.[0])?.id;
        }
        const queue = seasonId ? await emby.getEpisodes(item.id, seasonId) : [];
        if (sessionStore.session?.serverId !== serverId) return;
        const episode = resume ?? queue?.find((e) => !e.played && e.positionTicks) ?? queue?.find((e) => !e.played) ?? queue?.[0];
        if (!episode) {
          router.openDetail(item);
          return;
        }
        await playerStore.openPlayback(episode, { episodesQueue: queue });
      } else {
        await playerStore.openPlayback(item);
      }
    } catch (err) {
      report(err);
    } finally {
      preparingSeries = false;
    }
  }
</script>

{#snippet displayOptionsMenu()}
  <Popover.Root bind:open={optionsOpen}>
    <Popover.Trigger class="home-options-btn" aria-label="显示选项" title="显示选项">
      <Icon name="sliders" size={13.5} />
      <span>显示选项</span>
    </Popover.Trigger>
    <Popover.Portal>
      <Popover.Content class="emby-popover home-options-pop" align="end" sideOffset={8}>
        {#each options as opt (opt.key)}
          <div class="option">
            <span>{opt.label}</span>
            <Switch
              label={opt.label}
              checked={preferencesStore.prefs[opt.key]}
              onchange={(v) => void preferencesStore.set(opt.key, v).catch(report)}
            />
          </div>
        {/each}
        {#if server?.id && displayedLibraries.length}
          <div class="popover-divider"></div>
          <div class="popover-heading">显示的媒体库</div>
          {#each displayedLibraries as lib (lib.id)}
            <div class="option">
              <span class="opt-lib">{lib.name}</span>
              <Switch
                label={'显示 ' + lib.name}
                checked={!isLibraryHidden(hidden, server.id, lib.id)}
                onchange={(v) => void toggleLibraryVisible(lib.id, v)}
              />
            </div>
          {/each}
        {/if}
      </Popover.Content>
    </Popover.Portal>
  </Popover.Root>
{/snippet}

<div class="page-shell home-shell">
  {#if ambientArtwork}
    <div class="home-ambient" aria-hidden="true">
      <img
        src={ambientArtwork}
        alt=""
        decoding="async"
        onload={(e) => e.currentTarget.removeAttribute('hidden')}
        onerror={(e) => e.currentTarget.setAttribute('hidden', '')}
      />
    </div>
  {/if}

  <div
    class="home-body app-scroll"
    bind:this={homeBodyEl}
    onscroll={(e) => {
      if (e.currentTarget.scrollTop > 20) userScrolled = true;
    }}
  >
    {#if sessionStore.homeError}
      <ErrorBanner message={sessionStore.homeError} onRetry={() => void sessionStore.refresh(true)} />
    {/if}

    {#if !server}
      <StateView
        kind="empty"
        icon="server"
        title="还没有连接服务器"
        description="添加或选择一个媒体服务器即可浏览媒体库"
        actionLabel="管理服务器"
        onAction={() => router.selectTab('servers')}
      />
    {:else if home}
      {#if preferencesStore.prefs.showCarousel && heroItems.length}
        <HeroCarousel
          items={heroItems}
          onPlay={play}
          onDetail={(i) => router.openDetail(i)}
        />
      {/if}

      {#if libraries.length}
        <MediaShelf title="媒体库" headerAction={displayOptionsMenu}>
          {#each libraries as library, i (library.id)}
            <LibraryCard
              {library}
              eager={i < 6}
              thumbUrl={shelvesByLibrary.get(library.id)?.items?.[0]?.backdropImageUrl}
              onclick={() => router.openLibrary(library)}
            />
          {/each}
        </MediaShelf>
      {:else}
        <div class="home-options-fallback">
          {@render displayOptionsMenu()}
        </div>
      {/if}

      {#if home.continueWatching?.length}
        <MediaShelf title="继续观看">
          {#each home.continueWatching as item, i (item.id)}
            <LandscapeCard
              {item}
              eager={i < 6}
              onOpen={(i) => router.openDetail(withMediaSource(i, { serverId: server.id }))}
            />
          {/each}
        </MediaShelf>
      {/if}

      {#if home.shelfError}
        <ErrorBanner message={home.shelfError} />
      {/if}

      {#each shelves as shelf, shelfIdx (shelf.libraryId)}
        {@const library = libraries.find((l) => l.id === shelf.libraryId)}
        {#if library && shelf.items?.length}
          <MediaShelf title={library.name} onAction={() => router.openLibrary(library)}>
            {#each shelf.items as item, i (item.id)}
              <PosterCard
                {item}
                eager={shelfIdx === 0 && i < 8}
                onOpen={(i) => router.openDetail(withMediaSource(i, { serverId: server.id }))}
              />
            {/each}
          </MediaShelf>
        {/if}
      {/each}

      {#each libraries.filter(l => failedShelves[l.id]) as failed (failed.id)}
        <ErrorBanner message={failed.name + ' · ' + failedShelves[failed.id]} onRetry={() => { delete failedShelves[failed.id]; userScrolled = true; }} />
      {/each}
      {#if shelfBusy}
        <div class="shelf-loading" role="status" aria-label="正在加载更多媒体库">
          <span class="skeleton shelf-skel-bar"></span>
        </div>
      {:else if nextLibrary}
        <div class="shelf-sentinel" bind:this={sentinelEl} aria-hidden="true"></div>
      {/if}

      {#if !sessionStore.refreshing && !sessionStore.homeError && !home.libraries?.length && !home.continueWatching?.length}
        <StateView kind="empty" icon="film" title="服务器中还没有媒体" />
      {/if}
    {:else if sessionStore.refreshing}
      <div class="home-skeleton" aria-label="正在加载媒体库">
        <div class="skeleton hero-skel"></div>
        <div class="row-skel">
          {#each Array(6) as _, idx (idx)}
            <div class="skeleton card-skel"></div>
          {/each}
        </div>
      </div>
    {/if}
  </div>
</div>

<style>
  .home-shell {
    position: relative;
    overflow: hidden;
  }

  .home-ambient {
    position: absolute;
    inset: -40px -40px auto -40px;
    height: 420px;
    z-index: 0;
    pointer-events: none;
    overflow: hidden;
    mask-image: linear-gradient(180deg, rgba(0, 0, 0, 0.92) 0%, rgba(0, 0, 0, 0.45) 55%, transparent 100%);
    -webkit-mask-image: linear-gradient(180deg, rgba(0, 0, 0, 0.92) 0%, rgba(0, 0, 0, 0.45) 55%, transparent 100%);
  }

  .home-ambient img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    filter: blur(78px) saturate(165%);
    transform: scale(1.18);
    opacity: 0.22;
  }

  :global([data-theme='light']) .home-ambient img {
    opacity: 0.11;
    filter: blur(84px) saturate(145%);
  }

  .home-body {
    position: relative;
    z-index: 1;
    min-height: 0;
    flex: 1;
    padding: calc(var(--top-nav-height, 60px) + 8px) var(--page-pad-x) 48px;
    display: flex;
    flex-direction: column;
    gap: var(--shelf-gap);
  }

  .home-body > :global(*) {
    flex-shrink: 0;
  }

  .home-options-fallback {
    display: flex;
    justify-content: flex-end;
  }

  :global(.home-options-btn) {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    height: 30px;
    padding: 0 12px;
    border-radius: var(--r-pill);
    background: var(--glass-sheen), var(--glass-bg);
    border: 1px solid var(--glass-border);
    box-shadow: var(--glass-shadow);
    backdrop-filter: blur(20px) saturate(175%);
    -webkit-backdrop-filter: blur(20px) saturate(175%);
    color: var(--ink-2);
    font-size: 12px;
    font-weight: 600;
    transition:
      background-color var(--dur-fast) var(--ease-out),
      color var(--dur-fast) var(--ease-out),
      border-color var(--dur-fast) var(--ease-out);
  }

  :global(.home-options-btn:hover) {
    background: var(--glass-sheen), var(--glass-bg-hover);
    color: var(--ink-1);
    border-color: var(--glass-border);
  }

  :global(.home-options-pop) {
    min-width: 224px;
  }

  .option {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 20px;
    padding: 7px 9px;
    font-size: 13px;
    font-weight: 550;
  }

  .opt-lib {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .shelf-sentinel {
    width: 100%;
    height: 1px;
    pointer-events: none;
  }

  .shelf-loading {
    display: flex;
    justify-content: center;
    padding: 4px 0 8px;
  }

  .shelf-skel-bar {
    width: 48px;
    height: 4px;
    border-radius: var(--r-pill);
  }

  .home-skeleton {
    display: flex;
    flex-direction: column;
    gap: 24px;
  }

  .hero-skel {
    height: clamp(290px, 42vh, 424px);
    border-radius: 16px;
  }

  .row-skel {
    display: grid;
    grid-template-columns: repeat(6, minmax(0, 1fr));
    gap: 14px;
  }

  .card-skel {
    aspect-ratio: 2 / 3;
    border-radius: var(--r-md);
  }

  @media (max-width: 760px) {
    .row-skel {
      grid-template-columns: repeat(3, minmax(0, 1fr));
    }
  }
</style>
