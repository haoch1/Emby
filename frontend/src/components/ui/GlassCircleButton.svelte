<script lang="ts">
  import type { Snippet } from 'svelte';
  let { label, onclick, active, disabled = false, children, size = 32 }: {
    label: string; onclick: () => void; active?: boolean; disabled?: boolean; children: Snippet; size?: number;
  } = $props();
</script>
<button type="button" class="toolbar-circle-btn no-drag" class:active aria-pressed={active} {disabled}
  aria-label={label} title={label} {onclick} style:width={size + 'px'} style:height={size + 'px'}>
  {@render children()}
</button>
