<script lang="ts">
  import type { Snippet } from 'svelte';

  let {
    label,
    title = label,
    variant = 'toolbar',
    size = 32,
    active = false,
    disabled = false,
    expanded,
    class: className = '',
    onclick,
    children,
  }: {
    label: string;
    title?: string;
    variant?: 'toolbar' | 'overlay' | 'ghost';
    size?: number;
    active?: boolean;
    disabled?: boolean;
    expanded?: boolean;
    class?: string;
    onclick?: (event: MouseEvent) => void;
    children: Snippet;
  } = $props();
</script>

<button
  type="button"
  class={`ui-icon-btn no-drag v-${variant} ${className}`}
  class:active
  aria-label={label}
  aria-pressed={expanded === undefined ? active : undefined}
  aria-expanded={expanded}
  {title}
  {disabled}
  style:width={size + 'px'}
  style:height={size + 'px'}
  {onclick}
>
  {@render children()}
</button>

<style>
  .ui-icon-btn {
    display: inline-grid;
    place-items: center;
    border-radius: var(--r-pill);
    flex-shrink: 0;
    transition:
      background-color var(--dur-fast) var(--ease-out),
      border-color var(--dur-fast) var(--ease-out),
      color var(--dur-fast) var(--ease-out),
      box-shadow var(--dur-fast) var(--ease-out),
      transform var(--dur-fast) var(--ease-spring);
  }

  .ui-icon-btn:active:not([disabled]) {
    transform: scale(0.94);
  }

  .v-toolbar {
    background: var(--surface);
    border: 1px solid var(--border);
    color: var(--ink-2);
    box-shadow: var(--shadow-xs);
  }

  .v-toolbar:hover:not([disabled]) {
    background: var(--surface-hover);
    border-color: var(--border-strong);
    color: var(--ink-1);
  }

  .v-toolbar.active,
  .v-toolbar.active:hover:not([disabled]) {
    background: var(--accent);
    color: var(--accent-fg);
    border-color: transparent;
  }

  .v-overlay {
    background: rgba(14, 16, 22, 0.58);
    border: 1px solid rgba(255, 255, 255, 0.18);
    color: #FFFFFF;
    backdrop-filter: blur(16px);
    -webkit-backdrop-filter: blur(16px);
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.22);
  }

  .v-overlay:hover:not([disabled]) {
    background: rgba(24, 27, 36, 0.78);
    border-color: rgba(255, 255, 255, 0.30);
  }

  .v-overlay.active,
  .v-overlay.active:hover:not([disabled]) {
    background: #FFFFFF;
    color: #111318;
    border-color: #FFFFFF;
  }

  .v-ghost {
    background: transparent;
    color: var(--ink-2);
  }

  .v-ghost:hover:not([disabled]) {
    background: var(--surface-hover);
    color: var(--ink-1);
  }

  .v-ghost.active {
    background: var(--accent-soft);
    color: var(--ink-1);
  }
</style>
