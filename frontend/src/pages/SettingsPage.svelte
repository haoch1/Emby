<script lang="ts">
  import PageHeader from '../components/shell/PageHeader.svelte';
  import Icon, { type IconName } from '../components/ui/Icon.svelte';
  import { router, type SettingsTab } from '../lib/stores/router.svelte';
  import AboutSettings from './settings/AboutSettings.svelte';
  import DanmakuSettings from './settings/DanmakuSettings.svelte';
  import GeneralSettings from './settings/GeneralSettings.svelte';
  import NetworkCacheSettings from './settings/NetworkCacheSettings.svelte';
  import PlaybackSettings from './settings/PlaybackSettings.svelte';
  import SubtitleSettings from './settings/SubtitleSettings.svelte';

  const tabs: ReadonlyArray<{
    id: SettingsTab;
    label: string;
    icon: IconName;
    page: typeof GeneralSettings;
  }> = [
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

<div class="page-shell">
  <PageHeader title="偏好设置" bordered />

  <div class="settings-layout">
    <nav class="settings-nav app-scroll-x" aria-label="偏好设置分类">
      {#each tabs as tab (tab.id)}
        {@const selected = active.id === tab.id}
        <button
          type="button"
          class="settings-tab"
          class:selected
          aria-current={selected ? 'page' : undefined}
          onclick={() => choose(tab.id)}
        >
          <Icon name={tab.icon} size={16} strokeWidth={selected ? 2.25 : 2} />
          <span>{tab.label}</span>
        </button>
      {/each}
    </nav>

    <div class="settings-body app-scroll" bind:this={pane}>
      <div class="contents">
        <h2>{active.label}</h2>
        {#key active.id}
          <div class="pref-pane-enter">
            <active.page />
          </div>
        {/key}
      </div>
    </div>
  </div>
</div>

<style>
  .settings-layout {
    display: flex;
    flex: 1;
    min-height: 0;
    min-width: 0;
  }

  .settings-nav {
    flex: 0 0 188px;
    width: 188px;
    padding: 12px 10px;
    display: flex;
    flex-direction: column;
    gap: 3px;
    border-right: 1px solid var(--separator);
    background: transparent;
  }

  .settings-tab {
    display: flex;
    align-items: center;
    gap: 10px;
    height: 36px;
    padding: 0 11px;
    border-radius: var(--r-md);
    font-size: 13.5px;
    font-weight: 600;
    color: var(--ink-2);
    text-align: left;
    white-space: nowrap;
    transition:
      background-color var(--dur-fast) var(--ease-out),
      color var(--dur-fast) var(--ease-out),
      transform var(--dur-fast) var(--ease-spring);
  }

  .settings-tab:hover:not(.selected) {
    background: var(--surface-hover);
    color: var(--ink-1);
  }

  .settings-tab:active {
    transform: scale(0.98);
  }

  .settings-tab.selected {
    background: var(--sidebar-active-bg);
    color: var(--sidebar-active-fg);
    font-weight: 700;
    box-shadow: var(--sidebar-active-shadow);
  }

  .settings-body {
    flex: 1;
    min-width: 0;
    min-height: 0;
    padding: 20px clamp(16px, 3vw, 38px) 48px;
  }

  .contents {
    display: flex;
    flex-direction: column;
    gap: 20px;
    max-width: 720px;
    margin: 0 auto;
  }

  h2 {
    font-family: var(--font-display);
    font-size: 24px;
    font-weight: 750;
    letter-spacing: -0.025em;
    line-height: 1.25;
  }

  .pref-pane-enter {
    display: flex;
    flex-direction: column;
    gap: 20px;
    animation: app-fade-in 170ms var(--ease-spring) both;
  }

  @media (max-width: 767px) {
    .settings-layout {
      flex-direction: column;
    }

    .settings-nav {
      flex: none;
      width: 100%;
      flex-direction: row;
      padding: 8px 14px;
      gap: 6px;
      border-right: 0;
      border-bottom: 1px solid var(--separator);
    }

    .settings-tab {
      height: 32px;
      padding: 0 12px;
      border-radius: var(--r-pill);
      font-size: 12.5px;
      background: var(--field-bg);
      gap: 6px;
    }

    .settings-body {
      padding: 16px 16px 40px;
    }

    h2 {
      font-size: 20px;
    }
  }
</style>
