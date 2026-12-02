<script lang="ts">
  import { onMount } from 'svelte';
  import { fade } from 'svelte/transition';
  import { themeStore } from '../../lib/stores/theme.svelte';
  import type { MediaItem } from '../../lib/api/types';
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
  let qualityTag = $derived(current ? resolutionTag(current) : '');
  let hasResume = $derived(current ? progressPercent(current) > 2 && !current.played : false);

  function goTo(next: number) {
    if (items.length <= 1) return;
    const target = ((next % items.length) + items.length) % items.length;
    index = target;
  }

  $effect(() => {
    if (items.length <= 1 || hovering || focused || matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    const timer = setInterval(() => {
      index = (index + 1) % items.length;
    }, 6500);
    return () => clearInterval(timer);
  });
</script>

{#if current}
  <section
    class="hero-carousel"
    aria-label="精选推荐"
    onfocusin={() => focused = true}
    onfocusout={e => focused = e.relatedTarget instanceof Node && e.currentTarget.contains(e.relatedTarget)}
    onmouseenter={() => (hovering = true)}
    onmouseleave={() => (hovering = false)}
  >
    {#key current.id}
      <div class="hero-slide" in:fade={{ duration: ready ? 360 : 0 }} out:fade={{ duration: 360 }}>
        {#if current.backdropImageUrl || current.primaryImageUrl}
          <img
            class="hero-bg"
            src={current.backdropImageUrl || current.primaryImageUrl}
            alt=""
            decoding="async"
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

          <h1 class="hero-title">{current.name}</h1>

          {#if themeStore.prefs.showRatingBadges}<div class="hero-ratings">
            <RatingBadges item={current} onDark={true} />
          </div>{/if}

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
    height: clamp(336px, 43vh, 428px);
    border-radius: var(--radius-hero);
    overflow: hidden;
    background: #121318;
    border: 0;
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
    .hero-carousel:hover .hero-bg { transform: scale(1.02); }
  }
  .hero-carousel button:focus-visible { outline: 1.5px solid rgba(255, 255, 255, 0.56); outline-offset: 2px; }
  .hero-scrim-left {
    position: absolute;
    inset: 0;
    background: linear-gradient(90deg, rgba(0, 0, 0, 0.84) 0%, rgba(0, 0, 0, 0.42) 48%, transparent 100%);
    pointer-events: none;
  }

  .hero-scrim-bottom {
    position: absolute;
    inset: 0;
    background: linear-gradient(180deg, transparent 0%, rgba(0, 0, 0, 0.28) 54%, rgba(0, 0, 0, 0.88) 100%);
    pointer-events: none;
  }

  .hero-content {
    position: absolute;
    left: 28px;
    right: 150px;
    bottom: 26px;
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 9px;
  }

  .hero-meta {
    display: inline-flex;
    align-items: center;
    gap: 9px;
    font-size: 12.5px;
    color: rgba(255, 255, 255, 0.86);
  }

  .hero-quality {
    padding: 2px 7px;
    border-radius: 5px;
    background: rgba(255, 255, 255, 0.16);
    border: 0.5px solid rgba(255, 255, 255, 0.18);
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
    font-size: 31px;
    font-weight: 800;
    line-height: 1.12;
    letter-spacing: -0.026em;
    color: #FFFFFF;
    text-shadow: 0 2px 12px rgba(0, 0, 0, 0.45);
    display: -webkit-box;
    -webkit-line-clamp: 1;
    line-clamp: 1;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .hero-ratings {
    margin-top: -1px;
  }

  .hero-actions {
    display: inline-flex;
    align-items: center;
    gap: 11px;
    margin-top: 6px;
  }

  .hero-cta-primary,
  .hero-cta-secondary {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 7px;
    height: 39px;
    padding: 0 21px;
    border-radius: var(--radius-pill);
    font-size: 13.5px;
    font-weight: 700;
    transition:
      transform var(--dur-fast) var(--ease-spring),
      background-color var(--dur-fast) var(--ease-out),
      box-shadow var(--dur-fast) var(--ease-out);
  }

  .hero-cta-primary {
    background: var(--hero-primary-bg);
    color: var(--hero-primary-fg);
    border: 1px solid var(--hero-primary-border);
    backdrop-filter: blur(18px);
    -webkit-backdrop-filter: blur(18px);
    box-shadow: 0 4px 16px rgba(0, 0, 0, 0.28);
  }

  .hero-cta-primary:hover {
    background: var(--hero-primary-bg-hover);
    transform: scale(1.025);
  }

  .hero-cta-secondary {
    backdrop-filter: blur(20px);
    background: rgba(255, 255, 255, 0.89);
    color: #16161A;
    border: 1px solid rgba(255, 255, 255, 0.5);
    box-shadow: 0 4px 14px rgba(0, 0, 0, 0.22);
  }

  .hero-cta-secondary:hover {
    background: #FFFFFF;
    transform: scale(1.025);
  }

  :global(html[data-theme="dark"]) .hero-cta-secondary {
    background: rgba(255, 255, 255, 0.16);
    color: #FFFFFF;
    border-color: rgba(255, 255, 255, 0.24);
    backdrop-filter: blur(16px);
    -webkit-backdrop-filter: blur(16px);
  }

  :global(html[data-theme="dark"]) .hero-cta-secondary:hover {
    background: rgba(255, 255, 255, 0.26);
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
    gap: 7px;
    z-index: 3;
  }

  .hero-dot {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: rgba(255, 255, 255, 0.36);
    transition:
      background-color var(--dur-fast) var(--ease-out),
      transform var(--dur-fast) var(--ease-spring);
  }

  .hero-dot:hover {
    background: rgba(255, 255, 255, 0.72);
  }

  .hero-dot.active {
    background: #FFFFFF;
    transform: scale(1.18);
  }
</style>
