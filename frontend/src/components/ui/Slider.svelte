<script lang="ts">
  let { value, min = 0, max = 100, step = 1, label, disabled = false, onchange }: {
    value: number; min?: number; max?: number; step?: number; label: string; disabled?: boolean; onchange: (next: number) => void;
  } = $props();
</script>
<input class="donby-range" type="range" aria-label={label} {min} {max} {step} {value} {disabled}
  style:--fill={Math.min(100, Math.max(0, 100 * (value - min) / (max - min || 1))) + '%'}
  oninput={event => onchange(event.currentTarget.valueAsNumber)} />
