<script lang="ts">
  import { onMount } from 'svelte';
  import { cubicOut } from 'svelte/easing';
  import { fade } from 'svelte/transition';
  import { emby, errorMessage } from './lib/api';
  import { playerStore } from './lib/stores/player.svelte';
  import { preferencesStore } from './lib/stores/preferences.svelte';
  import { router } from './lib/stores/router.svelte';
  import { sessionStore } from './lib/stores/session.svelte';
  import { uiStore } from './lib/stores/ui.svelte';
  import PlayerView from './components/player/PlayerView.svelte';
  import AppSidebar from './components/shell/AppSidebar.svelte';
  import LinePickerModal from './components/shell/LinePickerModal.svelte';
  import MobileNavBar from './components/shell/MobileNavBar.svelte';
  import ServerEditorModal from './components/shell/ServerEditorModal.svelte';
  import Toast from './components/shell/Toast.svelte';
  import TopNavBar from './components/shell/TopNavBar.svelte';
  import ConfirmDialog from './components/ui/ConfirmDialog.svelte';
  import AggregatePage from './pages/AggregatePage.svelte';
  import DetailPage from './pages/DetailPage.svelte';
  import FavoritesPage from './pages/FavoritesPage.svelte';
  import HomePage from './pages/HomePage.svelte';
  import LibraryPage from './pages/LibraryPage.svelte';
  import SearchPage from './pages/SearchPage.svelte';
  import ServersPage from './pages/ServersPage.svelte';
  import SettingsPage from './pages/SettingsPage.svelte';

  onMount(() => {
    const report = (err: unknown) => uiStore.showToast(errorMessage(err), 'error');
    void preferencesStore.load().catch(report);
    void uiStore.initWindowEvents().catch(report);
    void sessionStore.bootstrap().catch(report);
    void playerStore.loadCapabilities().catch(report);
  });

  $effect(() => {
    document.documentElement.classList.toggle('native-player-active', Boolean(playerStore.active));
    return () => document.documentElement.classList.remove('native-player-active');
  });

  function handleWindowKeys(e: KeyboardEvent) {
    if (
      playerStore.active ||
      uiStore.serverEditor.open ||
      uiStore.linePickerServerId ||
      uiStore.deleteServerTarget ||
      uiStore.mobileNavOpen ||
      e.defaultPrevented ||
      (typeof document !== 'undefined' && document.querySelector('[role="dialog"]'))
    ) {
      return;
    }
    const editing =
      e.target instanceof Element &&
      e.target.closest('input,textarea,select,[contenteditable]');
    const key = e.key.toLowerCase();
    const shortcut = e.ctrlKey || e.metaKey;

    if ((shortcut && key === 'k') || (!editing && key === '/')) {
      router.selectTab('search');
    } else if (shortcut && key === 'r') {
      void sessionStore.refresh(true);
    } else if (shortcut && key === 'l') {
      sessionStore.openActiveLinePicker();
    } else if (!editing && key === 'escape') {
      router.back();
    } else {
      return;
    }
    e.preventDefault();
  }

  let showingOverlay = $derived(Boolean(router.currentDetailItem || router.selectedLibrary));
  let showingTopNav = $derived(!showingOverlay && router.selectedTab !== 'search');
  let activeHomeServerId = $derived(
    router.openedServerId && sessionStore.servers.some((s) => s.id === router.openedServerId)
      ? router.openedServerId
      : null,
  );
  let showingHome = $derived(
    !showingOverlay && router.selectedTab === 'home' && Boolean(activeHomeServerId),
  );
  let deleteBusy = $state(false);

  async function confirmDeleteServer() {
    const target = uiStore.deleteServerTarget;
    if (!target || deleteBusy) return;
    deleteBusy = true;
    try {
      await emby.deleteServer(target.id);
      uiStore.closeDeleteServer();
      await sessionStore.bootstrap();
    } catch (err) {
      uiStore.showToast(errorMessage(err), 'error');
    } finally {
      deleteBusy = false;
    }
  }
</script>

<svelte:window onkeydown={handleWindowKeys} />

<div class="app-shell" inert={Boolean(playerStore.active)} class:playing={Boolean(playerStore.active)}>
  <AppSidebar />

  <main class="stage">
    {#if showingTopNav}
      <TopNavBar />
    {/if}

    <div class="stage-body" class:with-top-nav={showingTopNav}>
      {#if activeHomeServerId}
        {#key activeHomeServerId}
          <div
            class="stage-layer home-layer"
            class:covered={!showingHome}
            inert={!showingHome}
          >
            <HomePage />
          </div>
        {/key}
      {/if}

      {#if router.currentDetailItem}
        {#key router.currentDetailItem.serverId + ':' + router.currentDetailItem.id}
          <div
            class="stage-layer overlay-layer"
            in:fade={{ duration: 110, easing: cubicOut }}
            out:fade={{ duration: 90, easing: cubicOut }}
          >
            <DetailPage preview={router.currentDetailItem} />
          </div>
        {/key}
      {:else if router.selectedLibrary}
        {#key router.selectedLibrary.id}
          <div
            class="stage-layer overlay-layer"
            in:fade={{ duration: 100, easing: cubicOut }}
            out:fade={{ duration: 90, easing: cubicOut }}
          >
            <LibraryPage />
          </div>
        {/key}
      {:else if !showingHome}
        {#key router.selectedTab}
          <div class="stage-layer tab-layer" in:fade={{ duration: 90, easing: cubicOut }}>
            {#if router.selectedTab === 'favorites'}
              <FavoritesPage />
            {:else if router.selectedTab === 'aggregate'}
              <AggregatePage />
            {:else if router.selectedTab === 'search'}
              <SearchPage />
            {:else if router.selectedTab === 'settings'}
              <SettingsPage />
            {:else}
              <ServersPage />
            {/if}
          </div>
        {/key}
      {/if}
    </div>
  </main>

  <MobileNavBar />
</div>

{#if playerStore.active}
  <PlayerView />
{/if}

<LinePickerModal />
<ServerEditorModal />
<ConfirmDialog
  bind:open={
    () => Boolean(uiStore.deleteServerTarget),
    (next) => {
      if (!next && !deleteBusy) uiStore.closeDeleteServer();
    }
  }
  title="删除服务器？"
  description={`确定要从此设备移除「${uiStore.deleteServerTarget?.name ?? ''}」的连接信息吗？`}
  confirmLabel="删除服务器"
  danger
  busy={deleteBusy}
  onConfirm={() => void confirmDeleteServer()}
  onCancel={() => uiStore.closeDeleteServer()}
/>
<Toast />

<style>
  .app-shell {
    position: relative;
    display: flex;
    height: 100%;
    width: 100%;
    overflow: hidden;
    background: var(--canvas-ambient);
  }

  .app-shell::after {
    content: '';
    position: fixed;
    inset: 0;
    pointer-events: none;
    z-index: 999;
    box-shadow:
      inset 0 1px 0 var(--window-top-highlight),
      inset 0 0 0 1px var(--window-edge-border);
  }

  .app-shell.playing {
    visibility: hidden;
  }

  .app-shell.playing::after {
    display: none;
  }

  .stage {
    position: relative;
    display: flex;
    flex-direction: column;
    flex: 1;
    min-width: 0;
    height: 100%;
    overflow: hidden;
    background: transparent;
  }

  .stage-body {
    position: relative;
    flex: 1;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }

  .stage-body.with-top-nav :global(.page-header) {
    margin-top: var(--top-nav-height);
    height: 46px;
    background: transparent;
  }

  .stage-body.with-top-nav :global(.page-header .window-controls),
  .stage-body.with-top-nav :global(.page-header .mobile-menu-trigger) {
    display: none;
  }

  .stage-layer {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    background: transparent;
  }

  .stage-layer.overlay-layer {
    z-index: 2;
    background: var(--canvas-ambient);
  }

  .stage-layer.home-layer {
    z-index: 1;
    transition: opacity 200ms var(--ease-spring), transform 220ms var(--ease-spring);
  }

  .stage-layer.home-layer.covered {
    opacity: 0;
    transform: scale(0.992);
    pointer-events: none;
  }

  @media (prefers-reduced-motion: reduce) {
    .stage-layer.home-layer {
      transition: none;
    }
  }
</style>
