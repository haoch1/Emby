<script lang="ts">
  import { untrack } from 'svelte';
  import PosterCard from '../components/media/PosterCard.svelte';
  import WindowControls from '../components/shell/WindowControls.svelte';
  import Icon from '../components/ui/Icon.svelte';
  import SegmentedControl from '../components/ui/SegmentedControl.svelte';
  import SelectMenu from '../components/ui/SelectMenu.svelte';
  import { emby, errorMessage, type MediaItem, type LibraryQuery } from '../lib/api';
  import { appStore } from '../lib/stores/app.svelte';
  import { router } from '../lib/stores/router.svelte';

  const library = $derived(router.selectedLibrary);
  const modes = [
    { value: 'all', label: '全部' },
    { value: 'unplayed', label: '未观看' },
    { value: 'favorite', label: '已收藏' },
  ];
  const sorts = [
    { value: 'dateAdded', label: '添加时间' },
    { value: 'name', label: '名称' },
    { value: 'premiere', label: '上映日期' },
    { value: 'rating', label: '评分' },
  ];
  let filter = $state('all');
  let genre = $state('');
  let year = $state('');
  let sort = $state('dateAdded');
  let asc = $state(false);
  let showFilters = $state(true);
  let query = $state('');
  let term = $state('');
  let genres = $state<string[]>([]);
  let years = $state<number[]>([]);
  let items = $state<MediaItem[]>([]);
  let count = $state(0);
  let offset = $state(0);
  let more = $state(false);
  let busy = $state(false);
  let error = $state('');
  let facetError = $state('');
  let facetsBusy = $state(false);
  let refreshBusy = $derived(busy || facetsBusy);
  let reload = $state(0);
  let spinTurns = $state(0);
  let spinRequest = $state<number | null>(null);

  function refreshPage() {
    spinTurns += 1;
    spinRequest = spinTurns;
    reload++;
  }

  let generation = 0;
  let scroll: HTMLElement;
  const pageSize = 60;

  $effect(() => {
    const value = query.trim();
    const timer = setTimeout(() => (term = value), 200);
    return () => clearTimeout(timer);
  });

  $effect(() => {
    const id = library?.id;
    reload;
    let current = true;
    genres = [];
    years = [];
    facetError = '';
    facetsBusy = !!id;
    if (id)
      emby
        .getLibraryFilters(id)
        .then((page) => {
          if (current) {
            genres = page.genres ?? [];
            years = page.years ?? [];
          }
        })
        .catch((err) => {
          if (current) facetError = errorMessage(err);
        })
        .finally(() => {
          if (current) facetsBusy = false;
        });
    return () => {
      current = false;
    };
  });

  let criteria = $derived({
    libraryId: library?.id ?? '',
    query: term,
    genre,
    year: Number(year),
    sortBy: sort,
    sortOrder: asc ? 'asc' : 'desc',
    played: filter === 'unplayed' ? false : undefined,
    favorite: filter === 'favorite' || undefined,
  });

  $effect(() => {
    const options = criteria;
    appStore.dataRevision;
    reload;
    const version = ++generation;
    items = [];
    count = 0;
    offset = 0;
    more = false;
    error = '';
    busy = false;
    scroll?.scrollTo({ top: 0 });
    if (options.libraryId) untrack(() => void fetchPage(version));
    return () => {
      generation++;
    };
  });

  $effect(() => {
    if (spinRequest === null) return;
    if (!refreshBusy) {
      spinRequest = null;
      return;
    }
    const timer = setInterval(() => {
      if (refreshBusy) spinTurns += 1;
    }, 920);
    return () => clearInterval(timer);
  });

  async function fetchPage(version: number) {
    if (busy || version !== generation) return;
    busy = true;
    error = '';
    try {
      const request: LibraryQuery = { ...criteria, start: offset, limit: pageSize };
      const page = await emby.getLibraryItems(request);
      if (version !== generation) return;
      const next = page.items ?? [];
      const seen = new Set(items.map((item) => item.id));
      items = [...items, ...next.filter((item) => !seen.has(item.id) && seen.add(item.id))];
      offset += next.length;
      count = page.total;
      more = next.length > 0 && offset < count;
    } catch (err) {
      if (version === generation) error = errorMessage(err);
    } finally {
      if (version === generation) busy = false;
    }
  }

  function watchEnd(node: HTMLElement) {
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting) && more && !busy && !error)
          void fetchPage(generation);
      },
      { root: scroll, rootMargin: '240px' },
    );
    observer.observe(node);
    return { destroy: () => observer.disconnect() };
  }
</script>

<div class="page-shell library">
  <header class="page-topbar bordered window-drag">
    <button class="toolbar-circle-btn" title="返回媒体库首页" aria-label="返回媒体库首页" onclick={() => router.closeLibrary()}><Icon name="chevron-left" size={15} strokeWidth={2.2}/></button>
    <h1>{library?.name ?? '媒体库'}</h1><span class="count">{count}</span><span class="page-topbar-spacer"></span>
    <button class="toolbar-circle-btn" aria-label="刷新媒体库" onclick={refreshPage}><span class="refresh-glyph" style:transform={`rotate(${spinTurns * 360}deg)`}><Icon name="refresh" size={16}/></span></button>
    <button class="toolbar-circle-btn" aria-label="筛选与排序" aria-expanded={showFilters} onclick={() => showFilters = !showFilters}><Icon name="filter" size={15}/></button>
    <div class="search-pill no-drag" role="search"><Icon name="search" size={14}/><input aria-label="搜索媒体库" placeholder="搜索媒体库" bind:value={query}/>
      {#if query}<button aria-label="清除搜索" onclick={() => query = ''}><Icon name="x" size={12}/></button>{/if}
    </div><WindowControls/>
  </header>
  {#if showFilters}
    <div class="filters">
      <SegmentedControl options={modes} value={filter} onchange={v => filter = v} ariaLabel="观看状态" size="s"/>
      <SelectMenu options={[{ value:'', label:'全部类型' }, ...genres.map(g => ({ value:g,label:g }))]} value={genre} onchange={v => genre = v} width="104px" size="s" ariaLabel="类型"/>
      <SelectMenu options={[{ value:'', label:'全部年份' }, ...years.map(y => ({ value:String(y),label:String(y) }))]} value={year} onchange={v => year = v} width="94px" size="s" ariaLabel="年份"/>
      <SelectMenu options={sorts} value={sort} onchange={v => sort = v} width="105px" size="s" ariaLabel="排序"/>
      <button class="order" aria-label="切换排序方向" onclick={() => asc = !asc}><Icon name="sort" size={13}/>{asc ? '升序' : '降序'}</button>
      {#if facetError}<button title={facetError} onclick={() => reload++}>重试筛选项</button>{/if}
    </div>
  {/if}
  <div class="grid-scroll donby-scroll" bind:this={scroll} aria-busy={busy}>
    <div class="grid">
      {#each items as item (item.id)}<div class="poster"><PosterCard {item} fluid onOpen={i => router.openDetail(i)}/></div>{/each}
    </div>
    {#if error}<div class="state" role="alert">{error}<button onclick={() => fetchPage(generation)}>重试</button></div>
    {:else if busy}<p class="state" role="status">正在载入…</p>
    {:else if more}<button class="load-more" use:watchEnd onclick={() => fetchPage(generation)}>载入更多</button>
    {:else if !items.length}<div class="state"><Icon name="filter" size={28} strokeWidth={1.85}/><strong>没有符合条件的媒体</strong>
      {#if filter !== 'all' || genre || year || query}<button onclick={() => { filter = 'all'; genre = ''; year = ''; query = ''; }}>清除筛选</button>{/if}
    </div>{/if}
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
  .library header {
    padding-right: 18px;
    height: 52px;
    gap: 9px;
  }
  h1 {
    min-width: 0;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    font-size: 16px;
    letter-spacing: -0.018em;
  }
  .count,
  .state {
    color: var(--ink-2);
    font-size: 12px;
    font-variant-numeric: tabular-nums;
  }
  .search-pill,
  .order {
    display: flex;
    align-items: center;
    gap: 7px;
    background: var(--glass-bg);
    border: 1px solid var(--glass-border);
    box-shadow: var(--glass-shadow);
    border-radius: 999px;
    color: var(--ink-2);
    backdrop-filter: blur(24px) saturate(180%);
  }
  .search-pill {
    height: 32px;
    padding: 0 10px;
    width: clamp(84px, 16vw, 200px);
    min-width: 0;
    transition: border-color var(--dur-fast) var(--ease-out), box-shadow var(--dur-fast) var(--ease-out);
  }
  .search-pill:focus-within {
    outline: none;
    border-color: var(--focus-border);
    box-shadow: 0 0 0 2px var(--focus-ring), var(--glass-shadow);
  }
  .search-pill input,
  .search-pill input:focus-visible {
    outline: none !important;
    box-shadow: none !important;
    border: 0;
    background: transparent;
    color: var(--ink-1);
    width: 0;
    flex: 1;
    font: inherit;
    font-size: 12.5px;
    font-weight: 550;
  }
  .search-pill button {
    display: grid;
    place-items: center;
  }
  .filters {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
    padding: 12px 24px 4px;
  }
  .filters :global(.donby-sel-trigger) {
    border-radius: 999px;
  }
  .order {
    padding: 0 10px;
    height: 30px;
    font-size: 12px;
    font-weight: 600;
  }
  .grid-scroll {
    flex: 1;
    min-height: 0;
    overflow: auto;
    padding: 18px 24px 30px;
  }
  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, calc(146px * var(--poster-scale, 1))), 1fr));
    gap: 22px 16px;
  }
  .poster {
    min-width: 0;
    animation: appear 0.28s cubic-bezier(0.22, 1, 0.36, 1) both;
  }
  @keyframes appear {
    from {
      opacity: 0;
      transform: translateY(5px);
    }
    to {
      opacity: 1;
      transform: none;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .poster {
      animation: none;
    }
  }
  .state {
    display: grid;
    place-items: center;
    gap: 12px;
    padding: 44px 16px;
    text-align: center;
  }
  .state button,
  .load-more {
    background: var(--surface-hover);
    border-radius: 999px;
    padding: 7px 15px;
    font-size: 12px;
    font-weight: 600;
  }
  .load-more {
    display: block;
    margin: 16px auto 0;
  }
</style>
