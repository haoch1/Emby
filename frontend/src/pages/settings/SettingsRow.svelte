<script lang="ts">
  import type { Snippet } from 'svelte';

  let {
    label,
    detail = '',
    children,
  }: {
    label: string;
    detail?: string;
    children: Snippet;
  } = $props();
</script>

<div class="settings-row">
  <div class="row-label">
    <strong>{label}</strong>
    {#if detail}
      <small>{detail}</small>
    {/if}
  </div>
  <div class="row-control">
    {@render children()}
  </div>
</div>

<style>
  .settings-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 8px 16px;
    padding: 12px 16px;
    min-height: 50px;
  }

  .settings-row + :global(.settings-row) {
    border-top: 1px solid var(--separator);
  }

  .row-label {
    flex: 1 1 140px;
    min-width: 0;
  }

  strong {
    display: block;
    font-size: 13.5px;
    line-height: 1.45;
    font-weight: 600;
    color: var(--ink-1);
  }

  small {
    display: block;
    margin-top: 2px;
    font-size: 12px;
    line-height: 1.45;
    font-weight: 500;
    color: var(--ink-2);
    overflow-wrap: anywhere;
  }

  .row-control {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 8px;
    max-width: 100%;
  }
</style>
