<script lang="ts" generics="T extends string">
  import SelectMenu from '../../components/ui/SelectMenu.svelte';
  import PreferenceRow from './PreferenceRow.svelte';
  let {
    label,
    value,
    choices,
    onchange,
  }: { label: string; value: T; choices: ReadonlyArray<readonly [T, string]>; onchange: (value: T) => void } =
    $props();
  let options = $derived(choices.map(([value, label]) => ({ value, label })));
  function choose(id: string) {
    const match = choices.find(([value]) => value === id);
    if (match) onchange(match[0]);
  }
</script>
<PreferenceRow {label}><SelectMenu ariaLabel={label} {value} {options} onchange={choose} size="s" width="146px"/></PreferenceRow>
