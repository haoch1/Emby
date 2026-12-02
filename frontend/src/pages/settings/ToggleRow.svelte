<script lang="ts">
  import Switch from '../../components/ui/Switch.svelte';
  import PreferenceRow from './PreferenceRow.svelte';
  let {
    label,
    checked,
    onchange,
    detail = '',
  }: { label: string; checked: boolean; onchange: (value: boolean) => void; detail?: string } = $props();
</script>
<PreferenceRow {label} {detail}><Switch {label} {checked} {onchange}/></PreferenceRow>
