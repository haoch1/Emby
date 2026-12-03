<script lang="ts">
  import Button from './Button.svelte';
  import Icon, { type IconName } from './Icon.svelte';

  let {
    kind = 'empty',
    icon,
    title,
    description = '',
    actionLabel = '',
    compact = false,
    onAction,
  }: {
    kind?: 'loading' | 'empty' | 'error';
    icon?: IconName;
    title: string;
    description?: string;
    actionLabel?: string;
    compact?: boolean;
    onAction?: () => void;
  } = $props();

  let displayIcon = $derived<IconName>(
    icon ?? (kind === 'loading' ? 'spinner' : kind === 'error' ? 'alert-circle' : 'info'),
  );
</script>

<div
  class="ui-state-view"
  class:compact
  class:is-error={kind === 'error'}
  role={kind === 'error' ? 'alert' : kind === 'loading' ? 'status' : undefined}
>
  <div class="ui-state-icon">
    <Icon name={displayIcon} size={compact ? 20 : 24} strokeWidth={1.9} class={kind === 'loading' ? 'spin' : ''} />
  </div>
  <h3 class="ui-state-title">{title}</h3>
  {#if description}
    <p class="ui-state-desc">{description}</p>
  {/if}
  {#if actionLabel && onAction}
    <div class="ui-state-action">
      <Button variant="secondary" size="sm" pill onclick={onAction}>{actionLabel}</Button>
    </div>
  {/if}
</div>

<style>
  .ui-state-view {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    text-align: center;
    gap: 8px;
    padding: 56px 24px;
    min-height: 36vh;
  }

  .ui-state-view.compact {
    min-height: 0;
    padding: 28px 16px;
  }

  .ui-state-icon {
    display: grid;
    place-items: center;
    width: 48px;
    height: 48px;
    border-radius: var(--r-lg);
    background: var(--surface);
    border: 1px solid var(--border);
    box-shadow: var(--shadow-xs);
    color: var(--ink-2);
    margin-bottom: 4px;
  }

  .ui-state-view.compact .ui-state-icon {
    width: 40px;
    height: 40px;
  }

  .ui-state-view.is-error .ui-state-icon {
    color: var(--status-danger);
    border-color: color-mix(in srgb, var(--status-danger) 28%, transparent);
    background: color-mix(in srgb, var(--status-danger) 8%, var(--surface));
  }

  .ui-state-title {
    font-size: 15px;
    font-weight: 700;
    color: var(--ink-1);
    letter-spacing: -0.015em;
  }

  .ui-state-desc {
    max-width: 360px;
    font-size: 12.5px;
    color: var(--ink-2);
    line-height: 1.5;
    overflow-wrap: anywhere;
  }

  .ui-state-action {
    margin-top: 8px;
  }
</style>
