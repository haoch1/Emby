<script lang="ts">
  import { Dialog, Popover } from 'bits-ui';
  import { emby, errorMessage, type MediaItem, type MediaDetail, type MediaSourceInfo, type PersonInfo } from '../lib/api';
  import { appStore } from '../lib/stores/app.svelte';
  import { playerStore } from '../lib/stores/player.svelte';
  import { router } from '../lib/stores/router.svelte';
  import { themeStore } from '../lib/stores/theme.svelte';
  import { clockTime, durationLabel, formatBitrate, formatBytes, formatDateCN, progressPercent } from '../lib/utils/format';
  import GlassCircleButton from '../components/ui/GlassCircleButton.svelte';
  import Icon, { type IconName } from '../components/ui/Icon.svelte';
  import RatingBadges from '../components/ui/RatingBadges.svelte';
  import SelectMenu from '../components/ui/SelectMenu.svelte';
  import CastCard from '../components/media/CastCard.svelte';
  import MediaShelf from '../components/media/MediaShelf.svelte';
  import PosterCard from '../components/media/PosterCard.svelte';
  import WindowControls from '../components/shell/WindowControls.svelte';

  let { preview }: { preview: MediaItem } = $props();
  let detail = $state<MediaDetail | null>(null), episodeDetail = $state<MediaDetail | null>(null);
  let failure = $state(''), episodeError = $state(''), expanded = $state(false), logoFailed = $state(false);
  let seasonId = $state(''), episodes = $state<MediaItem[]>([]), epId = $state('');
  let sourceId = $state(''), audio = $state<number>(), sub = $state<number>();
  let busy = $state(false), episodeLoading = $state(false), reload = $state(0), actionError = $state('');
  let versionOpen = $state(false), audioOpen = $state(false), subOpen = $state(false), moreOpen = $state(false);
  let selectedPerson = $state<PersonInfo | null>(null);
  let sheetOpen = $state(false), worksBusy = $state(false), worksError = $state(''), worksRetry = $state(0);
  let works = $state<MediaItem[]>([]);
  let castTrigger: HTMLElement | null = null;
  let heartChanges = $state(0);
  let scrolled = $state(false);

  let item = $derived(detail?.item ?? preview);
  let series = $derived(item.type === 'Series');
  let season = $derived(item.type === 'Season');
  let episodic = $derived(series || season);
  let target = $derived(episodic ? episodes.find(e => e.id === epId) : item);
  let sources = $derived((episodic ? episodeDetail : detail)?.mediaSources ?? []);
  let episodePeople = $derived((episodeDetail?.people ?? []).filter(p =>
    !(detail?.people ?? []).some(regular => (regular.id && p.id ? regular.id === p.id : regular.name === p.name) && regular.type === p.type && regular.role === p.role)));
  let source = $derived(sources.find(s => s.id === sourceId) ?? sources[0]);
  let image = $derived(item.backdropImageUrl || item.thumbImageUrl || item.primaryImageUrl);
  let playable = $derived(!!target && !playerStore.isStarting && !episodeLoading && (!episodic || !!episodeDetail)
    && ['Episode', 'Movie', 'Video', 'Trailer', 'MusicVideo'].includes(target.type));
  let audioTracks = $derived((source?.mediaStreams ?? []).filter(s => s.type.toLowerCase() === 'audio'));
  let subTracks = $derived((source?.mediaStreams ?? []).filter(s => s.type.toLowerCase() === 'subtitle'));
  let specLine = $derived([
    durationLabel(target?.runtimeTicks || item.runtimeTicks), formatDateCN(item.premiereDate, item.year),
    [source?.resolutionLabel || item.resolutionLabel, source?.hdrLabel || item.hdrLabel].filter(Boolean).join(' '),
    (source?.fps || item.frameRate) ? (source?.fps || item.frameRate) + ' FPS' : '',
    (source?.sizeBytes || item.fileSizeBytes) ? formatBytes(source?.sizeBytes || item.fileSizeBytes) : '',
  ].filter(Boolean).join(' · '));
  let specs = $derived([
    ['封装格式', (source?.container || item.container)?.toUpperCase()],
    ['文件大小', (source?.sizeBytes || item.fileSizeBytes) ? formatBytes(source?.sizeBytes || item.fileSizeBytes) : '—'],
    ['总码率', formatBitrate(source?.bitrate)],
    ['视频编码', source?.videoCodec || item.videoCodec],
    ['分辨率', source?.width && source.height ? source.width + ' × ' + source.height : item.resolutionLabel],
    ['音频轨道', audioTracks.map(s => s.displayTitle || s.title || s.codec).join(' / ') || item.audioCodec],
    ['字幕轨道', subTracks.map(s => s.displayTitle || s.title || s.language).join(' / ')],
  ]);

  $effect(() => {
    const id = preview.id;
    void reload;
    void appStore.dataRevision;
    let current = true;
    failure = '';
    emby.getItemDetail(id).then(result => {
      if (!current) return;
      detail = result;
      if (result.item.type === 'Season') seasonId = result.item.id;
      else if (!result.seasons?.some(s => s.id === seasonId)) seasonId = result.seasons?.[0]?.id ?? '';
    }).catch(err => { if (current) failure = errorMessage(err); });
    return () => { current = false; };
  });

  $effect(() => {
    const id = seasonId, seriesId = series ? preview.id : item.seriesId;
    void reload;
    if (!id || !seriesId) return;
    let current = true;
    episodes = []; epId = ''; episodeError = ''; episodeLoading = true;
    emby.getEpisodes(seriesId, id).then(rows => {
      if (!current) return;
      episodes = rows ?? [];
      epId = (episodes.find(e => !e.played && e.positionTicks) ?? episodes.find(e => !e.played) ?? episodes[0])?.id ?? '';
    }).catch(err => { if (current) episodeError = errorMessage(err); })
      .finally(() => { if (current) episodeLoading = false; });
    return () => { current = false; };
  });

  $effect(() => {
    const id = epId;
    void reload;
    let current = true;
    episodeDetail = null; sourceId = ''; audio = undefined; sub = undefined;
    if (id) emby.getEpisodeDetail(id).then(d => { if (current) episodeDetail = d; })
      .catch(err => { if (current) episodeError = errorMessage(err); });
    return () => { current = false; };
  });

  function closeMenus() {
    versionOpen = audioOpen = subOpen = moreOpen = false;
  }
  function openPerson(person: PersonInfo) {
    castTrigger = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    selectedPerson = person;
    sheetOpen = true;
  }
  $effect(() => {
    const person = sheetOpen ? selectedPerson : (item.type === 'Person' ? item : null);
    if (!person?.id) return;
    void worksRetry;
    let current = true;
    works = [];
    worksError = '';
    worksBusy = true;
    emby.getPersonItems(person.id, 60)
      .then(items => { if (current) works = items ?? []; })
      .catch(err => { if (current) worksError = errorMessage(err); })
      .finally(() => { if (current) worksBusy = false; });
    return () => { current = false; };
  });
  function openWork(work: MediaItem) {
    sheetOpen = false;
    router.openDetail(work);
  }
  async function play(fromBeginning = false, episode?: MediaItem) {
    closeMenus();
    const media = episode ?? target;
    if (!media || playerStore.isStarting || (!episode && !playable)) return;
    const useTracks = !episode || episodeDetail?.item.id === episode.id;
    try { await playerStore.openPlayback(media, {
      fromBeginning, mediaSourceId: useTracks ? source?.id : undefined,
      audioStreamIndex: useTracks ? audio : undefined, subtitleStreamIndex: useTracks ? sub : undefined,
      episodesQueue: episodes,
    }); }
    catch (err) { actionError = errorMessage(err); }
  }
  async function change(key: 'played' | 'isFavorite' | 'positionTicks') {
    closeMenus();
    if (!detail || busy) return;
    busy = true; actionError = '';
    const id = detail.item.id;
    try {
      if (key === 'played') detail.item.played = await emby.markPlayed(id, !detail.item.played);
      else if (key === 'isFavorite') {
        detail.item.isFavorite = await emby.toggleFavorite(id, !detail.item.isFavorite);
        heartChanges++;
      }
      else { await emby.resetProgress(id); detail.item.positionTicks = 0; }
      void appStore.refresh();
    } catch (err) { actionError = errorMessage(err); }
    finally { busy = false; }
  }
  function chooseTrack(isAudio: boolean, index?: number) {
    if (isAudio) audio = index; else sub = index;
    closeMenus();
  }
  function chooseSource(s: MediaSourceInfo) { closeMenus(); sourceId = s.id; audio = undefined; sub = undefined; }
  const selectors: ReadonlyArray<{ label: string; key: 'source' | 'audio' | 'sub'; icon: IconName }> = [
    { label: '媒体版本', key: 'source', icon: 'film' },
    { label: '音频轨道', key: 'audio', icon: 'audio' },
    { label: '字幕轨道', key: 'sub', icon: 'subtitles' },
  ];
</script>

<div class="detail-page">
  <header class="detail-bar window-drag" class:scrolled>
    {#if appStore.sidebarCollapsed}
      <GlassCircleButton label="展开侧边栏" onclick={() => appStore.toggleSidebar()}>
        <Icon name="sidebar" size={16} />
      </GlassCircleButton>
    {/if}
    <GlassCircleButton label="返回" onclick={() => router.back()}>
      <Icon name="chevron-left" size={16} strokeWidth={2.2} />
    </GlassCircleButton>
    <GlassCircleButton label="服务器首页" onclick={() => router.openServerHome(item.serverId || appStore.session?.serverId || '')}>
      <Icon name="home" size={15} />
    </GlassCircleButton>
    <span class="topbar-title" class:shown={scrolled}>{item.name}</span>
    <div class="spacer"></div>
    <div class="topbar-actions">
      <GlassCircleButton label="在服务器中搜索" onclick={() => appStore.closeServerToTab('search')}>
        <Icon name="search" size={15} />
      </GlassCircleButton>
      <Popover.Root bind:open={moreOpen}>
        <Popover.Trigger class="toolbar-circle-btn" aria-label="更多选项" title="更多选项">
          <Icon name="dots" size={16} />
        </Popover.Trigger>
        <Popover.Portal>
          <Popover.Content class="donby-popover" align="end" sideOffset={8}>
            <button class="popover-item" onclick={() => { closeMenus(); appStore.openLinePicker(item.serverId); }}>切换服务器线路</button>
            <button class="popover-item" disabled={!detail || busy} onclick={() => change('positionTicks')}>重置观看进度</button>
          </Popover.Content>
        </Popover.Portal>
      </Popover.Root>
      <WindowControls variant={scrolled ? 'toolbar' : 'glass'} />
    </div>
  </header>

  <div class="detail-scroll donby-scroll" onscroll={(e) => (scrolled = e.currentTarget.scrollTop > 220)}>
    <section class="hero">
      <div class="backdrop">
        {#if image}<img src={image} alt="" fetchpriority="high" />{/if}
      </div>
      <div class="hero-grid">
        <div class="identity">
          {#if item.logoImageUrl && !logoFailed}
            <img class="logo" src={item.logoImageUrl} alt={item.name} onerror={() => (logoFailed = true)} />
          {:else}
            <h1>{item.name}</h1>
          {/if}
          {#if item.type !== 'Person'}<div class="action-row">
            <button
              type="button"
              class="hero-circle-btn"
              disabled={!playable}
              aria-label="从头播放"
              title="从头播放"
              onclick={() => play(true)}
            >
              <Icon name="restart" size={17} />
            </button>
            <button
              type="button"
              class="hero-circle-btn"
              class:active={!!item.played}
              disabled={!detail || busy}
              aria-label={item.played ? '标为未看' : '标为已看'}
              title={item.played ? '标为未看' : '标为已看'}
              onclick={() => change('played')}
            >
              <Icon name="check" size={17} strokeWidth={2.1} />
            </button>
            <button
              type="button"
              class="hero-circle-btn favorite"
              class:saved={item.isFavorite}
              aria-label={item.isFavorite ? '取消收藏' : '收藏'}
              title={item.isFavorite ? '取消收藏' : '收藏'}
              aria-pressed={!!item.isFavorite}
              disabled={!detail || busy}
              onclick={() => change('isFavorite')}
            >
              {#key heartChanges}
                <span class:pop={heartChanges > 0}>
                  <Icon name="heart" size={17} filled={!!item.isFavorite} />
                </span>
              {/key}
            </button>

            {#snippet trackMenu(selector: (typeof selectors)[number])}
              <Popover.Trigger class="hero-circle-btn track" aria-label={selector.label} title={selector.label}>
                <Icon name={selector.icon} size={17} />
              </Popover.Trigger>
              <Popover.Portal>
                <Popover.Content class="donby-popover" align="start" sideOffset={7}>
                  <div class="popover-heading">{selector.label}</div>
                  {#if selector.key === 'source'}
                    {#each sources as s (s.id)}
                      <button class="popover-item" class:selected={s.id === source?.id} onclick={() => chooseSource(s)}>
                        <span>{s.name}</span>
                        {#if s.id === source?.id}<Icon name="check" size={13} strokeWidth={2.2} />{/if}
                      </button>
                    {:else}
                      <span class="option-empty">暂无可选版本</span>
                    {/each}
                  {:else}
                    {@const isAudio = selector.key === 'audio'}
                    {@const selected = isAudio ? audio : sub}
                    <button class="popover-item" class:selected={selected === undefined} onclick={() => chooseTrack(isAudio)}>
                      <span>自动</span>
                      {#if selected === undefined}<Icon name="check" size={13} strokeWidth={2.2} />{/if}
                    </button>
                    {#if !isAudio}
                      <button class="popover-item" class:selected={sub === -2} onclick={() => chooseTrack(false, -2)}>
                        <span>关闭字幕</span>
                        {#if sub === -2}<Icon name="check" size={13} strokeWidth={2.2} />{/if}
                      </button>
                    {/if}
                    {#each (isAudio ? audioTracks : subTracks) as stream (stream.index)}
                      <button class="popover-item" class:selected={selected === stream.index} onclick={() => chooseTrack(isAudio, stream.index)}>
                        <span>{stream.displayTitle || stream.title || stream.language || stream.codec}</span>
                        {#if selected === stream.index}<Icon name="check" size={13} strokeWidth={2.2} />{/if}
                      </button>
                    {/each}
                  {/if}
                </Popover.Content>
              </Popover.Portal>
            {/snippet}
            <Popover.Root bind:open={versionOpen}>{@render trackMenu(selectors[0])}</Popover.Root>
            <Popover.Root bind:open={audioOpen}>{@render trackMenu(selectors[1])}</Popover.Root>
            <Popover.Root bind:open={subOpen}>{@render trackMenu(selectors[2])}</Popover.Root>
          </div>
          <button type="button" class="play" disabled={!playable} onclick={() => play()}>
            <Icon name="play" size={14} filled />
            <span>{target?.positionTicks && !target.played ? '继续播放 ' + clockTime(target.positionTicks / 10000000) : '立即播放'}</span>
          </button>{/if}
        </div>

        <div class="description">
          {#if themeStore.prefs.showRatingBadges}<RatingBadges {item} />{/if}
          {#if item.genres?.length}<div class="genres">{item.genres.join(' · ')}</div>{/if}
          {#if specLine}<p class="spec-line tnum">{specLine}</p>{/if}
          {#if item.overview}
            <button
              type="button"
              class="synopsis"
              class:expanded
              aria-expanded={expanded}
              title={expanded ? '收起简介' : '展开简介'}
              onclick={() => (expanded = !expanded)}
            >
              {item.overview}
            </button>
          {/if}
        </div>
      </div>
    </section>

    <div class="content">
      {#if failure || actionError || episodeError || detail?.seasonsError}
        <div class="error-banner" role="alert">
          <span>{failure || actionError || episodeError || ('无法读取季列表：' + detail?.seasonsError)}</span>
          <button onclick={() => { actionError = ''; episodeError = ''; reload++; }}>重试</button>
        </div>
      {/if}

      {#if (series && detail?.seasons?.length) || season}
        <section class="episodes">
          <div class="section-head">
            <h2>选集</h2>
            {#if series && detail}<SelectMenu
              width="120px"
              ariaLabel="选择季"
              options={detail.seasons.map(s => ({ value: s.id, label: s.name }))}
              value={seasonId}
              onchange={v => (seasonId = v)}
            />{/if}
          </div>
          <div class="episode-list donby-scroll-x">
            {#each episodes as ep (ep.id)}
              <button
                type="button"
                class="episode"
                class:chosen={ep.id === epId}
                aria-pressed={ep.id === epId}
                onclick={() => (epId = ep.id)}
                ondblclick={() => play(false, ep)}
              >
                <div class="still">
                  {#if ep.thumbImageUrl || ep.primaryImageUrl || ep.backdropImageUrl}
                    <img src={ep.thumbImageUrl || ep.primaryImageUrl || ep.backdropImageUrl} alt="" loading="lazy" />
                  {/if}
                  <span class="tnum">{durationLabel(ep.runtimeTicks)}</span>
                  <i style:width={progressPercent(ep) + '%'}></i>
                </div>
                <strong>{ep.episodeNumber ? ep.episodeNumber + '. ' : ''}{ep.name}</strong>
              </button>
            {:else}
              <p class="status">{episodeLoading ? '正在读取剧集…' : '本季暂无剧集'}</p>
            {/each}
          </div>
        </section>
      {/if}

      {#if detail?.people?.length}
        <MediaShelf title="演职人员" gap={15}>
          {#each detail.people as person}<CastCard {person} onclick={openPerson} />{/each}
        </MediaShelf>
      {/if}
      {#if episodePeople.length}
        <MediaShelf title="本集演职人员" gap={15}>
          {#each episodePeople as person}<CastCard {person} onclick={openPerson} />{/each}
        </MediaShelf>
      {/if}
      {#if detail?.peopleError}
        <div class="error-banner" role="status">演职人员资料读取不完整：{detail.peopleError}<button onclick={() => reload++}>重试</button></div>
      {:else if detail && !detail.people.length && !episodePeople.length && ['Movie', 'Series', 'Season', 'Episode'].includes(item.type)}
        <section><h2>演职人员</h2><p class="status">服务器暂无演职人员资料</p></section>
      {/if}

      {#if item.type === 'Person'}
        <section>
          <h2>相关作品</h2>
          {#if worksBusy}<p class="status">正在读取作品…</p>
          {:else if worksError}<div class="error-banner" role="alert">{worksError}<button onclick={() => worksRetry++}>重试</button></div>
          {:else if works.length}<div class="works-grid">{#each works as work (work.id)}<PosterCard item={work} fluid onOpen={openWork}/>{/each}</div>
          {:else}<p class="status">此服务器暂无相关作品</p>{/if}
        </section>
      {:else if detail}
        <section>
          <h2>媒体信息</h2>
          <dl class="specs">
            {#each specs as [label, value]}
              <div>
                <dt>{label}</dt>
                <dd>{value || '—'}</dd>
              </div>
            {/each}
          </dl>
        </section>
      {/if}

      {#if detail?.similar?.length}
        <MediaShelf title="更多类似" gap={15}>
          {#each detail.similar as related (related.id)}
            <PosterCard item={related} onOpen={i => router.openDetail(i)} />
          {/each}
        </MediaShelf>
      {/if}
    </div>
  </div>
</div>

<Dialog.Root bind:open={sheetOpen}>
  <Dialog.Portal>
    <Dialog.Overlay class="donby-dialog-scrim" />
    <Dialog.Content
      class="donby-dialog works-sheet"
      onCloseAutoFocus={e => {
        if (castTrigger?.isConnected) {
          e.preventDefault();
          castTrigger.focus({ preventScroll: true });
        }
      }}
    >
      <header class="sheet-head">
        <Dialog.Title class="sheet-title">{selectedPerson?.name}的作品</Dialog.Title>
        <Dialog.Close class="toolbar-circle-btn" aria-label="关闭作品列表">
          <Icon name="x" size={14} />
        </Dialog.Close>
      </header>
      <div class="sheet-body donby-scroll" aria-busy={worksBusy}>
        {#if worksBusy}
          <p class="status" role="status">正在载入作品…</p>
        {:else if worksError}
          <div class="error-banner" role="alert">
            <span>{worksError}</span>
            <button onclick={() => worksRetry++}>重试</button>
          </div>
        {:else if works.length}
          <div class="works-grid">
            {#each works as work (work.id)}
              <PosterCard item={work} fluid onOpen={openWork} />
            {/each}
          </div>
        {:else}
          <p class="status">此服务器暂无相关作品</p>
        {/if}
      </div>
    </Dialog.Content>
  </Dialog.Portal>
</Dialog.Root>

<style>
  .detail-page,
  .detail-scroll {
    position: relative;
    height: 100%;
  }

  .detail-scroll {
    flex: 1;
    min-height: 0;
    background: var(--canvas);
    padding: 0;
  }

  .detail-bar {
    position: absolute;
    inset: 0 0 auto;
    z-index: 6;
    height: var(--topbar-height);
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 0 18px 0 22px;
    border-bottom: 1px solid transparent;
    transition:
      background-color 220ms var(--ease-out),
      border-color 220ms var(--ease-out),
      backdrop-filter 220ms var(--ease-out);
  }

  .detail-bar.scrolled {
    background: color-mix(in srgb, var(--canvas) 84%, transparent);
    backdrop-filter: blur(24px) saturate(160%);
    -webkit-backdrop-filter: blur(24px) saturate(160%);
    border-bottom-color: var(--separator);
  }

  .topbar-title {
    margin-left: 4px;
    font-size: 15px;
    font-weight: 700;
    letter-spacing: -0.015em;
    color: var(--ink-1);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    opacity: 0;
    transform: translateY(3px);
    transition: opacity 180ms var(--ease-out), transform 180ms var(--ease-out);
  }

  .topbar-title.shown {
    opacity: 1;
    transform: none;
  }

  .spacer {
    flex: 1;
    min-width: 8px;
  }

  .topbar-actions {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .hero {
    position: relative;
    isolation: isolate;
    padding: clamp(210px, 31vh, 330px) var(--page-pad-x) 0;
  }

  .backdrop {
    position: absolute;
    z-index: -1;
    inset: 0 0 -1px 0;
    overflow: hidden;
    background: var(--canvas);
  }

  .backdrop img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    object-position: center 26%;
  }

  .backdrop::before {
    content: '';
    position: absolute;
    inset: 0 0 auto;
    height: 96px;
    z-index: 1;
    background: linear-gradient(180deg, rgba(0, 0, 0, 0.28) 0%, rgba(0, 0, 0, 0) 100%);
    pointer-events: none;
  }

  .backdrop::after {
    content: '';
    position: absolute;
    inset: 0;
    z-index: 1;
    background: linear-gradient(
      to bottom,
      rgba(var(--canvas-rgb), 0) 0%,
      rgba(var(--canvas-rgb), 0) 28%,
      rgba(var(--canvas-rgb), 0.24) 50%,
      rgba(var(--canvas-rgb), 0.68) 72%,
      rgba(var(--canvas-rgb), 0.94) 89%,
      var(--canvas) 100%
    );
    pointer-events: none;
  }

  .hero-grid {
    display: grid;
    grid-template-columns: minmax(270px, 0.88fr) minmax(230px, 1.12fr);
    gap: clamp(20px, 3vw, 44px);
    align-items: end;
  }

  .identity {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 13px;
    min-width: 0;
  }

  .logo {
    width: auto;
    max-width: min(100%, 330px);
    height: 76px;
    object-fit: contain;
    object-position: left bottom;
    filter: drop-shadow(0 2px 6px rgba(0, 0, 0, 0.45));
  }

  h1 {
    font-size: clamp(28px, 3.2vw, 44px);
    font-weight: 800;
    line-height: 1.12;
    letter-spacing: -0.028em;
    color: var(--ink-1);
    text-wrap: balance;
  }

  .action-row {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .action-row :global(.hero-circle-btn.active) {
    background: var(--accent);
    color: var(--accent-fg);
    border-color: transparent;
  }

  :global(html[data-theme="dark"]) .action-row :global(.hero-circle-btn) {
    background: rgba(255, 255, 255, 0.12);
    border-color: rgba(255, 255, 255, 0.16);
    color: #FFFFFF;
  }

  :global(html[data-theme="dark"]) .action-row :global(.hero-circle-btn:hover:not([disabled])) {
    background: rgba(255, 255, 255, 0.22);
    color: #FFFFFF;
  }

  :global(html[data-theme="dark"]) .action-row :global(.hero-circle-btn.active) {
    background: var(--accent);
    color: var(--accent-fg);
    border-color: transparent;
  }

  .action-row :global(.hero-circle-btn.favorite.saved) {
    background: rgba(255, 255, 255, 0.96);
    color: #E11D48;
    border-color: rgba(225, 29, 72, 0.22);
  }

  :global(html[data-theme="dark"]) .action-row :global(.hero-circle-btn.favorite.saved) {
    background: rgba(225, 29, 72, 0.24);
    border-color: rgba(251, 113, 133, 0.42);
    color: #FB7185;
  }

  .favorite span {
    display: inline-grid;
    place-items: center;
  }

  .favorite .pop {
    animation: heart-pop 340ms ease-out;
  }

  @keyframes heart-pop {
    0% { transform: scale(0.78); }
    45% { transform: scale(1.2); }
    75% { transform: scale(0.96); }
    100% { transform: scale(1); }
  }

  .play {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    min-height: 39px;
    padding: 0 22px;
    border-radius: 999px;
    font-size: 13.5px;
    font-weight: 700;
    color: var(--accent-fg);
    background: var(--accent);
    box-shadow: var(--glass-shadow);
    transition: transform 180ms var(--ease-spring), box-shadow 180ms var(--ease-out);
  }

  .play:hover:not(:disabled) {
    transform: translateY(-1px) scale(1.02);
    box-shadow: var(--glass-shadow-hover);
  }

  .play:active:not(:disabled) {
    transform: scale(0.97);
  }

  .description {
    display: grid;
    gap: 7px;
    min-width: 0;
  }

  .genres,
  .spec-line,
  .status {
    color: var(--ink-2);
  }

  .genres {
    font-size: 12.5px;
    font-weight: 600;
  }

  .spec-line {
    font-size: 12px;
    line-height: 1.55;
  }

  .synopsis {
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 3;
    line-clamp: 3;
    overflow: hidden;
    font-size: 13px;
    line-height: 1.65;
    color: var(--ink-1);
    text-align: left;
    user-select: text;
  }

  .synopsis.expanded {
    display: block;
  }

  .content {
    padding: 30px var(--page-pad-x) 48px;
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 28px;
  }

  .content > * {
    min-width: 0;
  }

  h2 {
    font-size: 18px;
    font-weight: 700;
    letter-spacing: -0.02em;
    color: var(--ink-1);
  }

  .section-head {
    display: flex;
    gap: 14px;
    align-items: center;
    margin-bottom: 12px;
  }

  .episode-list {
    display: flex;
    gap: 14px;
    padding: 4px 2px 8px;
  }

  .episode {
    flex: 0 0 212px;
    min-width: 0;
    text-align: left;
    transition: transform 180ms var(--ease-spring);
  }

  .episode:hover {
    transform: translateY(-2px);
  }

  .episode:active {
    transform: scale(0.97);
  }

  .episode strong {
    display: block;
    margin-top: 7px;
    font-size: 13px;
    font-weight: 650;
    color: var(--ink-1);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .still {
    position: relative;
    aspect-ratio: 16/9;
    border-radius: var(--radius-ep);
    background: var(--sidebar-solid);
    border: 0;
    box-shadow: var(--media-shadow);
    overflow: hidden;
    transform: translateZ(0);
    transition: box-shadow 180ms var(--ease-out);
  }

  .episode:hover .still {
    box-shadow: var(--media-shadow-hover);
  }

  .chosen .still {
    outline: 2px solid var(--ink-1);
    outline-offset: 2px;
  }

  .still img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .still span {
    position: absolute;
    right: 8px;
    top: 8px;
    padding: 2px 8px;
    border-radius: 999px;
    background: var(--badge-smoked-bg);
    color: white;
    font-size: 10.5px;
    font-weight: 600;
  }

  .still i {
    position: absolute;
    bottom: 0;
    left: 0;
    height: 3px;
    background: white;
  }

  .specs {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(175px, 1fr));
    gap: 10px;
    overflow: visible;
    margin: 12px 0 0;
  }

  .specs div {
    min-width: 0;
    overflow-wrap: anywhere;
    padding: 13px 15px;
    background: var(--surface);
    backdrop-filter: blur(20px);
    box-shadow: var(--card-shadow);
    border: 1px solid var(--border-subtle);
    border-radius: var(--radius-card);
  }

  dt {
    color: var(--ink-2);
    font-size: 11.5px;
  }

  dd {
    margin: 5px 0 0;
    font-size: 13.5px;
    font-weight: 650;
    color: var(--ink-1);
  }

  .option-empty {
    display: block;
    padding: 6px 10px;
    color: var(--ink-2);
  }

  :global(.donby-dialog.works-sheet) {
    display: flex;
    flex-direction: column;
    width: min(800px, calc(100vw - 36px));
    overflow: hidden;
    padding: 0;
    background: color-mix(in srgb, var(--popover-solid) 90%, transparent);
    backdrop-filter: blur(28px) saturate(145%);
  }

  .sheet-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 16px 22px;
    border-bottom: 1px solid var(--separator);
  }

  .sheet-head :global(.sheet-title) {
    font-size: 18px;
    letter-spacing: -0.02em;
  }

  .sheet-body {
    overflow-y: auto;
    padding: 20px 22px 24px;
  }

  .works-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(130px, 100%), 1fr));
    gap: 18px 14px;
  }

  @media (max-width: 850px) {
    .hero-grid {
      grid-template-columns: 1fr;
      gap: 18px;
    }
    .description {
      max-width: 62ch;
    }
  }
</style>
