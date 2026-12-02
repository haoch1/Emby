<script module lang="ts">
  import { isWailsRuntime } from '../../lib/api';
  // Opening media can fail before the first snapshot mounts the viewport.
  let fatal = $state<{ id: string; message: string } | null>(null);
  if (isWailsRuntime()) {
    const listener = import('@wailsio/runtime').then(({ Events }) => Events.On('playback:error', e => {
      const data = e.data as { sessionId: string; recoverable: boolean; message: string };
      if (data?.sessionId && !data.recoverable) fatal = { id: data.sessionId, message: data.message || '无法继续读取此媒体。' };
    }));
    void listener.catch(err => console.error('播放错误事件订阅失败', err));
    import.meta.hot?.dispose(() => { void listener.then(unsubscribe => unsubscribe()).catch(() => {}); });
  }
  // The HWND outlives a view, so stale resize / teardown calls must stay ordered across mounts.
  let boundsSequence = 0;
</script>
<script lang="ts">
  import { errorMessage, isDemoMode, type PlaybackSnapshot } from '../../lib/api';
  import { playerStore } from '../../lib/stores/player.svelte';
  import { appStore } from '../../lib/stores/app.svelte';
  import CinemaSession from './CinemaSession.svelte';

  let viewport = $state<HTMLDivElement>();
  let active = $derived(playerStore.active);
  let sessionId = $derived(active?.session.sessionId);
  let status = $derived(playerStore.snapshot as PlaybackSnapshot & { firstFrameReady?: boolean; endReason?: string; error?: string });
  let firstFrameSession = $state('');
  $effect(() => { if (status.firstFrameReady) firstFrameSession = status.sessionId; });
  let frame = $derived(!!sessionId && firstFrameSession === sessionId);
  let selectedLine = $state<{ id: string; previous?: string } | null>(null);
  let failure = $derived(fatal?.id === sessionId ? fatal?.message : status.endReason === 'error' ? status.error || '无法继续读取此媒体。' : '');
  const showError = (err: unknown) => appStore.showToast(errorMessage(err), 'error');

  $effect(() => {
    const node = viewport;
    const id = sessionId;
    if (isDemoMode || !node || !id) return;
    document.documentElement.classList.add('native-player-active');
    let raf = 0;
    let last = '';
    function send() {
      raf = 0;
      if (!node || playerStore.active?.session.sessionId !== id) return;
      const rect = node.getBoundingClientRect();
      const scale = window.devicePixelRatio || 1;
      const x = Math.round(rect.left * scale), y = Math.round(rect.top * scale);
      const w = Math.round(rect.right * scale) - x, h = Math.round(rect.bottom * scale) - y;
      const visible = !document.hidden && w > 0 && h > 0;
      const key = [x, y, w, h, visible].join(',');
      if (last === key) return;
      last = key;
      void playerStore.setNativeVideoBounds(x, y, w, h, visible, ++boundsSequence).catch(showError);
    }
    function schedule() { if (!raf) raf = requestAnimationFrame(send); }
    function visibility() { cancelAnimationFrame(raf); send(); }
    const observer = new ResizeObserver(schedule);
    observer.observe(node, { box: 'device-pixel-content-box' });
    window.addEventListener('resize', schedule);
    window.addEventListener('scroll', schedule, true);
    document.addEventListener('fullscreenchange', schedule);
    document.addEventListener('visibilitychange', visibility);
    send();
    return () => {
      observer.disconnect(); cancelAnimationFrame(raf);
      window.removeEventListener('resize', schedule);
      window.removeEventListener('scroll', schedule, true);
      document.removeEventListener('fullscreenchange', schedule);
      document.removeEventListener('visibilitychange', visibility);
      document.documentElement.classList.remove('native-player-active');
      void playerStore.setNativeVideoBounds(0, 0, 0, 0, false, ++boundsSequence).catch(showError);
    };
  });

  function retry() {
    if (!active || playerStore.isStarting) return;
    void playerStore.openPlayback(active.item, {
      episodesQueue: active.episodesQueue, mediaSourceId: active.mediaSourceId,
    }).catch(showError);
  }
  function switchLine() {
    if (!active) return;
    const server = appStore.servers.find(s => s.id === active?.session.serverId);
    selectedLine = { id: active.session.sessionId, previous: server?.activeLineId };
    appStore.openLinePicker(active.session.serverId);
  }
  $effect(() => {
    if (!selectedLine || appStore.linePickerServerId) return;
    const change = selectedLine;
    const server = appStore.servers.find(s => s.id === active?.session.serverId);
    selectedLine = null;
    if (change.id === sessionId && server?.activeLineId !== change.previous) retry();
  });
</script>

{#if active}
  <div class="cinema" class:demo={isDemoMode} bind:this={viewport} aria-label="影院播放器">
    {#if !isDemoMode}
      <div class="cover" class:ready={frame && !failure} aria-hidden="true">
        {#if active.session.posterUrl}<img src={active.session.posterUrl} alt="" />{/if}
      </div>
    {/if}
    {#key active.session.sessionId}
      <CinemaSession {active} {switchLine} {failure} {retry} waiting={!isDemoMode && !frame} />
    {/key}
  </div>
{/if}

<style>
  .cinema { position: fixed; inset: 0; z-index: 70; isolation: isolate; overflow: hidden;
    color: #fff; background: transparent; color-scheme: dark; font-variant-numeric: tabular-nums; }
  .cinema.demo { background: #000; }
  .cover { position: absolute; inset: 0; background: #08090a; opacity: 1; pointer-events: none;
    transition: opacity 320ms cubic-bezier(.22,1,.36,1); }
  .cover img { width: 100%; height: 100%; object-fit: cover; filter: brightness(.44); }
  .cover.ready { opacity: 0; }
</style>
