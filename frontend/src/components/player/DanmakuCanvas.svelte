<script lang="ts">
  import type { DanmakuComment, Preferences } from '../../lib/api/types';
  import { convertCaptionText, type SubtitleConvertTC } from '../../lib/utils/captionDisplay';
  import { compileDanmakuBlockFilter } from '../../lib/utils/danmakuDisplay';
  import { danmakuWindow } from '../../lib/utils/danmakuWindow';
  type DanmakuDisplayOptions = Preferences['danmaku'];

  const BASE_TRAVERSE_SECONDS = 7.4;
  const STILL_SECONDS = 4.2;

  interface Placement {
    time: number;
    duration: number;
    text: string;
    color: string;
    y: number;
    scrolling: boolean;
    textWidth: number;
  }

  let {
    comments,
    options,
    positionSeconds = 0,
    paused = false,
    buffering = false,
    playbackRate = 1,
    mediaRatio = 16 / 9,
    convertTC = 'off',
  }: {
    comments: DanmakuComment[];
    options: DanmakuDisplayOptions;
    positionSeconds?: number;
    paused?: boolean;
    buffering?: boolean;
    playbackRate?: number;
    mediaRatio?: number;
    convertTC?: SubtitleConvertTC;
  } = $props();

  let canvas = $state<HTMLCanvasElement>();
  let ordered = $derived.by(() => comments.some((c, i) => i > 0 && comments[i - 1].timeSeconds > c.timeSeconds)
    ? [...comments].sort((a, b) => a.timeSeconds - b.timeSeconds) : comments);

  // Smooth 60fps clock interpolation for native-mpv (4Hz backend updates) and mock playback
  let clockBaseTime = 0;
  let clockAnchorNow = 0;
  let clockPaused = false;
  let clockBuffering = false;
  let clockRate = 1;

  $effect(() => {
    const pos = positionSeconds;
    clockBaseTime = Number.isFinite(pos) ? pos : 0;
    clockAnchorNow = performance.now();
    clockPaused = paused;
    clockBuffering = buffering;
    clockRate = Number.isFinite(playbackRate) && playbackRate > 0 ? playbackRate : 1;
  });

  function readLiveTime(now: number): number {
    if (clockPaused || clockBuffering) return clockBaseTime;
    const elapsed = Math.max(0, (now - clockAnchorNow) / 1000);
    return clockBaseTime + elapsed * clockRate;
  }

  function firstAt(entries: Placement[], time: number): number {
    let low = 0;
    let high = entries.length;
    while (low < high) {
      const mid = (low + high) >>> 1;
      if (entries[mid].time < time) low = mid + 1;
      else high = mid;
    }
    return low;
  }

  function layoutComments(
    ctx: CanvasRenderingContext2D,
    entries: DanmakuComment[],
    width: number,
    fontSize: number,
    traverseSeconds: number,
    topY: number,
    lanes: { freeAt: number; tailClearAt: number }[],
    prepareText: (raw: string) => string,
  ): Placement[] {
    const laneHeight = Math.round(fontSize * 1.42);
    if (!lanes.length) return [];
    const maxTextWidth = Math.max(60, width * 0.86);
    const result: Placement[] = [];
    const safeGap = fontSize * 1.6;

    for (const entry of entries) {
      if (!Number.isFinite(entry.timeSeconds) || entry.timeSeconds < 0 || !Number.isInteger(entry.color) ||
          entry.color < 0 || entry.color > 0xffffff || typeof entry.text !== 'string') continue;
      // Crowded tracks discard most comments. Avoid text measurement when
      // every lane is still occupied at this timestamp.
      if (entry.mode === 'scroll' ? lanes.every(lane => lane.freeAt > entry.timeSeconds)
          : lanes.every(lane => lane.tailClearAt > entry.timeSeconds)) continue;
      const text = prepareText(entry.text);
      if (!text) continue;
      const textWidth = Math.min(maxTextWidth, ctx.measureText(text).width);
      const color = '#' + entry.color.toString(16).padStart(6, '0');

      if (entry.mode === 'scroll') {

        // Total travel distance = width + textWidth; velocity v = (width + textWidth) / traverseSeconds
        const v = (width + textWidth) / traverseSeconds;
        const enterDuration = (textWidth + safeGap) / v;
        const arrivalAtLeft = width / v;

        let chosen = -1;
        for (let lane = 0; lane < lanes.length; lane++) {
          const state = lanes[lane];
          // Guarantee both: right edge has cleared AND new faster comment won't overtake tail before left exit
          if (entry.timeSeconds >= state.freeAt && entry.timeSeconds + arrivalAtLeft >= state.tailClearAt) {
            chosen = lane;
            break;
          }
        }
        if (chosen < 0) continue;

        lanes[chosen] = {
          freeAt: entry.timeSeconds + enterDuration,
          tailClearAt: entry.timeSeconds + traverseSeconds,
        };

        result.push({
          time: entry.timeSeconds,
          duration: traverseSeconds,
          text,
          color,
          y: topY + (chosen + 0.82) * laneHeight,
          scrolling: true,
          textWidth,
        });
      } else {
        for (let i = 0; i < lanes.length; i++) {
          const lane = entry.mode === 'bottom' ? lanes.length - 1 - i : i;
          if (lanes[lane].tailClearAt > entry.timeSeconds) continue;
          const until = entry.timeSeconds + STILL_SECONDS;
          lanes[lane] = { freeAt: until, tailClearAt: until };
          result.push({ time: entry.timeSeconds, duration: STILL_SECONDS, text, color,
            y: topY + (lane + 0.82) * laneHeight, scrolling: false, textWidth });
          break;
        }
      }
    }
    return result;
  }

  $effect(() => {
    const element = canvas;
    if (!element) return;


    const opts = { ...options };
    const ratio = mediaRatio || 16 / 9;
    const conversion = convertTC;
    const traverseSeconds = BASE_TRAVERSE_SECONDS / Math.max(0.25, opts.speed);
    const { isBlocked } = compileDanmakuBlockFilter(opts.blockKeywords);

    const entries = ordered;
    function prepareText(raw: string) {
      const trimmed = raw.trim();
      const converted = conversion === 'off' ? trimmed : convertCaptionText(trimmed, conversion);
      return isBlocked(converted) ? '' : converted;
    }

    const ctx = element.getContext('2d');
    if (!ctx) return;
    if (!entries.length) {
      ctx.clearRect(0, 0, element.width, element.height);
      return;
    }

    let frame = 0;
    let dirty = true;
    let placementsAt: (at: number) => Placement[] = () => [];
    let boxWidth = 0;
    let boxHeight = 0;
    let stageWidth = 0;
    let stageHeight = 0;
    let topY = 0;
    let bottomY = 0;
    let fontSize = 20;

    function resize(): boolean {
      if (!element || !ctx) return false;
      boxWidth = element.clientWidth;
      boxHeight = element.clientHeight;
      if (boxWidth <= 0 || boxHeight <= 0) return false;

      stageWidth = Math.min(boxWidth, boxHeight * ratio);
      stageHeight = Math.min(boxHeight, boxWidth / ratio);
      fontSize = Math.max(12, opts.fontSize * Math.min(1.4, stageHeight / 720));
      topY = Math.max(14, Math.min(stageHeight * 0.09, fontSize * 0.7));
      bottomY = stageHeight * opts.displayArea;

      const dpr = window.devicePixelRatio || 1;
      element.width = Math.ceil(boxWidth * dpr);
      element.height = Math.ceil(boxHeight * dpr);
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      ctx.font = `${opts.bold ? 650 : 500} ${fontSize}px "Segoe UI Variable Display", "PingFang SC", "Microsoft YaHei UI", system-ui, sans-serif`;
      ctx.lineWidth = Math.max(2.2, fontSize / 7.5);
      ctx.lineJoin = 'round';
      ctx.textBaseline = 'alphabetic';
      ctx.strokeStyle = 'rgba(0, 0, 0, 0.86)';

      const rows = Math.max(0, Math.min(opts.maxLines, Math.floor((bottomY - topY) / Math.round(fontSize * 1.42))));
      const lanes = Array.from({ length: rows }, () => ({ freeAt: -Infinity, tailClearAt: -Infinity }));
      placementsAt = danmakuWindow(entries, Math.max(traverseSeconds, STILL_SECONDS),
        () => { for (const lane of lanes) { lane.freeAt = -Infinity; lane.tailClearAt = -Infinity; } },
        batch => layoutComments(ctx, batch, stageWidth, fontSize, traverseSeconds, topY, lanes, prepareText));
      dirty = false;
      return true;
    }

    function paint(now: number) {
      if (!ctx) return;
      if (dirty && !resize()) return;
      ctx.clearRect(0, 0, boxWidth, boxHeight);

      const current = readLiveTime(now);
      const time = current - opts.offsetSeconds;
      const placements = placementsAt(time);

      ctx.save();
      ctx.translate((boxWidth - stageWidth) / 2, (boxHeight - stageHeight) / 2);
      ctx.beginPath();
      ctx.rect(0, topY - fontSize, stageWidth, bottomY - topY + fontSize * 1.5);
      ctx.clip();

      const maxTextWidth = Math.max(60, stageWidth * 0.86);
      let shown = 0;
      const startIdx = firstAt(placements, time - Math.max(traverseSeconds, STILL_SECONDS) - 1);

      for (let i = startIdx; i < placements.length && shown < 120; i++) {
        const item = placements[i];
        const age = time - item.time;
        if (age < 0) break;
        if (age >= item.duration) continue;

        const progress = age / item.duration;
        const x = item.scrolling
          ? stageWidth - progress * (stageWidth + item.textWidth)
          : stageWidth / 2;

        ctx.textAlign = item.scrolling ? 'left' : 'center';
        ctx.fillStyle = item.color;
        ctx.strokeText(item.text, x, item.y, maxTextWidth);
        ctx.fillText(item.text, x, item.y, maxTextWidth);
        shown++;
      }

      ctx.restore();
    }

    function shouldKeepAnimating(): boolean {
      if (document.hidden) return false;
      return !clockPaused && !clockBuffering;
    }

    function render(now: number) {
      frame = 0;
      paint(now);
      if (shouldKeepAnimating()) {
        schedule();
      }
    }

    function schedule() {
      if (!frame && !document.hidden) {
        frame = requestAnimationFrame(render);
      }
    }

    function invalidate() {
      dirty = true;
      schedule();
    }

    const observer = new ResizeObserver(invalidate);
    observer.observe(element);

    window.addEventListener('resize', invalidate);
    element.addEventListener('danmaku-nudge', schedule);
    document.addEventListener('visibilitychange', schedule);
    schedule();

    return () => {
      cancelAnimationFrame(frame);
      observer.disconnect();
      element.removeEventListener('danmaku-nudge', schedule);
      window.removeEventListener('resize', invalidate);
      document.removeEventListener('visibilitychange', schedule);
      ctx.clearRect(0, 0, boxWidth, boxHeight);
    };
  });

  $effect(() => {
    void [positionSeconds, paused, buffering, playbackRate];
    canvas?.dispatchEvent(new Event('danmaku-nudge'));
  });
</script>

<canvas
  bind:this={canvas}
  class="danmaku-canvas"
  aria-hidden="true"
  style:opacity={options.opacity}
></canvas>

<style>
  .danmaku-canvas {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    pointer-events: none;
    z-index: 10;
  }
</style>
