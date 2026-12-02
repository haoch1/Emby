<script lang="ts">
  import type { Snippet } from 'svelte';
  import Icon from '../ui/Icon.svelte';

  let {
    title,
    subtitle = '',
    actionLabel = '',
    onAction,
    gap = 15,
    padX = 0,
    children,
  }: {
    title: string;
    subtitle?: string;
    actionLabel?: string;
    onAction?: () => void;
    gap?: number;
    padX?: number;
    children: Snippet;
  } = $props();

  let scroller = $state<HTMLDivElement>();
  let canPrev = $state(false);
  let canNext = $state(false);

  function syncScrollButtons() {
    if (!scroller) return;
    canPrev = scroller.scrollLeft > 4;
    canNext = scroller.scrollLeft + scroller.clientWidth < scroller.scrollWidth - 4;
  }

  function nudge(dir: -1 | 1) {
    if (!scroller) return;
    const step = Math.max(320, Math.round(scroller.clientWidth * 0.78));
    scroller.scrollBy({ left: dir * step, behavior: 'smooth' });
  }

  $effect(() => {
    if (!scroller) return;
    syncScrollButtons();
    const ro = new ResizeObserver(syncScrollButtons);
    ro.observe(scroller);
    return () => ro.disconnect();
  });
</script>

<section class="media-shelf">
  <header class="shelf-head" style={padX ? `padding-left:${padX}px;padding-right:${padX}px;` : undefined}>
    <div class="shelf-titles">
      <h2 class="shelf-title">{title}</h2>
      {#if subtitle}
        <span class="shelf-sub">{subtitle}</span>
      {/if}
    </div>

    <div class="shelf-controls">
      {#if canPrev || canNext}
        <div class="shelf-arrows">
          <button
            type="button"
            class="shelf-arrow-btn"
            aria-label="向左滚动"
            disabled={!canPrev}
            onclick={() => nudge(-1)}
          >
            <Icon name="chevron-left" size={13} strokeWidth={2.1} />
          </button>
          <button
            type="button"
            class="shelf-arrow-btn"
            aria-label="向右滚动"
            disabled={!canNext}
            onclick={() => nudge(1)}
          >
            <Icon name="chevron-right" size={13} strokeWidth={2.1} />
          </button>
        </div>
      {/if}

      {#if actionLabel && onAction}
        <button type="button" class="shelf-more" onclick={onAction}>
          <span>{actionLabel}</span>
          <span class="shelf-more-arrow"><Icon name="chevron-right" size={12} strokeWidth={2.1} /></span>
        </button>
      {/if}
    </div>
  </header>

  <div
    bind:this={scroller}
    class="shelf-row donby-scroll-x"
    style={`gap:${gap}px;${padX ? `padding-left:${padX}px;padding-right:${padX}px;` : ''}`}
    onscroll={syncScrollButtons}
  >
    {@render children()}
  </div>
</section>

<style>
  .media-shelf {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .shelf-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  .shelf-titles {
    display: inline-flex;
    align-items: baseline;
    gap: 10px;
    min-width: 0;
  }

  .shelf-title {
    font-size: 18px;
    font-weight: 700;
    letter-spacing: -0.02em;
    color: var(--ink-1);
    line-height: 1.2;
  }

  .shelf-sub {
    font-size: 12px;
    color: var(--ink-2);
  }

  .shelf-controls {
    display: inline-flex;
    align-items: center;
    gap: 10px;
    flex-shrink: 0;
  }

  .shelf-arrows {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    opacity: 0;
    transition: opacity var(--dur-fast) var(--ease-out);
  }

  .media-shelf:hover .shelf-arrows,
  .shelf-arrows:focus-within {
    opacity: 1;
  }

  .shelf-arrow-btn {
    display: inline-grid;
    place-items: center;
    width: 26px;
    height: 26px;
    border-radius: 50%;
    background: var(--glass-bg);
    border: 1px solid var(--border-subtle);
    color: var(--ink-1);
    transition: background-color 180ms var(--ease-out), transform 180ms var(--ease-spring);
  }

  .shelf-arrow-btn:hover:not([disabled]) {
    background: var(--glass-bg-hover);
    transform: scale(1.06);
  }

  .shelf-arrow-btn:active:not([disabled]) {
    transform: scale(0.94);
  }

  .shelf-more {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    font-size: 12.5px;
    font-weight: 600;
    color: var(--ink-2);
    transition: color 180ms var(--ease-out);
  }

  .shelf-more-arrow {
    display: inline-grid;
    place-items: center;
    transition: transform 180ms var(--ease-spring);
  }

  .shelf-more:hover {
    color: var(--ink-1);
  }

  .shelf-more:hover .shelf-more-arrow {
    transform: translateX(2px);
  }

  .shelf-row {
    display: flex;
    align-items: flex-start;
    padding-top: 4px;
    padding-bottom: 10px;
  }
</style>
