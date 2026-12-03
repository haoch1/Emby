<script lang="ts">
  import type { Snippet } from 'svelte';
  import { errorMessage } from '../../lib/api';
  import { preferencesStore } from '../../lib/stores/preferences.svelte';
  import { uiStore } from '../../lib/stores/ui.svelte';
  import Icon from '../ui/Icon.svelte';
  import IconButton from '../ui/IconButton.svelte';
  import WindowControls from './WindowControls.svelte';

  let {
    title = '',
    count,
    bordered = false,
    transparent = false,
    scrolled = false,
    onBack,
    backLabel = '返回',
    leading,
    actions,
  }: {
    title?: string;
    count?: number | string;
    bordered?: boolean;
    transparent?: boolean;
    scrolled?: boolean;
    onBack?: () => void;
    backLabel?: string;
    leading?: Snippet;
    actions?: Snippet;
  } = $props();

  let overHero = $derived(transparent && !scrolled);
  let btnVariant = $derived<'overlay' | 'toolbar'>(overHero ? 'overlay' : 'toolbar');

  function expandSidebar() {
    void preferencesStore
      .toggleSidebar(false)
      .catch((err) => uiStore.showToast(errorMessage(err), 'error'));
  }
</script>

<header
  class="page-header window-drag"
  class:bordered
  class:transparent
  class:scrolled
>
  <div class="header-left">
    <span class="mobile-menu-trigger">
      <IconButton variant={btnVariant} label="打开导航菜单" onclick={() => uiStore.openMobileNav()}>
        <Icon name="menu" size={16} />
      </IconButton>
    </span>

    {#if preferencesStore.sidebarCollapsed}
      <span class="desktop-expand-trigger">
        <IconButton variant={btnVariant} label="展开侧边栏" onclick={expandSidebar}>
          <Icon name="sidebar" size={16} />
        </IconButton>
      </span>
    {/if}

    {#if onBack}
      <IconButton variant={btnVariant} label={backLabel} onclick={onBack}>
        <Icon name="chevron-left" size={16} strokeWidth={2.2} />
      </IconButton>
    {/if}

    {#if leading}
      {@render leading()}
    {/if}

    {#if title}
      <h1 class="header-title" class:overlay-hidden={transparent && !scrolled}>{title}</h1>
    {/if}

    {#if count !== undefined && count !== ''}
      <span class="header-count tnum">{count}</span>
    {/if}
  </div>

  <div class="header-spacer"></div>

  <div class="header-actions no-drag">
    {#if actions}
      {@render actions()}
    {/if}
    <WindowControls variant={overHero ? 'overlay' : 'toolbar'} />
  </div>
</header>

<style>
  .page-header {
    display: flex;
    align-items: center;
    gap: 10px;
    height: var(--topbar-height);
    padding: 0 16px 0 var(--page-pad-x);
    flex-shrink: 0;
    background: transparent;
    border-bottom: 1px solid transparent;
    transition:
      background-color var(--dur-med) var(--ease-out),
      border-color var(--dur-med) var(--ease-out);
  }

  .page-header.bordered {
    border-bottom-color: var(--separator);
  }

  .page-header.transparent {
    position: absolute;
    inset: 0 0 auto;
    z-index: 10;
    background: transparent;
  }

  .page-header.transparent.scrolled {
    background: var(--glass-sheen), var(--glass-bg);
    backdrop-filter: blur(26px) saturate(190%);
    -webkit-backdrop-filter: blur(26px) saturate(190%);
    border-bottom-color: var(--glass-border-subtle);
  }

  .header-left {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
  }

  .header-title {
    font-size: 16px;
    font-weight: 700;
    letter-spacing: -0.018em;
    color: var(--ink-1);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    transition: opacity 180ms var(--ease-out), transform 180ms var(--ease-out);
  }

  .header-title.overlay-hidden {
    opacity: 0;
    transform: translateY(3px);
    pointer-events: none;
  }

  .header-count {
    font-size: 12px;
    font-weight: 600;
    color: var(--ink-3);
    white-space: nowrap;
    flex-shrink: 0;
  }

  .header-spacer {
    flex: 1;
    min-width: 8px;
  }

  .header-actions {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-shrink: 0;
  }

  .mobile-menu-trigger {
    display: none;
  }

  .desktop-expand-trigger {
    display: inline-flex;
  }

  @media (max-width: 899px) {
    .mobile-menu-trigger {
      display: inline-flex;
    }

    .desktop-expand-trigger {
      display: none;
    }

    .page-header {
      padding: 0 12px 0 14px;
      gap: 6px;
    }

    .header-actions {
      gap: 6px;
    }
  }
</style>
