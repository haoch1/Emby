<script lang="ts">
  import Icon, { type IconName } from '../components/ui/Icon.svelte';
  import { appStore } from '../lib/stores/app.svelte';
  import { router, type SettingsTab } from '../lib/stores/router.svelte';
  import WindowControls from '../components/shell/WindowControls.svelte';
  import GeneralSettings from './settings/GeneralSettings.svelte';
  import PlaybackSettings from './settings/PlaybackSettings.svelte';
  import SubtitleSettings from './settings/SubtitleSettings.svelte';
  import DanmakuSettings from './settings/DanmakuSettings.svelte';
  import NetworkCacheSettings from './settings/NetworkCacheSettings.svelte';
  import AboutSettings from './settings/AboutSettings.svelte';

  const tabs: ReadonlyArray<{ id: SettingsTab; label: string; icon: IconName; page: typeof GeneralSettings }> = [
    { id: 'general', label: '通用', icon: 'settings', page: GeneralSettings },
    { id: 'playback', label: '播放', icon: 'play-circle', page: PlaybackSettings },
    { id: 'subtitles', label: '字幕', icon: 'subtitles', page: SubtitleSettings },
    { id: 'danmaku', label: '弹幕', icon: 'danmaku', page: DanmakuSettings },
    { id: 'network', label: '网络与缓存', icon: 'globe', page: NetworkCacheSettings },
    { id: 'about', label: '关于', icon: 'info', page: AboutSettings },
  ];
  let active = $derived(tabs.find((t) => t.id === router.selectedSettingsTab) ?? tabs[0]);
  let pane: HTMLElement;
  function choose(tab: SettingsTab) {
    router.openSettings(tab);
    pane?.scrollTo({ top: 0 });
  }
</script>
<div class="preferences">
  <aside>
    <header class="window-drag">
      {#if appStore.sidebarCollapsed}<button class="toolbar-circle-btn" aria-label="展开侧栏" onclick={() => appStore.toggleSidebar()}><Icon name="sidebar" size={16}/></button>{/if}
      <h1>偏好设置</h1>
    </header>
    <nav aria-label="偏好设置分类">
      {#each tabs as tab (tab.id)}<button class:selected={active.id === tab.id} aria-current={active.id === tab.id ? 'page' : undefined} onclick={() => choose(tab.id)}>
        <Icon name={tab.icon} size={16} strokeWidth={active.id === tab.id ? 2.25 : 2}/><span>{tab.label}</span>
      </button>{/each}
    </nav>
  </aside>
  <div class="pane">
    <header class="window-drag controls"><WindowControls/></header>
    <div class="settings-body donby-scroll" bind:this={pane}>
      <div class="contents">
        <h2>{active.label}</h2>
        {#key active.id}
          <div class="pref-pane-enter"><active.page/></div>
        {/key}
      </div>
    </div>
  </div>
</div>
<style>
  .preferences {
    display: flex;
    height: 100%;
    width: 100%;
    min-height: 0;
    background: var(--canvas);
    color: var(--ink-1);
  }
  aside {
    flex: 0 0 188px;
    width: 188px;
    border-right: 1px solid var(--separator);
    background: var(--sidebar-bg);
  }
  header {
    display: flex;
    align-items: center;
    gap: 8px;
    height: 52px;
    flex-shrink: 0;
    padding: 0 16px;
  }
  h1 {
    font-size: 17px;
    letter-spacing: -0.02em;
  }
  nav {
    display: flex;
    flex-direction: column;
    padding: 5px 10px;
    gap: 3px;
  }
  nav button {
    display: flex;
    align-items: center;
    gap: 10px;
    height: 35px;
    border-radius: 10px;
    padding: 0 11px;
    font-size: 13.5px;
    font-weight: 600;
    text-align: left;
    transition:
      background-color 180ms var(--ease-out),
      color 180ms var(--ease-out),
      transform 180ms var(--ease-spring);
  }
  nav button:active {
    transform: scale(0.98);
  }
  nav button:hover {
    background: var(--surface-hover);
  }
  nav button.selected {
    background: var(--sidebar-active-bg, var(--ink-1));
    color: var(--sidebar-active-fg, var(--canvas));
    font-weight: 700;
  }
  .pane {
    min-width: 0;
    flex: 1;
    display: flex;
    flex-direction: column;
  }
  .controls {
    justify-content: flex-end;
    padding: 0 18px;
  }
  .settings-body {
    min-height: 0;
    overflow-y: auto;
    overflow-x: hidden;
    scrollbar-gutter: stable;
    flex: 1;
    padding: 2px clamp(16px, 3vw, 38px) 48px;
  }
  .contents {
    display: flex;
    flex-direction: column;
    gap: 20px;
    max-width: 700px;
    margin: 0 auto;
  }
  h2 {
    margin: 0 0 2px;
    font-size: 26px;
    font-weight: 750;
    letter-spacing: -0.025em;
    line-height: 1.25;
  }
  .pref-pane-enter {
    display: flex;
    flex-direction: column;
    gap: 20px;
    animation: pref-fade 170ms var(--ease-spring) both;
  }
  @keyframes pref-fade {
    from {
      opacity: 0;
      transform: translateY(3px);
    }
    to {
      opacity: 1;
      transform: none;
    }
  }
  .contents :global(.pref-group) {
    display: flex;
    flex-direction: column;
    gap: 8px;
    min-width: 0;
  }
  .contents :global(.pref-group > h3) {
    color: var(--ink-2);
    padding-left: 4px;
    font-size: 12.5px;
    line-height: 1.5;
    font-weight: 600;
  }
  .contents :global(.pref-card) {
    min-width: 0;
    border-radius: var(--radius-card);
    background: var(--surface);
    border: 1px solid var(--border-subtle);
    box-shadow: var(--card-shadow);
    overflow: hidden;
  }
  .contents :global(.pref-button) {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    font-weight: 600;
    font-size: 12.5px;
    padding: 6px 12px;
    border-radius: 999px;
    background: var(--field-bg);
    border: 1px solid var(--border-subtle);
  }
  .contents :global(.pref-button:hover:not(:disabled)) {
    background: var(--surface-active);
  }
  .contents :global(.pref-button.primary) {
    background: var(--ink-1);
    color: var(--canvas);
  }
  .contents :global(.pref-note) {
    margin: 0;
    padding: 11px 16px;
    font-size: 12.5px;
    color: var(--ink-2);
    overflow-wrap: anywhere;
  }
  .contents :global(.pref-input) {
    min-width: 0;
    font: inherit;
    font-size: 12.5px;
    font-weight: 550;
    border-radius: 8px;
    padding: 7px 10px;
    color: var(--ink-1);
    background: var(--field-bg);
    border: 1px solid var(--border-subtle);
    transition: border-color var(--dur-fast) var(--ease-out), box-shadow var(--dur-fast) var(--ease-out);
  }
  .contents :global(.pref-input:focus-visible) {
    outline: none;
    border-color: var(--focus-border);
    box-shadow: 0 0 0 2px var(--focus-ring);
  }
  .contents :global(.pref-button:focus-visible) { outline-offset: 1px; }
  @media (max-width: 760px) {
    aside {
      width: 48px;
      flex-basis: 48px;
    }
    aside header {
      justify-content: center;
      padding: 0;
    }
    h1,
    nav button span {
      position: absolute;
      width: 1px;
      height: 1px;
      clip-path: inset(50%);
      overflow: hidden;
    }
    nav {
      padding: 4px;
    }
    nav button {
      justify-content: center;
      padding: 0;
    }
  }
</style>
