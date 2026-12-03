<script lang="ts">
  import Icon from './Icon.svelte';

  let {
    message,
    retryLabel = '重试',
    onRetry,
  }: {
    message: string;
    retryLabel?: string;
    onRetry?: () => void;
  } = $props();
</script>

<div class="ui-error-banner" role="alert">
  <div class="ui-error-body">
    <Icon name="alert-circle" size={15} filled />
    <span>{message}</span>
  </div>
  {#if onRetry}
    <button type="button" class="ui-error-retry" onclick={onRetry}>{retryLabel}</button>
  {/if}
</div>

<style>
  .ui-error-banner {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 10px 14px;
    border-radius: var(--r-md);
    background: color-mix(in srgb, var(--status-danger) 10%, var(--surface));
    border: 1px solid color-mix(in srgb, var(--status-danger) 28%, transparent);
    color: var(--status-danger);
    font-size: 12.5px;
    font-weight: 550;
  }

  .ui-error-body {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
  }

  .ui-error-body span {
    overflow-wrap: anywhere;
  }

  .ui-error-retry {
    padding: 4px 10px;
    border-radius: var(--r-pill);
    background: color-mix(in srgb, var(--status-danger) 16%, transparent);
    color: inherit;
    font-size: 12px;
    font-weight: 600;
    flex-shrink: 0;
    transition: background-color var(--dur-fast) var(--ease-out);
  }

  .ui-error-retry:hover {
    background: color-mix(in srgb, var(--status-danger) 24%, transparent);
  }
</style>
