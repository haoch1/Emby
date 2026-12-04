<script lang="ts">
  import { onMount } from 'svelte';
  import { fade } from 'svelte/transition';
  import type { MediaItem } from '../../lib/api/types';
  import { preferencesStore } from '../../lib/stores/preferences.svelte';
  import { cardArtwork } from '../../lib/utils/cardArtwork.svelte';
  import { progressPercent, resolutionTag } from '../../lib/utils/format';
  import Icon from '../ui/Icon.svelte';
  import RatingBadges from '../ui/RatingBadges.svelte';

  let {
    items,
    onPlay,
    onDetail,
  }: {
    items: MediaItem[];
    onPlay: (item: MediaItem) => void;
    onDetail: (item: MediaItem) => void;
  } = $props();

  let index = $state(0);
  let hovering = $state(false);
  let focused = $state(false);
  let ready = $state(false);

  onMount(() => {
    ready = true;
  });

  let safeIndex = $derived(items.length ? Math.min(index, items.length - 1) : 0);
  let current = $derived(items[safeIndex]);
  const heroBg = cardArtwork(() => [current?.backdropImageUrl, current?.primaryImageUrl], 1600);
  let qualityTag = $derived(current ? resolutionTag(current) : '');
  let hasResume = $derived(current ? progressPercent(current) > 2 && !current.played : false);

  function goTo(next: number) {
    if (items.length <= 1) return;
    index = ((next % items.length) + items.length) % items.length;
  }

  function handleKeydown(e: KeyboardEvent) {
    if (items.length <= 1) return;
    if (e.key === 'ArrowLeft') {
      e.preventDefault();
      goTo(safeIndex - 1);
    } else if (e.key === 'ArrowRight') {
      e.preventDefault();
      goTo(safeIndex + 1);
    }
  }

  $effect(() => {
    if (
      items.length <= 1 ||
      hovering ||
      focused ||
      matchMedia('(prefers-reduced-motion: reduce)').matches
    ) {
      return;
    }
    const timer = setInterval(() => {
      index = (index + 1) % items.length;
    }, 6500);
    return () => clearInterval(timer);
  });

  $effect(() => {
    if (items.length <= 1) return;
    const next = items[(safeIndex + 1) % items.length];
    const nextUrl = next?.backdropImageUrl || next?.primaryImageUrl;
    if (!nextUrl) return;
    const img = new Image();
    img.decoding = 'async';
    img.src = nextUrl;
  });
</script>

{#if current}
  <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
  <section
    class="hero-carousel"
    aria-roledescription="carousel"
    aria-label="精选推荐"
    onkeydown={handleKeydown}
    onfocusin={() => (focused = true)}
    onfocusout={(e) =>
      (focused = e.relatedTarget instanceof Node && e.currentTarget.contains(e.relatedTarget))}
    onmouseenter={() => (hovering = true)}
    onmouseleave={() => (hovering = false)}
  >
    {#key current.id}
      <div class="hero-slide" in:fade={{ duration: ready ? 340 : 0 }} out:fade={{ duration: 340 }}>
        {#if heroBg.src}
          <img
            class="hero-bg"
            src={heroBg.src}
            alt=""
            loading="eager"
            fetchpriority="high"
            decoding="async"
            onerror={heroBg.onerror}
          />
        {/if}
        <div class="hero-scrim-left" aria-hidden="true"></div>
        <div class="hero-scrim-bottom" aria-hidden="true"></div>

        <div class="hero-content">
          <div class="hero-meta">
            {#if qualityTag}
              <span class="hero-quality">{qualityTag}</span>
            {/if}
            {#if current.year}
              <span class="hero-year tnum">{current.year}</span>
            {/if}
            {#if current.genres?.length}
              <span class="hero-genres">{current.genres.slice(0, 3).join(' · ')}</span>
            {/if}
          </div>

          <h2 class="hero-title">{current.name}</h2>

          {#if preferencesStore.prefs.showRatingBadges}
            <div class="hero-ratings">
              <RatingBadges item={current} onDark={true} />
            </div>
          {/if}

          <div class="hero-actions">
            <button type="button" class="hero-cta-primary" onclick={() => onPlay(current)}>
              <Icon name="play" size={14} filled />
              <span>{hasResume ? '继续播放' : '立即播放'}</span>
            </button>
            <button type="button" class="hero-cta-secondary" onclick={() => onDetail(current)}>
              <Icon name="info" size={15} />
              <span>详情</span>
            </button>
          </div>
        </div>
      </div>
    {/key}

    {#if items.length > 1}
      <div class="hero-dots" role="group" aria-label="轮播页码">
        {#each items as slide, i (slide.id)}
          <button
            type="button"
            aria-pressed={i === safeIndex}
            aria-label={`切换到 ${slide.name}`}
            class="hero-dot"
            class:active={i === safeIndex}
            onclick={() => goTo(i)}
          ></button>
        {/each}
      </div>
    {/if}
  </section>
{/if}

<style>
  .hero-carousel {
    position: relative;
    width: 100%;
    height: clamp(290px, 42vh, 424px);
    border-radius: 16px;
    overflow: hidden;
    background: #111318;
    box-shadow: var(--hero-shadow);
    transform: translateZ(0);
  }

  .hero-slide {
    position: absolute;
    inset: 0;
  }

  .hero-bg {
    width: 100%;
    height: 100%;
    object-fit: cover;
    object-position: center 22%;
    transition: transform 520ms var(--ease-out);
  }

  @media (hover: hover) and (prefers-reduced-motion: no-preference) {
    .hero-carousel:hover .hero-bg {
      transform: scale(1.02);
    }
  }

  .hero-carousel button:focus-visible {
    outline: 1.5px solid rgba(255, 255, 255, 0.56);
    outline-offset: 2px;
  }

  .hero-scrim-left {
    position: absolute;
    inset: 0;
    background: linear-gradient(90deg, rgba(8, 9, 12, 0.86) 0%, rgba(8, 9, 12, 0.42) 50%, transparent 100%);
    pointer-events: none;
  }

  .hero-scrim-bottom {
    position: absolute;
    inset: 0;
    background: linear-gradient(180deg, transparent 0%, rgba(8, 9, 12, 0.28) 54%, rgba(8, 9, 12, 0.90) 100%);
    pointer-events: none;
  }

  .hero-content {
    position: absolute;
    left: 28px;
    right: 140px;
    bottom: 26px;
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
  }

  .hero-meta {
    display: inline-flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 8px;
    font-size: 12.5px;
    color: rgba(255, 255, 255, 0.86);
  }

  .hero-quality {
    padding: 2px 7px;
    border-radius: var(--r-sm);
    background: rgba(255, 255, 255, 0.16);
    border: 0.5px solid rgba(255, 255, 255, 0.2);
    font-size: 10.5px;
    font-weight: 700;
    color: #FFFFFF;
    backdrop-filter: blur(8px);
  }

  .hero-year {
    font-weight: 650;
  }

  .hero-genres {
    color: rgba(255, 255, 255, 0.78);
    font-weight: 500;
  }

  .hero-title {
    font-family: var(--font-display);
    font-size: clamp(24px, 2.7vw, 32px);
    font-weight: 800;
    line-height: 1.14;
    letter-spacing: -0.026em;
    color: #FFFFFF;
    text-shadow: 0 2px 12px rgba(0, 0, 0, 0.45);
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .hero-ratings {
    margin-top: 1px;
  }

  .hero-actions {
    display: inline-flex;
    align-items: center;
    gap: 10px;
    margin-top: 6px;
  }

  .hero-cta-primary,
  .hero-cta-secondary {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 7px;
    height: 38px;
    padding: 0 20px;
    border-radius: var(--r-pill);
    font-size: 13.5px;
    font-weight: 700;
    transition:
      transform var(--dur-fast) var(--ease-spring),
      background-color var(--dur-fast) var(--ease-out);
  }

  .hero-cta-primary {
    background: #FFFFFF;
    color: #111318;
    box-shadow: 0 4px 16px rgba(0, 0, 0, 0.28);
  }

  .hero-cta-primary:hover {
    background: rgba(255, 255, 255, 0.92);
    transform: scale(1.02);
  }

  .hero-cta-secondary {
    background: rgba(255, 255, 255, 0.16);
    color: #FFFFFF;
    border: 1px solid rgba(255, 255, 255, 0.24);
    backdrop-filter: blur(16px);
    -webkit-backdrop-filter: blur(16px);
  }

  .hero-cta-secondary:hover {
    background: rgba(255, 255, 255, 0.26);
    transform: scale(1.02);
  }

  .hero-cta-primary:active,
  .hero-cta-secondary:active {
    transform: scale(0.97);
  }

  .hero-dots {
    position: absolute;
    right: 22px;
    bottom: 24px;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    z-index: 3;
  }

  .hero-dot {
    width: 7px;
    height: 7px;
    border-radius: var(--r-pill);
    background: rgba(255, 255, 255, 0.36);
    transition:
      width var(--dur-fast) var(--ease-spring),
      background-color var(--dur-fast) var(--ease-out);
  }

  .hero-dot:hover {
    background: rgba(255, 255, 255, 0.72);
  }

  .hero-dot.active {
    width: 18px;
    background: #FFFFFF;
  }

  @media (max-width: 639px) {
    .hero-carousel {
      height: 280px;
      border-radius: var(--r-lg);
    }

    .hero-content {
      left: 18px;
      right: 18px;
      bottom: 18px;
      gap: 6px;
    }

    .hero-dots {
      top: 14px;
      right: 14px;
      bottom: auto;
    }

    .hero-cta-primary,
    .hero-cta-secondary {
      height: 34px;
      padding: 0 15px;
      font-size: 12.5px;
    }
  }
</style>
