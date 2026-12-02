<script lang="ts">
  import { errorMessage } from '../../lib/api';
  import { appStore } from '../../lib/stores/app.svelte';
  import { router } from '../../lib/stores/router.svelte';
  import Icon, { type IconName } from '../ui/Icon.svelte';
  import ServerBadge from '../ui/ServerBadge.svelte';
  import GlassCircleButton from '../ui/GlassCircleButton.svelte';
  const tabs: ReadonlyArray<{ id: 'search' | 'servers' | 'records' | 'settings'; label: string; icon: IconName }> = [
    { id: 'search', label: '搜索', icon: 'search' },
    { id: 'servers', label: '服务器', icon: 'server' },
    { id: 'records', label: '记录', icon: 'history' },
    { id: 'settings', label: '设置', icon: 'settings' },
  ];
</script>

<aside class="donby-sidebar" class:collapsed={appStore.sidebarCollapsed} inert={appStore.sidebarCollapsed} aria-label="主导航">
  <div class="sidebar-inner">
    <header class="sidebar-top window-drag">
      <div class="sidebar-brand">
        <svg width="22" height="22" viewBox="0 0 64 64" aria-hidden="true">
          <path class="brand-tile" d="M32 3C55 3 61 3 61 26v12c0 23-6 23-29 23S3 61 3 38V26C3 3 9 3 32 3Z" />
          <path fill="currentColor" d="M15.1 14.6h16.8v22.2a13.7 13.7 0 0 1-13.7 13.7h-3.1z M34.3 14.6a17.95 17.95 0 0 1 0 35.9z" />
        </svg>
        <span>Emby</span>
      </div>
      <GlassCircleButton label="收起侧边栏" onclick={() => appStore.toggleSidebar()}>
        <Icon name="sidebar" size={16} />
      </GlassCircleButton>
    </header>
    <div class="sidebar-body donby-scroll">
      {#if appStore.servers.length}
        <nav class="sidebar-group" aria-label="服务器列表">
          {#each appStore.servers as server (server.id)}
            {@const active = router.openedServerId === server.id}
            <button class="sidebar-row server-row" class:active aria-current={active ? 'page' : undefined}
              onclick={() => appStore.openServer(server.id).catch(err => appStore.showToast(errorMessage(err), 'error'))}>
              <ServerBadge name={server.name} type={server.serverType} size={22} inverted={active}/><span class="row-label">{server.name}</span>
            </button>
          {/each}
        </nav>
        <div class="sidebar-divider"></div>
      {/if}
      <nav class="sidebar-group" aria-label="功能">
        {#each tabs as tab}
          {@const active = !router.openedServerId && router.selectedTab === tab.id}
          <button class="sidebar-row" class:active aria-current={active ? 'page' : undefined} onclick={() => appStore.closeServerToTab(tab.id)}>
            <span class="row-icon"><Icon name={tab.icon} size={17} strokeWidth={active ? 2.25 : 2} /></span>{tab.label}
          </button>
        {/each}
      </nav>
    </div>
  </div>
</aside>
<style>
  .donby-sidebar {
    width: var(--sidebar-width);
    flex-shrink: 0;
    height: 100%;
    background: linear-gradient(180deg, var(--sidebar-wash), transparent 32%, rgba(0,0,0,.016)), color-mix(in srgb, var(--sidebar-bg) 96%, transparent);
    border-right: 1px solid var(--separator);
    overflow: hidden;
    transition:
      width var(--dur-med) var(--ease-spring),
      opacity var(--dur-fast) var(--ease-out),
      border-color var(--dur-fast) var(--ease-out);
  }

  .donby-sidebar {
    backdrop-filter: blur(26px) saturate(150%);
    -webkit-backdrop-filter: blur(26px) saturate(150%);
  }

  .donby-sidebar.collapsed {
    width: 0;
    opacity: 0;
    border-right-width: 0;
    pointer-events: none;
  }

  .sidebar-inner {
    display: flex;
    flex-direction: column;
    width: var(--sidebar-width);
    height: 100%;
  }

  .sidebar-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    height: 52px;
    padding: 4px 12px 0 14px;
    flex-shrink: 0;
  }

  .sidebar-brand {
    display: flex;
    align-items: center;
    gap: 7px;
    color: var(--ink-1);
    font-size: 14px;
    font-weight: 700;
    letter-spacing: -0.028em;
    user-select: none;
    pointer-events: none;
  }

  .brand-tile {
    fill: var(--surface-strong);
    stroke: var(--border-strong);
    stroke-width: 2.8;
  }

  .sidebar-body {
    flex: 1;
    min-height: 0;
    padding: 4px 12px 18px;
  }

  .sidebar-group {
    display: flex;
    flex-direction: column;
    gap: 3px;
  }

  .sidebar-divider {
    height: 1px;
    margin: 12px 6px;
    background: var(--separator);
  }

  .sidebar-row {
    display: flex;
    align-items: center;
    gap: 11px;
    width: 100%;
    height: 36px;
    padding: 0 11px;
    border-radius: 10px;
    font-size: 13.5px;
    font-weight: 600;
    color: var(--ink-1);
    text-align: left;
    transition:
      background-color var(--dur-fast) var(--ease-out),
      color var(--dur-fast) var(--ease-out),
      box-shadow var(--dur-fast) var(--ease-out),
      transform var(--dur-fast) var(--ease-spring);
  }

  .sidebar-row.server-row {
    height: 38px;
    font-weight: 650;
  }

  .sidebar-row:hover:not(.active) {
    background: var(--surface-hover);
  }

  .sidebar-row:active { transform: scale(.97); }

  .sidebar-row.active {
    background: var(--sidebar-active-bg);
    color: var(--sidebar-active-fg);
    font-weight: 700;
    box-shadow: var(--sidebar-active-shadow);
  }

  .row-icon {
    display: inline-grid;
    place-items: center;
    width: 20px;
    color: var(--ink-2);
    flex-shrink: 0;
    transition: color var(--dur-fast) var(--ease-out);
  }

  .sidebar-row:hover:not(.active) .row-icon {
    color: var(--ink-1);
  }

  .sidebar-row.active .row-icon {
    color: var(--sidebar-active-fg);
  }

  .row-label {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

</style>
