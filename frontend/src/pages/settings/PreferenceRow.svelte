<script lang="ts">
  import type { Snippet } from 'svelte';
  let { label, detail = '', children }: { label: string; detail?: string; children: Snippet } = $props();
</script>
<div class="row">
  <div class="label"><strong>{label}</strong>{#if detail}<small>{detail}</small>{/if}</div>
  <div class="control">{@render children()}</div>
</div>
<style>
  .row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 8px 14px;
    padding: 11px 16px;
    min-height: 46px;
  }
  .row + :global(.row) {
    border-top: 1px solid var(--separator);
  }
  .label {
    flex: 1 1 100px;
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
    margin-top: 3px;
    font-size: 12px;
    line-height: 1.45;
    font-weight: 500;
    color: var(--ink-2);
    overflow-wrap: anywhere;
  }
  .control {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 8px;
    max-width: 100%;
  }
</style>
