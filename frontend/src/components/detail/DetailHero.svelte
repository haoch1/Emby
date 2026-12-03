<script lang="ts">
  import { Popover } from 'bits-ui';
  import type {
    MediaDetail,
    MediaItem,
    MediaSourceInfo,
    MediaStream,
  } from '../../lib/api';
  import { preferencesStore } from '../../lib/stores/preferences.svelte';
  import { clockTime } from '../../lib/utils/format';
  import Icon, { type IconName } from '../ui/Icon.svelte';
  import RatingBadges from '../ui/RatingBadges.svelte';

  let {
    item,
    detail,
    target,
    sources,
    selectedSource,
    audioTracks,
    subTracks,
    selectedAudio,
    selectedSub,
    specLine,
    playable,
    busy,
    onPlay,
    onTogglePlayed,
    onToggleFavorite,
    onSelectSource,
    onSelectTrack,
  }: {
    item: MediaItem;
    detail: MediaDetail | null;
    target: MediaItem | undefined;
    sources: MediaSourceInfo[];
    selectedSource: MediaSourceInfo | undefined;
    audioTracks: MediaStream[];
    subTracks: MediaStream[];
    selectedAudio: number | undefined;
    selectedSub: number | undefined;
    specLine: string;
    playable: boolean;
    busy: boolean;
    onPlay: (fromBeginning?: boolean) => void;
    onTogglePlayed: () => void;
    onToggleFavorite: () => void;
    onSelectSource: (source: MediaSourceInfo) => void;
    onSelectTrack: (isAudio: boolean, index?: number) => void;
  } = $props();

  let logoFailed = $state(false);
  let expanded = $state(false);
  let heartChanges = $state(0);
  let versionOpen = $state(false);
  let audioOpen = $state(false);
  let subOpen = $state(false);
  let trackQuery = $state('');

  $effect(() => {
    void versionOpen;
    void audioOpen;
    void subOpen;
    trackQuery = '';
  });

  let lastFav: boolean | undefined;
  $effect(() => {
    const current = Boolean(item.isFavorite);
    if (lastFav !== undefined && lastFav !== current) {
      heartChanges += 1;
    }
    lastFav = current;
  });

  $effect(() => {
    void item.id;
    logoFailed = false;
    expanded = false;
  });

  let image = $derived(item.backdropImageUrl || item.thumbImageUrl || item.primaryImageUrl);

  const selectors: ReadonlyArray<{ label: string; key: 'source' | 'audio' | 'sub'; icon: IconName }> = [
    { label: '媒体版本', key: 'source', icon: 'film' },
    { label: '音频轨道', key: 'audio', icon: 'audio' },
    { label: '字幕轨道', key: 'sub', icon: 'subtitles' },
  ];

  function closeMenus() {
    versionOpen = false;
    audioOpen = false;
    subOpen = false;
  }
</script>

<section class="hero">
  <div class="backdrop">
    {#if image}
      <img src={image} alt="" fetchpriority="high" />
    {/if}
  </div>

  <div class="hero-grid">
    <div class="identity">
      {#if item.logoImageUrl && !logoFailed}
        <img class="logo" src={item.logoImageUrl} alt={item.name} onerror={() => (logoFailed = true)} />
      {:else}
        <h1>{item.name}</h1>
      {/if}

      {#if item.type !== 'Person'}
        <div class="action-row">
          <button
            type="button"
            class="hero-circle-btn"
            disabled={!playable}
            aria-label="从头播放"
            title="从头播放"
            onclick={() => onPlay(true)}
          >
            <Icon name="restart" size={17} />
          </button>

          <button
            type="button"
            class="hero-circle-btn"
            class:active={Boolean(item.played)}
            disabled={!detail || busy}
            aria-label={item.played ? '标为未看' : '标为已看'}
            title={item.played ? '标为未看' : '标为已看'}
            onclick={onTogglePlayed}
          >
            <Icon name="check" size={17} strokeWidth={2.15} />
          </button>

          <button
            type="button"
            class="hero-circle-btn favorite"
            class:saved={item.isFavorite}
            aria-label={item.isFavorite ? '取消收藏' : '收藏'}
            title={item.isFavorite ? '取消收藏' : '收藏'}
            aria-pressed={Boolean(item.isFavorite)}
            disabled={!detail || busy}
            onclick={onToggleFavorite}
          >
            {#key heartChanges}
              <span class:pop={heartChanges > 0}>
                <Icon name="heart" size={17} filled={Boolean(item.isFavorite)} />
              </span>
            {/key}
          </button>

          {#snippet trackMenu(selector: (typeof selectors)[number])}
            <Popover.Trigger
              class="hero-circle-btn track"
              aria-label={selector.label}
              title={selector.label}
            >
              <Icon name={selector.icon} size={17} />
            </Popover.Trigger>
            <Popover.Portal>
              <Popover.Content class="emby-popover track-popover" align="start" sideOffset={7}>
                <div class="popover-heading">{selector.label}</div>
                {#if selector.key === 'source'}
                  <div class="track-list app-scroll">
                    {#each sources as s (s.id)}
                      <button
                        type="button"
                        class="popover-item"
                        class:selected={s.id === selectedSource?.id}
                        onclick={() => {
                          closeMenus();
                          onSelectSource(s);
                        }}
                      >
                        <span title={s.name}>{s.name}</span>
                        {#if s.id === selectedSource?.id}
                          <Icon name="check" size={13} strokeWidth={2.2} />
                        {/if}
                      </button>
                    {:else}
                      <span class="option-empty">暂无可选版本</span>
                    {/each}
                  </div>
                {:else}
                  {@const isAudio = selector.key === 'audio'}
                  {@const current = isAudio ? selectedAudio : selectedSub}
                  {@const allTracks = isAudio ? audioTracks : subTracks}
                  {@const needle = trackQuery.trim().toLowerCase()}
                  {@const visibleTracks = needle
                    ? allTracks.filter((st) =>
                        [st.displayTitle, st.title, st.language, st.codec]
                          .filter(Boolean)
                          .join(' ')
                          .toLowerCase()
                          .includes(needle),
                      )
                    : allTracks}
                  {#if allTracks.length >= 12}
                    <input
                      type="search"
                      class="track-filter"
                      placeholder={isAudio ? '筛选音频轨道…' : '筛选字幕轨道…'}
                      aria-label={isAudio ? '筛选音频轨道' : '筛选字幕轨道'}
                      bind:value={trackQuery}
                    />
                  {/if}
                  <div class="track-list app-scroll">
                    {#if !needle}
                      <button
                        type="button"
                        class="popover-item"
                        class:selected={current === undefined}
                        onclick={() => {
                          closeMenus();
                          onSelectTrack(isAudio);
                        }}
                      >
                        <span>自动</span>
                        {#if current === undefined}
                          <Icon name="check" size={13} strokeWidth={2.2} />
                        {/if}
                      </button>
                      {#if !isAudio}
                        <button
                          type="button"
                          class="popover-item"
                          class:selected={selectedSub === -2}
                          onclick={() => {
                            closeMenus();
                            onSelectTrack(false, -2);
                          }}
                        >
                          <span>关闭字幕</span>
                          {#if selectedSub === -2}
                            <Icon name="check" size={13} strokeWidth={2.2} />
                          {/if}
                        </button>
                      {/if}
                    {/if}
                    {#each visibleTracks as stream (stream.index)}
                      {@const label =
                        stream.displayTitle || stream.title || stream.language || stream.codec || `轨道 ${stream.index}`}
                      <button
                        type="button"
                        class="popover-item"
                        class:selected={current === stream.index}
                        onclick={() => {
                          closeMenus();
                          onSelectTrack(isAudio, stream.index);
                        }}
                      >
                        <span title={label}>{label}</span>
                        {#if current === stream.index}
                          <Icon name="check" size={13} strokeWidth={2.2} />
                        {/if}
                      </button>
                    {:else}
                      {#if needle}
                        <span class="option-empty">没有匹配的轨道</span>
                      {/if}
                    {/each}
                  </div>
                {/if}
              </Popover.Content>
            </Popover.Portal>
          {/snippet}

          <Popover.Root bind:open={versionOpen}>{@render trackMenu(selectors[0])}</Popover.Root>
          <Popover.Root bind:open={audioOpen}>{@render trackMenu(selectors[1])}</Popover.Root>
          <Popover.Root bind:open={subOpen}>{@render trackMenu(selectors[2])}</Popover.Root>
        </div>

        <button type="button" class="play-cta" disabled={!playable} onclick={() => onPlay()}>
          <Icon name="play" size={14} filled />
          <span>
            {target?.positionTicks && !target.played
              ? '继续播放 ' + clockTime(target.positionTicks / 10_000_000)
              : '立即播放'}
          </span>
        </button>
      {/if}
    </div>

    <div class="description">
      {#if preferencesStore.prefs.showRatingBadges}
        <RatingBadges {item} />
      {/if}
      {#if item.genres?.length}
        <div class="genres">{item.genres.join(' · ')}</div>
      {/if}
      {#if specLine}
        <p class="spec-line tnum">{specLine}</p>
      {/if}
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

<style>
  .hero {
    position: relative;
    isolation: isolate;
    padding: clamp(190px, 30vh, 320px) var(--page-pad-x) 0;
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
    background: linear-gradient(180deg, rgba(0, 0, 0, 0.30) 0%, transparent 100%);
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
    grid-template-columns: minmax(270px, 0.9fr) minmax(240px, 1.1fr);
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
    font-family: var(--font-display);
    font-size: clamp(26px, 3.1vw, 42px);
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

  :global(.hero-circle-btn) {
    position: relative;
    display: inline-grid;
    place-items: center;
    width: 38px;
    height: 38px;
    border-radius: var(--r-pill);
    background: var(--glass-bg);
    border: 1px solid var(--border);
    color: var(--ink-1);
    box-shadow: var(--shadow-sm);
    flex-shrink: 0;
    transition:
      background-color var(--dur-fast) var(--ease-out),
      border-color var(--dur-fast) var(--ease-out),
      transform var(--dur-fast) var(--ease-spring);
  }

  :global(.hero-circle-btn:hover:not([disabled])) {
    background: var(--glass-bg-hover);
    border-color: var(--border-strong);
    transform: scale(1.05);
  }

  :global(.hero-circle-btn:active:not([disabled])) {
    transform: scale(0.95);
  }

  :global(.hero-circle-btn.active) {
    background: var(--accent);
    color: var(--accent-fg);
    border-color: transparent;
  }

  :global(.hero-circle-btn.active:hover:not([disabled])) {
    background: var(--accent);
    color: var(--accent-fg);
    border-color: transparent;
    filter: brightness(0.94);
  }

  :global(.track-popover) {
    max-width: min(320px, calc(100vw - 24px));
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .track-filter {
    width: 100%;
    height: 30px;
    margin: 2px 0 4px;
    padding: 0 10px;
    border-radius: var(--r-sm);
    border: 1px solid var(--border);
    background: var(--field-bg);
    color: var(--ink-1);
    font-size: 12px;
    font-weight: 550;
  }

  .track-list {
    max-height: min(300px, 48vh);
    display: flex;
    flex-direction: column;
    gap: 1px;
  }

  .track-list :global(.popover-item span) {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  :global(.hero-circle-btn.favorite.saved),
  :global(.hero-circle-btn.favorite.saved:hover:not([disabled])) {
    background: rgba(255, 255, 255, 0.96);
    color: var(--status-favorite);
    border-color: color-mix(in srgb, var(--status-favorite) 26%, transparent);
  }

  :global(.hero-circle-btn.favorite.saved:hover:not([disabled])) {
    border-color: color-mix(in srgb, var(--status-favorite) 40%, transparent);
  }

  :global(html[data-theme="dark"] .hero-circle-btn.favorite.saved),
  :global(html[data-theme="dark"] .hero-circle-btn.favorite.saved:hover:not([disabled])) {
    background: color-mix(in srgb, var(--status-favorite) 22%, transparent);
    border-color: color-mix(in srgb, var(--status-favorite) 42%, transparent);
    color: var(--status-favorite);
  }

  :global(html[data-theme="dark"] .hero-circle-btn.favorite.saved:hover:not([disabled])) {
    background: color-mix(in srgb, var(--status-favorite) 30%, transparent);
    border-color: color-mix(in srgb, var(--status-favorite) 56%, transparent);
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

  .play-cta {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    min-height: 40px;
    padding: 0 22px;
    border-radius: var(--r-pill);
    font-size: 13.5px;
    font-weight: 700;
    color: var(--accent-fg);
    background: var(--accent);
    box-shadow: var(--shadow-md);
    transition:
      transform var(--dur-fast) var(--ease-spring),
      box-shadow var(--dur-fast) var(--ease-out);
  }

  .play-cta:hover:not(:disabled) {
    transform: translateY(-1px) scale(1.015);
    box-shadow: var(--shadow-lg);
  }

  .play-cta:active:not(:disabled) {
    transform: scale(0.97);
  }

  .description {
    display: grid;
    gap: 7px;
    min-width: 0;
  }

  .genres,
  .spec-line {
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

  .option-empty {
    display: block;
    padding: 6px 10px;
    color: var(--ink-2);
    font-size: 12px;
  }

  @media (max-width: 760px) {
    .hero {
      padding-top: clamp(160px, 28vh, 230px);
    }

    .hero-grid {
      grid-template-columns: 1fr;
      gap: 18px;
    }

    .logo {
      height: 58px;
    }
  }
</style>
