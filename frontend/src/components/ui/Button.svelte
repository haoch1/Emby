<script lang="ts">
  import type { Snippet } from 'svelte';
  import Icon from './Icon.svelte';

  let {
    variant = 'subtle',
    size = 'md',
    pill = false,
    type = 'button',
    disabled = false,
    loading = false,
    fullWidth = false,
    title,
    ariaLabel,
    ariaExpanded,
    class: className = '',
    onclick,
    children,
  }: {
    variant?: 'primary' | 'secondary' | 'subtle' | 'ghost' | 'danger' | 'danger-soft';
    size?: 'sm' | 'md' | 'lg';
    pill?: boolean;
    type?: 'button' | 'submit' | 'reset';
    disabled?: boolean;
    loading?: boolean;
    fullWidth?: boolean;
    title?: string;
    ariaLabel?: string;
    ariaExpanded?: boolean;
    class?: string;
    onclick?: (event: MouseEvent) => void;
    children: Snippet;
  } = $props();
</script>

<button
  {type}
  class={`ui-btn v-${variant} s-${size} ${pill ? 'is-pill' : ''} ${fullWidth ? 'is-full' : ''} ${className}`}
  disabled={disabled || loading}
  {title}
  aria-label={ariaLabel}
  aria-expanded={ariaExpanded}
  {onclick}
>
  {#if loading}
    <Icon name="spinner" size={size === 'sm' ? 12 : 14} class="spin" />
  {/if}
  {@render children()}
</button>

<style>
  .ui-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    border-radius: var(--r-md);
    font-weight: 600;
    white-space: nowrap;
    flex-shrink: 0;
    transition:
      background-color var(--dur-fast) var(--ease-out),
      border-color var(--dur-fast) var(--ease-out),
      color var(--dur-fast) var(--ease-out),
      box-shadow var(--dur-fast) var(--ease-out),
      transform var(--dur-fast) var(--ease-spring);
  }

  .ui-btn:active:not([disabled]) {
    transform: scale(0.975);
  }

  .ui-btn.is-pill {
    border-radius: var(--r-pill);
  }

  .ui-btn.is-full {
    width: 100%;
  }

  .s-sm {
    height: 30px;
    padding: 0 11px;
    font-size: 12px;
    gap: 5px;
  }

  .s-md {
    height: 36px;
    padding: 0 15px;
    font-size: 13px;
  }

  .s-lg {
    height: 40px;
    padding: 0 20px;
    font-size: 13.5px;
    gap: 7px;
  }

  .v-primary {
    background: var(--accent);
    color: var(--accent-fg);
    box-shadow: var(--shadow-xs);
  }

  .v-primary:hover:not([disabled]) {
    filter: brightness(1.06);
  }

  .v-secondary {
    background: var(--surface-elevated);
    color: var(--ink-1);
    border: 1px solid var(--border);
    box-shadow: var(--shadow-xs);
  }

  .v-secondary:hover:not([disabled]) {
    background: var(--surface-hover);
    border-color: var(--border-strong);
  }

  .v-subtle {
    background: var(--field-bg);
    color: var(--ink-1);
    border: 1px solid var(--border-subtle);
  }

  .v-subtle:hover:not([disabled]) {
    background: var(--surface-hover);
    border-color: var(--border-strong);
  }

  .v-ghost {
    background: transparent;
    color: var(--ink-2);
  }

  .v-ghost:hover:not([disabled]) {
    background: var(--surface-hover);
    color: var(--ink-1);
  }

  .v-danger {
    background: var(--status-danger);
    color: #FFFFFF;
  }

  .v-danger:hover:not([disabled]) {
    filter: brightness(1.08);
  }

  .v-danger-soft {
    background: color-mix(in srgb, var(--status-danger) 11%, transparent);
    color: var(--status-danger);
    border: 1px solid color-mix(in srgb, var(--status-danger) 24%, transparent);
  }

  .v-danger-soft:hover:not([disabled]) {
    background: color-mix(in srgb, var(--status-danger) 18%, transparent);
  }
</style>
