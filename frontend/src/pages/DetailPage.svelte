<script lang="ts">
  import { Popover } from 'bits-ui';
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
  import { durationLabel, formatBitrate, formatBytes, formatDateCN } from '../lib/utils/format';
  import DetailHero from '../components/detail/DetailHero.svelte';
  import EpisodeStrip from '../components/detail/EpisodeStrip.svelte';
  import MediaSpecsPanel from '../components/detail/MediaSpecsPanel.svelte';
  import PersonWorksModal from '../components/detail/PersonWorksModal.svelte';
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
  let episodeDetail = $state<MediaDetail | null>(null);
  let failure = $state('');
  let episodeError = $state('');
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
  let selectedPerson = $state<PersonInfo | null>(null);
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
        !(detail?.people ?? []).some(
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
      detail = cached.value;
      if (cached.value.item.type === 'Season') seasonId = cached.value.item.id;
      else if (!cached.value.seasons?.some((s) => s.id === seasonId)) {
        seasonId = cached.value.seasons?.[0]?.id ?? '';
      }
    } else if (detail?.item.id !== id) {
      detail = null;
    }
    emby
      .getItemDetail(id)
      .then((result) => {
        if (!current) return;
        mediaCache.detail.set(cacheKey, result);
        detail = result;
        if (result.item.type === 'Season') seasonId = result.item.id;
        else if (!result.seasons?.some((s) => s.id === seasonId)) {
          seasonId = result.seasons?.[0]?.id ?? '';
        }
      })
      .catch((err) => {
        if (current) failure = errorMessage(err);
      });
    return () => {
      current = false;
    };
  });

  $effect(() => {
    const id = seasonId;
    const seriesId = series ? preview.id : item.seriesId;
    const sid = currentServerId;
    void reload;
    if (!id || !seriesId) return;
    const epKey = `${sid}:${seriesId}:${id}`;
    let current = true;
    episodeError = '';
    const cached = mediaCache.episodes.peek(epKey);
    if (cached) {
      episodes = cached.value;
      if (!epId || !cached.value.some((e) => e.id === epId)) {
        epId =
          (episodes.find((e) => !e.played && e.positionTicks) ??
            episodes.find((e) => !e.played) ??
            episodes[0])?.id ?? '';
      }
      episodeLoading = false;
    } else {
      episodes = [];
      epId = '';
      episodeLoading = true;
    }
    emby
      .getEpisodes(seriesId, id)
      .then((rows) => {
        if (!current) return;
        const list = rows ?? [];
        mediaCache.episodes.set(epKey, list);
        episodes = list;
        if (!epId || !list.some((e) => e.id === epId)) {
          epId =
            (episodes.find((e) => !e.played && e.positionTicks) ??
              episodes.find((e) => !e.played) ??
              episodes[0])?.id ?? '';
        }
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
    const sid = currentServerId;
    void reload;
    let current = true;
    sourceId = '';
    audio = undefined;
    sub = undefined;
    if (id) {
      const epDetailKey = `${sid}:${id}`;
      const cached = mediaCache.detail.peek(epDetailKey);
      episodeDetail = cached ? cached.value : null;
      emby
        .getEpisodeDetail(id)
        .then((d) => {
          if (current) {
            mediaCache.detail.set(epDetailKey, d);
            episodeDetail = d;
          }
        })
        .catch((err) => {
          if (current) episodeError = errorMessage(err);
        });
    } else {
      episodeDetail = null;
    }
    return () => {
      current = false;
    };
  });

  $effect(() => {
    const person = sheetOpen ? selectedPerson : item.type === 'Person' ? item : null;
    if (!person?.id) return;
    const sid = currentServerId;
    const pKey = `${sid}:${person.id}`;
    void worksRetry;
    let current = true;
    worksError = '';
    const cached = mediaCache.personItems.peek(pKey);
    if (cached) {
      works = cached.value;
      worksBusy = false;
    } else {
      works = [];
      worksBusy = true;
    }
    emby
      .getPersonItems(person.id, 60)
      .then((rows) => {
        if (current) {
          const list = rows ?? [];
          mediaCache.personItems.set(pKey, list);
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

  function openPerson(person: PersonInfo) {
    castTrigger = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    selectedPerson = person;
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
        onclick={() =>
          router.openServerHome(item.serverId || sessionStore.session?.serverId || '')}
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
                uiStore.openLinePicker(item.serverId);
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
      {#if failure || actionError || episodeError || detail?.seasonsError}
        <ErrorBanner
          message={failure || actionError || episodeError || '无法读取季列表：' + detail?.seasonsError}
          onRetry={() => {
            actionError = '';
            episodeError = '';
            reload++;
          }}
        />
      {/if}

      {#if (series && detail?.seasons?.length) || season}
        <EpisodeStrip
          seasons={detail?.seasons ?? []}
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

      {#if detail?.people?.length}
        <MediaShelf title="演职人员" gap={15}>
          {#each detail.people as person}
            <CastCard {person} onclick={openPerson} />
          {/each}
        </MediaShelf>
      {/if}

      {#if episodePeople.length}
        <MediaShelf title="本集演职人员" gap={15}>
          {#each episodePeople as person}
            <CastCard {person} onclick={openPerson} />
          {/each}
        </MediaShelf>
      {/if}

      {#if detail?.peopleError}
        <ErrorBanner
          message={`演职人员资料读取不完整：${detail.peopleError}`}
          onRetry={() => reload++}
        />
      {:else if detail && !detail.people.length && !episodePeople.length && ['Movie', 'Series', 'Season', 'Episode'].includes(item.type)}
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
              {#each works as work (work.id)}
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

      {#if detail?.similar?.length}
        <MediaShelf title="更多类似" gap={15}>
          {#each detail.similar as related (related.id)}
            <PosterCard item={related} onOpen={(i) => router.openDetail(i)} />
          {/each}
        </MediaShelf>
      {/if}
    </div>
  </div>
</div>

<PersonWorksModal
  bind:open={sheetOpen}
  person={selectedPerson}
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
