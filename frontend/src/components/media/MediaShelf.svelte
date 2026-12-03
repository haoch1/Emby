<script lang="ts">
  import type { Snippet } from 'svelte';
  import Icon from '../ui/Icon.svelte';

  let {
    title = '',
    subtitle = '',
    actionLabel = '',
    onAction,
    header,
    headerAction,
    gap = 14,
    children,
  }: {
    title?: string;
    subtitle?: string;
    actionLabel?: string;
    onAction?: () => void;
    header?: Snippet;
    headerAction?: Snippet;
    gap?: number;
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
    const step = Math.max(300, Math.round(scroller.clientWidth * 0.78));
    scroller.scrollBy({ left: dir * step, behavior: 'smooth' });
  }

  $effect(() => {
    if (!scroller) return;
    syncScrollButtons();
    const ro = new ResizeObserver(syncScrollButtons);
    ro.observe(scroller);
    const mo = new MutationObserver(syncScrollButtons);
    mo.observe(scroller, { childList: true });
    return () => {
      ro.disconnect();
      mo.disconnect();
    };
  });
</script>

<section class="media-shelf">
  {#if header || title || subtitle || headerAction || (actionLabel && onAction)}
    <header class="shelf-head">
      <div class="shelf-titles">
        {#if header}
          {@render header()}
        {:else if onAction}
          <button type="button" class="shelf-title-btn" onclick={onAction}>
            <span class="shelf-title">{title}</span>
            <span class="shelf-title-chevron" aria-hidden="true">
              <Icon name="chevron-right" size={16} strokeWidth={2.25} />
            </span>
          </button>
        {:else if title}
          <h2 class="shelf-title">{title}</h2>
        {/if}
        {#if subtitle}
          <span class="shelf-sub">{subtitle}</span>
        {/if}
      </div>

      {#if headerAction || (actionLabel && onAction)}
        <div class="shelf-controls">
          {#if actionLabel && onAction}
            <button type="button" class="shelf-more" onclick={onAction}>
              <span>{actionLabel}</span>
              <span class="shelf-more-arrow"><Icon name="chevron-right" size={12} strokeWidth={2.1} /></span>
            </button>
          {/if}
          {#if headerAction}
            {@render headerAction()}
          {/if}
        </div>
      {/if}
    </header>
  {/if}

  <div class="shelf-track">
    {#if canPrev}
      <button
        type="button"
        class="edge-nav prev"
        aria-label="向左滚动"
        onclick={() => nudge(-1)}
      >
        <Icon name="chevron-left" size={16} strokeWidth={2.2} />
      </button>
    {/if}

    <div
      bind:this={scroller}
      class="shelf-row app-scroll-x"
      style={`gap:${gap}px;`}
      onscroll={syncScrollButtons}
    >
      {@render children()}
    </div>

    {#if canNext}
      <button
        type="button"
        class="edge-nav next"
        aria-label="向右滚动"
        onclick={() => nudge(1)}
      >
        <Icon name="chevron-right" size={16} strokeWidth={2.2} />
      </button>
    {/if}
  </div>
</section>

<style>
  .media-shelf {
    display: flex;
    flex-direction: column;
    gap: 12px;
    content-visibility: auto;
    contain-intrinsic-size: auto 260px;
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
    font-size: 17px;
    font-weight: 700;
    letter-spacing: -0.02em;
    color: var(--ink-1);
    line-height: 1.25;
  }

  .shelf-title-btn {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 2px 0;
    border-radius: var(--r-sm);
    color: var(--ink-1);
    text-align: left;
    transition: opacity var(--dur-fast) var(--ease-out);
  }

  .shelf-title-btn:focus-visible {
    outline: 1.5px solid var(--focus-border);
    outline-offset: 2px;
  }

  .shelf-title-chevron {
    display: inline-grid;
    place-items: center;
    color: var(--ink-2);
    transition:
      transform var(--dur-fast) var(--ease-spring),
      color var(--dur-fast) var(--ease-out);
  }

  .shelf-title-btn:hover .shelf-title-chevron {
    color: var(--ink-1);
    transform: translateX(3px);
  }

  .shelf-sub {
    font-size: 12px;
    color: var(--ink-2);
  }

  .shelf-controls {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    flex-shrink: 0;
  }

  .shelf-more {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    font-size: 12.5px;
    font-weight: 600;
    color: var(--ink-2);
    transition: color var(--dur-fast) var(--ease-out);
  }

  .shelf-more-arrow {
    display: inline-grid;
    place-items: center;
    transition: transform var(--dur-fast) var(--ease-spring);
  }

  .shelf-more:hover {
    color: var(--ink-1);
  }

  .shelf-more:hover .shelf-more-arrow {
    transform: translateX(2px);
  }

  .shelf-track {
    position: relative;
  }

  .shelf-row {
    display: flex;
    align-items: flex-start;
    padding-top: 4px;
    padding-bottom: 10px;
  }

  .edge-nav {
    position: absolute;
    top: calc(50% - 14px);
    transform: translateY(-50%);
    z-index: 6;
    display: inline-grid;
    place-items: center;
    width: 34px;
    height: 34px;
    border-radius: var(--r-pill);
    background: rgba(18, 22, 30, 0.56);
    border: 1px solid rgba(255, 255, 255, 0.18);
    color: #FFFFFF;
    box-shadow: 0 4px 14px rgba(0, 0, 0, 0.28);
    backdrop-filter: blur(14px) saturate(160%);
    -webkit-backdrop-filter: blur(14px) saturate(160%);
    opacity: 0;
    pointer-events: none;
    transition:
      opacity var(--dur-fast) var(--ease-out),
      background-color var(--dur-fast) var(--ease-out),
      transform var(--dur-fast) var(--ease-spring);
  }

  .edge-nav.prev {
    left: 6px;
  }

  .edge-nav.next {
    right: 6px;
  }

  .shelf-track:hover .edge-nav,
  .shelf-track:focus-within .edge-nav {
    opacity: 1;
    pointer-events: auto;
  }

  .edge-nav:hover {
    background: rgba(18, 22, 30, 0.80);
    transform: translateY(-50%) scale(1.06);
  }

  .edge-nav:active {
    transform: translateY(-50%) scale(0.95);
  }

  @media (hover: none), (max-width: 639px) {
    .edge-nav {
      display: none;
    }
  }
</style>
