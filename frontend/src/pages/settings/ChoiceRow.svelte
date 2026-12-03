<script lang="ts" generics="T extends string">
  import SelectMenu from '../../components/ui/SelectMenu.svelte';
  import SettingsRow from './SettingsRow.svelte';

  let {
    label,
    detail = '',
    value,
    choices,
    onchange,
  }: {
    label: string;
    detail?: string;
    value: T;
    choices: ReadonlyArray<readonly [T, string]>;
    onchange: (value: T) => void;
  } = $props();

  let options = $derived(choices.map(([val, lbl]) => ({ value: val, label: lbl })));

  function choose(id: string) {
    const match = choices.find(([val]) => val === id);
    if (match) onchange(match[0]);
  }
</script>

<SettingsRow {label} {detail}>
  <SelectMenu ariaLabel={label} {value} {options} onchange={choose} size="s" width="146px" />
</SettingsRow>
