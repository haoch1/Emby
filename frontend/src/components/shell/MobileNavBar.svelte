<script lang="ts">
  import { errorMessage } from '../../lib/api';
  import { router, type TabId } from '../../lib/stores/router.svelte';
  import { sessionStore } from '../../lib/stores/session.svelte';
  import { uiStore } from '../../lib/stores/ui.svelte';
  import Icon, { type IconName } from '../ui/Icon.svelte';

  type MobileDest = { id: TabId; label: string; icon: IconName };

  const destinations: ReadonlyArray<MobileDest> = [
    { id: 'home', label: '首页', icon: 'home' },
    { id: 'favorites', label: '收藏', icon: 'heart' },
    { id: 'aggregate', label: '聚合', icon: 'infinity' },
    { id: 'search', label: '搜索', icon: 'search' },
    { id: 'settings', label: '设置', icon: 'settings' },
  ];

  function isActive(dest: MobileDest): boolean {
    if (router.currentDetailItem || router.selectedLibrary) return false;
    if (dest.id === 'home') {
      return router.selectedTab === 'home' || router.selectedTab === 'servers';
    }
    return router.selectedTab === dest.id;
  }

  function navigate(dest: MobileDest) {
    uiStore.closeMobileNav();
    if (dest.id === 'home') {
      if (router.openedServerId) {
        router.selectTab('home');
        return;
      }
      const target = sessionStore.activeServer ?? sessionStore.servers[0];
      if (target) {
        void sessionStore
          .openServer(target.id)
          .catch((err) => uiStore.showToast(errorMessage(err), 'error'));
      } else {
        router.selectTab('servers');
      }
      return;
    }
    router.selectTab(dest.id);
  }
</script>

<nav class="mobile-nav" aria-label="快捷导航">
  {#each destinations as dest (dest.id)}
    {@const active = isActive(dest)}
    <button
      type="button"
      class="mobile-nav-btn"
      class:active
      aria-current={active ? 'page' : undefined}
      onclick={() => navigate(dest)}
    >
      <Icon
        name={dest.icon}
        size={18}
        strokeWidth={active ? 2.25 : 1.95}
      />
      <span>{dest.label}</span>
    </button>
  {/each}
</nav>

<style>
  .mobile-nav {
    display: none;
  }

  @media (max-width: 639px) {
    .mobile-nav {
      position: fixed;
      left: 12px;
      right: 12px;
      bottom: max(10px, env(safe-area-inset-bottom, 0px));
      z-index: 50;
      height: 56px;
      padding: 4px 6px;
      border-radius: 26px;
      display: grid;
      grid-template-columns: repeat(5, minmax(0, 1fr));
      align-items: center;
      gap: 2px;
      background: var(--glass-sheen), var(--glass-bg);
      border: 1px solid var(--glass-border);
      box-shadow: var(--glass-shadow);
      backdrop-filter: blur(28px) saturate(195%);
      -webkit-backdrop-filter: blur(28px) saturate(195%);
    }

    .mobile-nav-btn {
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      gap: 3px;
      height: 46px;
      min-width: 0;
      border-radius: 20px;
      color: var(--ink-3);
      font-size: 10.5px;
      font-weight: 600;
      transition:
        color var(--dur-fast) var(--ease-out),
        background-color var(--dur-fast) var(--ease-out),
        box-shadow var(--dur-fast) var(--ease-out);
    }

    .mobile-nav-btn.active {
      border-radius: 20px;
      background: var(--glass-pill-active-bg);
      color: var(--glass-pill-active-fg);
      box-shadow: var(--glass-pill-active-shadow);
      font-weight: 700;
    }

    .mobile-nav-btn:active {
      background: var(--surface-hover);
    }
  }
</style>
