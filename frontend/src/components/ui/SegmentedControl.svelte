<script module lang="ts">
  export interface SegmentOption<K extends string = string> {
    value: K;
    label: string;
  }
</script>

<script lang="ts" generics="T extends string">
  let {
    options,
    value,
    onchange,
    size = 'm',
    fullWidth = false,
    ariaLabel = '视图切换',
  }: {
    options: SegmentOption<T>[];
    value: T;
    onchange: (next: T) => void;
    size?: 's' | 'm';
    fullWidth?: boolean;
    ariaLabel?: string;
  } = $props();

  let trackEl = $state<HTMLDivElement>();
  let btnEls = $state<Record<string, HTMLButtonElement | undefined>>({});
  let thumbX = $state(0);
  let thumbW = $state(0);
  let ready = $state(false);

  function measure() {
    const activeBtn = btnEls[value];
    if (!activeBtn) {
      thumbW = 0;
      return;
    }
    thumbX = activeBtn.offsetLeft;
    thumbW = activeBtn.offsetWidth;
  }

  $effect(() => {
    measure();
    if (!ready && thumbW > 0) {
      const frame = requestAnimationFrame(() => {
        ready = true;
      });
      return () => cancelAnimationFrame(frame);
    }
  });

  $effect(() => {
    if (!trackEl) return;
    const ro = new ResizeObserver(measure);
    ro.observe(trackEl);
    for (const option of options) {
      const button = btnEls[option.value];
      if (button) ro.observe(button);
    }
    return () => ro.disconnect();
  });
</script>

<div bind:this={trackEl} class="donby-seg" class:full-width={fullWidth} class:seg-s={size === 's'} role="tablist" aria-label={ariaLabel}>
  {#if thumbW > 0}
    <span
      class="donby-seg-thumb"
      class:ready
      style={`transform:translateX(${thumbX}px);width:${thumbW}px;`}
      aria-hidden="true"
    ></span>
  {/if}
  {#each options as opt (opt.value)}
    <button
      bind:this={btnEls[opt.value]}
      type="button"
      role="tab"
      aria-selected={value === opt.value}
      class="donby-seg-btn"
      class:active={value === opt.value}
      onclick={() => onchange(opt.value)}
    >
      {opt.label}
    </button>
  {/each}
</div>

<style>
  .donby-seg {
    position: relative;
    display: inline-flex;
    align-items: center;
    align-self: flex-start;
    width: fit-content;
    padding: 3px;
    border-radius: 9px;
    background: var(--segmented-bg);
    border: 1px solid var(--border-subtle);
    flex-shrink: 0;
  }

  .donby-seg.full-width {
    display: flex;
    width: 100%;
  }

  .donby-seg.full-width .donby-seg-btn {
    flex: 1;
    justify-content: center;
  }

  .donby-seg-thumb {
    position: absolute;
    top: 3px;
    bottom: 3px;
    left: 0;
    border-radius: 7px;
    background: var(--accent);
    box-shadow: 0 1px 4px rgba(0, 0, 0, 0.14);
    pointer-events: none;
  }

  .donby-seg-thumb.ready {
    transition:
      transform var(--dur-fast) var(--ease-spring),
      width var(--dur-fast) var(--ease-spring);
  }

  .donby-seg-btn {
    position: relative;
    display: inline-flex;
    align-items: center;
    z-index: 1;
    height: 26px;
    padding: 0 11px;
    border-radius: 7px;
    font-size: 12px;
    font-weight: 600;
    color: var(--ink-2);
    white-space: nowrap;
    transition: color var(--dur-fast) var(--ease-out);
  }

  .donby-seg.seg-s .donby-seg-btn {
    height: 24px;
    padding: 0 10px;
    font-size: 12px;
  }

  .donby-seg-btn:hover:not(.active) {
    color: var(--ink-1);
  }

  .donby-seg-btn.active {
    color: var(--accent-fg);
    font-weight: 700;
  }
</style>
