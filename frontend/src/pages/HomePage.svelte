<script lang="ts">
  import { Popover } from 'bits-ui';
  import { tick } from 'svelte';
  import { emby, errorMessage, type HomeShelf, type LibraryView, type MediaItem } from '../lib/api';
  import { appStore } from '../lib/stores/app.svelte';
  import { playerStore } from '../lib/stores/player.svelte';
  import { router } from '../lib/stores/router.svelte';
  import { themeStore } from '../lib/stores/theme.svelte';
  import { isLibraryHidden, toggleHiddenLibrary } from '../lib/utils/libraries';
  import HeroCarousel from '../components/media/HeroCarousel.svelte';
  import LandscapeCard from '../components/media/LandscapeCard.svelte';
  import LibraryCard from '../components/media/LibraryCard.svelte';
  import MediaShelf from '../components/media/MediaShelf.svelte';
  import PosterCard from '../components/media/PosterCard.svelte';
  import WindowControls from '../components/shell/WindowControls.svelte';
  import GlassCircleButton from '../components/ui/GlassCircleButton.svelte';
  import Icon from '../components/ui/Icon.svelte';
  import ServerBadge from '../components/ui/ServerBadge.svelte';
  import Switch from '../components/ui/Switch.svelte';

  let spinTurns = $state(0);
  let spinRequest = $state<number | null>(null);

  function refreshPage() {
    spinTurns += 1;
    spinRequest = spinTurns;
    if (!appStore.refreshing) void appStore.refresh();
  }

  $effect(() => {
    if (spinRequest === null) return;
    if (!appStore.refreshing) {
      spinRequest = null;
      return;
    }
    const timer = setInterval(() => {
      if (appStore.refreshing) spinTurns += 1;
    }, 920);
    return () => clearInterval(timer);
  });

  let server = $derived(appStore.activeServer);
  let home = $derived(appStore.homeData);
  let hidden = $derived(themeStore.prefs.hiddenLibraryIds ?? []);
  let libraries = $derived((home?.libraries ?? []).filter((l) => !isLibraryHidden(hidden, server?.id, l.id)));
  let extraShelves = $state<HomeShelf[]>([]);
  let shelfBusy = $state(false);
  let shelves = $derived([...(home?.latestShelves ?? []), ...extraShelves]);
  let nextLibrary = $derived(libraries.find(l => !shelves.some(s => s.libraryId === l.id)));
  $effect(() => { void home; extraShelves = []; shelfBusy = false; });
  async function loadNextShelf() {
    const library = nextLibrary, snapshot = home;
    if (shelfBusy || !library || !snapshot) return;
    shelfBusy = true;
    try {
      const items = await emby.getLatestShelf(snapshot.server.id, library.id);
      if (home === snapshot) extraShelves.push({ libraryId: library.id, title: library.name, items });
    } catch (err) { if (home === snapshot) report(err); }
    finally { if (home === snapshot) shelfBusy = false; }
  }
  let optionsOpen = $state(false);
  let menuLibraries = $state<LibraryView[]>([]);
  let displayedLibraries = $derived(menuLibraries.length ? menuLibraries : (home?.libraries ?? []));
  let favorites = $state(false), searching = $state(false), query = $state('');
  let field = $state<HTMLInputElement>();
  let filtered = $state<MediaItem[]>([]), busy = $state(false), problem = $state('');
  let term = $derived(query.trim());
  const options = [
    { key: 'showCarousel', label: '精选轮播' }, { key: 'showRatingBadges', label: '评分标识' },
    { key: 'showUnplayedBadges', label: '未看标识' },
  ] as const;

  $effect(() => {
    if (!optionsOpen || !server?.id) return;
    const serverId = server.id;
    void appStore.dataRevision;
    let current = true;
    emby
      .getLibraries(serverId)
      .then((list) => {
        if (current) menuLibraries = list ?? [];
      })
      .catch(() => {
        if (current) menuLibraries = home?.libraries ?? [];
      });
    return () => {
      current = false;
    };
  });

  async function toggleLibraryVisible(libraryId: string, visible: boolean) {
    if (!server?.id) return;
    try {
      await themeStore.set('hiddenLibraryIds', toggleHiddenLibrary(hidden, server.id, libraryId, !visible));
      await appStore.refresh();
    } catch (err) {
      report(err);
    }
  }

  function report(err: unknown) { appStore.showToast(errorMessage(err), 'error'); }
  async function toggleSearch() {
    searching = !searching;
    query = ''; favorites = false;
    if (searching) { await tick(); field?.focus(); }
  }
  $effect(() => {
    const id = router.openedServerId, text = term, saved = favorites;
    void appStore.dataRevision;
    filtered = []; problem = ''; busy = false;
    if (!id || (!text && !saved)) return;
    let current = true;
    busy = true;
    const timer = setTimeout(async () => {
      try {
        if (saved) {
          const results = await emby.getFavorites('', 200);
          if (current) filtered = results ?? [];
        } else {
          const [group] = await emby.searchMedia(text, id, 80);
          if (current) { filtered = group?.items ?? []; problem = group?.error ?? ''; }
        }
      } catch (err) { if (current) problem = errorMessage(err); }
      finally { if (current) busy = false; }
    }, saved ? 0 : 320);
    return () => { current = false; clearTimeout(timer); };
  });
  async function play(item: MediaItem) {
    try {
      if (item.type === 'Series') {
        const seasons = await emby.getSeasons(item.id);
        const queue = seasons?.length ? await emby.getEpisodes(item.id, seasons[0].id) : [];
        const episode = queue?.find(e => !e.played) ?? queue?.[0];
        if (!episode) { router.openDetail(item); return; }
        await playerStore.openPlayback(episode, { episodesQueue: queue });
      } else await playerStore.openPlayback(item);
    } catch (err) { report(err); }
  }
</script>

<div class="page-shell">
  <header class="page-topbar home-topbar window-drag">
    {#if appStore.sidebarCollapsed}<GlassCircleButton label="展开侧边栏" onclick={() => appStore.toggleSidebar()}><Icon name="sidebar" size={16}/></GlassCircleButton>{/if}
    {#if server}
      <ServerBadge name={server.name} type={server?.serverType} size={22}/>
      <strong class="server-name">{server.name}</strong>
      <GlassCircleButton label="切换线路" onclick={() => appStore.openLinePicker()}><Icon name="switch-lines" size={15}/></GlassCircleButton>
    {/if}
    <div class="page-topbar-spacer"></div>
    <div class="actions">
      <GlassCircleButton label="收藏" active={favorites} onclick={() => { favorites = !favorites; searching = false; query = ''; }}><Icon name="heart" size={16} filled={favorites}/></GlassCircleButton>
      <GlassCircleButton label="刷新首页" onclick={refreshPage}><span class="refresh-glyph" style:transform={`rotate(${spinTurns * 360}deg)`}><Icon name="refresh" size={16}/></span></GlassCircleButton>
      <Popover.Root bind:open={optionsOpen}><Popover.Trigger class="toolbar-circle-btn" aria-label="显示选项"><Icon name="dots" size={16}/></Popover.Trigger>
        <Popover.Portal><Popover.Content class="donby-popover home-options-pop" align="end" sideOffset={8}>
          {#each options as opt}
            <div class="option"><span>{opt.label}</span><Switch label={opt.label} checked={themeStore.prefs[opt.key]} onchange={v => themeStore.set(opt.key, v).catch(report)}/></div>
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
        </Popover.Content></Popover.Portal>
      </Popover.Root>
      {#if searching}
        <div class="inline-search no-drag"><Icon name="search" size={14}/><input type="search" aria-label="搜索此服务器" placeholder={'搜索此服务器'} bind:this={field} bind:value={query}
          onkeydown={e => { if (e.key === 'Escape') { e.stopPropagation(); void toggleSearch(); } }}/>
          <button aria-label="关闭搜索" onclick={toggleSearch}><Icon name="x" size={12}/></button></div>
      {:else}<GlassCircleButton label="搜索此服务器" onclick={toggleSearch}><Icon name="search" size={15}/></GlassCircleButton>{/if}
      <WindowControls/>
    </div>
  </header>
  <div class="home-body donby-scroll">
    {#if appStore.homeError}<div class="error-banner" role="alert">{appStore.homeError}<button onclick={() => appStore.refresh()}>重试</button></div>{/if}
    {#if term || favorites}
      <section><h2>{favorites ? '收藏' : '搜索结果'}</h2>
        {#if busy}<p class="status">正在读取…</p>{:else if problem}<p role="alert">{problem}</p>
        {:else if filtered.length}<div class="results">{#each filtered as item (item.id)}<PosterCard {item} fluid onOpen={i => router.openDetail(i)}/>{/each}</div>
        {:else}<p class="status">{favorites ? '还没有收藏的影片' : '没有找到匹配的媒体'}</p>{/if}
      </section>
    {:else if home}
      {#if themeStore.prefs.showCarousel && home.heroItems?.length}<HeroCarousel items={home.heroItems} onPlay={play} onDetail={i => router.openDetail(i)}/>{/if}
      {#if libraries.length}<MediaShelf title="我的媒体">{#each libraries as library (library.id)}
        <LibraryCard {library} thumbUrl={shelves.find(s => s.libraryId === library.id)?.items?.[0]?.backdropImageUrl} onclick={() => router.openLibrary(library)}/>
      {/each}</MediaShelf>{/if}
      {#if home.continueWatching?.length}<MediaShelf title="继续观看">{#each home.continueWatching as item (item.id)}<LandscapeCard {item} onOpen={i => router.openDetail(i)}/>{/each}</MediaShelf>{/if}
      {#if home.shelfError}<p class="status" role="status">{home.shelfError}</p>{/if}
      {#each shelves as shelf (shelf.libraryId)}
        {@const library = libraries.find(l => l.id === shelf.libraryId)}
        {#if library && shelf.items?.length}<MediaShelf title={'最近添加 · ' + library.name} actionLabel="查看全部" onAction={() => router.openLibrary(library)}>
          {#each shelf.items as item (item.id)}<PosterCard {item} onOpen={i => router.openDetail(i)}/>{/each}
        </MediaShelf>{/if}
      {/each}
      {#if nextLibrary}
        <button class="more-shelf" disabled={shelfBusy} onclick={loadNextShelf}>
          {shelfBusy ? '正在加载…' : '加载「' + nextLibrary.name + '」最近添加'}
        </button>
      {/if}
      {#if !home.libraries?.length && !home.heroItems?.length}<p class="status">服务器中还没有媒体。</p>{/if}
    {:else if appStore.refreshing}<div class="skeleton loading" aria-label="正在加载媒体库"></div>{/if}
  </div>
</div>

<style>
  .refresh-glyph {
    display: inline-grid;
    place-items: center;
    transform-origin: center;
    transition: transform 960ms cubic-bezier(0.32, 0.08, 0.24, 1);
  }
  @media (prefers-reduced-motion: reduce) {
    .refresh-glyph { transition: none; }
  }
  .home-topbar { padding: 0 18px 0 22px; }
  .server-name { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; font-size: 16px; font-weight: 700; letter-spacing: -.016em; }
  .actions, .inline-search { display: flex; align-items: center; gap: 8px; }
  .inline-search { max-width: 250px; opacity: 1; overflow: hidden; transition: max-width 240ms var(--ease-out), opacity 180ms ease, border-color 180ms ease, box-shadow 180ms ease; height: 32px; padding: 0 10px; background: var(--glass-bg); border: 1px solid var(--glass-border); border-radius: 999px; }
  @starting-style { .inline-search { max-width: 32px; opacity: 0; } }
  .inline-search:focus-within { border-color: var(--focus-border); box-shadow: 0 0 0 2px var(--focus-ring), var(--glass-shadow); }
  .inline-search input, .inline-search input:focus, .inline-search input:focus-visible { outline: none !important; box-shadow: none !important; width: clamp(70px, 10vw, 150px); min-width: 0; padding: 0; background: transparent; border: 0; font-weight: 550; }
  .inline-search button { display: grid; place-items: center; }
  :global(.home-options-pop) { min-width: 220px; }
  .option { display: flex; align-items: center; justify-content: space-between; gap: 24px; padding: 7px 9px; font-size: 13px; font-weight: 550; }
  .opt-lib { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .home-body { min-height: 0; flex: 1; padding: 12px var(--page-pad-x) 44px; display: flex; flex-direction: column; gap: var(--shelf-gap); }
  .home-body > :global(*) { flex-shrink: 0; }
  .results { display: grid; grid-template-columns: repeat(auto-fill,minmax(132px,1fr)); gap: 18px 14px; margin-top: 15px; }
  .status { padding-block: 28px; color: var(--ink-2); }
  .more-shelf { align-self: center; padding: 9px 18px; color: var(--ink-2); background: var(--surface); border-radius: 999px; }
  h2 { font-size: 18px; font-weight: 700; letter-spacing: -0.02em; }
  .loading { height: clamp(336px, 43vh, 428px); border-radius: var(--radius-hero); }
  @media(max-width: 820px) { .actions { gap: 4px; } .home-topbar { gap: 6px; } }
</style>
