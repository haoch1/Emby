<script lang="ts">
  import { Popover } from 'bits-ui';
  import { emby, errorMessage, type ServerProfile } from '../../lib/api';
  import { preferencesStore } from '../../lib/stores/preferences.svelte';
  import { router, type TabId } from '../../lib/stores/router.svelte';
  import { sessionStore } from '../../lib/stores/session.svelte';
  import { uiStore } from '../../lib/stores/ui.svelte';
  import { createRefreshSpin } from '../../lib/utils/spin.svelte';
  import ConfirmDialog from '../ui/ConfirmDialog.svelte';
  import Icon, { type IconName } from '../ui/Icon.svelte';
  import ServerBadge from '../ui/ServerBadge.svelte';
  import ServerPanel from './ServerPanel.svelte';
  import WindowControls from './WindowControls.svelte';

  const centerTabs: ReadonlyArray<{ id: TabId; label: string; icon: IconName }> = [
    { id: 'home', label: '首页', icon: 'home' },
    { id: 'favorites', label: '收藏', icon: 'heart' },
    { id: 'aggregate', label: '聚合视界', icon: 'infinity' },
  ];

  const spin = createRefreshSpin(() => sessionStore.refreshing);

  let serverPopoverOpen = $state(false);
  let pendingDelete = $state<ServerProfile | null>(null);
  let confirmOpen = $state(false);
  let deleting = $state(false);

  let activeServer = $derived(sessionStore.activeServer);

  function refreshAll() {
    spin.trigger();
    if (!sessionStore.refreshing) {
      void sessionStore.refresh(true);
    }
  }

  function selectCenterTab(id: TabId) {
    if (id === 'home') {
      if (router.openedServerId) {
        router.selectTab('home');
        return;
      }
      const target = sessionStore.activeServer ?? sessionStore.servers[0];
      if (target) {
        preferencesStore.touchServerUsed(target.id);
        void sessionStore
          .openServer(target.id)
          .catch((err) => uiStore.showToast(errorMessage(err), 'error'));
      } else {
        router.selectTab('servers');
      }
      return;
    }
    router.selectTab(id);
  }

  function requestDelete(server: ServerProfile) {
    serverPopoverOpen = false;
    pendingDelete = server;
    confirmOpen = true;
  }

  async function confirmDelete() {
    if (!pendingDelete || deleting) return;
    deleting = true;
    try {
      const id = pendingDelete.id;
      await emby.deleteServer(id);
      confirmOpen = false;
      pendingDelete = null;
      await sessionStore.bootstrap();
    } catch (err) {
      uiStore.showToast(errorMessage(err), 'error');
    } finally {
      deleting = false;
    }
  }
</script>

<header class="top-nav window-drag" aria-label="顶部导航栏">
  <div class="top-left no-drag">
    <button
      type="button"
      class="mobile-menu-btn"
      aria-label="打开菜单"
      title="打开菜单"
      onclick={() => uiStore.openMobileNav()}
    >
      <Icon name="menu" size={16} />
    </button>

    <div
      class="server-dropdown-wrap"
      class:desktop-hidden={preferencesStore.serverListMode === 'sidebar'}
    >
      <Popover.Root bind:open={serverPopoverOpen}>
        <Popover.Trigger
          class="server-pill-trigger"
          aria-label="切换服务器"
          title={activeServer?.name ?? '选择服务器'}
        >
          {#if activeServer}
            <ServerBadge name={activeServer.name} type={activeServer.serverType} size={18} />
            <span class="server-pill-name">{activeServer.name}</span>
          {:else}
            <Icon name="server" size={15} />
            <span class="server-pill-name">服务器</span>
          {/if}
          <span class="server-pill-caret" class:open={serverPopoverOpen}>
            <Icon name="chevron-down" size={13} strokeWidth={2.2} />
          </span>
        </Popover.Trigger>

        <Popover.Portal>
          <Popover.Content
            class="emby-popover server-dropdown-popover"
            side="bottom"
            align="start"
            sideOffset={8}
            collisionPadding={12}
            onInteractOutside={(e) => {
              const target = e.target as Element | null;
              if (target?.closest('[data-server-panel-portal]')) {
                e.preventDefault();
              }
            }}
          >
            <ServerPanel
              inPopover
              onSelect={() => (serverPopoverOpen = false)}
              onDelete={requestDelete}
            />
          </Popover.Content>
        </Popover.Portal>
      </Popover.Root>
    </div>
  </div>

  <nav class="top-center no-drag" aria-label="主视图切换">
    <div class="center-pill-track">
      {#each centerTabs as tab (tab.id)}
        {@const active =
          tab.id === 'home'
            ? router.selectedTab === 'home' || router.selectedTab === 'servers'
            : router.selectedTab === tab.id}
        <button
          type="button"
          class="center-pill-btn"
          class:active
          aria-current={active ? 'page' : undefined}
          onclick={() => selectCenterTab(tab.id)}
        >
          <Icon name={tab.icon} size={14} strokeWidth={active ? 2.2 : 1.95} />
          <span>{tab.label}</span>
        </button>
      {/each}
    </div>
  </nav>

  <div class="top-right no-drag">
    <button
      type="button"
      class="top-circle-btn hide-mobile"
      aria-label="搜索"
      title="搜索"
      onclick={() => router.selectTab('search')}
    >
      <Icon name="search" size={15} />
    </button>

    <button
      type="button"
      class="top-circle-btn"
      aria-label="刷新"
      title="刷新"
      onclick={refreshAll}
    >
      <span
        class="refresh-rotor"
        style={`transform: rotate(${spin.turns * 360}deg);`}
      >
        <Icon name="refresh" size={15} />
      </span>
    </button>

    <button
      type="button"
      class="top-circle-btn hide-mobile"
      class:active={router.selectedTab === 'settings'}
      aria-label="设置"
      title="设置"
      onclick={() => router.selectTab('settings')}
    >
      <Icon name="settings" size={15} />
    </button>

    <WindowControls variant="toolbar" />
  </div>
</header>

<ConfirmDialog
  bind:open={confirmOpen}
  title="删除服务器？"
  description={`确定要从此设备移除「${pendingDelete?.name ?? ''}」的连接信息吗？`}
  confirmLabel="删除服务器"
  danger
  busy={deleting}
  onConfirm={() => void confirmDelete()}
  onCancel={() => (pendingDelete = null)}
/>

<style>
  .top-nav {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
    align-items: center;
    gap: 12px;
    height: var(--top-nav-height);
    padding: 10px 16px 6px;
    flex-shrink: 0;
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    z-index: 30;
  }

  .top-nav::before {
    content: '';
    position: absolute;
    inset: 0 0 -18px 0;
    z-index: -1;
    pointer-events: none;
    background: linear-gradient(
      180deg,
      rgba(var(--canvas-rgb), 0.72) 0%,
      rgba(var(--canvas-rgb), 0.24) 62%,
      transparent 100%
    );
  }

  .top-left {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
    justify-self: start;
  }

  .mobile-menu-btn {
    display: none;
    place-items: center;
    width: 36px;
    height: 36px;
    border-radius: var(--r-pill);
    background: var(--glass-sheen), var(--glass-bg);
    border: 1px solid var(--glass-border);
    color: var(--ink-1);
    box-shadow: var(--glass-shadow);
    backdrop-filter: blur(26px) saturate(195%);
    -webkit-backdrop-filter: blur(26px) saturate(195%);
    flex-shrink: 0;
    transition:
      background-color var(--dur-fast) var(--ease-out),
      transform var(--dur-fast) var(--ease-spring);
  }

  .mobile-menu-btn:hover {
    background: var(--glass-sheen), var(--glass-bg-hover);
  }

  .server-dropdown-wrap {
    min-width: 0;
  }

  .server-dropdown-wrap.desktop-hidden {
    display: none;
  }

  :global(.server-pill-trigger) {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    height: 36px;
    max-width: min(210px, 34vw);
    padding: 0 12px 0 9px;
    border-radius: var(--r-pill);
    background: var(--glass-sheen), var(--glass-bg);
    border: 1px solid var(--glass-border);
    box-shadow: var(--glass-shadow);
    color: var(--ink-1);
    font-size: 13px;
    font-weight: 650;
    backdrop-filter: blur(26px) saturate(195%);
    -webkit-backdrop-filter: blur(26px) saturate(195%);
    transition:
      background-color var(--dur-fast) var(--ease-out),
      border-color var(--dur-fast) var(--ease-out),
      transform var(--dur-fast) var(--ease-spring);
  }

  :global(.server-pill-trigger:hover) {
    background: var(--glass-sheen), var(--glass-bg-hover);
  }

  :global(.server-pill-trigger:active) {
    transform: scale(0.98);
  }

  .server-pill-name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    min-width: 0;
  }

  .server-pill-caret {
    display: inline-grid;
    place-items: center;
    color: var(--ink-3);
    transition: transform var(--dur-fast) var(--ease-spring);
    flex-shrink: 0;
  }

  .server-pill-caret.open {
    transform: rotate(180deg);
  }

  :global(.server-dropdown-popover) {
    width: min(280px, calc(100vw - 24px));
    padding: 12px;
    border-radius: 18px;
    display: flex;
    flex-direction: column;
  }

  .top-center {
    justify-self: center;
  }

  .center-pill-track {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    height: 40px;
    padding: 4px;
    border-radius: var(--r-pill);
    background: var(--glass-sheen), var(--glass-bg);
    border: 1px solid var(--glass-border);
    box-shadow: var(--glass-shadow);
    backdrop-filter: blur(26px) saturate(195%);
    -webkit-backdrop-filter: blur(26px) saturate(195%);
  }

  .center-pill-btn {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 30px;
    padding: 0 14px;
    border-radius: var(--r-pill);
    font-size: 13px;
    font-weight: 600;
    color: var(--ink-2);
    white-space: nowrap;
    transition:
      background-color var(--dur-fast) var(--ease-out),
      color var(--dur-fast) var(--ease-out),
      box-shadow var(--dur-fast) var(--ease-out),
      transform var(--dur-fast) var(--ease-spring);
  }

  .center-pill-btn:hover:not(.active) {
    color: var(--ink-1);
    background: var(--surface-hover);
  }

  .center-pill-btn.active {
    background: var(--glass-pill-active-bg);
    color: var(--glass-pill-active-fg);
    font-weight: 700;
    box-shadow: var(--glass-pill-active-shadow);
  }

  .center-pill-btn:active {
    transform: scale(0.97);
  }

  .top-right {
    display: flex;
    align-items: center;
    gap: 8px;
    justify-self: end;
  }

  .top-circle-btn {
    display: inline-grid;
    place-items: center;
    width: 36px;
    height: 36px;
    border-radius: var(--r-pill);
    background: var(--glass-sheen), var(--glass-bg);
    border: 1px solid var(--glass-border);
    color: var(--ink-2);
    box-shadow: var(--glass-shadow);
    backdrop-filter: blur(26px) saturate(195%);
    -webkit-backdrop-filter: blur(26px) saturate(195%);
    transition:
      background-color var(--dur-fast) var(--ease-out),
      border-color var(--dur-fast) var(--ease-out),
      color var(--dur-fast) var(--ease-out),
      transform var(--dur-fast) var(--ease-spring);
  }

  .top-circle-btn:hover:not(.active) {
    background: var(--glass-sheen), var(--glass-bg-hover);
    color: var(--ink-1);
  }

  .top-circle-btn.active,
  .top-circle-btn.active:hover {
    background: var(--glass-pill-active-bg);
    color: var(--glass-pill-active-fg);
    box-shadow: var(--glass-pill-active-shadow);
  }

  .top-circle-btn:active {
    transform: scale(0.94);
  }

  .refresh-rotor {
    display: inline-grid;
    place-items: center;
    transition: transform 0.85s cubic-bezier(0.22, 1, 0.36, 1);
  }

  @media (max-width: 899px) {
    .top-nav {
      padding: 10px 12px 6px;
      gap: 8px;
    }

    .mobile-menu-btn {
      display: inline-grid;
    }

    .server-dropdown-wrap.desktop-hidden {
      display: block;
    }

    .center-pill-btn {
      padding: 0 11px;
      font-size: 12.5px;
    }
  }

  @media (max-width: 639px) {
    .top-nav {
      grid-template-columns: minmax(0, 1fr) auto;
    }

    .top-center,
    .hide-mobile {
      display: none;
    }

    :global(.server-pill-trigger) {
      max-width: min(210px, 56vw);
    }
  }
</style>
