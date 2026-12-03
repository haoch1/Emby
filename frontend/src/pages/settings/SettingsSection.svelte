<script lang="ts">
  import type { Snippet } from 'svelte';

  let {
    title = '',
    headerAside,
    children,
  }: {
    title?: string;
    headerAside?: Snippet;
    children: Snippet;
  } = $props();
</script>

<section class="settings-section">
  {#if title || headerAside}
    <div class="section-head">
      {#if title}
        <h3>{title}</h3>
      {/if}
      {#if headerAside}
        <div class="section-aside">
          {@render headerAside()}
        </div>
      {/if}
    </div>
  {/if}
  <div class="section-card">
    {@render children()}
  </div>
</section>

<style>
  .settings-section {
    display: flex;
    flex-direction: column;
    gap: 8px;
    min-width: 0;
  }

  .section-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 0 4px;
  }

  .section-head h3 {
    color: var(--ink-2);
    font-size: 12px;
    font-weight: 650;
    line-height: 1.5;
  }

  .section-aside {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
  }

  .section-card {
    min-width: 0;
    border-radius: var(--r-lg);
    background: var(--surface);
    border: 1px solid var(--border-subtle);
    box-shadow: var(--shadow-xs);
    overflow: hidden;
  }
</style>
