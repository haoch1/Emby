<script lang="ts">
  import { untrack } from 'svelte';
  import { errorMessage, isDemoMode } from '../../lib/api';
  import { playerStore } from '../../lib/stores/player.svelte';
  import { sessionStore } from '../../lib/stores/session.svelte';
  import { uiStore } from '../../lib/stores/ui.svelte';
  import CinemaSession from './CinemaSession.svelte';

  let viewport = $state<HTMLDivElement>();
  let active = $derived(playerStore.active);
  let sessionId = $derived(active?.session.sessionId);
  let status = $derived(playerStore.snapshot);
  let firstFrameSession = $state('');

  $effect(() => {
    if (status.firstFrameReady) firstFrameSession = status.sessionId;
  });

  let frame = $derived(Boolean(sessionId) && firstFrameSession === sessionId);
  let selectedLine = $state<{ id: string; previous?: string } | null>(null);
  let failure = $derived(
    playerStore.fatalError?.sessionId === sessionId
      ? playerStore.fatalError?.message
      : status.endReason === 'error'
        ? status.error || '无法继续读取此媒体'
        : '',
  );

  const showError = (err: unknown) => uiStore.showToast(errorMessage(err), 'error');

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
      const x = Math.round(rect.left * scale);
      const y = Math.round(rect.top * scale);
      const w = Math.round(rect.right * scale) - x;
      const h = Math.round(rect.bottom * scale) - y;
      const visible = !document.hidden && w > 0 && h > 0;
      const key = `${x},${y},${w},${h},${visible}`;
      if (last === key) return;
      last = key;
      void playerStore.setNativeVideoBounds(x, y, w, h, visible).catch(showError);
    }

    function schedule() {
      if (!raf) raf = requestAnimationFrame(send);
    }

    function visibility() {
      cancelAnimationFrame(raf);
      send();
    }

    const observer = new ResizeObserver(schedule);
    try {
      observer.observe(node, { box: 'device-pixel-content-box' });
    } catch {
      observer.observe(node);
    }
    window.addEventListener('resize', schedule);
    window.addEventListener('scroll', schedule, true);
    document.addEventListener('fullscreenchange', schedule);
    document.addEventListener('visibilitychange', visibility);
    send();

    return () => {
      observer.disconnect();
      cancelAnimationFrame(raf);
      window.removeEventListener('resize', schedule);
      window.removeEventListener('scroll', schedule, true);
      document.removeEventListener('fullscreenchange', schedule);
      document.removeEventListener('visibilitychange', visibility);
      document.documentElement.classList.remove('native-player-active');
      void playerStore.setNativeVideoBounds(0, 0, 0, 0, false).catch(showError);
    };
  });

  function retry() {
    if (!active || playerStore.isStarting) return;
    void playerStore
      .openPlayback(active.item, {
        episodesQueue: active.episodesQueue,
        mediaSourceId: active.mediaSourceId,
      })
      .catch(showError);
  }

  function switchLine() {
    if (!active) return;
    const server = sessionStore.servers.find((s) => s.id === active?.session.serverId);
    selectedLine = { id: active.session.sessionId, previous: server?.activeLineId };
    uiStore.openLinePicker(active.session.serverId);
  }

  $effect(() => {
    if (!selectedLine || uiStore.linePickerServerId) return;
    const change = selectedLine;
    const server = sessionStore.servers.find((s) => s.id === active?.session.serverId);
    selectedLine = null;
    if (change.id === sessionId && server?.activeLineId !== change.previous) untrack(retry);
  });
</script>

{#if active}
  <div class="cinema" class:demo={isDemoMode} bind:this={viewport} aria-label="影院播放器">
    {#if !isDemoMode}
      <div class="cover" class:ready={frame && !failure} aria-hidden="true">
        {#if active.session.posterUrl}
          <img src={active.session.posterUrl} alt="" />
        {/if}
      </div>
    {/if}
    {#key active.session.sessionId}
      <CinemaSession {active} {switchLine} {failure} {retry} waiting={!isDemoMode && !frame} />
    {/key}
  </div>
{/if}

<style>
  .cinema {
    position: fixed;
    inset: 0;
    z-index: 70;
    isolation: isolate;
    overflow: hidden;
    color: #FFFFFF;
    background: transparent;
    color-scheme: dark;
    font-variant-numeric: tabular-nums;
  }

  .cinema.demo {
    background: #000000;
  }

  .cover {
    position: absolute;
    inset: 0;
    background: #08090B;
    opacity: 1;
    pointer-events: none;
    transition: opacity 320ms var(--ease-spring);
  }

  .cover img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    filter: brightness(0.44);
  }

  .cover.ready {
    opacity: 0;
  }
</style>
