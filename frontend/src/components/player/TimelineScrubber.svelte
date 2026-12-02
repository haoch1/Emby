<script lang="ts">
  import type { ChapterInfo } from '../../lib/api/types';
  import { formatPlayerClock } from '../../lib/utils/playbackFormats';

  let {
    currentTime,
    duration,
    bufferedSeconds = 0,
    chapters = [],
    markers = undefined,
    showChapterMarkers = true,
    heatmap = [],
    showHeatmap = false,
    onScrubStart,
    onScrubPreview,
    onSeekCommit,
  }: {
    currentTime: number;
    duration: number;
    bufferedSeconds?: number;
    chapters?: ChapterInfo[];
    markers?: {
      introStartSeconds?: number;
      introEndSeconds?: number;
      creditsStartSeconds?: number;
    };
    showChapterMarkers?: boolean;
    heatmap?: number[];
    showHeatmap?: boolean;
    onScrubStart?: () => void;
    onScrubPreview?: (seconds: number | null) => void;
    onSeekCommit: (seconds: number) => void;
  } = $props();

  let trackEl = $state<HTMLDivElement>();
  let isHovered = $state(false);
  let isScrubbing = $state(false);
  let scrubTime = $state(0);
  let hoverTime = $state<number | null>(null);
  let hoverPct = $state(0);

  let safeDuration = $derived(duration > 0 ? duration : 0);
  let displayedTime = $derived(isScrubbing ? scrubTime : currentTime);

  function toPct(sec: number): number {
    if (safeDuration <= 0) return 0;
    return Math.min(100, Math.max(0, (sec / safeDuration) * 100));
  }

  let playedPct = $derived(toPct(displayedTime));

  let bufferedPct = $derived(toPct(currentTime + Math.max(0, bufferedSeconds)));

  let chapterTicks = $derived.by(() => {
    if (!showChapterMarkers || safeDuration <= 0) return [];
    const ticks: { sec: number; pct: number; name: string; kind: 'chapter' | 'marker' }[] = [];
    for (const ch of chapters) {
      const sec = ch.startTicks / 10_000_000;
      if (sec > 1 && sec < safeDuration - 1) {
        ticks.push({ sec, pct: toPct(sec), name: ch.name, kind: 'chapter' });
      }
    }
    if (markers?.introEndSeconds && markers.introEndSeconds > 1 && markers.introEndSeconds < safeDuration - 1) {
      ticks.push({
        sec: markers.introEndSeconds,
        pct: toPct(markers.introEndSeconds),
        name: '片头结束',
        kind: 'marker',
      });
    }
    if (markers?.creditsStartSeconds && markers.creditsStartSeconds > 1 && markers.creditsStartSeconds < safeDuration - 1) {
      ticks.push({
        sec: markers.creditsStartSeconds,
        pct: toPct(markers.creditsStartSeconds),
        name: '片尾开始',
        kind: 'marker',
      });
    }
    return ticks;
  });

  function chapterAt(seconds: number): string {
    if (!chapters.length) return '';
    let activeName = '';
    for (const ch of chapters) {
      const start = ch.startTicks / 10_000_000;
      if (start <= seconds) activeName = ch.name;
      else break;
    }
    return activeName;
  }

  let previewTime = $derived(isScrubbing ? scrubTime : hoverTime);
  let previewPct = $derived(isScrubbing ? playedPct : hoverPct);
  let previewChapter = $derived(previewTime !== null ? chapterAt(previewTime) : '');

  let heatmapPath = $derived.by(() => {
    if (!showHeatmap || !heatmap.length || safeDuration <= 0) return '';
    const counts = heatmap;
    const bins = counts.length;
    const peak = counts.reduce((peak, n) => Math.max(peak, n), 1);
    const pts: string[] = ['M 0 18'];
    for (let i = 0; i < bins; i++) {
      const prev = i > 0 ? counts[i - 1] : counts[i];
      const next = i < bins - 1 ? counts[i + 1] : counts[i];
      const smooth = (prev + counts[i] * 2 + next) / 4;
      const x = ((i + 0.5) / bins) * 100;
      const y = 18 - (smooth / peak) * 14.5;
      pts.push(`L ${x.toFixed(2)} ${y.toFixed(2)}`);
    }
    pts.push('L 100 18 Z');
    return pts.join(' ');
  });

  function ratioFromClientX(clientX: number): number {
    if (!trackEl) return 0;
    const rect = trackEl.getBoundingClientRect();
    return Math.min(1, Math.max(0, (clientX - rect.left) / Math.max(1, rect.width)));
  }

  function handlePointerDown(e: PointerEvent) {
    if (e.button !== 0 || safeDuration <= 0) return;
    e.stopPropagation();
    trackEl?.setPointerCapture(e.pointerId);
    const ratio = ratioFromClientX(e.clientX);
    const next = ratio * safeDuration;
    isScrubbing = true;
    scrubTime = next;
    hoverPct = ratio * 100;
    hoverTime = next;
    onScrubStart?.();
    onScrubPreview?.(next);
  }

  function handlePointerMove(e: PointerEvent) {
    if (safeDuration <= 0) return;
    const ratio = ratioFromClientX(e.clientX);
    const sec = ratio * safeDuration;
    hoverPct = ratio * 100;
    hoverTime = sec;
    if (isScrubbing) {
      scrubTime = sec;
      onScrubPreview?.(sec);
    }
  }

  function handlePointerUp(e: PointerEvent) {
    if (!isScrubbing) return;
    e.stopPropagation();
    if (trackEl?.hasPointerCapture(e.pointerId)) {
      trackEl.releasePointerCapture(e.pointerId);
    }
    const ratio = ratioFromClientX(e.clientX);
    const target = ratio * safeDuration;
    isScrubbing = false;
    scrubTime = target;
    onScrubPreview?.(null);
    onSeekCommit(target);
  }

  function handlePointerCancel() {
    if (!isScrubbing) return;
    isScrubbing = false;
    onScrubPreview?.(null);
  }

  function handleKeydown(e: KeyboardEvent) {
    if (safeDuration <= 0) return;
    if (e.key === 'ArrowLeft') {
      e.preventDefault();
      e.stopPropagation();
      onSeekCommit(Math.max(0, currentTime - (e.shiftKey ? 30 : 10)));
    } else if (e.key === 'ArrowRight') {
      e.preventDefault();
      e.stopPropagation();
      onSeekCommit(Math.min(safeDuration, currentTime + (e.shiftKey ? 30 : 10)));
    } else if (e.key === 'Home') {
      e.preventDefault();
      e.stopPropagation();
      onSeekCommit(0);
    } else if (e.key === 'End') {
      e.preventDefault();
      e.stopPropagation();
      onSeekCommit(safeDuration);
    }
  }
</script>

<div
  bind:this={trackEl}
  class="scrubber"
  class:hovered={isHovered}
  class:scrubbing={isScrubbing}
  class:disabled={safeDuration <= 0}
  role="slider"
  tabindex="0"
  aria-label="播放进度"
  aria-valuemin={0}
  aria-valuemax={Math.round(safeDuration)}
  aria-valuenow={Math.round(displayedTime)}
  aria-valuetext={formatPlayerClock(displayedTime)}
  onpointerenter={() => (isHovered = true)}
  onpointerleave={() => {
    isHovered = false;
    if (!isScrubbing) hoverTime = null;
  }}
  onpointerdown={handlePointerDown}
  onpointermove={handlePointerMove}
  onpointerup={handlePointerUp}
  onpointercancel={handlePointerCancel}
  onkeydown={handleKeydown}
>
  {#if heatmapPath}
    <svg class="scrubber-heatmap" viewBox="0 0 100 18" preserveAspectRatio="none" aria-hidden="true">
      <path d={heatmapPath} fill="rgba(255, 255, 255, 0.22)" />
    </svg>
  {/if}

  {#if previewTime !== null && safeDuration > 0}
    <div
      class="scrubber-tooltip tnum"
      style:left={`clamp(42px, ${previewPct.toFixed(2)}%, calc(100% - 42px))`}
    >
      <span class="tip-time">{formatPlayerClock(previewTime)}</span>
      {#if previewChapter}
        <span class="tip-sep">·</span>
        <span class="tip-chapter">{previewChapter}</span>
      {/if}
    </div>
  {/if}

  <div class="scrubber-rail" aria-hidden="true">
    <span class="scrubber-buffered" style:left="0" style:width={bufferedPct + '%'}></span>

    <span class="scrubber-played" style:width={playedPct + '%'}></span>

    {#each chapterTicks as tick, idx (idx)}
      <span
        class="scrubber-tick"
        class:marker={tick.kind === 'marker'}
        style:left={tick.pct + '%'}
      ></span>
    {/each}
  </div>

  <span class="scrubber-thumb" style:left={playedPct + '%'} aria-hidden="true"></span>
</div>

<style>
  .scrubber {
    position: relative;
    flex: 1;
    min-width: 120px;
    height: 22px;
    display: flex;
    align-items: center;
    cursor: pointer;
    user-select: none;
    touch-action: none;
    outline: none;
  }

  .scrubber.disabled {
    cursor: default;
    opacity: 0.5;
  }

  .scrubber:focus-visible .scrubber-rail {
    box-shadow: 0 0 0 2px rgba(255, 255, 255, 0.45);
  }

  .scrubber-heatmap {
    position: absolute;
    left: 0;
    right: 0;
    bottom: 11px;
    height: 16px;
    width: 100%;
    pointer-events: none;
    opacity: 0.85;
  }

  .scrubber-rail {
    position: relative;
    width: 100%;
    height: 4px;
    border-radius: 999px;
    background: rgba(255, 255, 255, 0.2);
    overflow: hidden;
    transition: height 130ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .scrubber.hovered .scrubber-rail,
  .scrubber.scrubbing .scrubber-rail {
    height: 6px;
  }

  .scrubber-buffered {
    position: absolute;
    top: 0;
    bottom: 0;
    border-radius: 999px;
    background: rgba(255, 255, 255, 0.32);
    transition: width 180ms ease-out;
  }

  .scrubber-played {
    position: absolute;
    left: 0;
    top: 0;
    bottom: 0;
    border-radius: 999px;
    background: #ffffff;
  }

  .scrubber-tick {
    position: absolute;
    top: 0;
    bottom: 0;
    width: 1px;
    transform: translateX(-.5px);
    background: rgba(10, 11, 15, 0.72);
    z-index: 2;
  }

  .scrubber-tick.marker {
    background: rgba(255,230,187,.8);
    width: 1.5px;
  }

  .scrubber-thumb {
    position: absolute;
    top: 50%;
    width: 12px;
    height: 12px;
    border-radius: 999px;
    background: #ffffff;
    box-shadow: 0 1px 4px rgba(0, 0, 0, 0.62);
    transform: translate(-50%, -50%) scale(.4);
    opacity: 0;
    pointer-events: none;
    transition:
      transform 150ms ease, opacity 150ms ease,
      box-shadow 130ms ease;
  }

  .scrubber:focus-visible .scrubber-thumb,
  .scrubber.hovered .scrubber-thumb,
  .scrubber.scrubbing .scrubber-thumb {
    opacity: 1;
    transform: translate(-50%, -50%) scale(1);
    box-shadow: 0 0 8px rgba(255, 255, 255, 0.38), 0 2px 6px rgba(0, 0, 0, 0.68);
  }

  .scrubber-tooltip {
    position: absolute;
    bottom: 26px;
    transform: translateX(-50%);
    display: inline-flex;
    align-items: center;
    gap: 5px;
    max-width: 240px;
    padding: 4px 10px;
    border-radius: 999px;
    background: rgba(12, 13, 18, 0.92);
    border: 1px solid rgba(255, 255, 255, 0.2);
    box-shadow: 0 8px 22px rgba(0, 0, 0, 0.56);
    color: #ffffff;
    font-size: 11.5px;
    font-weight: 600;
    white-space: nowrap;
    pointer-events: none;
    z-index: 20;
  }

  .tip-time {
    font-family: var(--font-mono);
  }

  .tip-sep {
    opacity: 0.5;
  }

  .tip-chapter {
    overflow: hidden;
    text-overflow: ellipsis;
    color: rgba(255, 255, 255, 0.86);
    font-weight: 500;
  }
</style>
