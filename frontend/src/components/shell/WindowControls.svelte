<script lang="ts">
  import { emby, errorMessage } from '../../lib/api';
  import { uiStore } from '../../lib/stores/ui.svelte';

  let {
    variant = 'toolbar',
  }: {
    variant?: 'toolbar' | 'overlay';
  } = $props();

  async function invoke(action: () => Promise<void>) {
    try {
      await action();
      await uiStore.syncWindowState();
    } catch (err) {
      uiStore.showToast(errorMessage(err), 'error');
    }
  }
</script>

<div class="window-controls no-drag" class:overlay={variant === 'overlay'} role="group" aria-label="窗口控制">
  <button type="button" aria-label="最小化" title="最小化" onclick={() => void invoke(emby.windowMinimize)}>
    <svg width="10" height="10" viewBox="0 0 10 10" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" aria-hidden="true">
      <path d="M1 5h8" />
    </svg>
  </button>
  <button
    type="button"
    aria-label={uiStore.windowState.maximized ? '还原' : '最大化'}
    title={uiStore.windowState.maximized ? '还原' : '最大化'}
    onclick={() => void invoke(emby.windowToggleMaximize)}
  >
    {#if uiStore.windowState.maximized}
      <svg width="10" height="10" viewBox="0 0 10 10" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <rect x="1.5" y="3" width="5.5" height="5.5" rx="1" />
        <path d="M3.5 3V2.2a.7.7 0 0 1 .7-.7h3.6a.7.7 0 0 1 .7.7v3.6a.7.7 0 0 1-.7.7H7" />
      </svg>
    {:else}
      <svg width="10" height="10" viewBox="0 0 10 10" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <rect x="1.5" y="1.5" width="7" height="7" rx="1.2" />
      </svg>
    {/if}
  </button>
  <button type="button" class="close" aria-label="关闭窗口" title="关闭窗口" onclick={() => void invoke(emby.windowClose)}>
    <svg width="10" height="10" viewBox="0 0 10 10" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" aria-hidden="true">
      <path d="M1.6 1.6l6.8 6.8M8.4 1.6l-6.8 6.8" />
    </svg>
  </button>
</div>

<style>
  .window-controls {
    display: flex;
    align-items: center;
    gap: 2px;
    flex: none;
    height: 36px;
    padding: 3px;
    border-radius: var(--r-pill);
    background: var(--glass-sheen), var(--glass-bg);
    border: 1px solid var(--glass-border);
    box-shadow: var(--glass-shadow);
    backdrop-filter: blur(26px) saturate(195%);
    -webkit-backdrop-filter: blur(26px) saturate(195%);
    color: var(--ink-2);
  }

  .window-controls.overlay {
    color: #FFFFFF;
    background: rgba(14, 16, 22, 0.56);
    border: 1px solid rgba(255, 255, 255, 0.14);
    backdrop-filter: blur(24px) saturate(180%);
    -webkit-backdrop-filter: blur(24px) saturate(180%);
    box-shadow:
      inset 0 1px 0.5px rgba(255, 255, 255, 0.24),
      0 2px 10px rgba(0, 0, 0, 0.22);
  }

  button {
    width: 30px;
    height: 28px;
    display: grid;
    place-items: center;
    border-radius: var(--r-pill);
    transition:
      background-color var(--dur-fast) var(--ease-out),
      color var(--dur-fast) var(--ease-out),
      transform var(--dur-fast) var(--ease-spring);
  }

  button:hover {
    background: var(--surface-active);
    color: var(--ink-1);
  }

  .overlay button:hover {
    background: rgba(255, 255, 255, 0.20);
    color: #FFFFFF;
  }

  button.close:hover {
    background: #E11D48;
    color: #FFFFFF;
  }

  button:active {
    transform: scale(0.95);
  }

  @media (max-width: 639px) {
    .window-controls {
      display: none;
    }
  }
</style>
