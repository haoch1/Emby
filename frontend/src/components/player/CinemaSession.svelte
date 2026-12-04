<script lang="ts">
  import { onMount, tick, untrack } from 'svelte';
  import {
    defaultPreferences,
    emby,
    errorMessage,
    isDemoMode,
    type ColorPipeline,
    type DanmakuComment,
    type MediaItem,
    type PlaybackTelemetry,
    type Preferences,
    type SubtitleStyleConfig,
  } from '../../lib/api';
  import { playerStore, type ActivePlayback } from '../../lib/stores/player.svelte';
  import { preferencesStore } from '../../lib/stores/preferences.svelte';
  import { uiStore } from '../../lib/stores/ui.svelte';
  import { previewLines, type PreviewCue } from '../../lib/utils/captionDisplay';
  import {
    formatBitrateBadge,
    formatDynamicRangeBadge,
    formatFpsBadge,
    formatResolutionBadge,
    formatVideoCodecBadge,
    formatWireSpeedMBs,
  } from '../../lib/utils/format';
  import Icon from '../ui/Icon.svelte';
  import CaptionLayout from './CaptionLayout.svelte';
  import CinemaStage from './CinemaStage.svelte';
  import DanmakuCanvas from './DanmakuCanvas.svelte';
  import DanmakuDrawer from './DanmakuDrawer.svelte';
  import DecoderVideoDrawer, { neutralPicture, type PictureAdjustment } from './DecoderVideoDrawer.svelte';
  import EpisodesChaptersDrawer from './EpisodesChaptersDrawer.svelte';
  import PlayerBottomBar, { SPEED_PRESETS, type PlayerDrawerTab } from './PlayerBottomBar.svelte';
  import PlayerDrawer from './PlayerDrawer.svelte';
  import PlayerTopBar from './PlayerTopBar.svelte';
  import TelemetryHUD from './TelemetryHUD.svelte';
  import TracksStyleDrawer from './TracksStyleDrawer.svelte';

  let {
    active,
    failure,
    waiting,
    retry,
    switchLine,
  }: {
    active: ActivePlayback;
    failure?: string | null;
    waiting: boolean;
    retry: () => void;
    switchLine: () => void;
  } = $props();

  let session = $derived(active.session);
  let snap = $derived(playerStore.snapshot);
  let duration = $derived(snap.durationSeconds || session.durationSeconds);
  let title = $derived(
    [
      active.item.seriesName || session.subtitle,
      active.item.episodeNumber
        ? 'S' +
          String(active.item.seasonNumber ?? 1).padStart(2, '0') +
          'E' +
          String(active.item.episodeNumber).padStart(2, '0')
        : '',
      session.title,
    ]
      .filter((v, i, a) => v && a.indexOf(v) === i)
      .join(' · '),
  );
  let chapters = $derived(snap.chapters?.length ? snap.chapters : session.chapters ?? []);
  let episodes = $state<MediaItem[]>([]);
  let queue = $derived(active.episodesQueue?.length ? active.episodesQueue : episodes);
  let index = $derived(queue.findIndex((e) => e.id === active.item.id));
  let episodeError = $state('');
  let loadingEpisodes = $state(false);
  let seasons = $state<MediaItem[]>([]);
  let selectedSeason = $state('');
  let seasonRequest = 0;
  let browsedEpisodes = $state<MediaItem[] | null>(null);
  let listedEpisodes = $derived(browsedEpisodes ?? queue);

  async function selectSeason(id: string) {
    const seriesId = active.item.seriesId;
    if (!seriesId) return;
    const request = ++seasonRequest;
    selectedSeason = id;
    loadingEpisodes = true;
    episodeError = '';
    try {
      const rows = await emby.getEpisodes(seriesId, id);
      if (isCurrent() && request === seasonRequest) {
        browsedEpisodes = rows ?? [];
        if (id === active.item.seasonId) episodes = rows ?? [];
      }
    } catch (err) {
      if (isCurrent() && request === seasonRequest) episodeError = errorMessage(err);
    } finally {
      if (isCurrent() && request === seasonRequest) loadingEpisodes = false;
    }
  }

  function selectEpisode(ep: MediaItem) {
    if (ep.id === active.item.id || playerStore.episodeBusy) return;
    const action = active.episodesQueue.some((e) => e.id === ep.id)
      ? playerStore.switchEpisode(ep)
      : playerStore.openPlayback(ep, { episodesQueue: listedEpisodes });
    void action.catch(reportTransition);
  }

  let playbackTime = $state(0);
  let awake = $state(true);
  let hovered = $state(false);
  let scrubbing = $state(false);
  let adjusting = $state(false);
  let drawer = $state<PlayerDrawerTab | null>(null);
  let section = $state<'tracks' | 'style' | 'online'>('tracks');
  let telemetry = $state(false);
  let browserFull = $state(false);
  let turbo = $state(false);
  let notice = $state('');
  let speedMenuOpen = $state(false);
  let visible = $derived(
    awake || speedMenuOpen || hovered || scrubbing || Boolean(drawer) || snap.paused || Boolean(failure) || waiting,
  );
  let stageWidth = $state(1440);
  let panel = $state<HTMLElement>();
  let stage: HTMLButtonElement;
  let previousFocus: HTMLElement | null = null;
  let hideTimer: ReturnType<typeof setTimeout>;
  let clickTimer: ReturnType<typeof setTimeout>;
  let holdTimer: ReturnType<typeof setTimeout>;
  let noticeTimer: ReturnType<typeof setTimeout>;
  let held: 'mouse' | 'key' | null = null;
  let oldRate = 1;
  let ignoreClick = false;
  let disposed = false;

  let picture = $state<PictureAdjustment>({ ...neutralPicture });
  let committedPicture = { ...neutralPicture };
  let pictureRevision = 0;
  let styleDraft = $state<SubtitleStyleConfig | null>(null);
  let style = $derived(styleDraft ?? preferencesStore.prefs.subtitle);
  let danmakuDraft = $state<Partial<Preferences['danmaku']> | null>(null);
  let danmakuOptions = $derived(
    danmakuDraft
      ? { ...preferencesStore.prefs.danmaku, ...danmakuDraft }
      : preferencesStore.prefs.danmaku,
  );
  let alignment = $state({ busy: false, summary: '', undo: false });
  let savedDelays: [number, number] | null = null;
  let imported = $state<Record<number, PreviewCue[]>>({});
  let previewDanmaku = $state(isDemoMode);
  let dmEnabled = $derived(previewDanmaku || preferencesStore.prefs.danmaku.enabled);

  const isCurrent = () => !disposed && playerStore.active?.session.sessionId === session.sessionId;
  const report = (err: unknown) => {
    if (isCurrent()) uiStore.showToast(errorMessage(err), 'error');
  };
  const reportTransition = (err: unknown) => uiStore.showToast(errorMessage(err), 'error');

  let pendingCommand: Promise<unknown> = Promise.resolve();
  let queuedSlider: { name: string; value: unknown } | null = null;

  function command(name: string, value?: unknown) {
    const slider = name === 'set-volume' || name === 'set-video-adjust';
    if (slider && queuedSlider?.name === name) {
      queuedSlider.value = value;
      return pendingCommand;
    }
    const request = { name, value };
    queuedSlider = slider ? request : null;
    const task = pendingCommand.then(() => {
      if (request === queuedSlider) queuedSlider = null;
      if (isCurrent()) return playerStore.command(name, request.value);
    });
    pendingCommand = task.catch(report);
    return task;
  }

  function wake() {
    awake = true;
    clearTimeout(hideTimer);
    hideTimer = setTimeout(() => (awake = false), 2800);
  }

  function hint(text: string) {
    clearTimeout(noticeTimer);
    notice = text;
    noticeTimer = setTimeout(() => (notice = ''), 1100);
    wake();
  }

  function close() {
    void playerStore.close(isDemoMode ? playbackTime : snap.positionSeconds).catch(reportTransition);
  }

  function episode(delta: number) {
    const ep = index >= 0 ? queue[index + delta] : null;
    if (ep) void playerStore.switchEpisode(ep).catch(reportTransition);
  }

  function openDrawer(tab: PlayerDrawerTab) {
    if (drawer === tab) {
      dismiss();
      return;
    }
    if (!drawer) {
      previousFocus = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    }
    drawer = tab;
    adjusting = false;
    if (tab === 'style' || tab === 'tracks') section = tab;
    wake();
    void tick().then(() => panel?.focus({ preventScroll: true }));
  }

  function dismiss() {
    drawer = null;
    adjusting = false;
    wake();
    previousFocus?.focus({ preventScroll: true });
    previousFocus = null;
  }

  function selectSection(tab: typeof section) {
    section = tab;
    drawer = tab === 'style' ? 'style' : 'tracks';
  }

  async function fullscreen() {
    try {
      if (!isDemoMode) await emby.windowToggleFullscreen();
      else if (document.fullscreenElement) await document.exitFullscreen();
      else await document.documentElement.requestFullscreen();
    } catch (err) {
      report(err);
    }
  }

  async function pin() {
    try {
      await emby.windowSetAlwaysOnTop(!uiStore.windowState.alwaysOnTop);
      await uiStore.syncWindowState();
    } catch (err) {
      report(err);
    }
  }

  function changeVolume(value: number) {
    if (snap.muted && value > 0) void command('set-mute', false);
    void command('set-volume', Math.round(Math.max(0, Math.min(100, value))));
  }

  function toggleMute() {
    if (snap.volume === 0) changeVolume(50);
    else void command('set-mute', !snap.muted);
  }

  function toggleDanmaku() {
    const desired = !dmEnabled;
    previewDanmaku = false;
    if (preferencesStore.prefs.danmaku.enabled !== desired) {
      void playerStore.toggleDanmaku().catch(report);
    }
  }

  function hold(kind: 'mouse' | 'key') {
    if (held || failure || !isCurrent()) return;
    held = kind;
    ignoreClick = false;
    clearTimeout(holdTimer);
    holdTimer = setTimeout(() => {
      if (!isCurrent()) return;
      oldRate = snap.speed;
      turbo = true;
      ignoreClick = true;
      void command('set-speed', 2);
    }, 420);
  }

  function release(kind?: 'mouse' | 'key', cancelled = false) {
    if (!held || (kind && held !== kind)) return;
    const wasHeld = held;
    held = null;
    clearTimeout(holdTimer);
    if (turbo) {
      turbo = false;
      void command('set-speed', oldRate);
    } else if (wasHeld === 'key' && !cancelled) {
      void command('seek-rel', preferencesStore.prefs.seekStepSeconds);
    }
    if (cancelled) ignoreClick = true;
  }

  function stageClick(e: MouseEvent) {
    if (ignoreClick) {
      ignoreClick = false;
      return;
    }
    if (drawer) {
      dismiss();
      return;
    }
    if (e.detail === 0) {
      void command('toggle-pause');
      return;
    }
    if (e.detail === 1) {
      clearTimeout(clickTimer);
      clickTimer = setTimeout(() => void command('toggle-pause'), 245);
    } else {
      clearTimeout(clickTimer);
    }
  }

  function keydown(e: KeyboardEvent) {
    if (e.isComposing || e.altKey || e.ctrlKey || e.metaKey || uiStore.linePickerServerId) return;
    const key = e.key.toLowerCase();
    if (key === 'escape') {
      if (e.defaultPrevented) return;
      e.preventDefault();
      e.stopPropagation();
      if (drawer) dismiss();
      else if (telemetry) telemetry = false;
      else if (document.fullscreenElement || uiStore.windowState.fullscreen) void fullscreen();
      else close();
      return;
    }
    const target = e.target instanceof HTMLElement ? e.target : null;
    if (failure || target?.closest('input,textarea,select,[contenteditable=true],[role=slider]')) return;
    if (key === ' ' && target?.closest('button') && target !== stage && target.matches(':focus-visible')) {
      return;
    }
    if (key === 'tab') {
      wake();
      return;
    }
    if (e.defaultPrevented || (e.repeat && !['arrowup', 'arrowdown', 'arrowleft', 'arrowright'].includes(key))) {
      return;
    }

    switch (key) {
      case ' ':
        void command('toggle-pause');
        break;
      case 'arrowleft':
        void command('seek-rel', -preferencesStore.prefs.seekStepSeconds);
        break;
      case 'arrowright':
        if (!e.repeat) hold('key');
        break;
      case 'arrowup':
      case 'arrowdown': {
        const vol = Math.round(Math.min(100, Math.max(0, snap.volume + (key === 'arrowup' ? 5 : -5))));
        changeVolume(vol);
        hint(`音量 ${vol}%`);
        break;
      }
      case 'f':
        void fullscreen();
        break;
      case 'm':
        toggleMute();
        break;
      case 'd':
        toggleDanmaku();
        break;
      case 'i':
        telemetry = !telemetry;
        break;
      case '[':
      case ']': {
        let nextRate: number = key === ']' ? SPEED_PRESETS[SPEED_PRESETS.length - 1] : SPEED_PRESETS[0];
        if (key === ']') {
          const found = SPEED_PRESETS.find((r) => r > snap.speed + 0.01);
          if (found !== undefined) nextRate = found;
        } else {
          for (let i = SPEED_PRESETS.length - 1; i >= 0; i--) {
            if (SPEED_PRESETS[i] < snap.speed - 0.01) {
              nextRate = SPEED_PRESETS[i];
              break;
            }
          }
        }
        void command('set-speed', nextRate);
        break;
      }
      case 'c': {
        const ids = [0, ...(snap.subtitleTracks ?? []).map((t) => t.id)];
        const currentId = snap.primarySubId <= 0 ? 0 : snap.primarySubId;
        const idx = ids.indexOf(currentId);
        void command('set-sub-primary', ids[(idx + 1) % ids.length]);
        break;
      }
      case 'n':
        episode(1);
        break;
      case 'p':
        episode(-1);
        break;
      default:
        return;
    }
    e.preventDefault();
    wake();
  }

  let queuedStyle: SubtitleStyleConfig | null = null;
  let lastAppliedStyleKey = '';
  let writingStyle = false;
  async function flushStyle() {
    if (writingStyle || !isCurrent()) return;
    writingStyle = true;
    try {
      while (queuedStyle && isCurrent()) {
        const next = queuedStyle;
        queuedStyle = null;
        const key = JSON.stringify(next);
        if (key === lastAppliedStyleKey) continue;
        try {
          await playerStore.applySubtitleStyle(next);
          lastAppliedStyleKey = key;
        } catch (err) {
          report(err);
        }
      }
    } finally {
      writingStyle = false;
    }
  }

  $effect(() => {
    const next = styleDraft
      ? { ...styleDraft, hudLiftPct: visible ? styleDraft.hudLiftPct : 0 }
      : preferencesStore.buildSubtitleStyleConfig(visible);
    const timer = setTimeout(() => {
      queuedStyle = next;
      void flushStyle();
    }, 32);
    return () => clearTimeout(timer);
  });

  function editStyle(next: SubtitleStyleConfig, commit: boolean) {
    styleDraft = commit ? null : next;
    if (commit) void preferencesStore.setGroup('subtitle', next).catch(report);
  }

  function editDanmaku(patch: Partial<Preferences['danmaku']>, commit: boolean) {
    danmakuDraft = commit ? null : { ...danmakuDraft, ...patch };
    if (commit) void preferencesStore.setGroup('danmaku', patch).catch(report);
  }

  async function align(mode: 'dual' | 'audio' | 'undo') {
    if (alignment.busy) return;
    alignment.busy = true;
    try {
      if (mode === 'undo') {
        await command('undo-subtitle-sync');
        if (isDemoMode && savedDelays) {
          await command('set-sub-delay', savedDelays[0]);
          await command('set-sub-secondary-delay', savedDelays[1]);
        }
        alignment.summary = '已恢复对齐前的时间轴';
        alignment.undo = false;
      } else {
        const before: [number, number] = [snap.primarySubDelay ?? 0, snap.secondarySubDelay ?? 0];
        const data = await (mode === 'dual'
          ? emby.syncDualSubtitles(session.sessionId)
          : emby.syncAudioSubtitle(session.sessionId));
        if (!isCurrent()) return;
        const offset =
          (mode === 'dual' ? data.secondaryOffsetSeconds : data.primaryOffsetSeconds) ??
          data.offsetSeconds;
        const scale = data.secondaryTimeScale ?? (isDemoMode && mode === 'dual' ? 1 : undefined);
        if (isDemoMode && data.method === 'preview') {
          await command(mode === 'dual' ? 'set-sub-secondary-delay' : 'set-sub-delay', offset || 0);
        }
        savedDelays = before;
        const detail = [
          data.summary || (data.method === 'preview' ? '演示对齐' : data.method),
          Number.isFinite(offset) ? '偏移 ' + offset.toFixed(2) + ' s' : '',
          scale ? 'FPS ×' + scale.toFixed(5) : '',
          Number.isFinite(data.confidence) ? '置信度 ' + Math.round(data.confidence * 100) + '%' : '',
        ].filter(Boolean);
        alignment.summary = detail.join(' · ');
        alignment.undo = data.method !== 'none';
        const fresh = await emby.getPlaybackSnapshot(session.sessionId);
        if (isCurrent()) {
          playerStore.snapshot = {
            ...playerStore.snapshot,
            primarySubDelay: fresh.primarySubDelay,
            secondarySubDelay: fresh.secondarySubDelay,
          };
        }
      }
    } catch (err) {
      if (isCurrent()) alignment.summary = errorMessage(err);
    } finally {
      if (isCurrent()) alignment.busy = false;
    }
  }

  async function configurePicture(next: PictureAdjustment) {
    const revision = ++pictureRevision;
    picture = next;
    try {
      await command('set-video-adjust', next);
      if (isCurrent() && revision === pictureRevision) committedPicture = next;
    } catch {
      if (isCurrent() && revision === pictureRevision) picture = committedPicture;
    }
  }

  async function configurePipeline(p: ColorPipeline) {
    try {
      await command('set-color-pipeline', p);
      if (isCurrent()) await preferencesStore.set('colorPipeline', p);
    } catch (err) {
      report(err);
    }
  }

  async function configureHardware(on: boolean) {
    try {
      await command('set-hwdec', on);
      if (isCurrent()) await preferencesStore.set('hardwareDecode', on);
    } catch (err) {
      report(err);
    }
  }

  let stats = $derived.by(() => {
    const live = playerStore.telemetry;
    if (!isDemoMode) return live;
    return {
      ...live,
      hwdecCurrent: preferencesStore.prefs.hardwareDecode ? 'D3D11VA' : 'SW',
      videoCodec: 'HEVC',
      width: 3840,
      height: 2160,
      fps: 23.976,
      droppedFrames: 0,
      videoBitrateKbps: 42600,
      audioCodec: 'TrueHD',
      audioChannels: 8,
      hdrTransfer: 'PQ',
      toneMapping: preferencesStore.prefs.colorPipeline.toneMapping,
      cacheSpeedBps: (17.5 + Math.sin(Math.floor(snap.positionSeconds / 2) * 0.2) * 0.8) * 1048576,
      bufferedSeconds: Math.max(0, snap.bufferedSeconds - snap.positionSeconds),
    };
  });

  let spec = $derived(session.videoSpec);
  let badges = $derived(
    [
      stats.hwdecCurrent ? (/^(no|sw|none|software)$/i.test(stats.hwdecCurrent) ? 'SW' : 'HW') : '',
      formatVideoCodecBadge(stats.videoCodec || spec?.videoCodec || active.item.videoCodec),
      formatDynamicRangeBadge(
        false,
        false,
        spec?.hdrLabel ||
          active.item.hdrLabel ||
          (stats.hdrTransfer?.match(/pq|2084/i) ? 'HDR10' : stats.hdrTransfer),
      ),
      formatResolutionBadge(stats.width ?? spec?.width, stats.height ?? spec?.height) ||
        spec?.resolutionLabel ||
        active.item.resolutionLabel,
      formatFpsBadge(stats.fps || spec?.fps || active.item.frameRate),
      formatBitrateBadge(stats.videoBitrateKbps, true) || formatBitrateBadge(spec?.bitrate),
    ].filter((s): s is string => Boolean(s)),
  );

  let hasNextEpisode = $derived(index >= 0 && index < queue.length - 1);
  let decoderModified = $derived.by(() => {
    const p = preferencesStore.prefs.colorPipeline;
    const d = defaultPreferences.colorPipeline;
    return (
      p.dynamicRange !== d.dynamicRange ||
      p.toneMapping !== d.toneMapping ||
      p.rangeBoost !== d.rangeBoost ||
      p.colorMode !== d.colorMode ||
      p.deinterlace !== d.deinterlace ||
      picture.aspect !== neutralPicture.aspect ||
      picture.brightness !== neutralPicture.brightness ||
      picture.contrast !== neutralPicture.contrast ||
      picture.saturation !== neutralPicture.saturation ||
      picture.gamma !== neutralPicture.gamma
    );
  });
  let timelineMarkers = $derived({
    introEndSeconds: session.skipIntroEnd ?? undefined,
    creditsStartSeconds: session.skipOutroStart ?? undefined,
  });

  let skipKind = $derived.by<'intro' | 'outro' | null>(() => {
    if (
      session.skipIntroEnd != null &&
      session.skipIntroEnd > 0 &&
      playbackTime >= (session.skipIntroStart ?? 0) &&
      playbackTime < session.skipIntroEnd
    ) {
      return 'intro';
    }
    if (
      session.skipOutroStart != null &&
      session.skipOutroStart > 0 &&
      playbackTime >= session.skipOutroStart &&
      playbackTime < duration
    ) {
      return 'outro';
    }
    return null;
  });
  let skip = $derived(
    skipKind === 'intro'
      ? { label: '跳过片头', isOutro: false }
      : skipKind === 'outro'
        ? { label: hasNextEpisode ? '跳过片尾 · 下一集' : '跳过片尾', isOutro: true }
        : null,
  );

  let skippedIntro = false;
  let skippedOutro = false;
  let advanced = false;

  $effect(() => {
    if (!preferencesStore.prefs.skipIntroOutro || !skip || snap.paused || waiting || failure) return;
    if (skip.isOutro ? skippedOutro : skippedIntro) return;
    if (skip.isOutro) skippedOutro = true;
    else skippedIntro = true;
    untrack(skipSegment);
  });

  $effect(() => {
    if (
      !advanced &&
      snap.ended &&
      snap.endReason === 'eof' &&
      !failure &&
      preferencesStore.prefs.autoPlayNext &&
      index >= 0 &&
      queue[index + 1]
    ) {
      advanced = true;
      untrack(() => episode(1));
    }
  });

  function skipSegment() {
    if (skip?.isOutro && index >= 0 && queue[index + 1]) episode(1);
    else if (skip) void command('seek', skip.isOutro ? duration : session.skipIntroEnd);
  }

  $effect(() => {
    const pos = snap.positionSeconds;
    const rate = snap.speed;
    const stopped = snap.paused || snap.seeking || snap.buffering || snap.ended || Boolean(failure);
    const end = duration;
    const smooth = isDemoMode || visible;
    playbackTime = pos;
    if (stopped || !smooth) return;
    const anchor = performance.now();
    let raf = 0;
    function frame(now: number) {
      playbackTime = Math.min(end || Infinity, pos + ((now - anchor) * rate) / 1000);
      raf = requestAnimationFrame(frame);
    }
    raf = requestAnimationFrame(frame);
    return () => cancelAnimationFrame(raf);
  });

  const dialogue = [
    [['– 别太兴奋 鲁滨逊太太', '– 谢谢您'], ['– Yeah. Easy there, Mrs. Robinson.', '– Thank you.']],
    [['– 你听到了吗？'], ['– Did you hear that?']],
    [['– 我们还有时间。'], ['– We still have time.']],
  ];

  function demoLines(id: number, delay: number) {
    if (!isDemoMode || id <= 0) return [];
    const t = playbackTime - delay;
    if (imported[id]) return previewLines(imported[id], t);
    const trackIndex = session.subtitleTracks?.findIndex((track) => track.id === id) ?? 0;
    return t < 0 ? [] : dialogue[Math.floor(t / 8) % dialogue.length][trackIndex === 1 ? 1 : 0];
  }

  let primary = $derived(demoLines(snap.primarySubId, snap.primarySubDelay ?? 0));
  let secondary = $derived(demoLines(snap.secondarySubId, snap.secondarySubDelay ?? 0));

  let demoComments = $derived.by(() => {
    if (!isDemoMode || playerStore.comments.length || playerStore.danmaku?.matched) return [];
    const lines = ['这个镜头的光线真好', '原来这里就有伏笔了', '好喜欢这段对白', '再看一遍还是很精彩', '这一幕记了好久'];
    const items: DanmakuComment[] = [];
    for (let t = 0, i = 0; t < Math.max(60, duration); t += 2.5 + (i % 7), i++) {
      items.push({
        timeSeconds: t,
        mode: i === 0 ? 'top' : 'scroll',
        color: 0xffffff,
        text: lines[i % lines.length],
      });
    }
    return items;
  });

  let comments = $derived(playerStore.comments.length ? playerStore.comments : demoComments);
  let heatmap = $derived.by(() => {
    if (playerStore.danmakuHeatmap.length) return playerStore.danmakuHeatmap;
    const bins = Array<number>(72).fill(0);
    for (const c of comments) {
      if (c.timeSeconds >= 0 && c.timeSeconds <= duration) {
        bins[Math.min(71, Math.floor((c.timeSeconds / Math.max(1, duration)) * 72))]++;
      }
    }
    return bins;
  });

  let drawerTitle = $derived(
    drawer === 'decoder'
      ? '解码与显示'
      : drawer === 'episodes'
        ? '选集与章节'
        : drawer === 'danmaku'
          ? '弹幕'
          : '音轨与字幕',
  );

  onMount(() => {
    if (snap.videoAdjust) picture = committedPicture = { ...neutralPicture, ...snap.videoAdjust };
    wake();
    stage?.focus({ preventScroll: true });
    void emby
      .refreshPlaybackStats(session.sessionId)
      .then((data: PlaybackTelemetry) => {
        if (isCurrent() && !playerStore.telemetry.videoCodec) playerStore.telemetry = data;
      })
      .catch(report);
    if (isDemoMode && snap.secondarySubId <= 0) {
      const subTrack = session.subtitleTracks?.find((t) => t.id !== snap.primarySubId);
      if (subTrack) void command('set-sub-secondary', subTrack.id);
    }
    if (active.item.seriesId) {
      selectedSeason = active.item.seasonId ?? '';
      void emby
        .getSeasons(active.item.seriesId)
        .then((rows) => {
          if (isCurrent()) seasons = rows ?? [];
        })
        .catch((err) => {
          if (isCurrent()) episodeError = errorMessage(err);
        });
      if (!active.episodesQueue.length && selectedSeason) void selectSeason(selectedSeason);
    }
    return () => {
      disposed = true;
      clearTimeout(hideTimer);
      clearTimeout(clickTimer);
      clearTimeout(holdTimer);
      clearTimeout(noticeTimer);
    };
  });
</script>

<svelte:window
  onkeydown={keydown}
  onkeyup={(e) => {
    if (e.key === 'ArrowRight') release('key');
  }}
  onpointermove={wake}
  onpointerup={() => release('mouse')}
  onpointercancel={() => release('mouse', true)}
  onblur={() => release(undefined, true)}
/>
<svelte:document onfullscreenchange={() => (browserFull = Boolean(document.fullscreenElement))} />

<div
  class="surface"
  bind:clientWidth={stageWidth}
  style:--caption-unit={Math.max(0.53, Math.min(1.8, stageWidth / 1500))}
  class:sleeping={!visible}
>
  {#if isDemoMode}
    <CinemaStage paused={snap.paused} {picture} pipeline={preferencesStore.prefs.colorPipeline} />
  {/if}

  <button
    type="button"
    class="stage-input"
    aria-label="播放或暂停影片"
    bind:this={stage}
    onclick={stageClick}
    ondblclick={(e) => {
      e.preventDefault();
      clearTimeout(clickTimer);
      void fullscreen();
    }}
    oncontextmenu={(e) => e.preventDefault()}
    onpointerdown={(e) => {
      if (!drawer && (e.button === 0 || e.button === 2)) {
        e.currentTarget.setPointerCapture(e.pointerId);
        hold('mouse');
      }
    }}
  ></button>

  {#if dmEnabled && !failure && !waiting}
    <DanmakuCanvas
      {comments}
      options={danmakuOptions}
      positionSeconds={snap.positionSeconds}
      paused={snap.paused || Boolean(snap.ended)}
      buffering={snap.buffering || snap.seeking}
      playbackRate={snap.speed}
      mediaRatio={isDemoMode ? 2.39 : stats.width && stats.height ? stats.width / stats.height : 16 / 9}
      convertTC={danmakuOptions.zhConvert}
    />
  {/if}

  {#if isDemoMode}
    <CaptionLayout {primary} {secondary} {style} hudVisible={visible} />
  {/if}

  {#if failure}
    <div class="error-backdrop">
      <section class="failure" role="alert">
        <Icon name="alert-circle" size={30} strokeWidth={1.85} />
        <h2>播放中断</h2>
        <p>{failure}</p>
        <div class="actions">
          <button type="button" class="default" disabled={playerStore.isStarting} onclick={retry}>重试</button>
          <button type="button" onclick={switchLine}>切换线路</button>
          <button type="button" onclick={close}>返回</button>
        </div>
      </section>
    </div>
  {:else}
    {#if waiting || snap.buffering}
      <div class="loading" role="status">
        <i></i>
        <span>{waiting ? '正在打开影片' : '正在缓冲'}</span>
      </div>
    {/if}
    {#if turbo || notice}
      <div class="hint" role="status">{turbo ? '▶▶  2×' : notice}</div>
    {/if}
  {/if}

  <PlayerTopBar
    visible={visible && !failure}
    {title}
    wireSpeedText={formatWireSpeedMBs(stats.cacheSpeedBps)}
    statsOpen={telemetry}
    pinned={uiStore.windowState.alwaysOnTop}
    fullscreen={isDemoMode ? browserFull : uiStore.windowState.fullscreen}
    episodeBusy={playerStore.episodeBusy}
    onBack={close}
    onToggleTelemetry={() => (telemetry = !telemetry)}
    onTogglePin={pin}
    onHoverChrome={(v) => {
      hovered = v;
      wake();
    }}
  />

  <PlayerBottomBar
    bind:speedMenuOpen
    visible={visible && !failure}
    specBadges={badges}
    paused={snap.paused}
    currentTime={playbackTime}
    {duration}
    bufferedSeconds={snap.bufferedSeconds}
    {chapters}
    markers={timelineMarkers}
    {heatmap}
    showHeatmap={danmakuOptions.showHeatmap}
    seekStepSeconds={preferencesStore.prefs.seekStepSeconds}
    volume={snap.volume / 100}
    muted={snap.muted}
    playbackRate={snap.speed}
    fullscreen={isDemoMode ? browserFull : uiStore.windowState.fullscreen}
    danmakuEnabled={dmEnabled}
    hasSubtitlesActive={snap.primarySubId > 0 || snap.secondarySubId > 0}
    {decoderModified}
    canPrevEpisode={index > 0}
    canNextEpisode={hasNextEpisode}
    activeDrawer={drawer}
    skipBanner={!failure && !drawer ? skip : null}
    episodeBusy={playerStore.episodeBusy}
    onTogglePlay={() => void command('toggle-pause')}
    onSeekRelative={(d) => void command('seek-rel', d)}
    onSeekCommit={(s) => void command('seek', s)}
    onScrubStateChange={(v) => {
      scrubbing = v;
      wake();
    }}
    onPrevEpisode={() => episode(-1)}
    onNextEpisode={() => episode(1)}
    onToggleMute={toggleMute}
    onVolumeChange={(v) => changeVolume(v * 100)}
    onRateChange={(v) => void command('set-speed', v)}
    onOpenDrawer={openDrawer}
    onToggleDanmaku={toggleDanmaku}
    onToggleFullscreen={fullscreen}
    onSkipBannerAction={skipSegment}
    onHoverChrome={(v) => {
      hovered = v;
      wake();
    }}
  />

  {#if telemetry && !failure}
    <TelemetryHUD {stats} {badges} line={session.activeLineName} onClose={() => (telemetry = false)} />
  {/if}

  {#if drawer && !failure}
    <PlayerDrawer title={drawerTitle} dimmed={adjusting} bind:panelRef={panel} onClose={dismiss}>
      {#if drawer === 'tracks' || drawer === 'style'}
        <TracksStyleDrawer
          {session}
          {snap}
          tab={section}
          onTab={selectSection}
          {style}
          onStyle={editStyle}
          onPreview={(v) => (adjusting = v)}
          onCommand={command}
          {alignment}
          onAlign={align}
          onImported={(id, cues) => (imported = { ...imported, [id]: cues })}
        />
      {:else if drawer === 'decoder'}
        <DecoderVideoDrawer
          {badges}
          line={session.activeLineName}
          hw={preferencesStore.prefs.hardwareDecode}
          pipeline={preferencesStore.prefs.colorPipeline}
          {picture}
          onHardware={configureHardware}
          onPipeline={configurePipeline}
          onPicture={configurePicture}
          onLine={switchLine}
          onTelemetry={() => {
            dismiss();
            telemetry = true;
          }}
        />
      {:else if drawer === 'danmaku'}
        <DanmakuDrawer
          count={comments.length}
          preview={demoComments.length > 0}
          title={active.item.seriesName || active.item.name}
          enabled={dmEnabled}
          onToggle={toggleDanmaku}
          options={danmakuOptions}
          onOptions={editDanmaku}
        />
      {:else}
        <EpisodesChaptersDrawer
          currentItemId={active.item.id}
          episodes={listedEpisodes}
          {seasons}
          selectedSeasonId={selectedSeason}
          onSelectSeason={selectSeason}
          {chapters}
          currentChapterIndex={snap.currentChapter ?? -1}
          currentTime={playbackTime}
          episodesLoading={loadingEpisodes}
          episodesError={episodeError}
          episodeBusy={playerStore.episodeBusy}
          onSelectEpisode={selectEpisode}
          onSelectChapter={(i) => void command('set-chapter', i)}
        />
      {/if}
    </PlayerDrawer>
  {/if}
</div>

<style>
  .surface {
    position: absolute;
    inset: 0;
    background: transparent;
    font-family: var(--font-sans);
  }

  .stage-input {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    background: transparent;
    border: 0;
    outline: none;
    touch-action: manipulation;
  }

  .sleeping,
  .sleeping .stage-input {
    cursor: none;
  }

  .surface :global(button:focus-visible),
  .surface :global(input:focus-visible),
  .surface :global(textarea:focus-visible) {
    outline: 1.5px solid rgba(255, 255, 255, 0.36);
    outline-offset: -2px;
    box-shadow: none;
  }

  .surface .stage-input:focus {
    outline: 0;
  }

  .failure,
  .hint,
  .loading {
    color: #FFFFFF;
    border: 0.5px solid var(--hud-border);
    background: var(--hud-surface-elevated);
    backdrop-filter: blur(28px) saturate(145%);
    -webkit-backdrop-filter: blur(28px) saturate(145%);
    box-shadow: 0 18px 54px rgba(0, 0, 0, 0.5), inset 0 0.5px 0 rgba(255, 255, 255, 0.12);
  }

  .error-backdrop {
    position: absolute;
    z-index: 40;
    inset: 0;
    display: grid;
    place-items: center;
    background: rgba(0, 0, 0, 0.36);
  }

  .failure {
    display: grid;
    justify-items: center;
    gap: 12px;
    text-align: center;
    padding: 25px;
    width: min(380px, 90%);
    border-radius: 20px;
  }

  .failure h2 {
    font-size: 19px;
  }

  .failure p {
    font-size: 13px;
    color: #D0D1D6;
    overflow-wrap: anywhere;
  }

  .failure .actions {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .failure button {
    color: #F5F5F7;
    font-size: 12px;
    font-weight: 600;
    background: rgba(255, 255, 255, 0.10);
    border-radius: var(--r-md);
    padding: 7px 14px;
  }

  .failure button:hover {
    background: rgba(255, 255, 255, 0.20);
  }

  .failure button.default {
    background: #F5F5F7;
    color: #14161B;
  }

  .loading,
  .hint {
    position: absolute;
    z-index: 22;
    left: 50%;
    translate: -50% -50%;
    display: flex;
    align-items: center;
    gap: 9px;
    padding: 8px 16px;
    border-radius: var(--r-pill);
    pointer-events: none;
    font-size: 13px;
    font-weight: 600;
  }

  .loading {
    top: 50%;
  }

  .hint {
    top: 17%;
  }

  .loading i {
    width: 14px;
    height: 14px;
    border-radius: 50%;
    border: 2px solid rgba(255, 255, 255, 0.28);
    border-top-color: #FFFFFF;
    animation: app-spin 0.8s linear infinite;
  }
</style>
