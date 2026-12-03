<script lang="ts">
  import Icon, { type IconName } from './Icon.svelte';

  let {
    id,
    type = 'text',
    value = $bindable(''),
    placeholder = '',
    ariaLabel,
    disabled = false,
    required = false,
    autocomplete,
    spellcheck,
    size = 'md',
    pill = false,
    leadingIcon,
    clearable = false,
    secretToggle = false,
    inputRef = $bindable<HTMLInputElement | undefined>(undefined),
    class: className = '',
    oninput,
    onchange,
    onkeydown,
  }: {
    id?: string;
    type?: 'text' | 'url' | 'password' | 'search';
    value?: string;
    placeholder?: string;
    ariaLabel?: string;
    disabled?: boolean;
    required?: boolean;
    autocomplete?: AutoFill;
    spellcheck?: boolean;
    size?: 'sm' | 'md' | 'lg';
    pill?: boolean;
    leadingIcon?: IconName;
    clearable?: boolean;
    secretToggle?: boolean;
    inputRef?: HTMLInputElement | undefined;
    class?: string;
    oninput?: (event: Event & { currentTarget: HTMLInputElement }) => void;
    onchange?: (event: Event & { currentTarget: HTMLInputElement }) => void;
    onkeydown?: (event: KeyboardEvent & { currentTarget: HTMLInputElement }) => void;
  } = $props();

  let revealed = $state(false);
  let effectiveType = $derived(type === 'password' && secretToggle && revealed ? 'text' : type);
</script>

<div
  class={`ui-input-box s-${size} ${pill ? 'is-pill' : ''} ${className}`}
  class:disabled
>
  {#if leadingIcon}
    <span class="ui-input-lead" aria-hidden="true">
      <Icon name={leadingIcon} size={size === 'sm' ? 13 : size === 'lg' ? 16 : 14} />
    </span>
  {/if}

  <input
    bind:this={inputRef}
    {id}
    type={effectiveType}
    bind:value
    {placeholder}
    aria-label={ariaLabel}
    {disabled}
    {required}
    {autocomplete}
    {spellcheck}
    {oninput}
    {onchange}
    {onkeydown}
  />

  {#if clearable && value && !disabled}
    <button
      type="button"
      class="ui-input-btn"
      aria-label="清除"
      title="清除"
      onclick={() => {
        value = '';
        inputRef?.focus();
      }}
    >
      <Icon name="x" size={12} />
    </button>
  {/if}

  {#if type === 'password' && secretToggle}
    <button
      type="button"
      class="ui-input-btn"
      aria-label={revealed ? '隐藏密码' : '显示密码'}
      aria-pressed={revealed}
      title={revealed ? '隐藏密码' : '显示密码'}
      onclick={() => (revealed = !revealed)}
    >
      <Icon name={revealed ? 'eye-off' : 'eye'} size={15} />
    </button>
  {/if}
</div>

<style>
  .ui-input-box {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    height: 36px;
    padding: 0 12px;
    border-radius: var(--r-md);
    border: 1px solid var(--border);
    background: var(--field-bg);
    color: var(--ink-1);
    transition:
      border-color var(--dur-fast) var(--ease-out),
      background-color var(--dur-fast) var(--ease-out),
      box-shadow var(--dur-fast) var(--ease-out);
  }

  .ui-input-box.s-sm {
    height: 32px;
    padding: 0 10px;
    gap: 6px;
  }

  .ui-input-box.s-lg {
    height: 42px;
    padding: 0 15px;
    gap: 10px;
  }

  .ui-input-box.is-pill {
    border-radius: var(--r-pill);
  }

  .ui-input-box:hover:not(.disabled) {
    border-color: var(--border-strong);
  }

  .ui-input-box:focus-within {
    border-color: var(--focus-border);
    background: var(--surface);
    box-shadow: 0 0 0 2px var(--focus-ring);
  }

  .ui-input-box.disabled {
    opacity: 0.5;
  }

  .ui-input-lead {
    display: inline-grid;
    place-items: center;
    color: var(--ink-3);
    flex-shrink: 0;
  }

  .ui-input-box:focus-within .ui-input-lead {
    color: var(--ink-1);
  }

  .ui-input-box input,
  .ui-input-box input:focus,
  .ui-input-box input:focus-visible {
    flex: 1;
    width: 0;
    min-width: 0;
    border: 0;
    background: transparent;
    color: var(--ink-1);
    font-size: 13px;
    font-weight: 550;
    outline: none !important;
    box-shadow: none !important;
    padding: 0;
  }

  .ui-input-box.s-sm input {
    font-size: 12.5px;
  }

  .ui-input-box.s-lg input {
    font-size: 13.5px;
  }

  .ui-input-box input::placeholder {
    color: var(--ink-3);
    font-weight: 500;
  }

  .ui-input-box input::-ms-reveal {
    display: none;
  }

  .ui-input-btn {
    display: inline-grid;
    place-items: center;
    width: 24px;
    height: 24px;
    border-radius: 50%;
    color: var(--ink-2);
    flex-shrink: 0;
    transition: background-color var(--dur-fast) var(--ease-out), color var(--dur-fast) var(--ease-out);
  }

  .ui-input-btn:hover {
    background: var(--surface-hover);
    color: var(--ink-1);
  }
</style>
