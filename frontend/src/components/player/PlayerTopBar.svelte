<script lang="ts">
  import Icon from '../ui/Icon.svelte';
  import WindowControls from '../shell/WindowControls.svelte';

  let {
    visible,
    title,
    wireSpeedText = '',
    statsOpen = false,
    pinned = false,
    fullscreen = false,
    episodeBusy = false,
    onBack,
    onToggleTelemetry,
    onTogglePin,
    onHoverChrome,
  }: {
    visible: boolean;
    title: string;
    wireSpeedText?: string;
    statsOpen?: boolean;
    pinned?: boolean;
    fullscreen?: boolean;
    episodeBusy?: boolean;
    onBack: () => void;
    onToggleTelemetry: () => void;
    onTogglePin: () => void;
    onHoverChrome?: (hovering: boolean) => void;
  } = $props();

  function trackHover(node: HTMLElement) {
    const enter = () => onHoverChrome?.(true);
    const leave = () => onHoverChrome?.(false);
    node.addEventListener('pointerenter', enter);
    node.addEventListener('pointerleave', leave);
    return {
      destroy() {
        node.removeEventListener('pointerenter', enter);
        node.removeEventListener('pointerleave', leave);
      },
    };
  }
</script>

<header class="hud-top window-drag tnum" class:visible use:trackHover inert={!visible}>
  <div class="top-left">
    <button
      type="button"
      class="top-circle-btn"
      disabled={episodeBusy}
      aria-label="退出播放"
      title="退出播放 (Esc)"
      onclick={onBack}
    >
      <Icon name="arrow-left" size={16} strokeWidth={2.2} />
    </button>
  </div>

  <div class="top-title" {title}>{title}</div>

  <div class="top-right no-drag">
    {#if wireSpeedText}
      <span class="top-speed tnum">{wireSpeedText}</span>
    {/if}

    <button
      type="button"
      class="top-icon-btn"
      class:active={statsOpen}
      aria-label="媒体遥测信息"
      title="媒体遥测 HUD (I)"
      onclick={onToggleTelemetry}
    >
      <Icon name="info" size={15} />
    </button>

    <button
      type="button"
      class="top-icon-btn"
      class:active={pinned}
      aria-label={pinned ? '取消置顶' : '窗口置顶'}
      title={pinned ? '取消窗口置顶' : '窗口置顶'}
      onclick={onTogglePin}
    >
      <Icon name="pin" size={14} filled={pinned} />
    </button>

    {#if !fullscreen}
      <div class="win-controls-wrap">
        <WindowControls variant="overlay" />
      </div>
    {/if}
  </div>
</header>

<style>
  .hud-top {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    z-index: 24;
    display: grid;
    grid-template-columns: minmax(90px, 1fr) minmax(0, 2fr) minmax(90px, 1fr);
    align-items: center;
    gap: 12px;
    padding: 10px 16px 26px;
    background: linear-gradient(180deg, rgba(0, 0, 0, 0.72) 0%, rgba(0, 0, 0, 0.24) 58%, transparent 100%);
    color: #FFFFFF;
    opacity: 0;
    pointer-events: none;
    transform: translateY(-6px);
    transition:
      opacity 220ms var(--ease-spring),
      transform 220ms var(--ease-spring);
  }

  .hud-top.visible {
    opacity: 1;
    pointer-events: auto;
    transform: translateY(0);
  }

  .top-left,
  .top-right {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .top-right {
    justify-content: flex-end;
  }

  .top-circle-btn {
    width: 32px;
    height: 32px;
    border-radius: var(--r-pill);
    display: inline-grid;
    place-items: center;
    background: rgba(14, 16, 22, 0.58);
    backdrop-filter: blur(16px);
    border: 1px solid rgba(255, 255, 255, 0.18);
    color: #FFFFFF;
    transition: background-color 140ms ease, transform 140ms var(--ease-spring);
  }

  .top-circle-btn:hover:not(:disabled) {
    background: rgba(255, 255, 255, 0.22);
  }

  .top-circle-btn:active:not(:disabled) {
    transform: scale(0.94);
  }

  .top-title {
    text-align: center;
    font-size: 14px;
    font-weight: 650;
    color: rgba(255, 255, 255, 0.96);
    text-shadow: 0 1px 4px rgba(0, 0, 0, 0.72);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .top-speed {
    font-family: var(--font-mono);
    font-size: 11.5px;
    font-weight: 600;
    color: rgba(255, 255, 255, 0.86);
    text-shadow: 0 1px 3px rgba(0, 0, 0, 0.68);
    white-space: nowrap;
  }

  .top-icon-btn {
    width: 28px;
    height: 28px;
    border-radius: var(--r-pill);
    display: inline-grid;
    place-items: center;
    color: rgba(255, 255, 255, 0.88);
    transition: background-color 140ms ease, color 140ms ease;
  }

  .top-icon-btn:hover,
  .top-icon-btn.active {
    background: rgba(255, 255, 255, 0.2);
    color: #FFFFFF;
  }

  .win-controls-wrap {
    margin-left: 2px;
    padding-left: 6px;
    border-left: 1px solid rgba(255, 255, 255, 0.16);
  }

  @media (max-width: 639px) {
    .top-speed,
    .win-controls-wrap {
      display: none;
    }
  }
</style>
