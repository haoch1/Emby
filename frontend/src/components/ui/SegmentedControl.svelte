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
    void value;
    void options.length;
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

  function onKeydown(event: KeyboardEvent, idx: number) {
    if (!options.length) return;
    let nextIdx = -1;
    if (event.key === 'ArrowRight') nextIdx = (idx + 1) % options.length;
    else if (event.key === 'ArrowLeft') nextIdx = (idx - 1 + options.length) % options.length;
    else if (event.key === 'Home') nextIdx = 0;
    else if (event.key === 'End') nextIdx = options.length - 1;
    else return;
    event.preventDefault();
    const nextOpt = options[nextIdx];
    onchange(nextOpt.value);
    btnEls[nextOpt.value]?.focus();
  }
</script>

<div
  bind:this={trackEl}
  class="ui-seg"
  class:full-width={fullWidth}
  class:seg-s={size === 's'}
  role="tablist"
  aria-label={ariaLabel}
>
  {#if thumbW > 0}
    <span
      class="ui-seg-thumb"
      class:ready
      style={`transform:translateX(${thumbX}px);width:${thumbW}px;`}
      aria-hidden="true"
    ></span>
  {/if}
  {#each options as opt, i (opt.value)}
    <button
      bind:this={btnEls[opt.value]}
      type="button"
      role="tab"
      tabindex={value === opt.value ? 0 : -1}
      aria-selected={value === opt.value}
      class="ui-seg-btn"
      class:active={value === opt.value}
      onclick={() => onchange(opt.value)}
      onkeydown={(e) => onKeydown(e, i)}
    >
      {opt.label}
    </button>
  {/each}
</div>

<style>
  .ui-seg {
    position: relative;
    display: inline-flex;
    align-items: center;
    align-self: flex-start;
    width: fit-content;
    max-width: 100%;
    padding: 3px;
    border-radius: var(--r-md);
    background: var(--segmented-bg);
    border: 1px solid var(--border-subtle);
    flex-shrink: 0;
  }

  .ui-seg.full-width {
    display: flex;
    width: 100%;
  }

  .ui-seg.full-width .ui-seg-btn {
    flex: 1;
    justify-content: center;
  }

  .ui-seg-thumb {
    position: absolute;
    top: 3px;
    bottom: 3px;
    left: 0;
    border-radius: 7px;
    background: var(--accent);
    box-shadow: var(--shadow-xs);
    pointer-events: none;
  }

  .ui-seg-thumb.ready {
    transition:
      transform var(--dur-fast) var(--ease-spring),
      width var(--dur-fast) var(--ease-spring);
  }

  .ui-seg-btn {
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

  .ui-seg.seg-s .ui-seg-btn {
    height: 24px;
    padding: 0 10px;
  }

  .ui-seg-btn:hover:not(.active) {
    color: var(--ink-1);
  }

  .ui-seg-btn.active {
    color: var(--accent-fg);
    font-weight: 700;
  }
</style>
