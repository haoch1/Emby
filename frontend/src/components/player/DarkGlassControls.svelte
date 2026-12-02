<script lang="ts">
  import { tick } from 'svelte';
  import Icon from '../ui/Icon.svelte';

  type Control =
    | { kind: 'switch'; label: string; checked: boolean; onToggle: (next: boolean) => void }
    | { kind: 'select'; label: string; value: string; options: ReadonlyArray<readonly [string, string]>; onSelect: (next: string) => void }
    | { kind: 'range'; label: string; value: number; min: number; max: number; step: number; display?: string;
        onInput: (next: number) => void; onCommit?: (next: number) => void; onPreview?: (active: boolean) => void };
  let control: Control = $props();
  const id = $props.id();
  let open = $state(false);
  let trigger = $state<HTMLButtonElement>();
  let list = $state<HTMLDivElement>();
  let container = $state<HTMLDivElement>();

  function focusOption(index: number) {
    const options = list?.querySelectorAll<HTMLButtonElement>('[role=option]');
    if (options?.length) options[Math.max(0, Math.min(options.length - 1, index))].focus();
  }
  async function expand() {
    if (control.kind !== 'select' || !control.options.length) return;
    const index = control.options.findIndex(([value]) => value === control.value);
    open = true;
    await tick();
    focusOption(index);
  }
  function collapse() {
    open = false;
    trigger?.focus({ preventScroll: true });
  }
  function navigate(event: KeyboardEvent, index: number, count: number) {
    switch (event.key) {
      case 'ArrowDown': focusOption(index + 1); break;
      case 'ArrowUp': focusOption(index - 1); break;
      case 'Home': focusOption(0); break;
      case 'End': focusOption(count - 1); break;
      case 'Escape': collapse(); break;
      default: return;
    }
    event.preventDefault();
    event.stopPropagation();
  }
</script>

<svelte:window onpointerdown={e => {
  if (open && e.target instanceof Node && !container?.contains(e.target)) open = false;
}} />

{#if control.kind === 'switch'}
  <button type="button" class="switch-row" role="switch" aria-checked={control.checked}
    onclick={() => control.kind === 'switch' && control.onToggle(!control.checked)}>
    <span>{control.label}</span><span class="switch" aria-hidden="true"><i></i></span>
  </button>
{:else if control.kind === 'range'}
  <label class="range-row">
    <span>{control.label}</span><output>{control.display ?? control.value}</output>
    <input type="range" aria-label={control.label} aria-valuetext={control.display}
      min={control.min} max={control.max} step={control.step} value={control.value}
      style:--pct={100 * (control.value - control.min) / (control.max - control.min) + '%'}
      onpointerdown={e => {
        if (control.kind === 'range' && control.onPreview) {
          e.currentTarget.setPointerCapture(e.pointerId);
          control.onPreview(true);
        }
      }}
      onlostpointercapture={() => control.kind === 'range' && control.onPreview?.(false)}
      onblur={() => control.kind === 'range' && control.onPreview?.(false)}
      oninput={e => control.kind === 'range' && control.onInput(e.currentTarget.valueAsNumber)}
      onchange={e => control.kind === 'range' && control.onCommit?.(e.currentTarget.valueAsNumber)} />
  </label>
{:else}
  <div class="select-row" bind:this={container}
    onfocusout={e => { if (!(e.relatedTarget instanceof Node) || !container?.contains(e.relatedTarget)) open = false; }}>
    <button type="button" class="select-trigger" bind:this={trigger} aria-haspopup="listbox"
      aria-expanded={open} aria-controls={open ? id : undefined}
      onclick={() => open ? collapse() : expand()}
      onkeydown={e => {
        if (e.key === 'ArrowDown' || e.key === 'ArrowUp') { e.preventDefault(); void expand(); }
      }}>
      <span>{control.label}</span>
      <span class="selected-value">{control.options.find(([value]) => value === control.value)?.[1] ?? control.value}<Icon name="chevrons-up-down" size={12} strokeWidth={2.1} /></span>
    </button>
    {#if open}
      <div class="options" {id} role="listbox" aria-label={control.label} bind:this={list}>
        {#each control.options as [value, label], index (value)}
          <button type="button" role="option" tabindex="-1" aria-selected={value === control.value}
            onkeydown={e => control.kind === 'select' && navigate(e, index, control.options.length)}
            onclick={() => { if (control.kind === 'select') control.onSelect(value); collapse(); }}>
            {label}{#if value === control.value}<Icon name="check" size={14} strokeWidth={2.2} />{/if}
          </button>
        {/each}
      </div>
    {/if}
  </div>
{/if}

<style>
  .switch-row, .select-trigger, .range-row { width: 100%; padding: 8px 12px; font-size: 12px; font-weight: 550; }
  .switch-row, .select-trigger, .options button { display: flex; align-items: center; justify-content: space-between; gap: 10px; text-align: start; min-height: 38px; }
  .switch-row:hover, .select-trigger:hover { background: #ffffff09; }
  .switch { flex: none; width: 34px; height: 20px; padding: 3px; border-radius: 20px; background: rgba(255,255,255,.18); transition: background .17s; }
  .switch i { display: block; width: 14px; height: 14px; border-radius: 50%; background: #fff; box-shadow: 0 1px 3px #0004;
    transition: transform .2s cubic-bezier(.2,.8,.2,1), background .17s; }
  [aria-checked=true] .switch { background: #fff; }
  [aria-checked=true] .switch i { transform: translateX(14px); background: #14151a; }
  .range-row { display: grid; grid-template-columns: 1fr auto; align-items: center; }
  output { font-variant-numeric: tabular-nums; }
  input { grid-column: 1/-1; width: 100%; height: 20px; margin: 0; appearance: none; background: transparent; cursor: pointer; border-radius: 9px; }
  input::-webkit-slider-runnable-track { height: 3.5px; border-radius: 9px; background: linear-gradient(to right,#fff var(--pct),rgba(255,255,255,.18) var(--pct)); }
  input::-webkit-slider-thumb { appearance: none; width: 13px; height: 13px; margin-top: -4.75px; border-radius: 50%; background: #fff; box-shadow: 0 1px 4px #0007; }
  input::-moz-range-track { height: 3.5px; border-radius: 9px; background: #ffffff2e; }
  input::-moz-range-progress { height: 3.5px; border-radius: 9px; background: white; }
  input::-moz-range-thumb { width: 13px; height: 13px; border: 0; border-radius: 50%; background: white; }
  .selected-value { display: inline-flex; align-items: center; gap: 5px; padding: 2px 7px; border-radius: 99px;
    background: #ffffff0e; color: #dddde2; font-size: 11px; }
  .options { margin: 0 8px 8px; padding: 3px; border-radius: 9px; background: #191a20; }
  .options button { width: 100%; min-height: 30px; padding: 4px 9px; border-radius: 7px; font-size: 12px; }
  .options button:hover, .options button:focus-visible { background: #ffffff15; }
  .options button[aria-selected=true] { color: white; font-weight: 600; background: #ffffff1a; }
  @media (prefers-reduced-motion: reduce) { .switch, .switch i { transition: none; } }
</style>
