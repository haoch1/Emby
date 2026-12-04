<script lang="ts">
  import { cardArtwork } from '../../lib/utils/cardArtwork.svelte';
  import type { MediaItem } from '../../lib/api/types';
  import { episodeCode, mediaTitle, progressPercent, remainingDurationLabel } from '../../lib/utils/format';
  import Icon from '../ui/Icon.svelte';

  let {
    item,
    width = 264,
    fluid = false,
    eager = false,
    onOpen,
  }: {
    item: MediaItem;
    width?: number;
    fluid?: boolean;
    eager?: boolean;
    onOpen: (item: MediaItem) => void;
  } = $props();

  let title = $derived(mediaTitle(item));
  let epCode = $derived(episodeCode(item));
  let pct = $derived(progressPercent(item));
  let remain = $derived(remainingDurationLabel(item));
  let subtitle = $derived(
    item.type === 'Episode'
      ? [epCode, item.name].filter(Boolean).join(' · ')
      : [item.year ? String(item.year) : '', item.genres?.slice(0, 2).join(' · ')]
          .filter(Boolean)
          .join(' · '),
  );
  const thumb = cardArtwork(() => [item.thumbImageUrl, item.backdropImageUrl, item.primaryImageUrl], 720);
</script>

<button
  type="button"
  class="land-card"
  class:fluid
  style={fluid ? undefined : `width:${width}px;`}
  onclick={() => onOpen(item)}
>
  <div class="land-thumb">
    {#if thumb.src}
      <img src={thumb.src} alt="" loading={eager ? 'eager' : 'lazy'} decoding="async" onerror={thumb.onerror} />
    {:else}
      <div class="land-placeholder" aria-hidden="true"></div>
    {/if}

    {#if pct > 0}
      <div class="land-scrim" aria-hidden="true"></div>
    {/if}

    {#if remain}
      <span class="land-top-right smoked-badge smoked-pill tnum">剩余 {remain}</span>
    {/if}

    {#if pct > 0}
      <div class="land-progress" aria-hidden="true">
        <div class="land-progress-fill" style={`width:${pct}%;`}></div>
      </div>
    {/if}
  </div>

  <div class="land-meta">
    <div class="land-texts">
      <div class="land-title">{title}</div>
      {#if subtitle}
        <div class="land-sub">{subtitle}</div>
      {/if}
    </div>
    <span class="land-info-icon" aria-hidden="true">
      <Icon name="info" size={14} />
    </span>
  </div>
</button>

<style>
  .land-card:focus-visible {
    outline: 1.5px solid var(--focus-border);
    outline-offset: 2px;
    border-radius: var(--r-md);
  }

  .land-card {
    min-width: 0;
    max-width: 100%;
    display: flex;
    flex-direction: column;
    gap: 7px;
    flex-shrink: 0;
    text-align: left;
  }

  .land-card.fluid {
    width: 100%;
    flex-shrink: 1;
  }

  .land-thumb {
    position: relative;
    width: 100%;
    aspect-ratio: 16 / 9;
    border-radius: var(--r-md);
    overflow: hidden;
    background: #171920;
    box-shadow: var(--media-shadow);
    transform: translateZ(0);
    transition:
      transform var(--dur-med) var(--ease-spring),
      box-shadow var(--dur-med) var(--ease-out);
  }

  .land-card:hover .land-thumb {
    transform: translateY(-2px);
    box-shadow: var(--media-shadow-hover);
  }

  .land-card:active .land-thumb {
    transform: scale(0.975);
  }

  .land-thumb img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    transition: transform 380ms var(--ease-out);
  }

  .land-card:hover .land-thumb img {
    transform: scale(1.03);
  }

  .land-placeholder {
    width: 100%;
    height: 100%;
    background: linear-gradient(135deg, #232631 0%, #14161D 100%);
  }

  .land-scrim {
    position: absolute;
    inset: 0;
    background: linear-gradient(
      to top,
      rgba(8, 10, 14, 0.52) 0%,
      transparent 40%
    );
    pointer-events: none;
  }

  .land-top-right {
    position: absolute;
    top: 8px;
    right: 8px;
    z-index: 2;
    pointer-events: none;
  }

  .land-progress {
    position: absolute;
    left: 10px;
    right: 10px;
    bottom: 8px;
    height: 3px;
    border-radius: var(--r-pill);
    background: rgba(255, 255, 255, 0.24);
    overflow: hidden;
    z-index: 2;
  }

  .land-progress-fill {
    height: 100%;
    border-radius: var(--r-pill);
    background: #FFFFFF;
  }

  .land-meta {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 8px;
    padding: 0 2px;
  }

  .land-texts {
    min-width: 0;
    flex: 1;
  }

  .land-title {
    font-size: 13.5px;
    font-weight: 650;
    letter-spacing: -0.01em;
    color: var(--ink-1);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .land-sub {
    margin-top: 2px;
    font-size: 11.5px;
    color: var(--ink-2);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .land-info-icon {
    color: var(--ink-3);
    margin-top: 2px;
    flex-shrink: 0;
    opacity: 0.72;
    transition: opacity var(--dur-fast) var(--ease-out), color var(--dur-fast) var(--ease-out);
  }

  .land-card:hover .land-info-icon {
    opacity: 1;
    color: var(--ink-1);
  }
</style>
