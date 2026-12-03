<script lang="ts">
  import Switch from '../../components/ui/Switch.svelte';
  import SettingsRow from './SettingsRow.svelte';

  let {
    label,
    checked,
    onchange,
    detail = '',
  }: {
    label: string;
    checked: boolean;
    onchange: (value: boolean) => void;
    detail?: string;
  } = $props();
</script>

<SettingsRow {label} {detail}>
  <Switch {label} {checked} {onchange} />
</SettingsRow>
