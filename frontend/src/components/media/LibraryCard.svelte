<script lang="ts">
  import { cardArtwork } from '../../lib/utils/cardArtwork.svelte';
  import type { LibraryView } from '../../lib/api/types';
  import Icon from '../ui/Icon.svelte';

  let {
    library,
    thumbUrl = '',
    count: _count,
    eager = false,
    onclick,
  }: {
    library: LibraryView;
    thumbUrl?: string;
    count?: number;
    eager?: boolean;
    onclick: () => void;
  } = $props();

  const cover = cardArtwork(() => [library.backdropImageUrl, library.primaryImageUrl, thumbUrl], 720);
</script>

<button type="button" class="lib-card" {onclick}>
  <div class="lib-thumb">
    {#if cover.src}
      <img class="lib-bg" src={cover.src} alt="" loading={eager ? 'eager' : 'lazy'} decoding="async" onerror={cover.onerror} />
    {:else}
      <div class="lib-fallback" aria-hidden="true">
        <Icon name="folder" size={26} strokeWidth={1.7} />
      </div>
    {/if}
  </div>

  <div class="lib-name" title={library.name}>{library.name}</div>
</button>

<style>
  .lib-card:focus-visible {
    outline: 1.5px solid var(--focus-border);
    outline-offset: 2px;
    border-radius: var(--r-md);
  }

  .lib-card {
    display: flex;
    flex-direction: column;
    gap: 8px;
    width: 224px;
    flex-shrink: 0;
    text-align: left;
  }

  .lib-thumb {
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

  .lib-card:hover .lib-thumb {
    transform: translateY(-2px);
    box-shadow: var(--media-shadow-hover);
  }

  .lib-card:active .lib-thumb {
    transform: scale(0.975);
  }

  .lib-bg,
  .lib-fallback {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
  }

  .lib-bg {
    object-fit: cover;
    transition: transform 380ms var(--ease-out);
  }

  .lib-card:hover .lib-bg {
    transform: scale(1.035);
  }

  .lib-fallback {
    display: grid;
    place-items: center;
    background: linear-gradient(135deg, #252936 0%, #14161D 100%);
    color: rgba(255, 255, 255, 0.48);
  }

  .lib-name {
    padding: 0 2px;
    font-size: 13.5px;
    font-weight: 600;
    letter-spacing: -0.01em;
    color: var(--ink-1);
    line-height: 1.3;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  @media (max-width: 639px) {
    .lib-card {
      width: 186px;
    }
  }
</style>
