<script module lang="ts">
  export interface TextTabOption<K extends string = string> {
    value: K;
    label: string;
    badge?: string | number;
  }
</script>

<script lang="ts" generics="T extends string">
  import { onMount } from 'svelte';

  let {
    tabs,
    value,
    onchange,
    ariaLabel = '页面标签',
  }: {
    tabs: TextTabOption<T>[];
    value: T;
    onchange: (next: T) => void;
    ariaLabel?: string;
  } = $props();

  let navEl = $state<HTMLElement>();
  let btnEls = $state<Record<string, HTMLButtonElement | undefined>>({});
  let barX = $state(0);
  let barW = $state(0);
  let ready = $state(false);

  function measure() {
    const activeBtn = btnEls[value];
    if (!activeBtn) {
      barW = 0;
      return;
    }
    barX = activeBtn.offsetLeft;
    barW = activeBtn.offsetWidth;
  }

  $effect(() => {
    void value;
    void tabs.length;
    measure();
    if (!ready && barW > 0) {
      requestAnimationFrame(() => {
        ready = true;
      });
    }
  });

  onMount(() => {
    measure();
    const ro = new ResizeObserver(measure);
    if (navEl) ro.observe(navEl);
    return () => ro.disconnect();
  });
</script>

<nav bind:this={navEl} class="donby-tabs" aria-label={ariaLabel}>
  {#if barW > 0}
    <span
      class="donby-tabs-bar"
      class:ready
      style={`transform:translateX(${barX}px);width:${barW}px;`}
      aria-hidden="true"
    ></span>
  {/if}
  {#each tabs as tab (tab.value)}
    <button
      bind:this={btnEls[tab.value]}
      type="button"
      class="donby-tab"
      class:active={value === tab.value}
      aria-current={value === tab.value ? 'page' : undefined}
      onclick={() => onchange(tab.value)}
    >
      <span>{tab.label}</span>
      {#if tab.badge !== undefined && tab.badge !== ''}
        <span class="donby-tab-badge tnum">{tab.badge}</span>
      {/if}
    </button>
  {/each}
</nav>

<style>
  .donby-tabs {
    position: relative;
    display: inline-flex;
    align-items: center;
    gap: 20px;
    border-bottom: 1px solid var(--separator);
  }

  .donby-tabs-bar {
    position: absolute;
    bottom: -1px;
    left: 0;
    height: 2px;
    border-radius: 9999px;
    background: var(--accent);
    pointer-events: none;
  }

  .donby-tabs-bar.ready {
    transition:
      transform var(--dur-fast) var(--ease-spring),
      width var(--dur-fast) var(--ease-spring);
  }

  .donby-tab {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 9px 2px;
    font-size: 13.5px;
    font-weight: 600;
    color: var(--ink-2);
    transition: color var(--dur-fast) var(--ease-out);
  }

  .donby-tab:hover {
    color: var(--ink-1);
  }

  .donby-tab.active {
    color: var(--ink-1);
    font-weight: 700;
  }

  .donby-tab-badge {
    padding: 1px 6px;
    border-radius: var(--radius-pill);
    background: var(--field-bg);
    font-size: 11px;
    color: var(--ink-2);
  }
</style>
