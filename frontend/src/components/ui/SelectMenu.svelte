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
    class={'donby-sel-trigger' + (size === 's' ? ' sel-s' : '') + (dark ? ' sel-dark' : '')}
    style={`width:${width};`}
    {disabled}
    aria-label={ariaLabel}
  >
    <span class="donby-sel-label">{selectedLabel}</span>
    <span class="donby-sel-caret" class:open>
      <Icon name="chevron-down" size={size === 's' ? 12 : 13} strokeWidth={2.1} />
    </span>
  </Popover.Trigger>

  <Popover.Portal to={portalTarget}>
    <Popover.Content
      class={'donby-popover donby-sel-pop' + (size === 's' ? ' sel-s' : '') + (dark ? ' sel-dark' : '')}
      side="bottom"
      {align}
      sideOffset={6}
    >
      <div class="donby-sel-list donby-scroll" role="listbox" aria-label={ariaLabel}>
        {#each options as opt (opt.value)}
          {@const selected = opt.value === value}
          <button
            type="button"
            role="option"
            aria-selected={selected}
            class="donby-sel-item"
            class:selected
            onclick={() => choose(opt.value)}
          >
            <span class="donby-sel-item-text">{opt.label}</span>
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
  :global(.donby-sel-trigger) {
    display: inline-flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    height: 34px;
    padding: 0 11px;
    border-radius: var(--radius-sm);
    background: var(--glass-bg);
    border: 1px solid var(--border-subtle);
    color: var(--ink-1);
    font-size: 12.5px;
    font-weight: 600;
    box-shadow: var(--glass-shadow);
    transition:
      background-color var(--dur-fast) var(--ease-out),
      border-color var(--dur-fast) var(--ease-out);
  }

  :global(.donby-sel-trigger:hover:not([disabled])) {
    background: var(--glass-bg-hover);
    border-color: var(--border-strong);
  }

  :global(.donby-sel-trigger.sel-s) {
    height: 30px;
    padding: 0 10px;
    font-size: 12px;
  }

  :global(.donby-sel-trigger.sel-dark) {
    background: rgba(255, 255, 255, 0.08);
    border-color: rgba(255, 255, 255, 0.14);
    color: #FFFFFF;
  }

  .donby-sel-label {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .donby-sel-caret {
    display: inline-grid;
    place-items: center;
    color: var(--ink-2);
    transition: transform var(--dur-fast) var(--ease-spring);
    flex-shrink: 0;
  }

  .donby-sel-caret.open {
    transform: rotate(180deg);
  }

  :global(.donby-sel-pop) {
    min-width: 168px;
    padding: 5px;
  }

  :global(.donby-sel-pop.sel-dark) {
    background: rgba(18, 20, 26, 0.94);
    border-color: rgba(255, 255, 255, 0.14);
    color: #FFFFFF;
  }

  .donby-sel-list {
    display: flex;
    flex-direction: column;
    gap: 2px;
    max-height: 260px;
  }

  .donby-sel-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    padding: 7px 10px;
    border-radius: 7px;
    font-size: 12.5px;
    font-weight: 550;
    color: inherit;
    text-align: left;
    transition: background-color var(--dur-fast) var(--ease-out);
  }

  .donby-sel-item:hover {
    background: var(--surface-hover);
  }

  .donby-sel-item.selected {
    background: var(--accent-soft);
    font-weight: 700;
  }

  .donby-sel-item-text {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
</style>
