<script lang="ts">
  let {
    value,
    min = 0,
    max = 100,
    step = 1,
    label,
    disabled = false,
    oninput,
    onchange,
  }: {
    value: number;
    min?: number;
    max?: number;
    step?: number;
    label: string;
    disabled?: boolean;
    oninput: (next: number) => void;
    onchange: (next: number) => void;
  } = $props();

  let pct = $derived(Math.min(100, Math.max(0, (100 * (value - min)) / (max - min || 1))) + '%');
</script>

<input
  class="ui-range"
  type="range"
  aria-label={label}
  {min}
  {max}
  {step}
  {value}
  {disabled}
  style:--fill={pct}
  oninput={(event) => oninput(event.currentTarget.valueAsNumber)}
  onchange={(event) => onchange(event.currentTarget.valueAsNumber)}
/>

<style>
  .ui-range {
    -webkit-appearance: none;
    appearance: none;
    width: 136px;
    height: 4px;
    border-radius: var(--r-pill);
    background: linear-gradient(to right, var(--accent) var(--fill, 0%), var(--border-strong) var(--fill, 0%));
    accent-color: var(--accent);
    cursor: pointer;
  }

  .ui-range::-webkit-slider-thumb {
    -webkit-appearance: none;
    appearance: none;
    width: 14px;
    height: 14px;
    border-radius: 50%;
    background: #FFFFFF;
    border: 1.5px solid var(--accent);
    box-shadow: 0 1px 4px rgba(0, 0, 0, 0.24);
    cursor: pointer;
    transition: transform var(--dur-fast) var(--ease-spring);
  }

  .ui-range::-webkit-slider-thumb:hover {
    transform: scale(1.14);
  }

  .ui-range::-moz-range-thumb {
    width: 14px;
    height: 14px;
    border-radius: 50%;
    background: #FFFFFF;
    border: 1.5px solid var(--accent);
    box-shadow: 0 1px 4px rgba(0, 0, 0, 0.24);
    cursor: pointer;
  }
</style>
