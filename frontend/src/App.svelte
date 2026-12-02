<script lang="ts">
  import { onMount } from 'svelte';
  import { cubicOut } from 'svelte/easing';
  import { fade } from 'svelte/transition';
  import { errorMessage } from './lib/api';
  import { appStore } from './lib/stores/app.svelte';
  import { playerStore } from './lib/stores/player.svelte';
  import { router } from './lib/stores/router.svelte';
  import { themeStore } from './lib/stores/theme.svelte';
  import PlayerView from './components/player/PlayerView.svelte';
  import LinePickerModal from './components/shell/LinePickerModal.svelte';
  import ServerEditorModal from './components/shell/ServerEditorModal.svelte';
  import Sidebar from './components/shell/Sidebar.svelte';
  import Toast from './components/shell/Toast.svelte';
  import DetailPage from './pages/DetailPage.svelte';
  import HomePage from './pages/HomePage.svelte';
  import LibraryPage from './pages/LibraryPage.svelte';
  import RecordsPage from './pages/RecordsPage.svelte';
  import SearchPage from './pages/SearchPage.svelte';
  import ServersPage from './pages/ServersPage.svelte';
  import SettingsPage from './pages/SettingsPage.svelte';

  onMount(() => {
    const report = (err: unknown) => appStore.showToast(errorMessage(err), 'error');
    void themeStore.load().catch(report);
    void appStore.bootstrap().catch(report);
    void playerStore.loadCapabilities().catch(report);
  });
  $effect(() => {
    document.documentElement.classList.toggle('native-player-active', Boolean(playerStore.active));
    return () => document.documentElement.classList.remove('native-player-active');
  });
  function keys(e: KeyboardEvent) {
    if (playerStore.active || appStore.serverEditorState.open || appStore.linePickerServerId || e.defaultPrevented) return;
    const editing = e.target instanceof Element && e.target.closest('input,textarea,select,[contenteditable],[role=dialog]');
    const key = e.key.toLowerCase(), shortcut = e.ctrlKey || e.metaKey;
    if ((shortcut && key === 'k') || (!editing && key === '/')) appStore.closeServerToTab('search');
    else if (shortcut && key === 'r') void appStore.refresh();
    else if (shortcut && key === 'l') appStore.openLinePicker();
    else if (!editing && key === 'escape') router.back();
    else return;
    e.preventDefault();
  }
  let showingOverlay = $derived(Boolean(router.currentDetailItem || router.selectedLibrary));
</script>

<svelte:window onkeydown={keys}/>
<div class="donby-shell" inert={!!playerStore.active} class:playing={!!playerStore.active}>
  <Sidebar/>
  <main class="stage">
    {#if router.openedServerId}
      {#key router.openedServerId}
        <div class="stage-layer home-layer" class:covered={showingOverlay} inert={showingOverlay}>
          <HomePage/>
        </div>
      {/key}
    {/if}
    {#if router.currentDetailItem}
      {#key router.currentDetailItem.serverId + ':' + router.currentDetailItem.id}
        <div
          class="stage-layer overlay-layer"
          in:fade={{ duration: 220, easing: cubicOut }}
          out:fade={{ duration: 170, easing: cubicOut }}
        >
          <DetailPage preview={router.currentDetailItem}/>
        </div>
      {/key}
    {:else if router.selectedLibrary}
      {#key router.selectedLibrary.id}
        <div
          class="stage-layer overlay-layer"
          in:fade={{ duration: 200, easing: cubicOut }}
          out:fade={{ duration: 160, easing: cubicOut }}
        >
          <LibraryPage/>
        </div>
      {/key}
    {:else if !router.openedServerId}
      {#key router.selectedTab}
        <div class="stage-layer tab-layer" in:fade={{ duration: 160, easing: cubicOut }}>
          {#if router.selectedTab === 'search'}<SearchPage/>
          {:else if router.selectedTab === 'records'}<RecordsPage/>
          {:else if router.selectedTab === 'settings'}<SettingsPage/>
          {:else}<ServersPage/>{/if}
        </div>
      {/key}
    {/if}
  </main>
</div>
{#if playerStore.active}<PlayerView/>{/if}
<LinePickerModal/><ServerEditorModal/><Toast/>

<style>
  .donby-shell { display: flex; height: 100%; width: 100%; overflow: hidden; background: var(--canvas); }
  .donby-shell.playing { visibility: hidden; }
  .stage { position: relative; flex: 1; min-width: 0; height: 100%; overflow: hidden; background: var(--canvas); }
  .stage-layer {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    background: var(--canvas);
  }
  .stage-layer.overlay-layer {
    z-index: 2;
  }
  .stage-layer.home-layer {
    z-index: 1;
    transition: opacity 210ms cubic-bezier(0.22, 1, 0.36, 1), transform 240ms cubic-bezier(0.22, 1, 0.36, 1);
  }
  .stage-layer.home-layer.covered {
    opacity: 0;
    transform: scale(0.99);
    pointer-events: none;
  }
  @media (prefers-reduced-motion: reduce) {
    .stage-layer.home-layer {
      transition: none;
    }
  }
</style>
