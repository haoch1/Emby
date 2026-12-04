<script lang="ts">
  import Icon from '../ui/Icon.svelte';
  import { isDemoMode, type PlaybackTelemetry } from '../../lib/api';
  import { formatChannelsLabel, formatWireSpeedMBs, formatBitrateBadge } from '../../lib/utils/format';
  let { stats, badges, line, onClose }: {
    stats: Partial<PlaybackTelemetry>; badges: string[]; line: string; onClose: () => void;
  } = $props();
  let specSummary = $derived.by(() => {
    const start = badges[0] === 'HW' || badges[0] === 'SW' ? 1 : 0;
    return badges.slice(start, start + 4).join(' · ');
  });
  let rows = $derived([
    ['渲染', isDemoMode ? '影院演示' : 'libmpv · DirectComposition'],
    ['解码方式', stats.hwdecCurrent],
    ['视频规格', specSummary],
    ['输出尺寸', stats.width && stats.height ? stats.width + ' × ' + stats.height : ''],
    ['视频码率', formatBitrateBadge(stats.videoBitrateKbps, true)],
    ['色调映射', stats.toneMapping],
    ['音频', [stats.audioCodec?.toUpperCase(), formatChannelsLabel(stats.audioChannels)].filter(Boolean).join(' · ')],
    ['丢帧', stats.droppedFrames?.toLocaleString()],
    ['网络速度', formatWireSpeedMBs(stats.cacheSpeedBps)],
    ['已缓冲', stats.bufferedSeconds == null ? '' : stats.bufferedSeconds.toFixed(1) + ' s'],
    ['播放线路', line],
  ]);
</script>
<aside class="telemetry-hud tnum" aria-label="媒体流遥测信息">
  <header class="telemetry-head"><div class="telemetry-title"><strong>媒体遥测</strong><span class="hotkey-chip">I</span></div>
    <button type="button" class="tele-close" aria-label="关闭遥测" onclick={onClose}><Icon name="x" size={13} /></button></header>
  <div class="telemetry-grid">{#each rows as row (row[0])}
    <div class="tele-row"><span>{row[0]}</span><strong>{row[1] || '—'}</strong></div>
  {/each}</div>
</aside>
<style>
  .telemetry-hud {
    position: absolute;
    top: 62px;
    left: 18px;
    z-index: 26;
    width: 318px;
    max-width: calc(100vw - 36px);
    padding: 12px 14px;
    border-radius: 20px;
    max-height: calc(100% - 130px);
    overflow-y: auto;
    background: var(--hud-surface-elevated);
    backdrop-filter: blur(36px) saturate(165%);
    -webkit-backdrop-filter: blur(36px) saturate(165%);
    border: 0.5px solid var(--hud-border);
    box-shadow: 0 24px 64px rgba(0, 0, 0, 0.54), inset 0 0.5px 0 rgba(255, 255, 255, 0.14);
    color: #ffffff;
    font-size: 11.5px;
    pointer-events: auto;
  }

  .telemetry-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding-bottom: 8px;
    margin-bottom: 8px;
    border-bottom: 1px solid rgba(255, 255, 255, 0.1);
  }

  .telemetry-title {
    display: flex;
    align-items: center;
    gap: 7px;
    font-size: 12px;
  }

  .hotkey-chip {
    padding: 1px 5px;
    border-radius: 4px;
    background: rgba(255, 255, 255, 0.12);
    font-family: var(--font-mono);
    font-size: 10px;
    color: rgba(255, 255, 255, 0.78);
  }

  .tele-close {
    width: 22px;
    height: 22px;
    display: inline-grid;
    place-items: center;
    border-radius: 999px;
    background: rgba(255, 255, 255, 0.08);
    color: rgba(255, 255, 255, 0.8);
    cursor: pointer;
    transition: background-color 140ms ease;
  }

  .tele-close:hover {
    background: rgba(255, 255, 255, 0.18);
    color: #ffffff;
  }

  .telemetry-grid {
    display: grid;
    gap: 0;
  }

  .tele-row {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 12px;
    padding: 5px 0;
    line-height: 1.35;
  }

  .tele-row + .tele-row { border-top: .5px solid #ffffff0c; }

  .tele-row > span {
    color: rgba(255, 255, 255, 0.58);
    flex-shrink: 0;
  }

  .tele-row > strong {
    font-family: var(--font-mono);
    font-size: 11px;
    font-weight: 600;
    color: rgba(255, 255, 255, 0.94);
    text-align: right;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
</style>
