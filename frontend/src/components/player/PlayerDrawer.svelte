<script lang="ts">
  import type { Snippet } from 'svelte';
  import Icon from '../ui/Icon.svelte';

  let {
    title,
    dimmed = false,
    panelRef = $bindable<HTMLElement | undefined>(undefined),
    onClose,
    children,
  }: {
    title: string;
    dimmed?: boolean;
    panelRef?: HTMLElement | undefined;
    onClose: () => void;
    children: Snippet;
  } = $props();
</script>

<aside class="player-drawer" class:dimmed tabindex="-1" bind:this={panelRef} aria-label={title}>
  <header class="drawer-head">
    <h2>{title}</h2>
    <button type="button" class="drawer-close" aria-label="关闭面板" onclick={onClose}>
      <Icon name="x" size={14} />
    </button>
  </header>

  <div class="drawer-scroll">
    {@render children()}
  </div>
</aside>

<style>
  .player-drawer {
    position: absolute;
    z-index: 28;
    right: 16px;
    top: 58px;
    bottom: 118px;
    width: min(326px, calc(100% - 28px));
    border-radius: 18px;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    outline: none;
    color: var(--hud-ink-1);
    background: var(--hud-surface-elevated);
    backdrop-filter: blur(34px) saturate(165%);
    -webkit-backdrop-filter: blur(34px) saturate(165%);
    border: 0.5px solid var(--hud-border);
    box-shadow: 0 24px 64px rgba(0, 0, 0, 0.56), inset 0 0.5px 0 rgba(255, 255, 255, 0.14);
    animation: drawer-arrive 220ms var(--ease-spring);
    transition: opacity 0.16s;
  }

  .player-drawer.dimmed {
    opacity: 0.36;
  }

  .drawer-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 14px 15px 12px 18px;
    flex-shrink: 0;
  }

  h2 {
    font-size: 15px;
    font-weight: 650;
    letter-spacing: -0.012em;
    color: #FFFFFF;
  }

  .drawer-close {
    display: grid;
    place-items: center;
    width: 26px;
    height: 26px;
    border-radius: 50%;
    background: rgba(255, 255, 255, 0.08);
    color: #FFFFFF;
    transition: background-color 140ms ease;
  }

  .drawer-close:hover {
    background: rgba(255, 255, 255, 0.18);
  }

  .drawer-scroll {
    min-height: 0;
    overflow-y: auto;
    overflow-x: hidden;
    scrollbar-gutter: stable;
    overscroll-behavior: contain;
    padding: 0 10px 16px 14px;
    display: flex;
    flex-direction: column;
    gap: 15px;
    font-size: 13px;
    scrollbar-width: thin;
    scrollbar-color: rgba(255, 255, 255, 0.18) transparent;
  }

  .drawer-scroll > :global(*) {
    flex-shrink: 0;
  }

  @supports selector(::-webkit-scrollbar) {
    .drawer-scroll {
      scrollbar-width: auto;
      scrollbar-color: auto;
    }

    .drawer-scroll::-webkit-scrollbar {
      width: 5px;
    }

    .drawer-scroll::-webkit-scrollbar-track {
      background: transparent;
    }

    .drawer-scroll::-webkit-scrollbar-thumb {
      background: rgba(255, 255, 255, 0.18);
      border: 0;
      border-radius: 999px;
    }
  }

  .player-drawer :global(h3) {
    margin: 0 0 6px;
    padding: 0 6px;
    color: rgba(255, 255, 255, 0.48);
    font-size: 11px;
    font-weight: 650;
    letter-spacing: 0.03em;
  }

  .player-drawer :global(.inspector-group) {
    border-radius: var(--r-md);
    overflow: hidden;
    border: 0.5px solid var(--hud-border-subtle);
    background: var(--hud-control-bg);
  }

  .player-drawer :global(.inspector-group > * + *) {
    position: relative;
  }

  .player-drawer :global(.inspector-group > * + *::before) {
    content: '';
    position: absolute;
    pointer-events: none;
    top: 0;
    inset-inline: 12px;
    border-top: 0.5px solid rgba(255, 255, 255, 0.07);
  }

  .player-drawer :global(small),
  .player-drawer :global(p),
  .player-drawer :global(output) {
    font-size: 11px;
    line-height: 1.45;
    color: var(--hud-ink-2);
    overflow-wrap: anywhere;
  }

  .player-drawer :global(.detail) {
    display: block;
    padding: 9px 12px;
  }

  .player-drawer :global(.choice) {
    display: flex;
    width: 100%;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    min-height: 37px;
    padding: 8px 12px;
    font-size: 12px;
    text-align: start;
  }

  .player-drawer :global(.choice:hover:not(:disabled)) {
    background: rgba(255, 255, 255, 0.06);
  }

  .player-drawer :global(.choice[aria-pressed='true']) {
    background: rgba(255, 255, 255, 0.11);
    color: #FFFFFF;
    font-weight: 600;
  }

  .player-drawer :global(.choice strong) {
    font-weight: inherit;
  }

  .player-drawer :global(.accessory) {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    color: rgba(255, 255, 255, 0.52);
    font-size: 11px;
  }

  .player-drawer :global(.result-label) {
    display: grid;
    gap: 2px;
    overflow-wrap: anywhere;
  }

  .player-drawer :global(.segments) {
    display: flex;
    gap: 2px;
    padding: 3px;
    background: rgba(255, 255, 255, 0.07);
    border-radius: var(--r-md);
  }

  .player-drawer :global(.segments button) {
    flex: 1;
    border-radius: 7px;
    min-height: 27px;
    color: rgba(255, 255, 255, 0.68);
    font-size: 12px;
    font-weight: 550;
  }

  .player-drawer :global(.segments .chosen) {
    background: rgba(255, 255, 255, 0.16);
    color: #FFFFFF;
    font-weight: 650;
  }

  .player-drawer :global(.setting),
  .player-drawer :global(.input-action),
  .player-drawer :global(.steps),
  .player-drawer :global(.actions) {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .player-drawer :global(.setting) {
    justify-content: space-between;
    font-size: 12px;
  }

  .player-drawer :global(.input-action) {
    padding: 8px;
  }

  .player-drawer :global(.actions) {
    flex-wrap: wrap;
  }

  .player-drawer :global(.steps) {
    margin-top: 5px;
  }

  .player-drawer :global(.input-action button),
  .player-drawer :global(.steps button),
  .player-drawer :global(.actions button) {
    color: #F5F5F7;
    font-size: 12px;
    font-weight: 600;
    background: rgba(255, 255, 255, 0.09);
    border-radius: var(--r-sm);
    padding: 6px 10px;
  }

  .player-drawer :global(.steps button) {
    flex: 1;
  }

  .player-drawer :global(.input-action button:hover:not(:disabled)),
  .player-drawer :global(.steps button:hover:not(:disabled)),
  .player-drawer :global(.actions button:hover:not(:disabled)) {
    background: rgba(255, 255, 255, 0.16);
  }

  .player-drawer :global(.input-action button:disabled),
  .player-drawer :global(.steps button:disabled),
  .player-drawer :global(.actions button:disabled) {
    opacity: 0.42;
  }

  .player-drawer :global(textarea),
  .player-drawer :global(input[type='search']) {
    appearance: none;
    min-width: 0;
    padding: 7px 10px;
    border-radius: var(--r-md);
    border: 0.5px solid rgba(255, 255, 255, 0.14);
    background: rgba(255, 255, 255, 0.05);
    color: #FFFFFF;
    font-size: 12px;
  }

  .player-drawer :global(input[type='search']) {
    flex: 1;
  }

  .player-drawer :global(textarea) {
    width: 100%;
    resize: vertical;
  }

  @keyframes drawer-arrive {
    from {
      opacity: 0;
      transform: translateX(12px);
    }
  }

  @media (max-width: 730px) {
    .player-drawer {
      bottom: 148px;
      right: 10px;
    }
  }

  @media (max-height: 480px) {
    .player-drawer {
      inset-block: 6px;
    }
  }
</style>
