<script lang="ts">
  import type { Snippet } from 'svelte';

  let {
    tone = 'neutral',
    size = 'sm',
    mono = false,
    class: className = '',
    children,
  }: {
    tone?: 'neutral' | 'accent' | 'ok' | 'warn' | 'danger';
    size?: 'xs' | 'sm';
    mono?: boolean;
    class?: string;
    children: Snippet;
  } = $props();
</script>

<span class={`ui-badge tone-${tone} sz-${size} ${mono ? 'is-mono' : ''} ${className}`}>
  {@render children()}
</span>

<style>
  .ui-badge {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    border-radius: var(--r-sm);
    font-weight: 600;
    line-height: 1.25;
    white-space: nowrap;
    flex-shrink: 0;
  }

  .sz-xs {
    padding: 1.5px 6px;
    font-size: 10.5px;
  }

  .sz-sm {
    padding: 2.5px 8px;
    font-size: 11px;
  }

  .is-mono {
    font-family: var(--font-mono);
    font-variant-numeric: tabular-nums;
  }

  .tone-neutral {
    background: var(--field-bg);
    color: var(--ink-2);
    border: 1px solid var(--border-subtle);
  }

  .tone-accent {
    background: var(--accent);
    color: var(--accent-fg);
  }

  .tone-ok {
    background: color-mix(in srgb, var(--status-ok) 12%, transparent);
    color: var(--status-ok);
  }

  .tone-warn {
    background: color-mix(in srgb, var(--status-warn) 14%, transparent);
    color: var(--status-warn);
  }

  .tone-danger {
    background: color-mix(in srgb, var(--status-danger) 12%, transparent);
    color: var(--status-danger);
  }
</style>
