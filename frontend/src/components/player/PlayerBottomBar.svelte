<script module lang="ts">
  export type PlayerDrawerTab = 'episodes' | 'tracks' | 'style' | 'danmaku' | 'decoder';
  export const SPEED_PRESETS = [0.5, 0.75, 1.0, 1.25, 1.5, 2.0, 2.5, 3.0] as const;

  export function trackChromeHover(node: HTMLElement, onHover?: (hovering: boolean) => void) {
    let callback = onHover;
    const enter = () => callback?.(true);
    const leave = () => callback?.(false);
    node.addEventListener('pointerenter', enter);
    node.addEventListener('pointerleave', leave);
    return {
      update(next?: (hovering: boolean) => void) {
        callback = next;
      },
      destroy() {
        node.removeEventListener('pointerenter', enter);
        node.removeEventListener('pointerleave', leave);
      },
    };
  }
</script>

<script lang="ts">
  import type { ChapterInfo } from '../../lib/api/types';
  import { formatPlayerClock } from '../../lib/utils/format';
  import Icon from '../ui/Icon.svelte';
  import TimelineScrubber from './TimelineScrubber.svelte';

  let {
    visible,
    speedMenuOpen = $bindable(false),
    specBadges = [],
    paused,
    currentTime,
    duration,
    bufferedSeconds = 0,
    chapters = [],
    heatmap = [],
    markers = undefined,
    showChapterMarkers = true,
    showHeatmap = false,
    seekStepSeconds = 10,
    volume = 1,
    muted = false,
    playbackRate = 1,
    fullscreen = false,
    danmakuEnabled = false,
    hasSubtitlesActive = false,
    decoderModified = false,
    canPrevEpisode = false,
    canNextEpisode = false,
    activeDrawer = null,
    skipBanner = null,
    episodeBusy = false,
    onTogglePlay,
    onSeekRelative,
    onSeekCommit,
    onScrubStateChange,
    onPrevEpisode,
    onNextEpisode,
    onToggleMute,
    onVolumeChange,
    onRateChange,
    onOpenDrawer,
    onToggleDanmaku,
    onToggleFullscreen,
    onSkipBannerAction,
    onHoverChrome,
  }: {
    visible: boolean;
    speedMenuOpen?: boolean;
    specBadges?: string[];
    paused: boolean;
    currentTime: number;
    duration: number;
    bufferedSeconds?: number;
    chapters?: ChapterInfo[];
    heatmap?: number[];
    markers?: {
      introEndSeconds?: number;
      creditsStartSeconds?: number;
    };
    showChapterMarkers?: boolean;
    showHeatmap?: boolean;
    seekStepSeconds?: number;
    volume?: number;
    muted?: boolean;
    playbackRate?: number;
    fullscreen?: boolean;
    danmakuEnabled?: boolean;
    hasSubtitlesActive?: boolean;
    decoderModified?: boolean;
    canPrevEpisode?: boolean;
    canNextEpisode?: boolean;
    activeDrawer?: PlayerDrawerTab | null;
    skipBanner?: { label: string; isOutro: boolean } | null;
    episodeBusy?: boolean;
    onTogglePlay: () => void;
    onSeekRelative: (delta: number) => void;
    onSeekCommit: (seconds: number) => void;
    onScrubStateChange?: (scrubbing: boolean) => void;
    onPrevEpisode: () => void;
    onNextEpisode: () => void;
    onToggleMute: () => void;
    onVolumeChange: (next01: number) => void;
    onRateChange: (rate: number) => void;
    onOpenDrawer: (tab: PlayerDrawerTab) => void;
    onToggleDanmaku: () => void;
    onToggleFullscreen: () => void;
    onSkipBannerAction?: () => void;
    onHoverChrome?: (hovering: boolean) => void;
  } = $props();

  let showRemaining = $state(false);
  let scrubPreview = $state<number | null>(null);
  let speedAnchor: HTMLDivElement;
  let speedButton: HTMLButtonElement;

  let shownTime = $derived(scrubPreview ?? currentTime);
  let shownWholeSec = $derived(Number.isFinite(shownTime) && shownTime > 0 ? Math.floor(shownTime) : 0);
  let remainingWholeSec = $derived(
    duration > 0 && Number.isFinite(shownTime) ? Math.floor(Math.max(0, duration - shownTime)) : 0,
  );
  let leftClockText = $derived(formatPlayerClock(shownWholeSec));
  let rightClockText = $derived(
    showRemaining && duration > 0
      ? '-' + formatPlayerClock(remainingWholeSec)
      : formatPlayerClock(duration),
  );
  let stepLabel = $derived(Math.max(1, Math.round(seekStepSeconds)));
</script>

{#snippet skipIcon(forward: boolean)}
  <svg width="20" height="20" viewBox="0 0 24 24" aria-hidden="true">
    <g
      transform={forward ? 'translate(24 0) scale(-1 1)' : undefined}
      fill="none"
      stroke="currentColor"
      stroke-width="2"
      stroke-linecap="round"
      stroke-linejoin="round"
    >
      <path d="M10 4.8a8.6 8.6 0 1 1-6.35 7.8" />
      <path d="m12 1.9-3.1 3.2 3.6 2.3" />
    </g>
    <text
      x="12.2"
      y="16.6"
      text-anchor="middle"
      fill="currentColor"
      font-family="system-ui, sans-serif"
      font-weight="750"
      font-size={stepLabel >= 10 ? '8' : '9'}
    >
      {stepLabel}
    </text>
  </svg>
{/snippet}

<svelte:window
  onpointerdown={(e) => {
    if (speedMenuOpen && e.target instanceof Node && !speedAnchor?.contains(e.target)) {
      speedMenuOpen = false;
    }
  }}
  onkeydowncapture={(e) => {
    if (speedMenuOpen && e.key === 'Escape') {
      e.preventDefault();
      e.stopImmediatePropagation();
      speedMenuOpen = false;
      speedButton?.focus();
    }
  }}
/>

{#if skipBanner && onSkipBannerAction}
  <button
    type="button"
    class="skip-banner"
    class:lifted={visible}
    onclick={() => onSkipBannerAction()}
  >
    {#if skipBanner.isOutro}
      <Icon name="skip-forward" size={14} />
    {:else}
      <Icon name="fast-forward" size={14} />
    {/if}
    <span>{skipBanner.label}</span>
  </button>
{/if}

<div
  inert={!visible}
  class="hud-bottom tnum"
  class:visible
  aria-label="播放控制栏"
  use:trackChromeHover={onHoverChrome}
>
  {#if specBadges.length > 0}
    <div class="spec-strip" aria-label="视频参数">
      {#each specBadges as badge, idx (idx + ':' + badge)}
        <span class="spec-chip">{badge}</span>
      {/each}
    </div>
  {/if}

  <div class="control-capsule">
    <div class="scrubber-row">
      <span class="clock-text">{leftClockText}</span>

      <TimelineScrubber
        {currentTime}
        {duration}
        {bufferedSeconds}
        {chapters}
        {markers}
        {showChapterMarkers}
        {heatmap}
        {showHeatmap}
        onScrubStart={() => onScrubStateChange?.(true)}
        onScrubPreview={(sec) => {
          scrubPreview = sec;
          if (sec === null) onScrubStateChange?.(false);
        }}
        onSeekCommit={(sec) => {
          scrubPreview = null;
          onScrubStateChange?.(false);
          onSeekCommit(sec);
        }}
      />

      <button
        type="button"
        class="clock-btn"
        title="点击切换总时长 / 剩余时长"
        onclick={() => (showRemaining = !showRemaining)}
      >
        {rightClockText}
      </button>
    </div>

    <div class="controls-row">
      <div class="transport-group">
        <button
          type="button"
          class="console-btn"
          disabled={!canPrevEpisode || episodeBusy}
          aria-label="上一集"
          title="上一集 (P)"
          onclick={onPrevEpisode}
        >
          <Icon name="skip-back" size={15} />
        </button>

        <button
          type="button"
          class="console-btn"
          aria-label={`快退 ${stepLabel} 秒`}
          title={`快退 ${stepLabel} 秒 (←)`}
          onclick={() => onSeekRelative(-stepLabel)}
        >
          {@render skipIcon(false)}
        </button>

        <button
          type="button"
          class="console-btn prominent"
          aria-label={paused ? '播放' : '暂停'}
          title={paused ? '播放 (Space)' : '暂停 (Space)'}
          onclick={onTogglePlay}
        >
          {#if paused}
            <Icon name="play" size={17} filled />
          {:else}
            <Icon name="pause" size={17} filled />
          {/if}
        </button>

        <button
          type="button"
          class="console-btn"
          aria-label={`快进 ${stepLabel} 秒`}
          title={`快进 ${stepLabel} 秒 (→)`}
          onclick={() => onSeekRelative(stepLabel)}
        >
          {@render skipIcon(true)}
        </button>

        <button
          type="button"
          class="console-btn"
          disabled={!canNextEpisode || episodeBusy}
          aria-label="下一集"
          title="下一集 (N)"
          onclick={onNextEpisode}
        >
          <Icon name="skip-forward" size={15} />
        </button>

        <div class="volume-group">
          <button
            type="button"
            class="console-btn"
            aria-label={muted || volume === 0 ? '取消静音' : '静音'}
            title="静音 (M)"
            onclick={onToggleMute}
          >
            {#if muted || volume === 0}
              <Icon name="volume-mute" size={15} />
            {:else if volume < 0.5}
              <Icon name="volume-low" size={15} />
            {:else}
              <Icon name="volume-high" size={15} />
            {/if}
          </button>
          <input
            type="range"
            class="mini-vol"
            aria-label="音量"
            min="0"
            max="1"
            step="0.02"
            style:--volume={(muted ? 0 : volume * 100) + '%'}
            value={muted ? 0 : volume}
            oninput={(e) => onVolumeChange(e.currentTarget.valueAsNumber)}
          />
        </div>
      </div>

      <div class="utility-group">
        <div class="popover-anchor" bind:this={speedAnchor}>
          <button
            type="button"
            class="speed-pill"
            bind:this={speedButton}
            aria-haspopup="true"
            aria-expanded={speedMenuOpen}
            class:active={speedMenuOpen || Math.abs(playbackRate - 1) > 0.01}
            aria-label="播放倍速"
            title="播放倍速 ([ / ])"
            onclick={() => (speedMenuOpen = !speedMenuOpen)}
          >
            {playbackRate}×
          </button>

          {#if speedMenuOpen}
            <div class="mini-pop bottom-pop" role="group" aria-label="可选倍速">
              <div class="mini-pop-title">播放倍速</div>
              {#each SPEED_PRESETS as spd (spd)}
                <button
                  type="button"
                  class="mini-pop-item"
                  class:selected={Math.abs(playbackRate - spd) < 0.02}
                  onclick={() => {
                    speedMenuOpen = false;
                    onRateChange(spd);
                  }}
                >
                  <span>{spd}×</span>
                  {#if Math.abs(playbackRate - spd) < 0.02}
                    <Icon name="check" size={13} strokeWidth={2.2} />
                  {/if}
                </button>
              {/each}
            </div>
          {/if}
        </div>

        <button
          type="button"
          class="circle-trigger"
          class:active={activeDrawer === 'tracks' || hasSubtitlesActive}
          aria-expanded={activeDrawer === 'tracks'}
          aria-label="音轨与双语字幕"
          title="音轨与字幕 (C 切换)"
          onclick={() => onOpenDrawer('tracks')}
        >
          <Icon name="subtitles" size={17} />
        </button>

        <button
          type="button"
          class="circle-trigger"
          class:active={activeDrawer === 'style'}
          aria-expanded={activeDrawer === 'style'}
          aria-label="字幕样式与 VAD 自动对齐"
          title="字幕样式与 VAD 对齐"
          onclick={() => onOpenDrawer('style')}
        >
          <Icon name="text-aa" size={17} />
        </button>

        <button
          type="button"
          class="circle-trigger"
          class:active={danmakuEnabled}
          aria-pressed={danmakuEnabled}
          aria-label="弹幕开关"
          title="弹幕开关 (D)"
          onclick={onToggleDanmaku}
        >
          <Icon name="danmaku" size={17} />
        </button>

        <button
          type="button"
          class="circle-trigger"
          class:active={activeDrawer === 'danmaku'}
          aria-expanded={activeDrawer === 'danmaku'}
          aria-label="弹幕设置"
          title="弹幕设置"
          onclick={() => onOpenDrawer('danmaku')}
        >
          <Icon name="sliders" size={16} />
        </button>

        <button
          type="button"
          class="circle-trigger"
          class:active={activeDrawer === 'decoder'}
          class:modified={decoderModified}
          aria-expanded={activeDrawer === 'decoder'}
          aria-label="解码与显示信息"
          title="解码与显示信息"
          onclick={() => onOpenDrawer('decoder')}
        >
          <Icon name="monitor" size={16} />
        </button>

        <button
          type="button"
          class="circle-trigger"
          class:active={activeDrawer === 'episodes'}
          aria-expanded={activeDrawer === 'episodes'}
          aria-label="选集与章节"
          title="选集与章节"
          onclick={() => onOpenDrawer('episodes')}
        >
          <Icon name="list" size={17} />
        </button>

        <span class="utility-divider" aria-hidden="true"></span>

        <button
          type="button"
          class="circle-trigger"
          aria-pressed={fullscreen}
          aria-label={fullscreen ? '退出全屏' : '进入全屏'}
          title="全屏切换 (F)"
          onclick={onToggleFullscreen}
        >
          <Icon name={fullscreen ? 'compress' : 'expand'} size={16} />
        </button>
      </div>
    </div>
  </div>
</div>

<style>
  .skip-banner {
    position: absolute;
    right: 22px;
    bottom: 24px;
    z-index: 23;
    display: inline-flex;
    align-items: center;
    gap: 7px;
    padding: 8px 15px;
    border-radius: var(--r-pill);
    background: var(--hud-surface-elevated);
    backdrop-filter: blur(20px);
    -webkit-backdrop-filter: blur(20px);
    border: 1px solid rgba(255, 255, 255, 0.24);
    box-shadow: 0 10px 28px rgba(0, 0, 0, 0.52);
    color: #FFFFFF;
    font-size: 12.5px;
    font-weight: 650;
    transition:
      transform 220ms var(--ease-spring),
      background-color 140ms ease;
  }

  .skip-banner.lifted {
    transform: translateY(-104px);
  }

  .skip-banner:hover {
    background: rgba(255, 255, 255, 0.22);
  }

  .hud-bottom {
    position: absolute;
    left: 0;
    right: 0;
    bottom: 0;
    z-index: 24;
    display: flex;
    flex-direction: column;
    gap: 7px;
    padding: 0 16px 14px;
    opacity: 0;
    pointer-events: none;
    transform: translateY(8px);
    transition:
      opacity 220ms var(--ease-spring),
      transform 220ms var(--ease-spring);
  }

  .hud-bottom::before {
    content: '';
    position: absolute;
    z-index: -1;
    inset: -38px 0 0;
    pointer-events: none;
    background: linear-gradient(to top, rgba(0, 0, 0, 0.52), transparent);
  }

  .hud-bottom.visible {
    opacity: 1;
    pointer-events: auto;
    transform: translateY(0);
  }

  .spec-strip {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
    padding-left: 4px;
  }

  .spec-chip {
    padding: 2px 6px;
    border-radius: var(--r-sm);
    background: rgba(13, 15, 20, 0.62);
    backdrop-filter: blur(12px);
    -webkit-backdrop-filter: blur(12px);
    border: 0.5px solid var(--hud-border);
    font-family: var(--font-mono);
    font-size: 10px;
    font-weight: 600;
    color: rgba(255, 255, 255, 0.94);
    letter-spacing: 0.02em;
  }

  .control-capsule {
    display: grid;
    gap: 6px;
    padding: 8px 16px 9px;
    border-radius: 16px;
    background: var(--hud-surface);
    backdrop-filter: blur(28px) saturate(165%);
    -webkit-backdrop-filter: blur(28px) saturate(165%);
    border: 0.5px solid var(--hud-border);
    box-shadow: 0 14px 40px rgba(0, 0, 0, 0.44), inset 0 0.5px 0 rgba(255, 255, 255, 0.14);
    color: #FFFFFF;
  }

  .scrubber-row {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .clock-text,
  .clock-btn {
    min-width: 50px;
    font-family: var(--font-mono);
    font-size: 12px;
    font-weight: 600;
    color: rgba(255, 255, 255, 0.92);
    white-space: nowrap;
  }

  .clock-btn {
    text-align: right;
    padding: 2px 0;
  }

  .clock-btn:hover {
    color: #FFFFFF;
  }

  .controls-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  .transport-group,
  .utility-group,
  .volume-group {
    display: flex;
    align-items: center;
    gap: 4px;
  }

  .console-btn,
  .circle-trigger,
  .speed-pill {
    position: relative;
    display: inline-grid;
    place-items: center;
    flex: none;
    width: 32px;
    height: 32px;
    border-radius: 50%;
    color: rgba(255, 255, 255, 0.88);
    transition:
      color 140ms,
      background-color 140ms,
      transform 180ms var(--ease-spring);
  }

  .console-btn:hover:not(:disabled),
  .circle-trigger:hover,
  .circle-trigger.active,
  .speed-pill:hover,
  .speed-pill.active {
    background: var(--hud-control-hover);
    color: #FFFFFF;
  }

  .console-btn:active:not(:disabled),
  .circle-trigger:active,
  .speed-pill:active {
    transform: scale(0.92);
  }

  .console-btn.prominent {
    width: 36px;
    height: 36px;
    background: rgba(255, 255, 255, 0.14);
    color: #FFFFFF;
  }

  .console-btn.prominent:hover:not(:disabled) {
    background: rgba(255, 255, 255, 0.24);
  }

  .console-btn:disabled {
    opacity: 0.34;
  }

  .speed-pill {
    width: auto;
    min-width: 32px;
    padding: 0 7px;
    border-radius: var(--r-pill);
    font-size: 12px;
    font-weight: 600;
  }

  .circle-trigger.modified::after {
    content: '';
    position: absolute;
    bottom: 3px;
    width: 4px;
    height: 4px;
    border-radius: 50%;
    background: #FFFFFF;
  }

  .utility-divider {
    height: 15px;
    width: 1px;
    margin: 0 2px;
    background: rgba(255, 255, 255, 0.16);
  }

  .volume-group {
    margin-left: 6px;
  }

  .mini-vol {
    appearance: none;
    width: 58px;
    height: 20px;
    background: transparent;
    border-radius: var(--r-pill);
    cursor: pointer;
  }

  .mini-vol::-webkit-slider-runnable-track {
    height: 3.5px;
    border-radius: 9px;
    background: linear-gradient(to right, #FFFFFF var(--volume), rgba(255, 255, 255, 0.25) var(--volume));
  }

  .mini-vol::-webkit-slider-thumb {
    appearance: none;
    width: 11px;
    height: 11px;
    margin-top: -3.75px;
    border-radius: 50%;
    transform: scale(0.65);
    transition: transform 0.16s;
    background: #FFFFFF;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.35);
  }

  .volume-group:hover .mini-vol::-webkit-slider-thumb,
  .mini-vol:focus-visible::-webkit-slider-thumb {
    transform: scale(1);
  }

  .mini-vol::-moz-range-track {
    height: 3.5px;
    border-radius: 8px;
    background: rgba(255, 255, 255, 0.25);
  }

  .mini-vol::-moz-range-progress {
    height: 3.5px;
    background: #FFFFFF;
  }

  .mini-vol::-moz-range-thumb {
    width: 10px;
    height: 10px;
    border: 0;
    background: #FFFFFF;
    border-radius: 50%;
  }

  .popover-anchor {
    position: relative;
  }

  .mini-pop {
    position: absolute;
    right: 0;
    min-width: 132px;
    padding: 6px;
    border-radius: var(--r-md);
    background: var(--hud-popover-bg);
    backdrop-filter: blur(24px);
    -webkit-backdrop-filter: blur(24px);
    border: 1px solid var(--hud-border);
    box-shadow: 0 14px 34px rgba(0, 0, 0, 0.65);
    display: grid;
    gap: 2px;
    z-index: 40;
  }

  .mini-pop.bottom-pop {
    overflow-y: auto;
    max-height: min(290px, calc(100dvh - 116px));
    bottom: 38px;
  }

  .mini-pop-title {
    padding: 4px 8px 5px;
    font-size: 10.5px;
    font-weight: 650;
    color: var(--hud-ink-3);
  }

  .mini-pop-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    height: 29px;
    padding: 0 9px;
    border-radius: var(--r-sm);
    color: rgba(255, 255, 255, 0.9);
    font-size: 12px;
    font-weight: 500;
    transition: background-color 120ms ease;
  }

  .mini-pop-item:hover {
    background: rgba(255, 255, 255, 0.12);
  }

  .mini-pop-item.selected {
    background: rgba(255, 255, 255, 0.2);
    color: #FFFFFF;
    font-weight: 650;
  }

  @media (max-width: 730px) {
    .hud-bottom {
      padding: 0 10px 10px;
    }

    .controls-row {
      flex-wrap: wrap;
      justify-content: center;
      gap: 4px 12px;
    }

    .volume-group {
      display: none;
    }

    .skip-banner.lifted {
      transform: translateY(-134px);
    }
  }
</style>
