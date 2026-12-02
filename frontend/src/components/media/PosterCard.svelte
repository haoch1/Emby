<script lang="ts">
  import type { MediaItem } from '../../lib/api/types';
  import { themeStore } from '../../lib/stores/theme.svelte';
  import { mediaTitle, progressPercent, resolutionTag } from '../../lib/utils/format';
  import Icon from '../ui/Icon.svelte';

  let {
    item,
    width = 156,
    fluid = false,
    badge = '',
    onOpen,
  }: {
    item: MediaItem;
    width?: number;
    fluid?: boolean;
    badge?: string;
    onOpen: (item: MediaItem) => void;
  } = $props();

  let title = $derived(mediaTitle(item));
  let rating = $derived(item.tmdbRating || item.communityRating);
  let pct = $derived(progressPercent(item));
  let resTag = $derived(badge || resolutionTag(item));
  let showUnplayed = $derived(themeStore.prefs.showUnplayedBadges && !item.played);
</script>

<button
  type="button"
  class="poster-card"
  class:fluid
  style={fluid ? undefined : `width:calc(${width}px * var(--poster-scale, 1));`}
  onclick={() => onOpen(item)}
>
  <div class="poster-frame">
    {#if item.primaryImageUrl || item.backdropImageUrl}
      <img
        src={item.primaryImageUrl || item.backdropImageUrl}
        alt=""
        loading="lazy"
        decoding="async"
      />
    {:else}
      <div class="poster-fallback">
        <span>{title}</span>
      </div>
    {/if}

    {#if resTag}
      <span class="poster-top-left smoked-badge">{resTag}</span>
    {/if}

    <div class="poster-top-right">
      {#if item.played}
        <span class="watched-dot" title="已观看">
          <Icon name="check" size={11} strokeWidth={2.4} />
        </span>
      {:else if showUnplayed}
        <span class="unplayed-pill tnum">{item.unplayedCount && item.unplayedCount > 1 ? item.unplayedCount : '未看'}</span>
      {/if}
    </div>

    <div class="poster-bottom-row">
      <div class="poster-bottom-left">
        {#if themeStore.prefs.showRatingBadges && rating && rating > 0}
          <span class="smoked-badge rating-chip tnum">
            <Icon name="star" size={9.5} filled />
            <span>{rating.toFixed(1)}</span>
          </span>
        {/if}
      </div>

      {#if item.isFavorite}
        <span class="fav-dot" aria-label="已收藏">
          <Icon name="heart" size={10.5} filled />
        </span>
      {/if}
    </div>

    {#if pct > 0 && pct < 98 && !item.played}
      <div class="poster-progress" aria-hidden="true">
        <div class="poster-progress-fill" style={`width:${pct}%;`}></div>
      </div>
    {/if}
  </div>

  <div class="poster-meta">
    <div class="poster-title">{title}</div>
    <div class="poster-sub tnum">
      {item.year || ''}
    </div>
  </div>
</button>

<style>
  .poster-card:focus-visible { outline: 1.5px solid var(--focus-border); outline-offset: 2px; border-radius: var(--radius-poster); }
  @media (prefers-reduced-motion: reduce) {
    .poster-card, .poster-card img, .poster-frame { transition: none; }
  }
  .poster-card {
    min-width: 0;
    max-width: 100%;
    display: flex;
    flex-direction: column;
    gap: 7px;
    flex-shrink: 0;
    text-align: left;
  }

  .poster-card.fluid {
    width: 100%;
    flex-shrink: 1;
  }

  .poster-frame {
    position: relative;
    width: 100%;
    aspect-ratio: 2 / 3;
    border-radius: var(--radius-poster);
    overflow: hidden;
    background: #17181E;
    border: 0;
    box-shadow: var(--media-shadow);
    transform: translateZ(0);
    transition:
      transform 220ms var(--ease-spring),
      box-shadow 220ms var(--ease-out);
  }

  .poster-card:hover .poster-frame {
    transform: translateY(-3px);
    box-shadow: var(--media-shadow-hover);
  }

  .poster-card:active .poster-frame { transform: scale(0.97); }

  .poster-frame img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    transition: transform 420ms var(--ease-out);
  }

  .poster-card:hover .poster-frame img {
    transform: scale(1.035);
  }

  .poster-fallback {
    width: 100%;
    height: 100%;
    display: grid;
    place-items: center;
    padding: 14px;
    text-align: center;
    background: linear-gradient(150deg, #252834 0%, #14161D 100%);
    color: rgba(255, 255, 255, 0.78);
    font-size: 13px;
    font-weight: 600;
  }

  .poster-top-left {
    position: absolute;
    top: 7px;
    left: 7px;
    z-index: 2;
    font-size: 9.5px;
    padding: 2px 6px;
  }

  .poster-top-right {
    position: absolute;
    top: 7px;
    right: 7px;
    z-index: 2;
  }

  .watched-dot {
    display: inline-grid;
    place-items: center;
    width: 20px;
    height: 20px;
    border-radius: 50%;
    background: var(--badge-smoked-bg);
    border: 1px solid var(--badge-smoked-border);
    color: #FFFFFF;
    backdrop-filter: blur(6px);
  }

  .unplayed-pill {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-width: 20px;
    height: 20px;
    padding: 0 6px;
    border-radius: var(--radius-pill);
    background: var(--accent);
    color: var(--accent-fg);
    font-size: 10.5px;
    font-weight: 700;
    box-shadow: 0 2px 6px rgba(0, 0, 0, 0.28);
  }

  .poster-bottom-row {
    position: absolute;
    left: 7px;
    right: 7px;
    bottom: 9px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 4px;
    z-index: 2;
  }

  .poster-bottom-left {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }

  .rating-chip {
    color: #FFFFFF;
    padding: 2px 6px;
    font-size: 10px;
  }

  .rating-chip span {
    color: #FFFFFF;
  }



  .fav-dot {
    display: inline-grid;
    place-items: center;
    width: 20px;
    height: 20px;
    border-radius: 50%;
    background: rgba(0, 0, 0, 0.56);
    color: #FB7185;
    backdrop-filter: blur(6px);
  }

  .poster-progress {
    position: absolute;
    left: 8px;
    right: 8px;
    bottom: 4px;
    height: 3px;
    border-radius: var(--radius-pill);
    background: rgba(255, 255, 255, 0.28);
    overflow: hidden;
    z-index: 3;
  }

  .poster-progress-fill {
    height: 100%;
    border-radius: var(--radius-pill);
    background: var(--overlay-progress-fill);
  }

  .poster-meta {
    padding: 0 2px;
  }

  .poster-title {
    font-size: 13.5px;
    font-weight: 650;
    color: var(--ink-1);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .poster-sub {
    margin-top: 2px;
    font-size: 11.5px;
    color: var(--ink-2);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
</style>
