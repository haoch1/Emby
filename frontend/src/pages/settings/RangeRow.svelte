<script lang="ts">
  import Slider from '../../components/ui/Slider.svelte';
  import SettingsRow from './SettingsRow.svelte';

  let {
    label,
    value,
    min,
    max,
    step = 1,
    unit = '',
    percent = false,
    onchange,
  }: {
    label: string;
    value: number;
    min: number;
    max: number;
    step?: number;
    unit?: string;
    percent?: boolean;
    onchange: (next: number) => void;
  } = $props();

  let draft = $state<number | null>(null);
  let displayed = $derived(draft ?? value);
</script>

<SettingsRow {label}>
  <Slider value={displayed} {min} {max} {step} {label}
    oninput={(next) => { draft = next; }}
    onchange={(next) => { draft = null; if (next !== value) onchange(next); }}
  />
  <span class="range-val tnum">
    {percent ? Math.round(displayed * 100) + '%' : Number(displayed.toFixed(2)) + unit}
  </span>
</SettingsRow>

<style>
  .range-val {
    min-width: 44px;
    text-align: right;
    color: var(--ink-2);
    font-size: 12px;
    font-weight: 600;
  }
</style>
