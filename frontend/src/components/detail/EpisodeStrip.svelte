<script lang="ts">
  import type { MediaItem } from '../../lib/api';
  import { durationLabel, progressPercent } from '../../lib/utils/format';
  import SelectMenu from '../ui/SelectMenu.svelte';

  let {
    seasons = [],
    selectedSeasonId = '',
    episodes = [],
    selectedEpisodeId = '',
    loading = false,
    showSeasonPicker = false,
    onSelectSeason,
    onSelectEpisode,
    onPlayEpisode,
  }: {
    seasons?: MediaItem[];
    selectedSeasonId?: string;
    episodes: MediaItem[];
    selectedEpisodeId: string;
    loading: boolean;
    showSeasonPicker: boolean;
    onSelectSeason: (seasonId: string) => void;
    onSelectEpisode: (episodeId: string) => void;
    onPlayEpisode: (episode: MediaItem) => void;
  } = $props();
</script>

<section class="episodes-section">
  <div class="section-head">
    <h2>选集</h2>
    {#if showSeasonPicker && seasons.length > 0}
      <SelectMenu
        width="132px"
        size="s"
        ariaLabel="选择季"
        options={seasons.map((s) => ({ value: s.id, label: s.name }))}
        value={selectedSeasonId}
        onchange={onSelectSeason}
      />
    {/if}
  </div>

  <div class="episode-list app-scroll-x">
    {#each episodes as ep, idx (ep.id)}
      {@const pct = progressPercent(ep)}
      <button
        type="button"
        class="episode"
        class:chosen={ep.id === selectedEpisodeId}
        aria-pressed={ep.id === selectedEpisodeId}
        onclick={() => onSelectEpisode(ep.id)}
        ondblclick={() => onPlayEpisode(ep)}
      >
        <div class="still">
          {#if ep.thumbImageUrl || ep.primaryImageUrl || ep.backdropImageUrl}
            <img
              src={ep.thumbImageUrl || ep.primaryImageUrl || ep.backdropImageUrl}
              alt=""
              loading={idx < 4 ? 'eager' : 'lazy'}
              decoding="async"
              onerror={(e) => e.currentTarget.setAttribute('hidden', '')}
            />
          {/if}
          {#if ep.runtimeTicks}
            <span class="still-duration smoked-badge smoked-pill tnum">
              {durationLabel(ep.runtimeTicks)}
            </span>
          {/if}
          {#if pct > 0}
            <i style:width={pct + '%'}></i>
          {/if}
        </div>
        <strong>{ep.episodeNumber ? ep.episodeNumber + '. ' : ''}{ep.name}</strong>
      </button>
    {:else}
      <p class="empty-note">{loading ? '正在读取剧集…' : '本季暂无剧集'}</p>
    {/each}
  </div>
</section>

<style>
  .episodes-section {
    min-width: 0;
  }

  .section-head {
    display: flex;
    gap: 12px;
    align-items: center;
    margin-bottom: 12px;
  }

  h2 {
    font-size: 17px;
    font-weight: 700;
    letter-spacing: -0.02em;
    color: var(--ink-1);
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
    transition: transform var(--dur-fast) var(--ease-spring);
  }

  .episode:hover {
    transform: translateY(-2px);
  }

  .episode:active {
    transform: scale(0.975);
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
    aspect-ratio: 16 / 9;
    border-radius: var(--r-md);
    background: var(--surface-subtle);
    box-shadow: var(--media-shadow);
    overflow: hidden;
    transform: translateZ(0);
    transition: box-shadow var(--dur-fast) var(--ease-out);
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

  .still-duration {
    position: absolute;
    right: 8px;
    top: 8px;
    z-index: 2;
    pointer-events: none;
  }

  .still i {
    position: absolute;
    bottom: 0;
    left: 0;
    height: 3px;
    background: #FFFFFF;
  }

  .empty-note {
    color: var(--ink-2);
    font-size: 13px;
  }

  @media (max-width: 639px) {
    .episode {
      flex-basis: 176px;
    }
  }
</style>
