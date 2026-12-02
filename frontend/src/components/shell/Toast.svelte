<script lang="ts">
  import { appStore } from '../../lib/stores/app.svelte';
  import Icon from '../ui/Icon.svelte';
</script>

{#if appStore.toast}
  {#key appStore.toast.id}
    <div class="toast-host" role="status" aria-live="polite">
      <div class="toast-pill glass-capsule" class:error={appStore.toast.tone === 'error'}>
        <span class="toast-icon" class:err={appStore.toast.tone === 'error'}>
          {#if appStore.toast.tone === 'error'}
            <Icon name="alert-circle" size={15} filled />
          {:else}
            <Icon name="info" size={15} filled />
          {/if}
        </span>
        <span class="toast-text">{appStore.toast.text}</span>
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
    max-width: min(460px, calc(100vw - 40px));
    font-size: 13px;
    font-weight: 600;
    color: var(--ink-1);
    box-shadow: var(--popover-shadow);
    animation: donby-fade-in 180ms var(--ease-out);
  }

  .toast-icon {
    display: inline-grid;
    place-items: center;
    color: var(--ink-2);
    flex-shrink: 0;
  }

  .toast-icon.err {
    color: var(--danger);
  }

  .toast-text {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
</style>
