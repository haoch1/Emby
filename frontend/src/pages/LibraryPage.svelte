<script lang="ts">
  import { untrack } from 'svelte';
  import { emby, errorMessage, type LibraryQuery, type MediaItem } from '../lib/api';
  import { mediaCache } from '../lib/stores/mediaCache';
  import { router } from '../lib/stores/router.svelte';
  import { sessionStore } from '../lib/stores/session.svelte';
  import { mediaKey } from '../lib/utils/format';
  import { createRefreshSpin } from '../lib/utils/spin.svelte';
  import PosterCard from '../components/media/PosterCard.svelte';
  import PageHeader from '../components/shell/PageHeader.svelte';
  import Button from '../components/ui/Button.svelte';
  import Icon from '../components/ui/Icon.svelte';
  import IconButton from '../components/ui/IconButton.svelte';
  import Input from '../components/ui/Input.svelte';
  import SegmentedControl from '../components/ui/SegmentedControl.svelte';
  import SelectMenu from '../components/ui/SelectMenu.svelte';
  import StateView from '../components/ui/StateView.svelte';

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
  let reload = $state(0);

  let refreshBusy = $derived(busy || facetsBusy);
  const spin = createRefreshSpin(() => refreshBusy);
  let hasActiveFilters = $derived(filter !== 'all' || Boolean(genre) || Boolean(year) || Boolean(query));

  let generation = 0;
  let lastFacetsReload = 0;
  let lastPageReload = 0;
  let retryPage: (() => void) | undefined;
  let scroll: HTMLElement;
  const pageSize = 60;

  function refreshPage() {
    spin.trigger();
    reload++;
  }

  function resetFilters() {
    filter = 'all';
    genre = '';
    year = '';
    query = '';
  }

  $effect(() => {
    const value = query.trim();
    if (!value) {
      term = '';
      return;
    }
    const timer = setTimeout(() => (term = value), 160);
    return () => clearTimeout(timer);
  });

  $effect(() => {
    const id = library?.id;
    const sid = library?.serverId || sessionStore.session?.serverId || '';
    const force = reload !== lastFacetsReload;
    lastFacetsReload = reload;
    let current = true;
    facetError = '';
    if (id) {
      const fKey = `${sid}:${id}`;
      const cached = mediaCache.libraryFilters.peek(fKey);
      if (cached) {
        genres = cached.value.genres ?? [];
        years = cached.value.years ?? [];
        facetsBusy = false;
        if (cached.fresh && !force) {
          return;
        }
      } else {
        genres = [];
        years = [];
        facetsBusy = true;
      }
      mediaCache.libraryFilters
        .load(fKey, () => emby.getLibraryFilters(id), force)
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
    } else {
      genres = [];
      years = [];
      facetsBusy = false;
    }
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
    const sid = library?.serverId || sessionStore.session?.serverId || '';
    const cacheKey = `${sid}:${JSON.stringify(options)}`;
    void sessionStore.dataRevision;
    const force = reload !== lastPageReload;
    lastPageReload = reload;
    const version = ++generation;
    error = '';
    busy = false;
    const cached = options.libraryId ? mediaCache.libraryPage.peek(cacheKey) : null;
    if (cached) {
      items = cached.value.items;
      count = cached.value.total;
      offset = cached.value.items.length;
      more = cached.value.items.length < cached.value.total;
      if (cached.fresh && !force) {
        scroll?.scrollTo({ top: 0 });
        return;
      }
    } else {
      items = [];
      count = 0;
      offset = 0;
      more = false;
    }
    scroll?.scrollTo({ top: 0 });
    if (options.libraryId) untrack(() => void fetchPage(version, cacheKey, true));
    return () => {
      generation++;
    };
  });

  async function fetchPage(version: number, cacheKey = '', reset = false) {
    if ((busy && !reset) || version !== generation) return;
    busy = true;
    error = '';
    const startOffset = reset ? 0 : offset;
    try {
      const request: LibraryQuery = { ...criteria, start: startOffset, limit: pageSize };
      const page = await emby.getLibraryItems(request);
      if (version !== generation) return;
      const next = page.items ?? [];
      if (reset) {
        items = next;
        offset = next.length;
        if (cacheKey) mediaCache.libraryPage.set(cacheKey, { items: next, total: page.total });
      } else {
        const seen = new Set(items.map((item) => item.id));
        items = [...items, ...next.filter((item) => !seen.has(item.id) && seen.add(item.id))];
        offset = startOffset + next.length;
      }
      count = page.total;
      more = next.length > 0 && offset < count;
    } catch (err) {
      if (version === generation) {
        error = errorMessage(err);
        retryPage = () => void fetchPage(version, cacheKey, reset);
      }
    } finally {
      if (version === generation) busy = false;
    }
  }

  function watchEnd(node: HTMLElement) {
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting) && more && !busy && !error) {
          void fetchPage(generation);
        }
      },
      { root: scroll ?? null, rootMargin: '240px' },
    );
    observer.observe(node);
    return { destroy: () => observer.disconnect() };
  }
</script>

<div class="page-shell">
  <PageHeader
    title={library?.name ?? '媒体库'}
    count={count > 0 ? count : undefined}
    bordered
    backLabel="返回媒体库首页"
    onBack={() => router.closeLibrary()}
  >
    {#snippet actions()}
      <IconButton label="刷新媒体库" onclick={refreshPage}>
        <span class="refresh-glyph" style:transform={`rotate(${spin.turns * 360}deg)`}>
          <Icon name="refresh" size={16} />
        </span>
      </IconButton>

      <IconButton
        label="筛选与排序"
        active={showFilters}
        expanded={showFilters}
        onclick={() => (showFilters = !showFilters)}
      >
        <Icon name="filter" size={15} />
      </IconButton>

      <div class="lib-search-wrap" role="search">
        <Input
          size="sm"
          pill
          leadingIcon="search"
          clearable
          ariaLabel="搜索媒体库"
          placeholder="搜索媒体库"
          bind:value={query}
        />
      </div>
    {/snippet}
  </PageHeader>

  {#if showFilters}
    <div class="filters">
      <SegmentedControl
        options={modes}
        value={filter}
        onchange={(v) => (filter = v)}
        ariaLabel="观看状态"
        size="s"
      />
      <SelectMenu
        options={[{ value: '', label: '全部类型' }, ...genres.map((g) => ({ value: g, label: g }))]}
        value={genre}
        onchange={(v) => (genre = v)}
        width="108px"
        size="s"
        pill
        ariaLabel="类型"
      />
      <SelectMenu
        options={[
          { value: '', label: '全部年份' },
          ...years.map((y) => ({ value: String(y), label: String(y) })),
        ]}
        value={year}
        onchange={(v) => (year = v)}
        width="98px"
        size="s"
        pill
        ariaLabel="年份"
      />
      <SelectMenu
        options={sorts}
        value={sort}
        onchange={(v) => (sort = v)}
        width="108px"
        size="s"
        pill
        ariaLabel="排序"
      />
      <Button
        variant="secondary"
        size="sm"
        pill
        ariaLabel="切换排序方向"
        onclick={() => (asc = !asc)}
      >
        <Icon name="sort" size={13} />
        <span>{asc ? '升序' : '降序'}</span>
      </Button>
      {#if hasActiveFilters}
        <Button variant="ghost" size="sm" pill onclick={resetFilters}>清除筛选</Button>
      {/if}
      {#if facetError}
        <Button variant="ghost" size="sm" pill title={facetError} onclick={() => reload++}>
          重试筛选项
        </Button>
      {/if}
    </div>
  {/if}

  <div class="grid-scroll app-scroll" bind:this={scroll} aria-busy={busy}>
    {#if busy && !items.length}
      <div class="grid">
        {#each Array(12) as _, idx (idx)}
          <div class="skeleton skel-poster"></div>
        {/each}
      </div>
    {:else}
      <div class="grid">
        {#each items as item, idx (mediaKey(item))}
          <div class="poster-cell">
            <PosterCard {item} fluid eager={idx < 8} onOpen={(i) => router.openDetail(i)} />
          </div>
        {/each}
      </div>
    {/if}

    {#if error}
      <StateView
        kind="error"
        title="加载失败"
        description={error}
        actionLabel="重试"
        compact
        onAction={() => retryPage?.()}
      />
    {:else if busy && items.length}
      <p class="loading-more" role="status">正在载入更多…</p>
    {:else if more}
      <div class="more-wrap" use:watchEnd>
        <Button variant="secondary" size="sm" pill onclick={() => void fetchPage(generation)}>
          载入更多
        </Button>
      </div>
    {:else if !busy && !items.length}
      <StateView
        kind="empty"
        icon="filter"
        title="没有符合条件的媒体"
        actionLabel={hasActiveFilters ? '清除筛选' : ''}
        onAction={hasActiveFilters ? resetFilters : undefined}
      />
    {/if}
  </div>
</div>

<style>
  .refresh-glyph {
    display: inline-grid;
    place-items: center;
    transform-origin: center;
    transition: transform 960ms cubic-bezier(0.32, 0.08, 0.24, 1);
  }

  .lib-search-wrap {
    width: clamp(110px, 18vw, 210px);
    min-width: 0;
  }

  .filters {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
    padding: 12px var(--page-pad-x) 4px;
    flex-shrink: 0;
  }

  .grid-scroll {
    flex: 1;
    min-height: 0;
    padding: 16px var(--page-pad-x) 36px;
  }

  .grid {
    display: grid;
    grid-template-columns: repeat(
      auto-fill,
      minmax(min(100%, calc(146px * var(--poster-scale, 1))), 1fr)
    );
    gap: 20px 16px;
  }

  .skel-poster {
    aspect-ratio: 2 / 3;
    border-radius: var(--r-md);
  }

  .poster-cell {
    min-width: 0;
    animation: app-fade-in 240ms var(--ease-spring) both;
  }

  .loading-more {
    text-align: center;
    padding: 20px;
    color: var(--ink-2);
    font-size: 12.5px;
  }

  .more-wrap {
    display: flex;
    justify-content: center;
    margin-top: 20px;
  }

  @media (max-width: 639px) {
    .lib-search-wrap {
      width: 132px;
    }
  }
</style>
