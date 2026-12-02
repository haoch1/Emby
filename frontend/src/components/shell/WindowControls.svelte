<script lang="ts">
  import { emby, errorMessage } from '../../lib/api';
  import { appStore } from '../../lib/stores/app.svelte';
  let { variant = 'toolbar', onDark = false }: { variant?: 'toolbar' | 'glass' | 'dark'; onDark?: boolean } = $props();
  async function invoke(action: () => Promise<void>) {
    try { await action(); appStore.windowState = await emby.getWindowState(); }
    catch (err) { appStore.showToast(errorMessage(err), 'error'); }
  }
</script>
<div class="window-controls controls no-drag" class:on-hero={onDark || variant !== 'toolbar'} role="group" aria-label="窗口控制">
  <button aria-label="最小化" title="最小化" onclick={() => invoke(emby.windowMinimize)}>
    <svg width="10" height="10" viewBox="0 0 10 10" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" aria-hidden="true">
      <path d="M1 5h8" />
    </svg>
  </button>
  <button aria-label={appStore.windowState.maximized ? '还原' : '最大化'} title={appStore.windowState.maximized ? '还原' : '最大化'} onclick={() => invoke(emby.windowToggleMaximize)}>
    {#if appStore.windowState.maximized}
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
  <button class="close" aria-label="关闭窗口" title="关闭窗口" onclick={() => invoke(emby.windowClose)}>
    <svg width="10" height="10" viewBox="0 0 10 10" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" aria-hidden="true">
      <path d="M1.6 1.6l6.8 6.8M8.4 1.6l-6.8 6.8" />
    </svg>
  </button>
</div>
<style>
  .controls { display: flex; align-items: center; gap: 2px; flex: none; padding-inline-start: 6px; color: var(--ink-2); }
  .controls.on-hero { color: white; background: rgba(20, 20, 24, 0.48); backdrop-filter: blur(20px); padding: 2px; border-radius: 999px; }
  button { width: 30px; height: 28px; display: grid; place-items: center; border-radius: 999px; transition: background 180ms var(--ease-out), color 180ms var(--ease-out), transform 180ms var(--ease-spring); }
  button:hover { background: var(--surface-active); color: var(--ink-1); }
  .on-hero button:hover { background: rgba(255, 255, 255, 0.2); color: white; }
  button.close:hover { background: #E11D48; color: white; }
  button:active { transform: scale(0.95); }
</style>
