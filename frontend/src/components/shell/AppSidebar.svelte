<script lang="ts">
  import { errorMessage, type ServerProfile } from '../../lib/api';
  import { preferencesStore } from '../../lib/stores/preferences.svelte';
  import { sessionStore } from '../../lib/stores/session.svelte';
  import { uiStore } from '../../lib/stores/ui.svelte';
  import { latencyClass } from '../../lib/utils/format';
  import Icon, { type IconName } from '../ui/Icon.svelte';
  import IconButton from '../ui/IconButton.svelte';
  import ServerBadge from '../ui/ServerBadge.svelte';
  import ServerPanel from './ServerPanel.svelte';

  let themeIcon = $derived<IconName>(
    preferencesStore.mode === 'light'
      ? 'sun'
      : preferencesStore.mode === 'dark'
        ? 'moon'
        : 'laptop',
  );
  let themeLabel = $derived(
    preferencesStore.mode === 'light'
      ? '浅色外观'
      : preferencesStore.mode === 'dark'
        ? '深色外观'
        : '跟随系统',
  );

  let railServers = $derived.by(() => {
    const base = preferencesStore.showPrivateServers
      ? sessionStore.servers
      : sessionStore.servers.filter((s) => !s.private);
    if (preferencesStore.serverSortMode === 'lastWatched') {
      const map = preferencesStore.serverLastUsedAt;
      return [...base].sort((a, b) => (map[b.id] ?? 0) - (map[a.id] ?? 0));
    }
    return base;
  });

  function openRailServer(server: ServerProfile) {
    preferencesStore.touchServerUsed(server.id);
    void sessionStore
      .openServer(server.id)
      .catch((err) => uiStore.showToast(errorMessage(err), 'error'));
  }

  function handleWindowKey(e: KeyboardEvent) {
    if (e.key === 'Escape' && uiStore.mobileNavOpen) {
      e.preventDefault();
      e.stopPropagation();
      uiStore.closeMobileNav();
    }
  }
</script>

<svelte:window onkeydown={handleWindowKey} />

{#if uiStore.mobileNavOpen}
  <div
    class="rail-scrim"
    role="presentation"
    onclick={() => uiStore.closeMobileNav()}
  ></div>
{/if}

<aside
  class="app-sidebar"
  class:mode-dropdown={preferencesStore.serverListMode === 'dropdown'}
  class:desktop-collapsed={preferencesStore.sidebarCollapsed}
  class:mobile-open={uiStore.mobileNavOpen}
  aria-label="服务器侧边栏"
>
  {#if preferencesStore.sidebarCollapsed}
    <div class="rail-collapsed">
      <div class="rail-top window-drag">
        <IconButton label="展开侧边栏" size={32} onclick={() => void preferencesStore.toggleSidebar(false)}>
          <Icon name="sidebar" size={16} />
        </IconButton>
      </div>

      <div class="rail-avatars app-scroll" role="list" aria-label="服务器快捷切换">
        {#each railServers as server (server.id)}
          {@const active = sessionStore.activeServer?.id === server.id}
          <button
            type="button"
            class="rail-avatar-btn"
            class:active
            title={server.name}
            aria-label={server.name}
            aria-current={active ? 'page' : undefined}
            onclick={() => openRailServer(server)}
          >
            <ServerBadge name={server.name} type={server.serverType} size={24} />
          </button>
        {/each}
      </div>

      <div class="rail-bottom">
        <button
          type="button"
          class="rail-add-circle"
          title="添加服务器"
          aria-label="添加服务器"
          onclick={() => uiStore.openServerEditor()}
        >
          <Icon name="plus" size={15} strokeWidth={2.2} />
        </button>
      </div>
    </div>
  {/if}

  <div class="sidebar-inner" class:hidden-collapsed={preferencesStore.sidebarCollapsed}>
    <header class="sidebar-top window-drag">
      <div class="brand-lockup">
        <svg class="brand-emblem" width="22" height="22" viewBox="0 0 64 64" aria-hidden="true">
          <path class="brand-tile" d="M32 3C55 3 61 3 61 26v12c0 23-6 23-29 23S3 61 3 38V26C3 3 9 3 32 3Z" />
          <path fill="currentColor" d="M15.1 14.6h16.8v22.2a13.7 13.7 0 0 1-13.7 13.7h-3.1z M34.3 14.6a17.95 17.95 0 0 1 0 35.9z" />
        </svg>
        <span class="brand-name">Emby</span>
      </div>

      <span class="desktop-toggle">
        <IconButton label="收起侧边栏" size={30} onclick={() => void preferencesStore.toggleSidebar(true)}>
          <Icon name="sidebar" size={15} />
        </IconButton>
      </span>
      <span class="mobile-close">
        <IconButton label="关闭导航菜单" size={30} onclick={() => uiStore.closeMobileNav()}>
          <Icon name="x" size={15} />
        </IconButton>
      </span>
    </header>

    <div class="sidebar-panel-wrap">
      <ServerPanel onSelect={() => uiStore.closeMobileNav()} />
    </div>

    <footer class="sidebar-footer">
      {#if sessionStore.activeServer}
        <button
          type="button"
          class="footer-line-btn"
          title="切换服务器线路"
          onclick={() => {
            uiStore.closeMobileNav();
            sessionStore.openActiveLinePicker();
          }}
        >
          <span
            class={`latency-dot ${latencyClass(sessionStore.activeLatencyMs)}`}
            aria-hidden="true"
          ></span>
          <span class="footer-line-name">
            {sessionStore.activeServer.activeLineName || '默认线路'}
          </span>
          {#if sessionStore.activeLatencyMs && sessionStore.activeLatencyMs > 0}
            <span class="footer-line-ms tnum">{sessionStore.activeLatencyMs} ms</span>
          {/if}
        </button>
      {/if}

      <button
        type="button"
        class="footer-theme-btn"
        title={`外观：${themeLabel}（点击切换）`}
        aria-label={`切换外观（当前：${themeLabel}）`}
        onclick={() =>
          preferencesStore
            .cycleTheme()
            .catch((err) => uiStore.showToast(errorMessage(err), 'error'))}
      >
        <Icon name={themeIcon} size={15} />
      </button>
    </footer>
  </div>
</aside>

<style>
  .rail-scrim {
    display: none;
  }

  .app-sidebar {
    width: 232px;
    flex-shrink: 0;
    height: 100%;
    background: var(--rail-glass);
    border-right: 1px solid var(--glass-border-subtle);
    backdrop-filter: blur(28px) saturate(185%);
    -webkit-backdrop-filter: blur(28px) saturate(185%);
    overflow: hidden;
    transition:
      width var(--dur-med) var(--ease-spring),
      border-color var(--dur-fast) var(--ease-out);
  }

  .app-sidebar.mode-dropdown {
    display: none;
  }

  .app-sidebar.desktop-collapsed {
    width: 58px;
  }

  .rail-collapsed {
    display: flex;
    flex-direction: column;
    align-items: center;
    width: 58px;
    height: 100%;
    padding-bottom: 12px;
  }

  .rail-top {
    display: grid;
    place-items: center;
    width: 100%;
    height: 56px;
    flex-shrink: 0;
  }

  .rail-avatars {
    flex: 1;
    min-height: 0;
    width: 100%;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    padding: 6px 0 12px;
  }

  .rail-avatar-btn {
    display: grid;
    place-items: center;
    width: 40px;
    height: 40px;
    border-radius: 12px;
    flex-shrink: 0;
    transition:
      background-color var(--dur-fast) var(--ease-out),
      box-shadow var(--dur-fast) var(--ease-out),
      transform var(--dur-fast) var(--ease-spring);
  }

  .rail-avatar-btn:hover:not(.active) {
    background: var(--surface-hover);
  }

  .rail-avatar-btn.active {
    background: var(--glass-pill-active-bg);
    box-shadow: var(--glass-pill-active-shadow);
  }

  .rail-avatar-btn:active {
    transform: scale(0.94);
  }

  .rail-bottom {
    padding-top: 8px;
    flex-shrink: 0;
  }

  .rail-add-circle {
    display: grid;
    place-items: center;
    width: 34px;
    height: 34px;
    border-radius: 50%;
    background: var(--glass-sheen), var(--field-bg);
    border: 1px solid var(--glass-border-subtle);
    color: var(--ink-2);
    box-shadow: var(--shadow-xs);
    transition:
      background-color var(--dur-fast) var(--ease-out),
      border-color var(--dur-fast) var(--ease-out),
      color var(--dur-fast) var(--ease-out),
      transform var(--dur-fast) var(--ease-spring);
  }

  .rail-add-circle:hover {
    background: var(--surface-hover);
    border-color: var(--border-strong);
    color: var(--ink-1);
  }

  .rail-add-circle:active {
    transform: scale(0.94);
  }

  .sidebar-inner {
    display: flex;
    flex-direction: column;
    width: 232px;
    height: 100%;
  }

  .sidebar-inner.hidden-collapsed {
    display: none;
  }

  .sidebar-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    height: 56px;
    padding: 0 12px 0 14px;
    flex-shrink: 0;
  }

  .brand-lockup {
    display: flex;
    align-items: center;
    gap: 8px;
    color: var(--ink-1);
    pointer-events: none;
  }

  .brand-emblem {
    display: block;
    color: var(--ink-1);
    flex-shrink: 0;
  }

  .brand-tile {
    fill: var(--surface-elevated);
    stroke: var(--border-strong);
    stroke-width: 2.8;
  }

  .brand-name {
    font-family: var(--font-display);
    font-size: 15px;
    font-weight: 750;
    letter-spacing: -0.025em;
  }

  .mobile-close {
    display: none;
  }

  .sidebar-panel-wrap {
    flex: 1;
    min-height: 0;
    display: flex;
    padding: 4px 10px 10px;
  }

  .latency-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--ink-3);
    flex-shrink: 0;
  }

  .latency-dot.good {
    background: var(--status-ok);
  }

  .latency-dot.warn {
    background: var(--status-warn);
  }

  .latency-dot.bad {
    background: var(--status-danger);
  }

  .sidebar-footer {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 6px;
    padding: 10px 12px 12px;
    border-top: 1px solid var(--separator);
    flex-shrink: 0;
  }

  .footer-line-btn {
    flex: 1;
    min-width: 0;
    height: 30px;
    padding: 0 9px;
    border-radius: var(--r-md);
    background: var(--glass-sheen), var(--field-bg);
    border: 1px solid var(--glass-border-subtle);
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 11.5px;
    font-weight: 600;
    color: var(--ink-2);
    transition: background-color var(--dur-fast) var(--ease-out), color var(--dur-fast) var(--ease-out);
  }

  .footer-line-btn:hover {
    background: var(--surface-hover);
    color: var(--ink-1);
  }

  .footer-line-name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    text-align: left;
  }

  .footer-line-ms {
    font-family: var(--font-mono);
    font-size: 10.5px;
    color: var(--ink-3);
    flex-shrink: 0;
  }

  .footer-theme-btn {
    display: inline-grid;
    place-items: center;
    width: 30px;
    height: 30px;
    border-radius: var(--r-md);
    background: var(--glass-sheen), var(--field-bg);
    border: 1px solid var(--glass-border-subtle);
    color: var(--ink-2);
    flex-shrink: 0;
    transition: background-color var(--dur-fast) var(--ease-out), color var(--dur-fast) var(--ease-out);
  }

  .footer-theme-btn:hover {
    background: var(--surface-hover);
    color: var(--ink-1);
  }

  /* Responsive Drawer Mode below 900px */
  @media (max-width: 899px) {
    .rail-scrim {
      display: block;
      position: fixed;
      inset: 0;
      z-index: 58;
      background: var(--scrim-modal);
      backdrop-filter: blur(4px);
    }

    .app-sidebar,
    .app-sidebar.mode-dropdown,
    .app-sidebar.desktop-collapsed {
      display: block;
      position: fixed;
      top: 0;
      left: 0;
      bottom: 0;
      z-index: 60;
      width: min(268px, 82vw);
      opacity: 1;
      border-right: 1px solid var(--border);
      box-shadow: var(--shadow-lg);
      transform: translateX(-105%);
      pointer-events: none;
      transition: transform var(--dur-med) var(--ease-spring);
    }

    .app-sidebar.mobile-open {
      transform: translateX(0);
      pointer-events: auto;
    }

    .rail-collapsed {
      display: none;
    }

    .sidebar-inner,
    .sidebar-inner.hidden-collapsed {
      display: flex;
      width: 100%;
    }

    .desktop-toggle {
      display: none;
    }

    .mobile-close {
      display: inline-flex;
    }
  }
</style>
