<script lang="ts">
  import { onMount, tick, untrack } from 'svelte';
  import Icon from '../ui/Icon.svelte';
  import { defaultPreferences, emby, errorMessage, isDemoMode, type ColorPipeline,
    type DanmakuComment, type MediaItem, type PlaybackTelemetry, type SubtitleStyleConfig } from '../../lib/api';
  import { appStore } from '../../lib/stores/app.svelte';
  import { playerStore, type ActivePlayback } from '../../lib/stores/player.svelte';
  import { themeStore } from '../../lib/stores/theme.svelte';
  import { previewLines, type PreviewCue } from '../../lib/utils/captionDisplay';
  import { formatBitrateBadge, formatDynamicRangeBadge, formatFpsBadge, formatResolutionBadge, formatVideoCodecBadge,
    formatWireSpeedMBs } from '../../lib/utils/playbackFormats';
  import CaptionLayout from './CaptionLayout.svelte';
  import CinemaStage from './CinemaStage.svelte';
  import DanmakuCanvas from './DanmakuCanvas.svelte';
  import DanmakuDrawer from './DanmakuDrawer.svelte';
  import DecoderVideoDrawer, { neutralPicture, type PictureAdjustment } from './DecoderVideoDrawer.svelte';
  import EpisodesChaptersDrawer from './EpisodesChaptersDrawer.svelte';
  import PlayerHUD, { type PlayerDrawerTab } from './PlayerHUD.svelte';
  import TelemetryHUD from './TelemetryHUD.svelte';
  import TracksStyleDrawer from './TracksStyleDrawer.svelte';

  let { active, failure, waiting, retry, switchLine }: {
    active: ActivePlayback; failure?: string | null; waiting: boolean; retry: () => void; switchLine: () => void;
  } = $props();
  let session = $derived(active.session);
  let snap = $derived(playerStore.snapshot);
  let duration = $derived(snap.durationSeconds || session.durationSeconds);
  let title = $derived([active.item.seriesName || session.subtitle, active.item.episodeNumber ?
    'S' + String(active.item.seasonNumber ?? 1).padStart(2,'0') + 'E' + String(active.item.episodeNumber).padStart(2,'0') : '',
    session.title].filter((v,i,a) => v && a.indexOf(v) === i).join('  ·  '));
  let chapters = $derived(snap.chapters?.length ? snap.chapters : session.chapters ?? []);
  let episodes = $state<MediaItem[]>([]);
  let queue = $derived(active.episodesQueue?.length ? active.episodesQueue : episodes);
  let index = $derived(queue.findIndex(e => e.id === active.item.id));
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
    selectedSeason = id; loadingEpisodes = true; episodeError = '';
    try {
      const rows = await emby.getEpisodes(seriesId, id);
      if (current() && request === seasonRequest) {
        browsedEpisodes = rows ?? [];
        if (id === active.item.seasonId) episodes = rows ?? [];
      }
    } catch (err) { if (request === seasonRequest) episodeError = errorMessage(err); }
    finally { if (request === seasonRequest) loadingEpisodes = false; }
  }
  function selectEpisode(ep: MediaItem) {
    if (ep.id === active.item.id || playerStore.episodeBusy) return;
    const action = active.episodesQueue.some(e => e.id === ep.id) ? playerStore.switchEpisode(ep)
      : playerStore.openPlayback(ep, { fromBeginning: true, episodesQueue: listedEpisodes });
    void action.catch(reportTransition);
  }
  let playbackTime = $state(0);
  let awake = $state(true), hovered = $state(false), scrubbing = $state(false), adjusting = $state(false);
  let drawer = $state<PlayerDrawerTab | null>(null);
  let section = $state<'tracks' | 'style' | 'online'>('tracks');
  let telemetry = $state(false), browserFull = $state(false);
  let turbo = $state(false), notice = $state('');
  let speedMenuOpen = $state(false);
  let visible = $derived(awake || speedMenuOpen || hovered || scrubbing || !!drawer || snap.paused || !!failure || waiting);
  let stageWidth = $state(1440);
  let panel = $state<HTMLElement>();
  let stage: HTMLButtonElement;
  let previousFocus: HTMLElement | null = null;
  let hideTimer: ReturnType<typeof setTimeout>, clickTimer: ReturnType<typeof setTimeout>;
  let holdTimer: ReturnType<typeof setTimeout>, noticeTimer: ReturnType<typeof setTimeout>;
  let held: 'mouse' | 'key' | null = null;
  let oldRate = 1, ignoreClick = false, disposed = false;
  let picture = $state<PictureAdjustment>({ ...neutralPicture });
  let committedPicture = { ...neutralPicture };
  let pictureRevision = 0;
  let styleDraft = $state<SubtitleStyleConfig | null>(null);
  let style = $derived(styleDraft ?? themeStore.prefs.subtitle);
  let alignment = $state({ busy: false, summary: '', undo: false });
  let savedDelays: [number, number] | null = null;
  let imported = $state<Record<number, PreviewCue[]>>({});
  let previewDanmaku = $state(isDemoMode);
  let dmEnabled = $derived(previewDanmaku || themeStore.prefs.danmaku.enabled);
  const current = () => !disposed && playerStore.active?.session.sessionId === session.sessionId;
  const report = (err: unknown) => { if (current()) appStore.showToast(errorMessage(err), 'error'); };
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
      if (current()) return playerStore.command(name, request.value);
    });
    pendingCommand = task.catch(report);
    return task;
  }
  function wake() {
    awake = true; clearTimeout(hideTimer);
    hideTimer = setTimeout(() => awake = false, 2800);
  }
  function hint(text: string) {
    clearTimeout(noticeTimer); notice = text; noticeTimer = setTimeout(() => notice = '', 1100); wake();
  }
  const reportTransition = (err: unknown) => appStore.showToast(errorMessage(err), 'error');
  function close() { void playerStore.close(isDemoMode ? playbackTime : snap.positionSeconds).catch(reportTransition); }
  function episode(delta: number) {
    const ep = index >= 0 ? queue[index + delta] : null;
    if (ep) void playerStore.switchEpisode(ep).catch(reportTransition);
  }
  function openDrawer(tab: PlayerDrawerTab) {
    if (drawer === tab) { dismiss(); return; }
    if (!drawer) previousFocus = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    drawer = tab; adjusting = false;
    if (tab === 'style' || tab === 'tracks') section = tab;
    wake(); void tick().then(() => panel?.focus({ preventScroll: true }));
  }
  function dismiss() {
    drawer = null; adjusting = false; wake();
    previousFocus?.focus({ preventScroll: true }); previousFocus = null;
  }
  function selectSection(tab: typeof section) { section = tab; drawer = tab === 'style' ? 'style' : 'tracks'; }
  async function fullscreen() {
    try {
      if (!isDemoMode) await emby.windowToggleFullscreen();
      else if (document.fullscreenElement) await document.exitFullscreen();
      else await document.documentElement.requestFullscreen();
    } catch (err) { report(err); }
  }
  async function pin() {
    try {
      await emby.windowSetAlwaysOnTop(!appStore.windowState.alwaysOnTop);
      appStore.windowState = await emby.getWindowState();
    } catch (err) { report(err); }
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
    if (themeStore.prefs.danmaku.enabled !== desired) void playerStore.toggleDanmaku().catch(report);
  }
  function hold(kind: 'mouse' | 'key') {
    if (held || failure || !current()) return;
    held = kind; ignoreClick = false;
    holdTimer = setTimeout(() => {
      oldRate = snap.speed; turbo = true; ignoreClick = true;
      void command('set-speed', 2);
    }, 420);
  }
  function release(kind?: 'mouse' | 'key', cancelled = false) {
    if (!held || (kind && held !== kind)) return;
    const wasHeld = held; held = null; clearTimeout(holdTimer);
    if (turbo) { turbo = false; void command('set-speed', oldRate); }
    else if (wasHeld === 'key' && !cancelled) void command('seek-rel', themeStore.prefs.seekStepSeconds);
    if (cancelled) ignoreClick = true;
  }
  function stageClick(e: MouseEvent) {
    if (ignoreClick) { ignoreClick = false; return; }
    if (drawer) { dismiss(); return; }
    if (e.detail === 0) { void command('toggle-pause'); return; }
    if (e.detail === 1) clickTimer = setTimeout(() => void command('toggle-pause'), 245);
    else clearTimeout(clickTimer);
  }
  function keydown(e: KeyboardEvent) {
    if (e.isComposing || e.altKey || e.ctrlKey || e.metaKey || appStore.linePickerServerId) return;
    const key = e.key.toLowerCase();
    if (key === 'escape') {
      if (e.defaultPrevented) return;
      e.preventDefault(); e.stopPropagation();
      if (drawer) dismiss(); else if (telemetry) telemetry = false;
      else if (document.fullscreenElement || appStore.windowState.fullscreen) void fullscreen(); else close();
      return;
    }
    const target = e.target instanceof HTMLElement ? e.target : null;
    if (failure || target?.closest('input,textarea,select,[contenteditable=true],[role=slider]')) return;
    if (key === ' ' && target?.closest('button') && target !== stage && target.matches(':focus-visible')) return;
    if (key === 'tab') { wake(); return; }
    if (e.defaultPrevented || e.repeat && !['arrowup','arrowdown','arrowleft','arrowright'].includes(key)) return;
    const rates = [0.5,.75,1,1.25,1.5,2,2.5,3];
    switch (key) {
      case ' ': void command('toggle-pause'); break;
      case 'arrowleft': void command('seek-rel', -themeStore.prefs.seekStepSeconds); break;
      case 'arrowright': if (!e.repeat) hold('key'); break;
      case 'arrowup': case 'arrowdown': {
        const vol = Math.min(100, Math.max(0, snap.volume + (key === 'arrowup' ? 5 : -5)));
        changeVolume(vol); hint('音量 ' + vol + '%'); break;
      }
      case 'f': void fullscreen(); break;
      case 'm': toggleMute(); break;
      case 'd': toggleDanmaku(); break;
      case 'i': telemetry = !telemetry; break;
      case '[': case ']': void command('set-speed', key === ']' ? rates.find(r => r > snap.speed) ?? 3 :
        [...rates].reverse().find(r => r < snap.speed) ?? .5); break;
      case 'c': {
        const ids = [0, ...(snap.subtitleTracks ?? []).map(t => t.id)];
        void command('set-sub-primary', ids[(ids.indexOf(snap.primarySubId) + 1) % ids.length]); break;
      }
      case 'n': episode(1); break;
      case 'p': episode(-1); break;
      default: return;
    }
    e.preventDefault(); wake();
  }

  let queuedStyle: SubtitleStyleConfig | null = null;
  let writingStyle = false;
  async function flushStyle() {
    if (writingStyle || !current()) return;
    writingStyle = true;
    try {
      while (queuedStyle && current()) {
        const next = queuedStyle; queuedStyle = null;
        await playerStore.applySubtitleStyle(next);
      }
    } catch (err) { report(err); }
    finally { writingStyle = false; }
  }
  $effect(() => {
    const next = styleDraft ? { ...styleDraft, hudLiftPct: visible ? styleDraft.hudLiftPct : 0 } : themeStore.buildSubtitleStyleConfig(visible);
    const timer = setTimeout(() => { queuedStyle = next; void flushStyle(); }, 32);
    return () => clearTimeout(timer);
  });
  function editStyle(next: SubtitleStyleConfig, commit: boolean) {
    styleDraft = commit ? null : next;
    if (commit) void themeStore.set('subtitle', next).catch(report);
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
        alignment.summary = '已恢复对齐前的时间轴'; alignment.undo = false;
      } else {
        const before: [number, number] = [snap.primarySubDelay ?? 0, snap.secondarySubDelay ?? 0];
        const result = await (mode === 'dual' ? emby.syncDualSubtitles(session.sessionId) : emby.syncAudioSubtitle(session.sessionId));
        if (!current()) return;
        const data = result as typeof result & { secondaryTimeScale?: number; secondaryOffsetSeconds?: number; primaryOffsetSeconds?: number };
        const offset = (mode === 'dual' ? data.secondaryOffsetSeconds : data.primaryOffsetSeconds) ?? data.offsetSeconds;
        const scale = data.secondaryTimeScale ?? (isDemoMode && mode === 'dual' ? 1 : undefined);
        if (isDemoMode && data.method === 'preview') await command(mode === 'dual' ? 'set-sub-secondary-delay' : 'set-sub-delay', offset || 0);
        savedDelays = before;
        const detail = [data.summary || (data.method === 'preview' ? '演示对齐' : data.method), Number.isFinite(offset) ? '偏移 ' + offset.toFixed(2) + ' s' : '',
          scale ? 'FPS ×' + scale.toFixed(5) : '',
          Number.isFinite(data.confidence) ? '置信度 ' + Math.round(data.confidence * 100) + '%' : ''].filter(Boolean);
        alignment.summary = detail.join(' · '); alignment.undo = data.method !== 'none';
        const fresh = await emby.getPlaybackSnapshot(session.sessionId);
        if (current()) playerStore.snapshot = { ...playerStore.snapshot, primarySubDelay: fresh.primarySubDelay, secondarySubDelay: fresh.secondarySubDelay };
      }
    } catch (err) { alignment.summary = errorMessage(err); }
    finally { alignment.busy = false; }
  }
  async function configurePicture(next: PictureAdjustment) {
    const revision = ++pictureRevision;
    picture = next;
    try {
      await command('set-video-adjust', next);
      if (current() && revision === pictureRevision) committedPicture = next;
    } catch {
      if (current() && revision === pictureRevision) picture = committedPicture;
    }
  }
  async function configurePipeline(p: ColorPipeline) {
    try { await command('set-color-pipeline', p); if (current()) await themeStore.set('colorPipeline', p); } catch (err) { report(err); }
  }
  async function configureHardware(on: boolean) {
    try { await command('set-hwdec', on); if (current()) await themeStore.set('hardwareDecode', on); } catch (err) { report(err); }
  }
  let stats = $derived.by(() => {
    const live = playerStore.telemetry;
    if (!isDemoMode) return live;
    return { ...live, hwdecCurrent: themeStore.prefs.hardwareDecode ? 'D3D11VA' : 'SW', videoCodec: 'HEVC',
      width: 3840, height: 2160, fps: 23.976, droppedFrames: 0, videoBitrateKbps: 42600,
      audioCodec: 'TrueHD', audioChannels: 8, hdrTransfer: 'PQ', toneMapping: themeStore.prefs.colorPipeline.toneMapping,
      cacheSpeedBps: (17.5 + Math.sin(Math.floor(snap.positionSeconds / 2) * .2) * .8) * 1048576, bufferedSeconds: snap.bufferedSeconds };
  });
  let spec = $derived(session.videoSpec);
  let badges = $derived([
    stats.hwdecCurrent ? (/^(no|sw|none|software)$/i.test(stats.hwdecCurrent) ? 'SW' : 'HW') : '',
    formatVideoCodecBadge(stats.videoCodec || spec?.videoCodec || active.item.videoCodec),
    formatDynamicRangeBadge(false, false, spec?.hdrLabel || active.item.hdrLabel || (stats.hdrTransfer?.match(/pq|2084/i) ? 'HDR10' : stats.hdrTransfer)),
    formatResolutionBadge(stats.width ?? spec?.width, stats.height ?? spec?.height) || spec?.resolutionLabel || active.item.resolutionLabel,
    formatFpsBadge(stats.fps || spec?.fps || active.item.frameRate), formatBitrateBadge(stats.videoBitrateKbps, true) || formatBitrateBadge(spec?.bitrate),
  ].filter((s): s is string => !!s));
  let skip = $derived.by(() => {
    if (session.skipIntroEnd != null && session.skipIntroEnd > 0 && playbackTime >= (session.skipIntroStart ?? 0) && playbackTime < session.skipIntroEnd)
      return { label: '跳过片头', isOutro: false };
    if (session.skipOutroStart != null && session.skipOutroStart > 0 && playbackTime >= session.skipOutroStart && playbackTime < duration)
      return { label: index >= 0 && queue[index + 1] ? '跳过片尾 · 下一集' : '跳过片尾', isOutro: true };
    return null;
  });
  let skippedIntro = false, skippedOutro = false, advanced = false;
  $effect(() => {
    if (!themeStore.prefs.skipIntroOutro || !skip || snap.paused || waiting || failure) return;
    if (skip.isOutro ? skippedOutro : skippedIntro) return;
    if (skip.isOutro) skippedOutro = true; else skippedIntro = true;
    untrack(skipSegment);
  });
  $effect(() => {
    if (!advanced && snap.ended && !failure && themeStore.prefs.autoPlayNext && index >= 0 && queue[index + 1] &&
        duration > 0 && snap.positionSeconds >= duration - 2) {
      advanced = true; untrack(() => episode(1));
    }
  });
  function skipSegment() {
    if (skip?.isOutro && index >= 0 && queue[index + 1]) episode(1);
    else if (skip) void command('seek', skip.isOutro ? duration : session.skipIntroEnd);
  }

  $effect(() => {
    const pos = snap.positionSeconds, rate = snap.speed, stopped = snap.paused || snap.seeking || snap.buffering || snap.ended || !!failure;
    const end = duration, anchor = performance.now();
    let raf = 0;
    playbackTime = pos;
    if (stopped) return;
    function frame(now: number) {
      playbackTime = Math.min(end || Infinity, pos + (now - anchor) * rate / 1000);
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
    const trackIndex = session.subtitleTracks?.findIndex(track => track.id === id) ?? 0;
    return t < 0 ? [] : dialogue[Math.floor(t / 8) % dialogue.length][trackIndex === 1 ? 1 : 0];
  }
  let primary = $derived(demoLines(snap.primarySubId, snap.primarySubDelay ?? 0));
  let secondary = $derived(demoLines(snap.secondarySubId, snap.secondarySubDelay ?? 0));
  let demoComments = $derived.by(() => {
    if (!isDemoMode || playerStore.comments.length || playerStore.danmaku?.matched) return [];
    const lines = ['这个镜头的光线真好', '原来这里就有伏笔了', '好喜欢这段对白', '再看一遍还是很精彩', '这一幕记了好久'];
    const items: DanmakuComment[] = [];
    for (let t = 0, i = 0; t < Math.max(60,duration); t += 2.5 + (i % 7), i++) {
      items.push({ timeSeconds: t, mode: i === 0 ? 'top' : 'scroll', color: 0xffffff, text: lines[i % lines.length] });
    }
    return items;
  });
  let comments = $derived(playerStore.comments.length ? playerStore.comments : demoComments);
  let heatmap = $derived.by(() => {
    if (playerStore.danmakuHeatmap.length) return playerStore.danmakuHeatmap;
    const bins = Array<number>(72).fill(0);
    for (const c of comments) if (c.timeSeconds >= 0 && c.timeSeconds <= duration) bins[Math.min(71,Math.floor(c.timeSeconds / Math.max(1,duration) * 72))]++;
    return bins;
  });
  onMount(() => {
    if (snap.videoAdjust) picture = committedPicture = { ...neutralPicture, ...snap.videoAdjust };
    wake(); stage?.focus({ preventScroll: true });
    void emby.refreshPlaybackStats(session.sessionId).then((data: PlaybackTelemetry) => {
      if (current() && !playerStore.telemetry.videoCodec) playerStore.telemetry = data;
    }).catch(report);
    if (isDemoMode && snap.secondarySubId <= 0) {
      const sub = session.subtitleTracks?.find(t => t.id !== snap.primarySubId);
      if (sub) void command('set-sub-secondary', sub.id);
    }
    if (active.item.seriesId) {
      selectedSeason = active.item.seasonId ?? '';
      void emby.getSeasons(active.item.seriesId).then(rows => seasons = rows ?? [])
        .catch(err => episodeError = errorMessage(err));
      if (!active.episodesQueue.length && selectedSeason) void selectSeason(selectedSeason);
    }
    return () => {
      disposed = true; clearTimeout(hideTimer); clearTimeout(clickTimer); clearTimeout(holdTimer); clearTimeout(noticeTimer);
    };
  });
</script>

<svelte:window onkeydown={keydown} onkeyup={e => { if (e.key === 'ArrowRight') release('key'); }}
  onpointermove={wake} onpointerup={() => release('mouse')} onpointercancel={() => release('mouse', true)}
  onblur={() => release(undefined,true)} />
<svelte:document onfullscreenchange={() => browserFull = !!document.fullscreenElement} />

<div class="surface" bind:clientWidth={stageWidth} style:--caption-unit={Math.max(.53,Math.min(1.8,stageWidth / 1500))} class:sleeping={!visible} class:adjusting>
  {#if isDemoMode}<CinemaStage paused={snap.paused} {picture} pipeline={themeStore.prefs.colorPipeline} />{/if}
  <button class="stage-input" aria-label="播放或暂停影片" bind:this={stage} onclick={stageClick}
    ondblclick={e => { e.preventDefault(); clearTimeout(clickTimer); void fullscreen(); }}
    oncontextmenu={e => e.preventDefault()}
    onpointerdown={e => { if (e.button === 0 || e.button === 2) { e.currentTarget.setPointerCapture(e.pointerId); hold('mouse'); } }}></button>
  {#if dmEnabled && !failure && !waiting}
    <DanmakuCanvas {comments} options={themeStore.prefs.danmaku} positionSeconds={snap.positionSeconds}
      paused={snap.paused || !!snap.ended} buffering={snap.buffering || snap.seeking} playbackRate={snap.speed}
      mediaRatio={isDemoMode ? 2.39 : stats.width && stats.height ? stats.width / stats.height : 16/9} convertTC={themeStore.prefs.danmaku.zhConvert} />
  {/if}
  {#if isDemoMode}
    <CaptionLayout {primary} {secondary} {style} hudVisible={visible} />
  {/if}
  {#if failure}
    <div class="error-backdrop"><section class="failure" role="alert">
      <Icon name="alert-circle" size={30} strokeWidth={1.85} /><h2>播放中断</h2><p>{failure}</p>
      <div class="actions"><button class="default" disabled={playerStore.isStarting} onclick={retry}>重试</button>
        <button onclick={switchLine}>切换线路</button><button onclick={close}>返回</button></div>
    </section></div>
  {:else}
    {#if waiting || snap.buffering}<div class="loading" role="status"><i></i>{waiting ? '正在打开影片' : '正在缓冲'}</div>{/if}
    {#if turbo || notice}<div class="hint" role="status">{turbo ? '▶▶  2×' : notice}</div>{/if}
  {/if}
  <PlayerHUD bind:speedMenuOpen visible={visible && !failure} {title} specBadges={badges} wireSpeedText={formatWireSpeedMBs(stats.cacheSpeedBps)}
    paused={snap.paused} currentTime={playbackTime} {duration} bufferedSeconds={snap.bufferedSeconds}
    {chapters} markers={{ introEndSeconds: session.skipIntroEnd ?? undefined, creditsStartSeconds: session.skipOutroStart ?? undefined }}
    {heatmap} showHeatmap={themeStore.prefs.danmaku.showHeatmap} volume={snap.volume / 100} muted={snap.muted}
    playbackRate={snap.speed} fullscreen={isDemoMode ? browserFull : appStore.windowState.fullscreen}
    pinned={appStore.windowState.alwaysOnTop} statsOpen={telemetry} danmakuEnabled={dmEnabled}
    hasSubtitlesActive={snap.primarySubId > 0 || snap.secondarySubId > 0} activeDrawer={drawer}
    decoderModified={JSON.stringify(themeStore.prefs.colorPipeline) !== JSON.stringify(defaultPreferences.colorPipeline) ||
      JSON.stringify(picture) !== JSON.stringify(neutralPicture)}
    canPrevEpisode={index > 0} canNextEpisode={index >= 0 && index < queue.length-1}
    episodeBusy={playerStore.episodeBusy} skipBanner={!failure && !drawer ? skip : null} onSkipBannerAction={skipSegment}
    onBack={close} onTogglePlay={() => command('toggle-pause')} onSeekRelative={d => command('seek-rel',d)}
    onSeekCommit={s => command('seek',s)} onScrubStateChange={v => { scrubbing = v; wake(); }}
    onPrevEpisode={() => episode(-1)} onNextEpisode={() => episode(1)} onToggleMute={toggleMute}
    onVolumeChange={v => changeVolume(v*100)} onRateChange={v => command('set-speed',v)}
    onOpenDrawer={openDrawer} onToggleTelemetry={() => telemetry = !telemetry} onTogglePin={pin} onToggleFullscreen={fullscreen}
    onToggleDanmaku={toggleDanmaku} onHoverChrome={v => { hovered = v; wake(); }} />
  {#if telemetry && !failure}
    <TelemetryHUD {stats} {badges} line={session.activeLineName} onClose={() => telemetry = false} />
  {/if}
  {#if drawer && !failure}
    <aside class="drawer" tabindex="-1" bind:this={panel} aria-label={drawer === 'decoder' ? '解码与显示' : drawer === 'episodes' ? '选集与章节' : drawer === 'danmaku' ? '弹幕' : '音轨与字幕'}>
      <header><h2>{drawer === 'decoder' ? '解码与显示' : drawer === 'episodes' ? '选集与章节' : drawer === 'danmaku' ? '弹幕' : '音轨与字幕'}</h2>
        <button class="close" aria-label="关闭面板" onclick={dismiss}><Icon name="x" size={14} /></button></header>
      <div class="drawer-scroll">
        {#if drawer === 'tracks' || drawer === 'style'}
          <TracksStyleDrawer {session} {snap} tab={section} onTab={selectSection} {style} onStyle={editStyle} onPreview={v => adjusting = v}
            onCommand={command} {alignment} onAlign={align} onImported={(id,cues) => imported = { ...imported,[id]: cues }} />
        {:else if drawer === 'decoder'}
          <DecoderVideoDrawer {badges} line={session.activeLineName} hw={themeStore.prefs.hardwareDecode}
            pipeline={themeStore.prefs.colorPipeline} {picture} onHardware={configureHardware} onPipeline={configurePipeline}
            onPicture={configurePicture} onLine={switchLine} onTelemetry={() => { dismiss(); telemetry = true; }} />
        {:else if drawer === 'danmaku'}
          <DanmakuDrawer count={comments.length} preview={demoComments.length > 0} title={active.item.seriesName || active.item.name} enabled={dmEnabled} onToggle={toggleDanmaku} />
        {:else}
          <EpisodesChaptersDrawer currentItemId={active.item.id} episodes={listedEpisodes} {seasons} selectedSeasonId={selectedSeason} onSelectSeason={selectSeason} {chapters} currentTime={playbackTime}
            episodesLoading={loadingEpisodes} episodesError={episodeError} episodeBusy={playerStore.episodeBusy}
            onSelectEpisode={selectEpisode}
            onSelectChapter={i => command('set-chapter',i)} />
        {/if}
      </div>
    </aside>
  {/if}
</div>

<style>
  .surface { position: absolute; inset: 0; background: transparent; font-family: var(--font-sans); }
  .stage-input { position: absolute; inset: 0; width: 100%; height: 100%; background: transparent; border: 0; outline: none; touch-action: manipulation; }
  .sleeping, .sleeping .stage-input { cursor: none; }
  .surface :global(button:focus-visible), .surface :global(input:focus-visible), .surface :global(textarea:focus-visible) {
    outline: 1.5px solid rgba(255, 255, 255, 0.36); outline-offset: -2px; box-shadow: none;
  }
  .surface .stage-input:focus { outline: 0; }
  .failure, .hint, .loading { color: #fff; border: 1px solid rgba(255,255,255,.12);
    background: rgba(18,19,24,.82); backdrop-filter: blur(32px) saturate(145%);
    box-shadow: 0 18px 54px #0007,inset 0 .5px 0 #ffffff1f; }
  .drawer {
    position: absolute; z-index: 28; right: 16px; top: 58px; bottom: 119px;
    width: min(324px,calc(100% - 32px)); border-radius: 20px;
    display: flex; flex-direction: column; overflow: hidden; outline: none;
    color: rgba(255,255,255,.88); background: rgba(18,19,24,.84);
    backdrop-filter: blur(36px) saturate(165%); border: .5px solid rgba(255,255,255,.13);
    box-shadow: 0 24px 64px rgba(0,0,0,.56), inset 0 .5px 0 rgba(255,255,255,.15);
    animation: arrive .24s cubic-bezier(.22,1,.36,1); transition: opacity .16s;
  }
  .drawer > header { display: flex; align-items: center; justify-content: space-between; padding: 14px 15px 12px 18px; }
  .drawer h2 { font-size: 15px; font-weight: 650; letter-spacing: -.012em; color: #fff; }
  .close { display: grid; place-items: center; width: 26px; height: 26px; border-radius: 50%; background: #ffffff0d; }
  .close:hover { background: #ffffff24; }
  .drawer-scroll { min-height: 0; overflow-y: auto; overflow-x: hidden; scrollbar-gutter: stable;
    overscroll-behavior: contain; padding: 0 8px 16px 13px; display: flex; flex-direction: column;
    gap: 15px; font-size: 13px; scrollbar-width: thin; scrollbar-color: #ffffff2e transparent; }
  .drawer-scroll > :global(*) { flex-shrink: 0; }
  @supports selector(::-webkit-scrollbar) {
    .drawer-scroll { scrollbar-width: auto; scrollbar-color: auto; }
    .drawer-scroll::-webkit-scrollbar { width: 5px; }
    .drawer-scroll::-webkit-scrollbar-track { background: transparent; }
    .drawer-scroll::-webkit-scrollbar-thumb { background: rgba(255,255,255,.18); border: 0; border-radius: 999px; }
  }
  .drawer :global(h3) { margin: 0 0 5px; padding: 0 6px; color: rgba(255,255,255,.46);
    font-size: 11px; font-weight: 600; letter-spacing: .03em; }
  .drawer :global(.inspector-group) { border-radius: 12px; overflow: hidden;
    border: .5px solid rgba(255,255,255,.08); background: rgba(255,255,255,.045); }
  .drawer :global(.inspector-group > * + *) { position: relative; }
  .drawer :global(.inspector-group > * + *::before) { content: ''; position: absolute; pointer-events: none;
    top: 0; inset-inline: 12px; border-top: .5px solid rgba(255,255,255,.07); }
  .drawer :global(small), .drawer :global(p), .drawer :global(output) {
    font-size: 11px; line-height: 1.45; color: #ffffff99; overflow-wrap: anywhere; }
  .drawer :global(.detail) { display: block; padding: 9px 12px; }
  .drawer :global(.choice) { display: flex; width: 100%; align-items: center; justify-content: space-between;
    gap: 10px; min-height: 37px; padding: 8px 12px; font-size: 12px; text-align: start; }
  .drawer :global(.choice:hover:not(:disabled)) { background: #ffffff0e; }
  .drawer :global(.choice[aria-pressed=true]) { background: rgba(255,255,255,.10); color: #fff; font-weight: 600; }
  .drawer :global(.choice strong) { font-weight: inherit; }
  .drawer :global(.accessory) { display: inline-flex; align-items: center; gap: 5px; color: #ffffff80; font-size: 11px; }
  .drawer :global(.result-label) { display: grid; gap: 2px; overflow-wrap: anywhere; }
  .drawer :global(.segments) { display: flex; gap: 2px; padding: 3px; background: #ffffff0e; border-radius: 10px; }
  .drawer :global(.segments button) { flex: 1; border-radius: 8px; min-height: 27px; color: #ffffffa8; font-size: 12px; }
  .drawer :global(.segments .chosen) { background: #ffffff22; color: white; font-weight: 600; }
  .drawer :global(.setting), .drawer :global(.input-action), .drawer :global(.steps), .drawer :global(.actions), .failure .actions {
    display: flex; align-items: center; gap: 6px; }
  .drawer :global(.setting) { justify-content: space-between; font-size: 12px; }
  .drawer :global(.input-action) { padding: 8px; }
  .drawer :global(.actions) { flex-wrap: wrap; }
  .drawer :global(.steps) { margin-top: 5px; }
  .drawer :global(.input-action button), .drawer :global(.steps button), .drawer :global(.actions button), .failure button {
    color: #f5f5f7; font-size: 12px; font-weight: 600; background: #ffffff14; border-radius: 8px; padding: 6px 10px; }
  .drawer :global(.steps button) { flex: 1; }
  .drawer :global(.input-action button:hover), .drawer :global(.steps button:hover), .drawer :global(.actions button:hover), .failure button:hover { background: #ffffff24; }
  .drawer :global(textarea), .drawer :global(input[type=search]) { appearance: none; min-width: 0; padding: 7px 10px;
    border-radius: 9px; border: .5px solid #ffffff1c; background: #ffffff09; color: #fff; font-size: 12px; }
  .drawer :global(input[type=search]) { flex: 1; }
  .drawer :global(textarea) { width: 100%; resize: vertical; }
  .adjusting .drawer { opacity: .38; }
  .error-backdrop { position: absolute; z-index: 40; inset: 0; display: grid; place-items: center; background: #0005; }
  .failure { display: grid; justify-items: center; gap: 12px; text-align: center; padding: 25px; width: min(380px,90%); border-radius: 22px; }
  .failure h2 { font-size: 19px; } .failure p { font-size: 13px; color: #d0d1d6; overflow-wrap: anywhere; }
  .failure button.default { background: #f5f5f7; color: #19191b; }
  .loading, .hint { position: absolute; z-index: 22; left: 50%; translate: -50% -50%; display: flex; align-items: center; gap: 9px;
    padding: 8px 16px; border-radius: 999px; pointer-events: none; font-size: 13px; }
  .loading { top: 50%; } .hint { top: 17%; }
  .loading i { width: 14px; height: 14px; border-radius: 50%; border: 2px solid #ffffff40; border-top-color: white; animation: spin .8s linear infinite; }
  @keyframes spin { to { transform: rotate(360deg); } } @keyframes arrive { from { opacity: 0; transform: translateX(12px); } }
  @media (max-width: 730px) { .drawer { bottom: 140px; right: 8px; } }
  @media (max-height: 480px) { .drawer { inset-block: 6px; } }
  @media (prefers-reduced-motion: reduce) { .drawer,.loading i { animation: none; } }
</style>
