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
  class="donby-switch"
  class:checked
  class:compact
  {disabled}
  onclick={() => onchange(!checked)}
>
  <span class="donby-switch-knob"></span>
</button>

<style>
  .donby-switch {
    position: relative;
    width: 38px;
    height: 21px;
    border-radius: var(--radius-pill);
    background: var(--border-strong);
    flex-shrink: 0;
    transition: background-color var(--dur-fast) var(--ease-out);
  }

  .donby-switch.compact {
    width: 32px;
    height: 18px;
  }

  .donby-switch.checked {
    background: var(--accent);
  }

  .donby-switch-knob {
    position: absolute;
    left: 2px;
    top: 2px;
    width: 17px;
    height: 17px;
    border-radius: 50%;
    background: #FFFFFF;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.22);
    transition: transform 200ms var(--ease-spring), background-color var(--dur-fast) var(--ease-out);
  }

  .donby-switch.compact .donby-switch-knob {
    width: 14px;
    height: 14px;
  }

  .donby-switch.checked .donby-switch-knob {
    transform: translateX(17px);
    background: var(--accent-fg);
  }

  .donby-switch.compact.checked .donby-switch-knob {
    transform: translateX(14px);
  }
</style>
