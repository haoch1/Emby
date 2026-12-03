<script lang="ts">
  let {
    checked = false,
    disabled = false,
    compact = false,
    label,
    onchange,
  }: {
    checked?: boolean;
    disabled?: boolean;
    compact?: boolean;
    label?: string;
    onchange: (next: boolean) => void;
  } = $props();
</script>

<button
  type="button"
  role="switch"
  aria-checked={checked}
  aria-label={label}
  class="ui-switch"
  class:checked
  class:compact
  {disabled}
  onclick={() => onchange(!checked)}
>
  <span class="ui-switch-knob"></span>
</button>

<style>
  .ui-switch {
    position: relative;
    width: 38px;
    height: 21px;
    border-radius: var(--r-pill);
    background: var(--border-strong);
    flex-shrink: 0;
    transition: background-color var(--dur-fast) var(--ease-out);
  }

  .ui-switch.compact {
    width: 32px;
    height: 18px;
  }

  .ui-switch.checked {
    background: var(--accent);
  }

  .ui-switch-knob {
    position: absolute;
    left: 2px;
    top: 2px;
    width: 17px;
    height: 17px;
    border-radius: 50%;
    background: #FFFFFF;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.24);
    transition: transform 200ms var(--ease-spring), background-color var(--dur-fast) var(--ease-out);
  }

  .ui-switch.compact .ui-switch-knob {
    width: 14px;
    height: 14px;
  }

  .ui-switch.checked .ui-switch-knob {
    transform: translateX(17px);
    background: var(--accent-fg);
  }

  .ui-switch.compact.checked .ui-switch-knob {
    transform: translateX(14px);
  }
</style>
