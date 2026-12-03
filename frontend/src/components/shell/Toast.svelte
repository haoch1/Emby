<script lang="ts">
  import { uiStore } from '../../lib/stores/ui.svelte';
  import Icon from '../ui/Icon.svelte';
</script>

{#if uiStore.toast}
  {#key uiStore.toast.id}
    <div class="toast-host" role="status" aria-live="polite">
      <div class="toast-pill" class:error={uiStore.toast.tone === 'error'}>
        <span class="toast-icon" class:err={uiStore.toast.tone === 'error'}>
          <Icon name={uiStore.toast.tone === 'error' ? 'alert-circle' : 'info'} size={15} filled />
        </span>
        <span class="toast-text">{uiStore.toast.text}</span>
      </div>
    </div>
  {/key}
{/if}

<style>
  .toast-host {
    position: fixed;
    left: 50%;
    bottom: 24px;
    transform: translateX(-50%);
    z-index: 200;
    pointer-events: none;
  }

  .toast-pill {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    padding: 8px 16px;
    max-width: min(460px, calc(100vw - 32px));
    border-radius: var(--r-pill);
    background: var(--popover-bg);
    border: 1px solid var(--border);
    box-shadow: var(--shadow-lg);
    backdrop-filter: blur(20px);
    -webkit-backdrop-filter: blur(20px);
    font-size: 13px;
    font-weight: 600;
    color: var(--ink-1);
    animation: app-fade-in 180ms var(--ease-out);
  }

  .toast-icon {
    display: inline-grid;
    place-items: center;
    color: var(--ink-2);
    flex-shrink: 0;
  }

  .toast-icon.err {
    color: var(--status-danger);
  }

  .toast-text {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  @media (max-width: 639px) {
    .toast-host {
      bottom: calc(var(--mobile-nav-height) + 12px);
    }
  }
</style>
