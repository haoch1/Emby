<script lang="ts">
  import { Popover } from 'bits-ui';
  import { untrack } from 'svelte';
  import {
    emby,
    errorMessage,
    type MediaDetail,
    type MediaItem,
    type MediaSourceInfo,
    type PersonInfo,
  } from '../lib/api';
  import { mediaCache } from '../lib/stores/mediaCache';
  import { playerStore } from '../lib/stores/player.svelte';
  import { router } from '../lib/stores/router.svelte';
  import { sessionStore } from '../lib/stores/session.svelte';
  import { uiStore } from '../lib/stores/ui.svelte';
  import { durationLabel, formatBitrate, formatBytes, formatDateCN, mediaKey } from '../lib/utils/format';
  import DetailHero from '../components/detail/DetailHero.svelte';
  import DetailExtras from '../components/detail/DetailExtras.svelte';
  import EpisodeStrip from '../components/detail/EpisodeStrip.svelte';
  import MediaSpecsPanel from '../components/detail/MediaSpecsPanel.svelte';
  import RelatedWorksModal from '../components/detail/RelatedWorksModal.svelte';
  import CastCard from '../components/media/CastCard.svelte';
  import MediaShelf from '../components/media/MediaShelf.svelte';
  import PosterCard from '../components/media/PosterCard.svelte';
  import PageHeader from '../components/shell/PageHeader.svelte';
  import ErrorBanner from '../components/ui/ErrorBanner.svelte';
  import Icon from '../components/ui/Icon.svelte';
  import IconButton from '../components/ui/IconButton.svelte';
  import StateView from '../components/ui/StateView.svelte';

  let { preview }: { preview: MediaItem } = $props();

  let detail = $state<MediaDetail | null>(null);
  let overview = $state.raw<MediaDetail | null>(null);
  let extraSeasons = $state<MediaItem[]>([]);
  let seasons = $derived(detail?.seasons?.length ? detail.seasons : extraSeasons);
  let seasonError = $state('');
  let seasonBusy = $state(false);
  let seasonRetry = $state(0);
  let credits = $state<PersonInfo[] | null>(null);
  let people = $derived(credits ?? detail?.people ?? []);
  let creditsError = $state('');
  let creditsBusy = $state(false);
  let creditsRetry = $state(0);
  let episodeDetail = $state<MediaDetail | null>(null);
  let failure = $state('');
  let episodeError = $state('');
  let trackError = $state('');
  let episodeRetry = $state(0);
  let trackRetry = $state(0);
  let seasonId = $state('');
  let episodes = $state<MediaItem[]>([]);
  let epId = $state('');
  let sourceId = $state('');
  let audio = $state<number>();
  let sub = $state<number>();
  let busy = $state(false);
  let episodeLoading = $state(false);
  let reload = $state(0);
  let actionError = $state('');
  let moreOpen = $state(false);
  let selectedSubject = $state<{ id: string; name: string; kind: 'person' | 'studio' } | null>(null);
  let sheetOpen = $state(false);
  let worksBusy = $state(false);
  let worksError = $state('');
  let worksRetry = $state(0);
  let works = $state<MediaItem[]>([]);
  let castTrigger: HTMLElement | null = null;
  let scrolled = $state(false);

  let item = $derived(detail?.item ?? preview);
  let series = $derived(item.type === 'Series');
  let season = $derived(item.type === 'Season');
  let episodic = $derived(series || season);
  let target = $derived(episodic ? episodes.find((e) => e.id === epId) : item);
  let sources = $derived((episodic ? episodeDetail : detail)?.mediaSources ?? []);
  let episodePeople = $derived(
    (episodeDetail?.people ?? []).filter(
      (p) =>
        !people.some(
          (regular) =>
            (regular.id && p.id ? regular.id === p.id : regular.name === p.name) &&
            regular.type === p.type &&
            regular.role === p.role,
        ),
    ),
  );
  let source = $derived(sources.find((s) => s.id === sourceId) ?? sources[0]);
  let playable = $derived(
    Boolean(target) &&
      !playerStore.isStarting &&
      !episodeLoading &&
      (!episodic || Boolean(episodeDetail)) &&
      ['Episode', 'Movie', 'Video', 'Trailer', 'MusicVideo'].includes(target!.type),
  );
  let audioTracks = $derived(
    (source?.mediaStreams ?? []).filter((s) => s.type.toLowerCase() === 'audio'),
  );
  let subTracks = $derived(
    (source?.mediaStreams ?? []).filter((s) => s.type.toLowerCase() === 'subtitle'),
  );
  let specLine = $derived(
    [
      durationLabel(target?.runtimeTicks || item.runtimeTicks),
      formatDateCN(item.premiereDate, item.year),
      [source?.resolutionLabel || item.resolutionLabel, source?.hdrLabel || item.hdrLabel]
        .filter(Boolean)
        .join(' '),
      source?.fps || item.frameRate ? (source?.fps || item.frameRate) + ' FPS' : '',
      source?.sizeBytes || item.fileSizeBytes
        ? formatBytes(source?.sizeBytes || item.fileSizeBytes)
        : '',
    ]
      .filter(Boolean)
      .join(' · '),
  );
  let specs = $derived<ReadonlyArray<readonly [string, string | undefined]>>([
    ['封装格式', (source?.container || item.container)?.toUpperCase()],
    [
      '文件大小',
      source?.sizeBytes || item.fileSizeBytes
        ? formatBytes(source?.sizeBytes || item.fileSizeBytes)
        : '—',
    ],
    ['总码率', formatBitrate(source?.bitrate)],
    ['视频编码', source?.videoCodec || item.videoCodec],
    [
      '分辨率',
      source?.width && source.height ? `${source.width} × ${source.height}` : item.resolutionLabel,
    ],
  ]);

  let currentServerId = $derived(preview.serverId || sessionStore.session?.serverId || '');

  function showDetail(value: MediaDetail) {
    detail = value;
    if (value.item.type === 'Season') seasonId = value.item.id;
    else if (value.seasons?.length && !value.seasons.some((s) => s.id === seasonId)) seasonId = value.seasons[0].id;
  }

  function showEpisodes(list: MediaItem[]) {
    episodes = list;
    if (!list.some((e) => e.id === epId)) {
      epId = (list.find((e) => !e.played && e.positionTicks) ?? list.find((e) => !e.played) ?? list[0])?.id ?? '';
    }
  }

  $effect(() => {
    const id = preview.id;
    const sid = currentServerId;
    const cacheKey = `${sid}:${id}`;
    void reload;
    void sessionStore.dataRevision;
    let current = true;
    failure = '';
    const cached = mediaCache.detail.peek(cacheKey);
    if (cached) {
      untrack(() => showDetail(cached.value));
    } else if (untrack(() => detail?.item.id) !== id) {
      detail = null;
    }
    mediaCache.detail
      .load(cacheKey, () => emby.getItemDetailOverview(id))
      .then((result) => {
        if (!current) return;
        showDetail(result);
        overview = result;
      })
      .catch((err) => {
        if (current) failure = errorMessage(err);
      });
    return () => {
      current = false;
    };
  });

  $effect(() => {
    const data = overview;
    void seasonRetry;
    seasonError = '';
    if (data?.item.type !== 'Series' || data.seasons?.length) {
      extraSeasons = [];
      seasonBusy = false;
      return;
    }
    let current = true;
    seasonBusy = true;
    const key = `${currentServerId}:${data.item.id}:seasons`;
    mediaCache.related.load(key, () => emby.getSeasons(data.item.id), seasonRetry > 0).then((rows) => {
      if (!current) return;
      extraSeasons = rows ?? [];
      if (!extraSeasons.some((s) => s.id === seasonId)) seasonId = extraSeasons[0]?.id ?? '';
    }).catch((err) => { if (current) seasonError = errorMessage(err); })
      .finally(() => { if (current) seasonBusy = false; });
    return () => { current = false; };
  });

  $effect(() => {
    const data = overview;
    void creditsRetry;
    credits = null;
    creditsError = '';
    const type = data?.item.type;
    if (!data || !['Movie', 'Series', 'Season', 'Episode', 'Video', 'MusicVideo', 'Trailer'].includes(type ?? '') ||
      (data.people?.length && type !== 'Episode' && type !== 'Season')) {
      creditsBusy = false;
      return;
    }
    let current = true;
    creditsBusy = true;
    const key = `${currentServerId}:${data.item.id}`;
    mediaCache.credits.load(key,
      () => emby.getItemCredits(data.item.id, data.item.seasonId ?? '', data.item.seriesId ?? ''),
      creditsRetry > 0,
    ).then((rows) => {
      if (current && rows?.length) credits = rows;
    }).catch((err) => { if (current) creditsError = errorMessage(err); })
      .finally(() => { if (current) creditsBusy = false; });
    return () => { current = false; };
  });

  $effect(() => {
    const id = seasonId;
    const seriesId = series ? preview.id : item.seriesId;
    const sid = currentServerId;
    void reload;
    void sessionStore.dataRevision;
    void episodeRetry;
    if (!id || !seriesId) {
      episodeLoading = false;
      episodeError = '';
      return;
    }
    const epKey = `${sid}:${seriesId}:${id}`;
    let current = true;
    episodeError = '';
    const cached = mediaCache.episodes.peek(epKey);
    if (cached) {
      untrack(() => showEpisodes(cached.value));
      episodeLoading = false;
    } else {
      episodes = [];
      epId = '';
      episodeLoading = true;
    }
    mediaCache.episodes
      .load(epKey, () => emby.getEpisodes(seriesId, id))
      .then((rows) => {
        if (!current) return;
        const list = rows ?? [];
        showEpisodes(list);
      })
      .catch((err) => {
        if (current) episodeError = errorMessage(err);
      })
      .finally(() => {
        if (current) episodeLoading = false;
      });
    return () => {
      current = false;
    };
  });

  $effect(() => {
    const id = epId;
    const forSeason = seasonId;
    const sid = currentServerId;
    void reload;
    void trackRetry;
    let current = true;
    trackError = '';
    sourceId = '';
    audio = undefined;
    sub = undefined;
    if (id) {
      const epDetailKey = `${sid}:${id}:season:${forSeason}`;
      const cached = mediaCache.detail.peek(epDetailKey);
      episodeDetail = cached ? cached.value : null;
      mediaCache.detail
        .load(epDetailKey, () => emby.getEpisodeDetailForSeason(id, forSeason))
        .then((d) => {
          if (current) {
            episodeDetail = d;
          }
        })
        .catch((err) => {
          if (current) trackError = errorMessage(err);
        });
    } else {
      episodeDetail = null;
    }
    return () => {
      current = false;
    };
  });

  $effect(() => {
    const subject = sheetOpen ? selectedSubject : item.type === 'Person' ? { id: item.id, name: item.name, kind: 'person' as const } : null;
    if (!subject || (!subject.id && !subject.name)) {
      worksBusy = false;
      worksError = '';
      return;
    }
    const sid = currentServerId;
    const cache = subject.kind === 'person' ? mediaCache.personItems : mediaCache.studioItems;
    const pKey = `${sid}:${JSON.stringify([subject.id, subject.id ? '' : subject.name])}`;
    void worksRetry;
    let current = true;
    worksError = '';
    const cached = cache.peek(pKey);
    if (cached) {
      works = cached.value;
      worksBusy = false;
    } else {
      works = [];
      worksBusy = true;
    }
    cache.load(pKey, () => {
      if (subject.kind === 'studio') {
        return subject.id ? emby.getStudioItems(subject.id, 60) : emby.getStudioItemsByName(subject.name, 60);
      }
      if (subject.id) return emby.getPersonItems(subject.id, 60);
      return emby.getPersonItemsByName(subject.name, 60);
    })
      .then((rows) => {
        if (current) {
          const list = rows ?? [];
          works = list;
        }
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

  function openSubject(subject: { id: string; name: string }, kind: 'person' | 'studio') {
    castTrigger = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    selectedSubject = { id: subject.id, name: subject.name, kind };
    sheetOpen = true;
  }

  function openWork(work: MediaItem) {
    sheetOpen = false;
    router.openDetail(work);
  }

  async function play(fromBeginning = false, episode?: MediaItem) {
    moreOpen = false;
    const media = episode ?? target;
    if (!media || playerStore.isStarting || (!episode && !playable)) return;
    const useTracks = !episode || episodeDetail?.item.id === episode.id;
    try {
      await playerStore.openPlayback(media, {
        fromBeginning,
        mediaSourceId: useTracks ? source?.id : undefined,
        audioStreamIndex: useTracks ? audio : undefined,
        subtitleStreamIndex: useTracks ? sub : undefined,
        episodesQueue: episodes,
      });
    } catch (err) {
      actionError = errorMessage(err);
    }
  }

  async function mutateState(key: 'played' | 'isFavorite' | 'positionTicks') {
    moreOpen = false;
    if (!detail || busy) return;
    busy = true;
    actionError = '';
    const id = detail.item.id;
    const sid = currentServerId;
    const epTarget = episodic ? target : undefined;
    try {
      if (key === 'played') {
        const nextPlayed = !detail.item.played;
        const confirmed = await emby.markPlayed(id, nextPlayed);
        detail.item.played = confirmed;
        detail.item.positionTicks = 0;
        if (episodic) {
          episodes = episodes.map((ep) => ({ ...ep, played: confirmed, positionTicks: 0 }));
          if (episodeDetail) {
            episodeDetail.item.played = confirmed;
            episodeDetail.item.positionTicks = 0;
          }
        }
      } else if (key === 'isFavorite') {
        detail.item.isFavorite = await emby.toggleFavorite(id, !detail.item.isFavorite);
      } else {
        const resetTargetId = epTarget ? epTarget.id : id;
        await emby.resetProgress(resetTargetId);
        if (epTarget) {
          episodes = episodes.map((ep) =>
            ep.id === epTarget.id ? { ...ep, positionTicks: 0 } : ep,
          );
          if (episodeDetail?.item.id === epTarget.id) {
            episodeDetail.item.positionTicks = 0;
          }
        } else {
          detail.item.positionTicks = 0;
        }
      }
      mediaCache.invalidateItem(sid, id);
      if (epTarget && epTarget.id !== id) mediaCache.invalidateItem(sid, epTarget.id);
      void sessionStore.refresh();
    } catch (err) {
      actionError = errorMessage(err);
    } finally {
      busy = false;
    }
  }

  function selectSource(nextSource: MediaSourceInfo) {
    sourceId = nextSource.id;
    audio = undefined;
    sub = undefined;
  }

  function selectTrack(isAudio: boolean, index?: number) {
    if (isAudio) audio = index;
    else sub = index;
  }
</script>

<div class="detail-page">
  <PageHeader
    title={item.name}
    transparent
    {scrolled}
    onBack={() => router.back()}
  >
    {#snippet leading()}
      <IconButton
        variant={scrolled ? 'toolbar' : 'overlay'}
        label="服务器首页"
        onclick={() => router.openServerHome(currentServerId)}
      >
        <Icon name="home" size={15} />
      </IconButton>
    {/snippet}

    {#snippet actions()}
      <IconButton
        variant={scrolled ? 'toolbar' : 'overlay'}
        label="在服务器中搜索"
        onclick={() => router.selectTab('search')}
      >
        <Icon name="search" size={15} />
      </IconButton>

      <Popover.Root bind:open={moreOpen}>
        <Popover.Trigger
          class={`ui-icon-btn no-drag ${scrolled ? 'v-toolbar' : 'v-overlay'}`}
          style="width:32px;height:32px;"
          aria-label="更多选项"
          title="更多选项"
        >
          <Icon name="dots" size={16} />
        </Popover.Trigger>
        <Popover.Portal>
          <Popover.Content class="emby-popover" align="end" sideOffset={8}>
            <button
              type="button"
              class="popover-item"
              onclick={() => {
                moreOpen = false;
                uiStore.openLinePicker(currentServerId);
              }}
            >
              切换服务器线路
            </button>
            <button
              type="button"
              class="popover-item"
              disabled={!detail || busy}
              onclick={() => void mutateState('positionTicks')}
            >
              重置观看进度
            </button>
          </Popover.Content>
        </Popover.Portal>
      </Popover.Root>
    {/snippet}
  </PageHeader>

  <div class="detail-scroll app-scroll" onscroll={(e) => (scrolled = e.currentTarget.scrollTop > 220)}>
    <DetailHero
      {item}
      {detail}
      {target}
      {sources}
      selectedSource={source}
      {audioTracks}
      {subTracks}
      selectedAudio={audio}
      selectedSub={sub}
      {specLine}
      {playable}
      {busy}
      onPlay={(fromBeginning) => void play(fromBeginning)}
      onTogglePlayed={() => void mutateState('played')}
      onToggleFavorite={() => void mutateState('isFavorite')}
      onSelectSource={selectSource}
      onSelectTrack={selectTrack}
    />

    <div class="content">
      {#if failure || actionError}
        <ErrorBanner
          message={failure || actionError}
          onRetry={() => {
            actionError = '';
            mediaCache.detail.delete(`${currentServerId}:${preview.id}`);
            reload++;
          }}
        />
      {/if}

      {#if seasonError}
        <ErrorBanner message={'季列表读取失败：' + seasonError} onRetry={() => seasonRetry++} />
      {:else if seasonBusy && !seasons.length}
        <StateView kind="loading" title="正在读取季列表…" compact />
      {/if}
      {#if (series && seasons.length) || season}
        <EpisodeStrip
          {seasons}
          selectedSeasonId={seasonId}
          {episodes}
          selectedEpisodeId={epId}
          loading={episodeLoading}
          showSeasonPicker={series && Boolean(detail)}
          onSelectSeason={(v) => (seasonId = v)}
          onSelectEpisode={(id) => (epId = id)}
          onPlayEpisode={(ep) => void play(false, ep)}
        />
      {/if}
      {#if episodeError}
        <ErrorBanner message={'剧集列表读取失败：' + episodeError} onRetry={() => episodeRetry++} />
      {/if}
      {#if trackError || episodeDetail?.peopleError}
        <ErrorBanner message={trackError || ('本集演职人员读取不完整：' + episodeDetail?.peopleError)} onRetry={() => {
          mediaCache.detail.delete(`${currentServerId}:${epId}:season:${seasonId}`);
          trackRetry++;
        }} />
      {/if}

      {#if people.length}
        <MediaShelf title="演职人员" gap={15}>
          {#each people as person, idx ((person.id || person.name) + ':' + (person.role || '') + ':' + idx)}
            <CastCard {person} onclick={(p) => openSubject(p, 'person')} />
          {/each}
        </MediaShelf>
      {/if}

      {#if episodePeople.length}
        <MediaShelf title="本集演职人员" gap={15}>
          {#each episodePeople as person, idx ((person.id || person.name) + ':' + (person.role || '') + ':' + idx)}
            <CastCard {person} onclick={(p) => openSubject(p, 'person')} />
          {/each}
        </MediaShelf>
      {/if}

      {#if creditsError}
        <ErrorBanner
          message={`演职人员资料读取不完整：${creditsError}`}
          onRetry={() => creditsRetry++}
        />
      {:else if creditsBusy && !people.length}
        <StateView kind="loading" title="正在读取演职人员…" compact />
      {:else if detail && !people.length && !episodePeople.length && ['Movie', 'Series', 'Season', 'Episode'].includes(item.type)}
        <section>
          <h2>演职人员</h2>
          <p class="empty-note">服务器暂无演职人员资料</p>
        </section>
      {/if}

      {#if item.type === 'Person'}
        <section>
          <h2>相关作品</h2>
          {#if worksBusy}
            <StateView kind="loading" title="正在读取作品…" compact />
          {:else if worksError}
            <StateView kind="error" title="无法读取作品" description={worksError} actionLabel="重试" compact onAction={() => worksRetry++} />
          {:else if works.length}
            <div class="works-grid">
              {#each works as work (mediaKey(work))}
                <PosterCard item={work} fluid onOpen={openWork} />
              {/each}
            </div>
          {:else}
            <StateView kind="empty" icon="film" title="此服务器暂无相关作品" compact />
          {/if}
        </section>
      {:else if detail}
        <MediaSpecsPanel
          {specs}
          {audioTracks}
          {subTracks}
          fallbackAudioCodec={item.audioCodec}
        />
      {/if}

      {#if detail}
        <DetailExtras {detail} {overview} serverId={currentServerId} onOpenItem={openWork} onOpenStudio={(studio) => openSubject(studio, 'studio')} />
      {/if}
    </div>
  </div>
</div>

<RelatedWorksModal
  bind:open={sheetOpen}
  title={selectedSubject ? `${selectedSubject.name}的作品` : '相关作品'}
  {works}
  busy={worksBusy}
  error={worksError}
  onRetry={() => worksRetry++}
  onSelectWork={openWork}
  onRestoreFocus={() => castTrigger}
/>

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

  @media (max-width: 639px) {
    .detail-scroll {
      padding-bottom: var(--mobile-nav-height);
    }
  }

  .content {
    padding: 28px var(--page-pad-x) 48px;
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 28px;
  }

  .content > * {
    min-width: 0;
  }

  h2 {
    font-size: 17px;
    font-weight: 700;
    letter-spacing: -0.02em;
    color: var(--ink-1);
  }

  .empty-note {
    margin-top: 8px;
    color: var(--ink-2);
    font-size: 13px;
  }

  .works-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(130px, 100%), 1fr));
    gap: 18px 14px;
    margin-top: 14px;
  }
</style>
