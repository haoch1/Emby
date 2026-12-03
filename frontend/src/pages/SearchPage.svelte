<script module lang="ts">
  import type { MediaItem } from '../lib/api';
  let selectedPerson = $state<{ item: MediaItem; query: string } | null>(null);
  let scope = $state('');
  let filter = $state('all');
</script>
<script lang="ts">
  import PosterCard from '../components/media/PosterCard.svelte';
  import CastCard from '../components/media/CastCard.svelte';
  import WindowControls from '../components/shell/WindowControls.svelte';
  import Icon from '../components/ui/Icon.svelte';
  import SelectMenu from '../components/ui/SelectMenu.svelte';
  import SegmentedControl from '../components/ui/SegmentedControl.svelte';
  import { emby, errorMessage, type SearchGroup } from '../lib/api';
  import { appStore } from '../lib/stores/app.svelte';
  import { router } from '../lib/stores/router.svelte';

  const kinds = [
    { value: 'all', label: '全部' },
    { value: 'movie', label: '电影' },
    { value: 'series', label: '剧集' },
    { value: 'person', label: '演职员' },
  ];
  let term = $derived(appStore.searchQuery.trim());
  let groups = $state<(SearchGroup & { error?: string })[]>([]);
  let searching = $state(false);
  let opening = $state(false);
  let error = $state('');
  let retry = $state(0);
  let input: HTMLInputElement;
  let scopes = $derived([
    { value: '', label: '当前服务器' },
    { value: 'all', label: '全部服务器' },
    ...appStore.servers.map((s) => ({ value: s.id, label: s.name })),
  ]);
  let effectiveScope = $derived(scopes.some((s) => s.value === scope) ? scope : '');
  let searchingPeople = $derived(filter === 'person');
  let person = $derived(selectedPerson?.query === term ? selectedPerson.item : null);
  let works = $state<MediaItem[]>([]);
  let worksBusy = $state(false);
  let worksError = $state('');
  let worksRetry = $state(0);
  $effect(() => {
    const id = person?.id;
    worksRetry;
    let current = true;
    works = [];
    worksError = '';
    worksBusy = !!id;
    if (id)
      emby
        .getPersonItems(id, 100)
        .then((items) => {
          if (current) works = items ?? [];
        })
        .catch((err) => {
          if (current) worksError = errorMessage(err);
        })
        .finally(() => {
          if (current) worksBusy = false;
        });
    return () => {
      current = false;
    };
  });

  $effect(() => {
    const q = term;
    const serverId = effectiveScope;
    const lookup = searchingPeople ? emby.searchPeople : emby.searchMedia;
    appStore.dataRevision;
    retry;
    let current = true;
    groups = [];
    error = '';
    searching = !!q;
    if (!q) return;
    const timer = setTimeout(async () => {
      try {
        const response = await lookup(q, serverId, 100);
        if (current) groups = response ?? [];
      } catch (err) {
        if (current) error = errorMessage(err);
      } finally {
        if (current) searching = false;
      }
    }, 380);
    return () => {
      current = false;
      clearTimeout(timer);
    };
  });

  let visibleGroups = $derived(
    groups
      .map((group) => {
        const matches = (group.items ?? []).filter(
          (item) => filter === 'all' || item.type.toLowerCase() === filter,
        );
        return {
          group,
          media: matches.filter((i) => i.type.toLowerCase() !== 'person'),
          people: matches.filter((i) => i.type.toLowerCase() === 'person'),
        };
      })
      .filter(({ group, media, people }) => media.length || people.length || group.error),
  );

  function submit(event: SubmitEvent) {
    event.preventDefault();
    if (term) appStore.addSearchHistory(term);
    input.blur();
  }

  async function openItem(item: MediaItem, serverId: string) {
    if (opening) return;
    opening = true;
    try {
      appStore.addSearchHistory(term);
      if (serverId && appStore.session?.serverId !== serverId) {
        await appStore.openServer(serverId);
        router.selectTab('search');
      }
      if (item.type.toLowerCase() === 'person') {
        selectedPerson = { item: { ...item, serverId }, query: term };
      } else router.openDetail({ ...item, serverId });
    } catch (err) {
      appStore.showToast(errorMessage(err), 'error');
    } finally {
      opening = false;
    }
  }
</script>

<div class="page-shell search-page">
  <header class="page-topbar window-drag">
    {#if appStore.sidebarCollapsed}<button class="toolbar-circle-btn" aria-label="展开侧栏" onclick={() => appStore.toggleSidebar()}><Icon name="sidebar" size={16}/></button>{/if}
    <h1 class="page-topbar-title">搜索</h1><span class="page-topbar-spacer"></span><WindowControls/>
  </header>
  <div class="search-scroll donby-scroll">
    <div class="search-tools">
      <form class="capsule" role="search" onsubmit={submit}>
        <Icon name="search" size={17}/><input bind:this={input} bind:value={appStore.searchQuery} aria-label="搜索电影、剧集或演职员" placeholder="搜索电影、剧集或演职员" autocomplete="off" spellcheck="false"/>
        {#if term}<button type="button" aria-label="清除搜索" onclick={() => { appStore.searchQuery = ''; input.focus(); }}><Icon name="x" size={13}/></button>{/if}
      </form>
      <SelectMenu options={scopes} value={effectiveScope} onchange={v => { scope = v; selectedPerson = null; }} ariaLabel="搜索范围" width="132px"/>
    </div>
    <SegmentedControl options={kinds} value={filter} onchange={v => { filter = v; selectedPerson = null; }} ariaLabel="结果类型"/>
    {#if person}
      <section class="group">
        <div class="section-head"><button class="toolbar-circle-btn back" aria-label="返回搜索结果" onclick={() => selectedPerson = null}><Icon name="chevron-left" size={14} strokeWidth={2.2}/></button>
          <h2>{person.name}的作品</h2><span>{works.length} 项</span></div>
        {#if worksBusy}<p class="empty" role="status">正在载入作品…</p>
        {:else if worksError}<div class="empty" role="alert">{worksError}<button onclick={() => worksRetry++}>重试</button></div>
        {:else if works.length}<div class="posters">{#each works as item (item.id)}<PosterCard {item} fluid onOpen={() => openItem(item, person?.serverId ?? item.serverId)}/>{/each}</div>
        {:else}<p class="empty">此服务器暂无相关作品</p>{/if}
      </section>
    {:else if !term}
      {#if appStore.searchHistory.length}
        <section class="history"><div class="section-head"><h2>最近搜索</h2><button onclick={() => appStore.clearSearchHistory()}>清除全部</button></div>
          <div class="chips">{#each appStore.searchHistory as q (q)}<span class="chip"><button onclick={() => { appStore.searchQuery = q; appStore.addSearchHistory(q); }}><Icon name="history" size={13}/>{q}</button><button aria-label={'移除搜索记录 ' + q} onclick={() => appStore.removeSearchHistory(q)}><Icon name="x" size={11}/></button></span>{/each}</div>
        </section>
      {:else}<div class="empty"><Icon name="search" size={34} strokeWidth={1.85}/><p>输入片名或姓名，搜索你的媒体库</p></div>{/if}
    {:else if searching}<div class="empty" role="status">正在搜索「{term}」…</div>
    {:else if error}<div class="empty" role="alert">{error}<button onclick={() => retry++}>重新搜索</button></div>
    {:else if !visibleGroups.length}<div class="empty"><Icon name="search" size={28} strokeWidth={1.85}/><p>没有找到与「{term}」匹配的结果</p></div>
    {:else}
      {#each visibleGroups as { group, media, people } (group.serverId)}
        <section class="group">
          <div class="section-head"><h2>{group.serverName}</h2><span>{media.length + people.length} 项</span></div>
          {#if group.error}<p class="group-error" role="status">{group.error} <button onclick={() => retry++}>重试</button></p>{/if}
          {#if media.length}<div class="posters">{#each media as item (item.id)}<PosterCard {item} fluid onOpen={() => openItem(item, group.serverId)}/>{/each}</div>{/if}
          {#if people.length}<h3>演职人员</h3><div class="people">{#each people as person (person.id)}<CastCard {person} onclick={() => openItem(person, group.serverId)}/>{/each}</div>{/if}
        </section>
      {/each}
    {/if}
  </div>
</div>

<style>
  .search-page header {
    height: 52px;
  }
  .search-scroll {
    flex: 1;
    min-height: 0;
    overflow: auto;
    padding: 12px 24px 40px;
  }
  .search-tools {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-bottom: 13px;
  }
  .search-tools :global(.donby-sel-trigger) {
    border-radius: 999px;
    height: 40px;
  }
  .capsule,
  .chip {
    display: flex;
    align-items: center;
    background: var(--glass-bg);
    border: 1px solid var(--glass-border);
    border-radius: 999px;
    box-shadow:
      inset 0 0.5px 0 color-mix(in srgb, var(--surface-strong) 72%, transparent),
      var(--glass-shadow);
    backdrop-filter: blur(24px) saturate(180%);
  }
  .capsule {
    gap: 10px;
    padding: 0 15px;
    height: 41px;
    flex: 1;
    min-width: 0;
    color: var(--ink-2);
    transition:
      border-color var(--dur-fast) var(--ease-out),
      background-color var(--dur-fast) var(--ease-out),
      box-shadow var(--dur-fast) var(--ease-out);
  }
  .capsule:focus-within {
    border-color: var(--focus-border);
    background: var(--surface-strong);
    box-shadow: 0 0 0 2px var(--focus-ring), var(--glass-shadow);
  }
  .capsule input,
  .capsule input:focus,
  .capsule input:focus-visible {
    flex: 1;
    min-width: 0;
    background: transparent;
    border: 0;
    outline: none !important;
    box-shadow: none !important;
    font: inherit;
    color: var(--ink-1);
    font-size: 13.5px;
    font-weight: 550;
  }
  .capsule button {
    display: grid;
    place-items: center;
    width: 23px;
    height: 23px;
    border-radius: 50%;
    background: var(--surface-hover);
  }
  .history,
  .group {
    margin-top: 28px;
  }
  .section-head {
    display: flex;
    align-items: baseline;
    gap: 9px;
    margin-bottom: 13px;
  }
  .section-head h2 {
    font-size: 18px;
    letter-spacing: -0.02em;
  }
  .section-head span,
  .section-head button,
  .empty,
  .group-error {
    color: var(--ink-2);
    font-size: 12px;
  }
  .section-head button {
    margin-left: auto;
  }
  .section-head button.back {
    margin-left: 0;
  }
  .chips,
  .people {
    display: flex;
    gap: 10px;
    flex-wrap: wrap;
  }
  .chip {
    padding: 2px 5px;
    max-width: 100%;
    gap: 2px;
  }
  .chip button {
    min-width: 0;
    overflow-wrap: anywhere;
    display: flex;
    align-items: center;
    gap: 5px;
    padding: 5px 6px;
    font-size: 12px;
    font-weight: 550;
  }
  .posters {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, calc(148px * var(--poster-scale, 1))), 1fr));
    gap: 20px 16px;
  }
  .group h3 { margin: 20px 0 0; font-size: 14px; color: var(--ink-2); }
  .people {
    margin-top: 12px;
    gap: 16px;
  }
  .empty {
    display: grid;
    place-content: center;
    justify-items: center;
    text-align: center;
    min-height: 38vh;
    gap: 12px;
  }
  .empty button,
  .group-error button {
    text-decoration: underline;
  }
</style>
