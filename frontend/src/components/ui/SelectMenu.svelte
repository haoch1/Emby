<script module lang="ts">
  export interface SelectOption {
    value: string;
    label: string;
  }
</script>

<script lang="ts">
  import { Popover } from 'bits-ui';
  import Icon from './Icon.svelte';

  let {
    options,
    value,
    onchange,
    width = '184px',
    size = 'm',
    pill = false,
    dark = false,
    disabled = false,
    ariaLabel = '选择选项',
    align = 'end',
    portalTarget = undefined,
  }: {
    options: SelectOption[];
    value: string;
    onchange: (next: string) => void;
    width?: string;
    size?: 's' | 'm';
    pill?: boolean;
    dark?: boolean;
    disabled?: boolean;
    ariaLabel?: string;
    align?: 'start' | 'end';
    portalTarget?: HTMLElement | undefined;
  } = $props();

  let open = $state(false);
  let selectedLabel = $derived(
    options.find((opt) => opt.value === value)?.label ?? options[0]?.label ?? '',
  );

  function choose(next: string) {
    onchange(next);
    open = false;
  }
</script>

<Popover.Root bind:open>
  <Popover.Trigger
    class={`ui-sel-trigger ${size === 's' ? 'sel-s' : ''} ${pill ? 'sel-pill' : ''} ${dark ? 'sel-dark' : ''}`}
    style={`width:${width};`}
    {disabled}
    aria-label={ariaLabel}
  >
    <span class="ui-sel-label">{selectedLabel}</span>
    <span class="ui-sel-caret" class:open>
      <Icon name="chevron-down" size={size === 's' ? 12 : 13} strokeWidth={2.1} />
    </span>
  </Popover.Trigger>

  <Popover.Portal to={portalTarget}>
    <Popover.Content
      class={`emby-popover ui-sel-pop ${size === 's' ? 'sel-s' : ''} ${dark ? 'sel-dark' : ''}`}
      side="bottom"
      {align}
      sideOffset={6}
    >
      <div class="ui-sel-list app-scroll" role="listbox" aria-label={ariaLabel}>
        {#each options as opt (opt.value)}
          {@const selected = opt.value === value}
          <button
            type="button"
            role="option"
            aria-selected={selected}
            class="ui-sel-item"
            class:selected
            onclick={() => choose(opt.value)}
          >
            <span class="ui-sel-item-text">{opt.label}</span>
            {#if selected}
              <Icon name="check" size={13} strokeWidth={2.2} />
            {/if}
          </button>
        {/each}
      </div>
    </Popover.Content>
  </Popover.Portal>
</Popover.Root>

<style>
  :global(.ui-sel-trigger) {
    display: inline-flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    height: 36px;
    padding: 0 11px;
    border-radius: var(--r-md);
    background: var(--surface);
    border: 1px solid var(--border);
    color: var(--ink-1);
    font-size: 12.5px;
    font-weight: 600;
    box-shadow: var(--shadow-xs);
    transition:
      background-color var(--dur-fast) var(--ease-out),
      border-color var(--dur-fast) var(--ease-out);
  }

  :global(.ui-sel-trigger:hover:not([disabled])) {
    background: var(--surface-hover);
    border-color: var(--border-strong);
  }

  :global(.ui-sel-trigger.sel-s) {
    height: 30px;
    padding: 0 10px;
    font-size: 12px;
  }

  :global(.ui-sel-trigger.sel-pill) {
    border-radius: var(--r-pill);
  }

  :global(.ui-sel-trigger.sel-dark) {
    background: rgba(255, 255, 255, 0.08);
    border-color: rgba(255, 255, 255, 0.14);
    color: #FFFFFF;
  }

  .ui-sel-label {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .ui-sel-caret {
    display: inline-grid;
    place-items: center;
    color: var(--ink-2);
    transition: transform var(--dur-fast) var(--ease-spring);
    flex-shrink: 0;
  }

  .ui-sel-caret.open {
    transform: rotate(180deg);
  }

  :global(.ui-sel-pop) {
    min-width: 160px;
    padding: 5px;
  }

  :global(.ui-sel-pop.sel-dark) {
    background: var(--hud-popover-bg);
    border-color: var(--hud-border);
    color: #FFFFFF;
  }

  .ui-sel-list {
    display: flex;
    flex-direction: column;
    gap: 2px;
    max-height: 260px;
  }

  .ui-sel-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    padding: 7px 10px;
    border-radius: var(--r-sm);
    font-size: 12.5px;
    font-weight: 550;
    color: inherit;
    text-align: left;
    transition: background-color var(--dur-fast) var(--ease-out);
  }

  .ui-sel-item:hover {
    background: var(--surface-hover);
  }

  .ui-sel-item.selected {
    background: var(--accent-soft);
    font-weight: 700;
  }

  .ui-sel-item-text {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
</style>
