<script lang="ts">
  import type { MediaItem } from '../../lib/api/types';
  import { preferencesStore } from '../../lib/stores/preferences.svelte';
  import { mediaTitle, progressPercent } from '../../lib/utils/format';
  import { cardArtwork } from '../../lib/utils/cardArtwork.svelte';
  import Icon from '../ui/Icon.svelte';

  let {
    item,
    width = 156,
    fluid = false,
    badge = '',
    eager = false,
    onOpen,
  }: {
    item: MediaItem;
    width?: number;
    fluid?: boolean;
    badge?: string;
    eager?: boolean;
    onOpen: (item: MediaItem) => void;
  } = $props();

  const CONTAINER_TYPES = new Set(['Series', 'Season', 'BoxSet', 'Folder', 'Playlist']);

  let title = $derived(mediaTitle(item));
  const cover = cardArtwork(() => [item.primaryImageUrl, item.thumbImageUrl, item.backdropImageUrl], 480);
  let rating = $derived(item.tmdbRating || item.communityRating);
  let pct = $derived(progressPercent(item));
  let isContainer = $derived(CONTAINER_TYPES.has(item.type));
  let showUnplayedCount = $derived(
    preferencesStore.prefs.showUnplayedBadges &&
      !item.played &&
      isContainer &&
      Boolean(item.unplayedCount && item.unplayedCount > 0),
  );
  let showRating = $derived(preferencesStore.prefs.showRatingBadges && Boolean(rating && rating > 0));
  let hasProgress = $derived(pct > 0 && pct < 98 && !item.played);
</script>

<button
  type="button"
  class="poster-card"
  class:fluid
  style={fluid ? undefined : `width:calc(${width}px * var(--poster-scale, 1));`}
  onclick={() => onOpen(item)}
  data-custom-badge={badge || undefined}
>
  <div class="poster-frame">
    {#if cover.src}
      <img
        src={cover.src}
        alt=""
        loading={eager ? 'eager' : 'lazy'}
        decoding="async"
        onerror={cover.onerror}
      />
    {:else}
      <div class="poster-fallback">
        <span>{title}</span>
      </div>
    {/if}

    {#if item.played || showUnplayedCount}
      <div class="poster-top-right">
        {#if item.played}
          <span class="watched-dot" title="已观看" aria-label="已观看">
            <Icon name="check" size={11} strokeWidth={2.5} />
          </span>
        {:else if showUnplayedCount}
          <span
            class="unplayed-count smoked-badge smoked-pill tnum"
            aria-label={item.type === 'Series' || item.type === 'Season'
              ? `未看 ${item.unplayedCount} 集`
              : `未看 ${item.unplayedCount} 项`}
          >
            {item.unplayedCount}
          </span>
        {/if}
      </div>
    {/if}

    {#if item.isFavorite || showRating}
      <div class="poster-bottom-row" class:has-progress={hasProgress}>
        <div class="poster-bottom-left">
          {#if item.isFavorite}
            <span class="fav-dot" title="已收藏" aria-label="已收藏">
              <Icon name="heart" size={10.5} filled />
            </span>
          {/if}
        </div>

        <div class="poster-bottom-right">
          {#if showRating && rating}
            <span class="smoked-badge smoked-pill rating-chip tnum">
              <span class="rating-star" aria-hidden="true">
                <Icon name="star" size={9.5} filled />
              </span>
              <span>{rating.toFixed(1)}</span>
            </span>
          {/if}
        </div>
      </div>
    {/if}

    {#if hasProgress}
      <div class="poster-progress" aria-hidden="true">
        <div class="poster-progress-fill" style={`width:${pct}%;`}></div>
      </div>
    {/if}
  </div>

  <div class="poster-meta">
    <div class="poster-title" title={title}>{title}</div>
    <div class="poster-sub tnum">{item.year || ''}</div>
  </div>
</button>

<style>
  .poster-card:focus-visible {
    outline: 1.5px solid var(--focus-border);
    outline-offset: 2px;
    border-radius: var(--r-md);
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
    border-radius: var(--r-md);
    overflow: hidden;
    background: #171920;
    box-shadow: var(--media-shadow);
    transform: translateZ(0);
    transition:
      transform var(--dur-med) var(--ease-spring),
      box-shadow var(--dur-med) var(--ease-out);
  }

  .poster-card:hover .poster-frame {
    transform: translateY(-3px);
    box-shadow: var(--media-shadow-hover);
  }

  .poster-card:active .poster-frame {
    transform: scale(0.97);
  }

  .poster-frame img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    transition: transform 380ms var(--ease-out);
  }

  .poster-card:hover .poster-frame img {
    transform: scale(1.03);
  }

  .poster-fallback {
    width: 100%;
    height: 100%;
    display: grid;
    place-items: center;
    padding: 14px;
    text-align: center;
    background: linear-gradient(155deg, #232631 0%, #13151C 100%);
    color: rgba(255, 255, 255, 0.8);
    font-size: 13px;
    font-weight: 600;
  }

  .poster-top-right {
    position: absolute;
    top: 8px;
    right: 8px;
    z-index: 2;
  }

  .watched-dot {
    display: inline-grid;
    place-items: center;
    width: 22px;
    height: 22px;
    border-radius: var(--r-pill);
    background: rgba(255, 255, 255, 0.90);
    box-shadow:
      inset 0 0.5px 0 rgba(255, 255, 255, 0.95),
      0 2px 8px rgba(0, 0, 0, 0.28);
    color: #14171E;
    backdrop-filter: blur(14px) saturate(160%);
    -webkit-backdrop-filter: blur(14px) saturate(160%);
  }

  .unplayed-count {
    min-width: 22px;
    height: 22px;
    padding: 0 6px;
    font-size: 10.5px;
    font-weight: 700;
    background: rgba(255, 255, 255, 0.88);
    color: #14171E;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.26);
  }

  .poster-bottom-row {
    position: absolute;
    left: 8px;
    right: 8px;
    bottom: 8px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 4px;
    z-index: 2;
    pointer-events: none;
    transition: bottom var(--dur-fast) var(--ease-out);
  }

  .poster-bottom-row.has-progress {
    bottom: 14px;
  }

  .poster-bottom-left,
  .poster-bottom-right {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }

  .rating-chip {
    height: 20px;
    padding: 0 7px;
    font-size: 10.5px;
    font-weight: 700;
    gap: 3.5px;
    background: rgba(14, 17, 24, 0.68);
  }

  .rating-star {
    display: inline-grid;
    place-items: center;
    color: #FBBF24;
  }

  .fav-dot {
    display: inline-grid;
    place-items: center;
    width: 20px;
    height: 20px;
    border-radius: var(--r-pill);
    background: var(--badge-smoked-bg);
    box-shadow:
      inset 0 0.5px 0 var(--badge-smoked-highlight),
      0 2px 6px rgba(0, 0, 0, 0.22);
    color: var(--status-favorite);
    backdrop-filter: blur(14px) saturate(160%);
    -webkit-backdrop-filter: blur(14px) saturate(160%);
  }

  .poster-progress {
    position: absolute;
    left: 8px;
    right: 8px;
    bottom: 6px;
    height: 3px;
    border-radius: var(--r-pill);
    background: rgba(255, 255, 255, 0.26);
    overflow: hidden;
    z-index: 3;
  }

  .poster-progress-fill {
    height: 100%;
    border-radius: var(--r-pill);
    background: #FFFFFF;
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
