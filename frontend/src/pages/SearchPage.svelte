<script lang="ts">
  import { emby, errorMessage, type MediaItem, type SearchGroup } from '../lib/api';
  import { mediaCache } from '../lib/stores/mediaCache';
  import { preferencesStore } from '../lib/stores/preferences.svelte';
  import { router } from '../lib/stores/router.svelte';
  import { searchStore, type SearchKind } from '../lib/stores/search.svelte';
  import { sessionStore } from '../lib/stores/session.svelte';
  import { uiStore } from '../lib/stores/ui.svelte';
  import { mediaKey, withMediaSource } from '../lib/utils/format';
  import CastCard from '../components/media/CastCard.svelte';
  import PosterCard from '../components/media/PosterCard.svelte';
  import WindowControls from '../components/shell/WindowControls.svelte';
  import Badge from '../components/ui/Badge.svelte';
  import Button from '../components/ui/Button.svelte';
  import ErrorBanner from '../components/ui/ErrorBanner.svelte';
  import Icon from '../components/ui/Icon.svelte';
  import IconButton from '../components/ui/IconButton.svelte';
  import StateView from '../components/ui/StateView.svelte';

  type ExtendedSearchKind = 'all' | 'movie' | 'series' | 'episode' | 'video' | 'person';

  const secondaryKinds: { value: ExtendedSearchKind; label: string }[] = [
    { value: 'movie', label: '电影' },
    { value: 'series', label: '剧' },
    { value: 'episode', label: '集' },
    { value: 'video', label: '视频' },
    { value: 'person', label: '演职员' },
  ];

  let typeFilter = $state<ExtendedSearchKind>(searchStore.filter);
  let term = $derived(searchStore.query.trim());
  let debouncedTerm = $state(searchStore.query.trim());
  let mediaGroups = $state<SearchGroup[]>([]);
  let peopleGroups = $state<SearchGroup[]>([]);
  let searching = $state(false);
  let opening = $state(false);
  let error = $state('');
  let retry = $state(0);
  let lastRetry = 0;
  let inputRef = $state<HTMLInputElement>();

  let visibleServers = $derived(
    sessionStore.servers.filter(
      (s) => preferencesStore.showPrivateServers || !s.private || s.id === sessionStore.activeServer?.id,
    ),
  );

  let effectiveScope = $derived(
    searchStore.scope &&
      searchStore.scope !== 'all' &&
      visibleServers.some((s) => s.id === searchStore.scope)
      ? searchStore.scope
      : 'all',
  );

  let person = $derived(
    searchStore.selectedPerson?.query === term &&
      searchStore.selectedPerson.item.serverId === sessionStore.activeServer?.id
      ? searchStore.selectedPerson.item : null,
  );
  let works = $state<MediaItem[]>([]);
  let worksBusy = $state(false);
  let worksError = $state('');
  let worksRetry = $state(0);

  $effect(() => {
    const selected = person;
    void worksRetry;
    let current = true;
    works = [];
    worksError = '';
    worksBusy = Boolean(selected?.id || selected?.name);
    if (selected && (selected.id || selected.name)) {
      const request = selected.id
        ? emby.getPersonItems(selected.id, 100)
        : emby.getPersonItemsByName(selected.name, 100);
      request
        .then((items) => {
          if (current) works = items ?? [];
        })
        .catch((err) => {
          if (current) worksError = errorMessage(err);
        })
        .finally(() => {
          if (current) worksBusy = false;
        });
    }
    return () => {
      current = false;
    };
  });

  $effect(() => {
    const q = term;
    if (!q) {
      debouncedTerm = '';
      return;
    }
    const timer = setTimeout(() => {
      debouncedTerm = q;
    }, 180);
    return () => clearTimeout(timer);
  });

  $effect(() => {
    const q = debouncedTerm;
    const scopeId = effectiveScope;
    const rev = sessionStore.dataRevision;
    const force = retry !== lastRetry;
    lastRetry = retry;
    const includePrivate = preferencesStore.showPrivateServers;
    let current = true;

    error = '';
    if (!q || !visibleServers.length) {
      mediaGroups = [];
      peopleGroups = [];
      searching = false;
      return;
    }

    const cacheKey = JSON.stringify([q, scopeId, includePrivate, sessionStore.activeServer?.id, visibleServers.map(s => s.id)]);
    const cached = mediaCache.search.peek(cacheKey);
    if (cached?.fresh && cached.value.revision === rev && !force) {
      mediaGroups = cached.value.mediaGroups;
      peopleGroups = cached.value.peopleGroups;
      searching = false;
      return;
    }

    if (cached) {
      mediaGroups = cached.value.mediaGroups;
      peopleGroups = cached.value.peopleGroups;
      searching = false;
    } else {
      mediaGroups = [];
      peopleGroups = [];
      searching = true;
    }

    void (async () => {
      try {
        const [mediaRes, peopleRes] = await Promise.allSettled([
          emby.searchMedia(q, scopeId, 100),
          emby.searchPeople(q, scopeId, 100),
        ]);
        if (!current) return;

        const nextMedia = mediaRes.status === 'fulfilled' ? mediaRes.value ?? [] : [];
        const nextPeople = peopleRes.status === 'fulfilled' ? peopleRes.value ?? [] : [];

        mediaGroups = nextMedia;
        peopleGroups = nextPeople;
        if (mediaRes.status === 'rejected') error = errorMessage(mediaRes.reason);
        else if (peopleRes.status === 'rejected') error = errorMessage(peopleRes.reason);
        else if (!nextMedia.some(g => g.error) && !nextPeople.some(g => g.error)) {
          mediaCache.search.set(cacheKey, {
            mediaGroups: nextMedia,
            peopleGroups: nextPeople,
            revision: rev,
          });
        }
      } finally {
        if (current) searching = false;
      }
    })();

    return () => {
      current = false;
    };
  });

  function matchesType(item: MediaItem, filter: ExtendedSearchKind): boolean {
    const t = item.type.toLowerCase();
    if (filter === 'all') return t !== 'person';
    if (filter === 'video') return t === 'video' || t === 'musicvideo';
    return t === filter;
  }

  let visibleGroups = $derived.by(() => {
    const byServer = new Map<
      string,
      {
        serverId: string;
        serverName: string;
        mediaGroup?: SearchGroup;
        peopleGroup?: SearchGroup;
      }
    >();

    for (const g of mediaGroups) {
      byServer.set(g.serverId, {
        serverId: g.serverId,
        serverName: g.serverName,
        mediaGroup: g,
      });
    }
    for (const g of peopleGroups) {
      const existing = byServer.get(g.serverId);
      if (existing) {
        existing.peopleGroup = g;
      } else {
        byServer.set(g.serverId, {
          serverId: g.serverId,
          serverName: g.serverName,
          peopleGroup: g,
        });
      }
    }

    const out: {
      serverId: string;
      serverName: string;
      media: MediaItem[];
      people: MediaItem[];
      error: string;
    }[] = [];

    for (const entry of byServer.values()) {
      const rawMedia = entry.mediaGroup?.items ?? [];
      const rawPeople = [
        ...(entry.peopleGroup?.items ?? []),
        ...rawMedia.filter((i) => i.type.toLowerCase() === 'person'),
      ];

      const seenPeople = new Set<string>();
      const dedupedPeople: MediaItem[] = [];
      for (const p of rawPeople) {
        const k = p.id || p.name;
        if (seenPeople.has(k)) continue;
        seenPeople.add(k);
        dedupedPeople.push(p);
      }

      const media =
        typeFilter === 'person'
          ? []
          : rawMedia.filter((item) => matchesType(item, typeFilter));
      const people = typeFilter === 'all' || typeFilter === 'person' ? dedupedPeople : [];

      const groupErr =
        typeFilter === 'person'
          ? entry.peopleGroup?.error ?? ''
          : entry.mediaGroup?.error || (typeFilter === 'all' ? entry.peopleGroup?.error ?? '' : '');

      if (media.length || people.length || groupErr) {
        out.push({
          serverId: entry.serverId,
          serverName: entry.serverName,
          media,
          people,
          error: groupErr,
        });
      }
    }

    return out;
  });

  function setTypeFilter(next: ExtendedSearchKind) {
    typeFilter = next;
    if (next === 'all' || next === 'movie' || next === 'series' || next === 'person') {
      searchStore.filter = next as SearchKind;
    }
    searchStore.clearPerson();
  }

  function setScope(next: string) {
    searchStore.scope = next;
    searchStore.clearPerson();
  }

  function handleBack() {
    if (person) {
      searchStore.clearPerson();
    } else {
      router.back();
    }
  }

  function submit(event: SubmitEvent) {
    event.preventDefault();
    if (term) {
      searchStore.addHistory(term);
      debouncedTerm = term;
    }
    inputRef?.blur();
  }

  async function openItem(item: MediaItem, serverId: string) {
    if (opening) return;
    opening = true;
    try {
      searchStore.addHistory(term);
      if (serverId && sessionStore.session?.serverId !== serverId) {
        await sessionStore.openServer(serverId);
        router.selectTab('search');
      }
      if (item.type.toLowerCase() === 'person') {
        searchStore.setPerson(withMediaSource(item, { serverId }), term);
      } else {
        router.openDetail(withMediaSource(item, { serverId }));
      }
    } catch (err) {
      uiStore.showToast(errorMessage(err), 'error');
    } finally {
      opening = false;
    }
  }
</script>

<div class="page-shell">
  <header class="search-header window-drag">
    <div class="search-header-left no-drag">
      <button
        type="button"
        class="back-circle-btn"
        aria-label={person ? '返回搜索结果' : '返回'}
        title={person ? '返回搜索结果' : '返回'}
        onclick={handleBack}
      >
        <Icon name="arrow-left" size={16} strokeWidth={2.1} />
      </button>
    </div>

    <div class="search-header-center no-drag">
      <form class="search-pill-form" role="search" onsubmit={submit}>
        <span class="search-leading-icon" aria-hidden="true">
          <Icon name="search" size={15} strokeWidth={2.1} />
        </span>
        <input
          bind:this={inputRef}
          bind:value={searchStore.query}
          type="search"
          aria-label="搜索电影、剧集或演职员"
          placeholder="搜索"
          autocomplete="off"
          spellcheck={false}
        />
        {#if searchStore.query}
          <button
            type="button"
            class="search-clear-btn"
            aria-label="清除搜索"
            onclick={() => {
              searchStore.query = '';
              searchStore.clearPerson();
              inputRef?.focus();
            }}
          >
            <Icon name="x" size={13} />
          </button>
        {/if}
      </form>
    </div>

    <div class="search-header-right no-drag">
      <WindowControls variant="toolbar" />
    </div>
  </header>

  <div class="search-filters">
    <div class="filter-row app-scroll-x" role="tablist" aria-label="结果类型">
      <button
        type="button"
        role="tab"
        aria-selected={typeFilter === 'all'}
        class="filter-pill"
        class:active={typeFilter === 'all'}
        onclick={() => setTypeFilter('all')}
      >
        聚合搜索
      </button>

      <span class="filter-divider" aria-hidden="true"></span>

      {#each secondaryKinds as kind (kind.value)}
        <button
          type="button"
          role="tab"
          aria-selected={typeFilter === kind.value}
          class="filter-pill"
          class:active={typeFilter === kind.value}
          onclick={() => setTypeFilter(kind.value)}
        >
          {kind.label}
        </button>
      {/each}
    </div>

    <div class="scope-row app-scroll-x" role="group" aria-label="服务器范围">
      <button
        type="button"
        aria-pressed={effectiveScope === 'all'}
        class="scope-pill"
        class:active={effectiveScope === 'all'}
        onclick={() => setScope('all')}
      >
        全部
      </button>

      {#each visibleServers as srv (srv.id)}
        <button
          type="button"
          aria-pressed={effectiveScope === srv.id}
          class="scope-pill"
          class:active={effectiveScope === srv.id}
          onclick={() => setScope(srv.id)}
        >
          {srv.name}
        </button>
      {/each}
    </div>
  </div>

  <div class="search-scroll app-scroll">
    {#if person}
      <section class="group first">
        <div class="section-head">
          <IconButton label="返回搜索结果" size={30} onclick={() => searchStore.clearPerson()}>
            <Icon name="chevron-left" size={14} strokeWidth={2.2} />
          </IconButton>
          <h2>{person.name}的作品</h2>
          <Badge>{works.length} 项</Badge>
        </div>

        {#if worksBusy}
          <StateView kind="loading" title="正在载入作品…" compact />
        {:else if worksError}
          <StateView
            kind="error"
            title="无法读取作品"
            description={worksError}
            actionLabel="重试"
            compact
            onAction={() => worksRetry++}
          />
        {:else if works.length}
          <div class="posters">
            {#each works as item (mediaKey(item))}
              <PosterCard
                {item}
                fluid
                onOpen={() => void openItem(item, person?.serverId ?? item.serverId)}
              />
            {/each}
          </div>
        {:else}
          <StateView kind="empty" icon="film" title="此服务器暂无相关作品" compact />
        {/if}
      </section>
    {:else if !term}
      {#if searchStore.history.length}
        <section class="history">
          <div class="section-head">
            <h2>最近搜索</h2>
            <div class="head-right">
              <Button variant="ghost" size="sm" pill onclick={() => searchStore.clearHistory()}>
                清除全部
              </Button>
            </div>
          </div>
          <div class="chips">
            {#each searchStore.history as q (q)}
              <span class="chip">
                <button
                  type="button"
                  class="chip-query"
                  onclick={() => {
                    searchStore.query = q;
                    searchStore.addHistory(q);
                  }}
                >
                  <Icon name="history" size={13} />
                  <span>{q}</span>
                </button>
                <button
                  type="button"
                  class="chip-remove"
                  aria-label={'移除搜索记录 ' + q}
                  onclick={() => searchStore.removeHistory(q)}
                >
                  <Icon name="x" size={11} />
                </button>
              </span>
            {/each}
          </div>
        </section>
      {:else}
        <StateView
          kind="empty"
          icon="search"
          title="搜索你的媒体库"
          description="输入片名、剧集名称或演职员姓名"
        />
      {/if}
    {:else if searching}
      <StateView kind="loading" title={`正在搜索「${term}」…`} />
    {:else if error && !visibleGroups.length}
      <StateView
        kind="error"
        title="搜索出错"
        description={error}
        actionLabel="重新搜索"
        onAction={() => retry++}
      />
    {:else if !visibleGroups.length}
      <StateView kind="empty" icon="search" title={`没有找到与「${term}」匹配的结果`} />
    {:else}
      {#if error}
        <ErrorBanner message={error} onRetry={() => retry++} />
      {/if}
      {#each visibleGroups as group (group.serverId)}
        <section class="group">
          <div class="section-head">
            <h2>{group.serverName}</h2>
            <Badge>{group.media.length + group.people.length} 项</Badge>
          </div>
          {#if group.error}
            <div class="group-err">
              <ErrorBanner message={group.error} onRetry={() => retry++} />
            </div>
          {/if}
          {#if group.media.length}
            <div class="posters">
              {#each group.media as item, idx (mediaKey(item))}
                <PosterCard
                  {item}
                  fluid
                  eager={idx < 8}
                  onOpen={() => void openItem(item, group.serverId)}
                />
              {/each}
            </div>
          {/if}
          {#if group.people.length}
            <h3>演职人员</h3>
            <div class="people">
              {#each group.people as p, idx ((p.id || p.name) + ':' + idx)}
                <CastCard person={p} onclick={() => void openItem(p, group.serverId)} />
              {/each}
            </div>
          {/if}
        </section>
      {/each}
    {/if}
  </div>
</div>

<style>
  .search-header {
    display: grid;
    grid-template-columns: 1fr minmax(0, 440px) 1fr;
    align-items: center;
    gap: 12px;
    height: 58px;
    padding: 0 16px 0 var(--page-pad-x);
    flex-shrink: 0;
  }

  .search-header-left {
    display: flex;
    align-items: center;
    justify-self: start;
  }

  .search-header-center {
    width: 100%;
    min-width: 0;
  }

  .search-header-right {
    display: flex;
    align-items: center;
    justify-self: end;
  }

  .back-circle-btn {
    display: inline-grid;
    place-items: center;
    width: 36px;
    height: 36px;
    border-radius: var(--r-pill);
    background: var(--glass-sheen), var(--glass-bg);
    border: 1px solid var(--glass-border);
    box-shadow: var(--glass-shadow);
    backdrop-filter: blur(22px) saturate(185%);
    -webkit-backdrop-filter: blur(22px) saturate(185%);
    color: var(--ink-1);
    transition:
      background-color var(--dur-fast) var(--ease-out),
      transform var(--dur-fast) var(--ease-spring);
  }

  .back-circle-btn:hover {
    background: var(--glass-sheen), var(--glass-bg-hover);
  }

  .back-circle-btn:active {
    transform: scale(0.94);
  }

  .back-circle-btn:focus-visible {
    outline: 1.5px solid var(--focus-border);
    outline-offset: 2px;
  }

  .search-pill-form {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    height: 38px;
    padding: 0 14px;
    border-radius: var(--r-pill);
    background: var(--glass-sheen), var(--glass-bg);
    border: 1px solid var(--glass-border);
    box-shadow: var(--glass-shadow);
    backdrop-filter: blur(22px) saturate(185%);
    -webkit-backdrop-filter: blur(22px) saturate(185%);
    color: var(--ink-2);
    transition:
      border-color var(--dur-fast) var(--ease-out),
      box-shadow var(--dur-fast) var(--ease-out),
      background-color var(--dur-fast) var(--ease-out);
  }

  .search-pill-form:focus-within {
    background: var(--glass-sheen), var(--glass-bg-hover);
    border-color: var(--focus-border);
    box-shadow: var(--glass-shadow), 0 0 0 2.5px var(--focus-ring);
    color: var(--ink-1);
  }

  .search-leading-icon {
    display: inline-grid;
    place-items: center;
    flex-shrink: 0;
    color: var(--ink-3);
  }

  .search-pill-form:focus-within .search-leading-icon {
    color: var(--ink-2);
  }

  .search-pill-form input,
  .search-pill-form input:focus,
  .search-pill-form input:focus-visible {
    flex: 1;
    min-width: 0;
    border: 0;
    outline: none !important;
    box-shadow: none !important;
    background: transparent;
    padding: 0;
    font-size: 13.5px;
    font-weight: 500;
    color: var(--ink-1);
  }

  .search-pill-form input::placeholder {
    color: var(--ink-3);
  }

  .search-pill-form input::-webkit-search-cancel-button {
    -webkit-appearance: none;
  }

  .search-clear-btn {
    display: inline-grid;
    place-items: center;
    width: 22px;
    height: 22px;
    border-radius: 50%;
    color: var(--ink-3);
    flex-shrink: 0;
    transition: background-color var(--dur-fast) var(--ease-out), color var(--dur-fast) var(--ease-out);
  }

  .search-clear-btn:hover {
    background: var(--surface-hover);
    color: var(--ink-1);
  }

  .search-filters {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 4px var(--page-pad-x) 10px;
    flex-shrink: 0;
  }

  .filter-row,
  .scope-row {
    display: flex;
    align-items: center;
    gap: 8px;
    padding-bottom: 2px;
  }

  .filter-divider {
    width: 1px;
    height: 16px;
    margin: 0 2px;
    background: var(--border-strong);
    flex-shrink: 0;
  }

  .filter-pill,
  .scope-pill {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    height: 32px;
    padding: 0 14px;
    border-radius: var(--r-pill);
    background: var(--glass-sheen), var(--glass-bg);
    border: 1px solid var(--glass-border);
    box-shadow: var(--glass-shadow);
    backdrop-filter: blur(22px) saturate(185%);
    -webkit-backdrop-filter: blur(22px) saturate(185%);
    color: var(--ink-2);
    font-size: 13px;
    font-weight: 600;
    white-space: nowrap;
    flex-shrink: 0;
    transition:
      background-color var(--dur-fast) var(--ease-out),
      border-color var(--dur-fast) var(--ease-out),
      color var(--dur-fast) var(--ease-out),
      box-shadow var(--dur-fast) var(--ease-out),
      transform var(--dur-fast) var(--ease-spring);
  }

  .filter-pill:hover:not(.active),
  .scope-pill:hover:not(.active) {
    background: var(--glass-sheen), var(--glass-bg-hover);
    color: var(--ink-1);
  }

  .filter-pill.active,
  .scope-pill.active {
    background: var(--glass-pill-active-bg);
    border-color: var(--glass-border);
    color: var(--glass-pill-active-fg);
    font-weight: 650;
    box-shadow: var(--glass-pill-active-shadow);
  }

  .filter-pill:active,
  .scope-pill:active {
    transform: scale(0.96);
  }

  .search-scroll {
    flex: 1;
    min-height: 0;
    padding: 8px var(--page-pad-x) 44px;
  }

  .history,
  .group {
    margin-top: 18px;
  }

  .group.first {
    margin-top: 8px;
  }

  .section-head {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-bottom: 14px;
  }

  .section-head h2 {
    font-size: 17px;
    font-weight: 700;
    letter-spacing: -0.02em;
  }

  .head-right {
    margin-left: auto;
  }

  .group-err {
    margin-bottom: 14px;
  }

  .chips {
    display: flex;
    gap: 8px;
    flex-wrap: wrap;
  }

  .chip {
    display: inline-flex;
    align-items: center;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--r-pill);
    padding: 2px 6px 2px 10px;
    gap: 4px;
    max-width: 100%;
    box-shadow: var(--shadow-xs);
  }

  .chip-query {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 4px 2px;
    font-size: 12.5px;
    font-weight: 550;
    color: var(--ink-1);
    min-width: 0;
    overflow-wrap: anywhere;
  }

  .chip-remove {
    display: inline-grid;
    place-items: center;
    width: 20px;
    height: 20px;
    border-radius: 50%;
    color: var(--ink-3);
    transition: background-color var(--dur-fast) var(--ease-out), color var(--dur-fast) var(--ease-out);
  }

  .chip-remove:hover {
    background: var(--surface-hover);
    color: var(--ink-1);
  }

  .posters {
    display: grid;
    grid-template-columns: repeat(
      auto-fill,
      minmax(min(100%, calc(148px * var(--poster-scale, 1))), 1fr)
    );
    gap: 20px 16px;
  }

  .group h3 {
    margin: 22px 0 12px;
    font-size: 14px;
    font-weight: 650;
    color: var(--ink-2);
  }

  .people {
    display: flex;
    gap: 16px;
    flex-wrap: wrap;
  }

  @media (max-width: 639px) {
    .search-header {
      grid-template-columns: auto 1fr;
      padding: 0 14px;
      gap: 10px;
    }

    .search-header-right {
      display: none;
    }

    .filter-pill,
    .scope-pill {
      height: 30px;
      padding: 0 12px;
      font-size: 12.5px;
    }
  }
</style>
