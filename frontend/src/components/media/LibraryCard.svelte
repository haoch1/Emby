<script lang="ts">
  import type { LibraryView } from '../../lib/api/types';
  import Icon from '../ui/Icon.svelte';

  let {
    library,
    thumbUrl = '',
    count,
    onclick,
  }: {
    library: LibraryView;
    thumbUrl?: string;
    count?: number;
    onclick: () => void;
  } = $props();

  let cover = $derived(library.backdropImageUrl || library.primaryImageUrl || thumbUrl);
  let displayCount = $derived(count ?? library.itemCount);
  let subTag = $derived(
    library.originalTitle && library.originalTitle !== library.name
      ? library.originalTitle
      : library.collectionType === 'tvshows'
        ? 'TV Series'
        : library.collectionType === 'movies'
          ? 'Movies'
          : 'Library',
  );
</script>

<button type="button" class="lib-card" {onclick}>
  {#if cover}
    <img class="lib-bg" src={cover} alt="" loading="lazy" decoding="async" />
  {:else}
    <div class="lib-fallback" aria-hidden="true"></div>
  {/if}
  <div class="lib-scrim" aria-hidden="true"></div>

  {#if displayCount != null}
    <span class="lib-count smoked-badge tnum">{displayCount}</span>
  {/if}

  <div class="lib-info">
    <span class="lib-name">{library.name}</span>
    <span class="lib-tag">
      <Icon name="arrow-up-right" size={10} strokeWidth={2.2} />
      <span>{subTag}</span>
    </span>
  </div>
</button>

<style>
  .lib-card:focus-visible { outline: 1.5px solid var(--focus-border); outline-offset: 2px; border-radius: var(--radius-lib); }
  @media (prefers-reduced-motion: reduce) {
    .lib-card, .lib-card img { transition: none; }
  }
  .lib-card {
    position: relative;
    display: block;
    width: 228px;
    aspect-ratio: 16 / 9;
    flex-shrink: 0;
    border-radius: var(--radius-lib);
    overflow: hidden;
    background: #1B1D24;
    border: 0;
    box-shadow: var(--media-shadow);
    transform: translateZ(0);
    text-align: left;
    transition:
      transform 220ms var(--ease-spring),
      box-shadow 220ms var(--ease-out);
  }

  .lib-card:hover {
    transform: translateY(-2px);
    box-shadow: var(--media-shadow-hover);
  }

  .lib-card:active {
    transform: scale(0.975);
  }

  .lib-bg,
  .lib-fallback {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
    transition: transform 420ms var(--ease-out);
  }

  .lib-card:hover .lib-bg {
    transform: scale(1.04);
  }

  .lib-fallback {
    background: linear-gradient(135deg, #272B36 0%, #14161D 100%);
  }

  .lib-scrim {
    position: absolute;
    inset: 0;
    background: linear-gradient(
      95deg,
      rgba(10, 11, 14, 0.78) 0%,
      rgba(10, 11, 14, 0.36) 58%,
      rgba(10, 11, 14, 0.12) 100%
    );
    pointer-events: none;
  }

  .lib-count {
    position: absolute;
    top: 9px;
    right: 9px;
    z-index: 2;
    font-size: 11px;
    padding: 2.5px 8px;
    border-radius: 7px;
  }

  .lib-info {
    position: absolute;
    left: 14px;
    right: 14px;
    bottom: 14px;
    z-index: 2;
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 5px;
  }

  .lib-name {
    font-size: 15.5px;
    font-weight: 750;
    letter-spacing: -0.015em;
    color: #FFFFFF;
    line-height: 1.15;
    text-shadow: 0 2px 8px rgba(0, 0, 0, 0.45);
  }

  .lib-tag {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    padding: 2px 7px;
    border-radius: 5px;
    background: rgba(0, 0, 0, 0.42);
    border: 0.5px solid rgba(255, 255, 255, 0.14);
    color: rgba(255, 255, 255, 0.84);
    font-size: 10px;
    font-weight: 600;
    backdrop-filter: blur(6px);
  }
</style>
