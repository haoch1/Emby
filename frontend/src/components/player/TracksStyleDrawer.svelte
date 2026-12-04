<script lang="ts">
  import InspectorControl from './InspectorControl.svelte';
  import Icon from '../ui/Icon.svelte';
  import { type PlaybackSession, type PlaybackSnapshot, type SubtitleStyleConfig } from '../../lib/api';
  import type { PreviewCue } from '../../lib/utils/captionDisplay';
  import RemoteSubtitleSearch from './RemoteSubtitleSearch.svelte';

  let { session, snap, tab, onTab, style, onStyle, onPreview, onCommand, alignment, onAlign, onImported }: {
    session: PlaybackSession; snap: PlaybackSnapshot; tab: 'tracks' | 'style' | 'online';
    onTab: (tab: 'tracks' | 'style' | 'online') => void; style: SubtitleStyleConfig;
    onStyle: (next: SubtitleStyleConfig, commit: boolean) => void; onPreview: (v: boolean) => void;
    onCommand: (cmd: string, value?: unknown) => void;
    alignment: { busy: boolean; summary: string; undo: boolean };
    onImported: (id: number, cues: PreviewCue[]) => void;
    onAlign: (mode: 'dual' | 'audio' | 'undo') => void;
  } = $props();
  const tabs = [{ id: 'tracks', label: '轨道' }, { id: 'style', label: '样式与对齐' }, { id: 'online', label: '在线·本地' }] as const;
  const fields = [
    { key: 'scale', label: '主字幕缩放', min: 0.5, max: 2.5, step: 0.05, unit: '×' },
    { key: 'secondaryScale', label: '副字幕缩放', min: 0.4, max: 1.8, step: 0.02, unit: '×' },
    { key: 'bottomMarginPct', label: '底部边距', min: 0, max: 40, step: 1, unit: '%' },
    { key: 'hudLiftPct', label: '控制栏避让', min: 0, max: 35, step: 1, unit: '%' },
    { key: 'lineGapPx', label: '双语行间距', min: 0, max: 30, step: 1, unit: ' px' },
    { key: 'outlineWidth', label: '描边', min: 0, max: 6, step: 0.25, unit: ' px' },
    { key: 'shadowDepth', label: '阴影', min: 0, max: 6, step: 0.25, unit: ' px' },
    { key: 'bgOpacity', label: '背景不透明度', min: 0, max: 1, step: 0.05, unit: 'pct' },
  ] as const;
  let tracks = $derived([
    { title: '音轨', cmd: 'set-audio', value: snap.activeAudioId, rows: snap.audioTracks ?? session.audioTracks },
    { title: '主字幕', cmd: 'set-sub-primary', value: snap.primarySubId, rows: snap.subtitleTracks ?? session.subtitleTracks },
    { title: '副字幕', cmd: 'set-sub-secondary', value: snap.secondarySubId, rows: snap.subtitleTracks ?? session.subtitleTracks },
  ]);
  let delays = $derived([
    { title: '主字幕', cmd: 'set-sub-delay', value: snap.primarySubDelay ?? 0 },
    { title: '副字幕', cmd: 'set-sub-secondary-delay', value: snap.secondarySubDelay ?? 0 },
  ]);
  function patch<K extends keyof SubtitleStyleConfig>(key: K, value: SubtitleStyleConfig[K], commit = true) {
    onStyle({ ...style, [key]: value }, commit);
  }
</script>

<div class="segments" role="group" aria-label="字幕设置">
  {#each tabs as section (section.id)}<button type="button" class:chosen={tab === section.id} aria-pressed={tab === section.id}
    onclick={() => onTab(section.id)}>{section.label}</button>{/each}
</div>
{#if tab === 'tracks'}
  {#each tracks as group (group.cmd)}
    <section><h3>{group.title}</h3>
      <div class="inspector-group">
        {#if group.cmd !== 'set-audio'}
          <button type="button" class="choice" aria-pressed={group.value <= 0} onclick={() => onCommand(group.cmd, 0)}>
            <span>关闭</span>{#if group.value <= 0}<Icon name="check" size={14} strokeWidth={2.2} />{/if}
          </button>
        {/if}
        {#each group.rows ?? [] as track (track.id)}
          {@const selected = group.value === track.id}
          <button type="button" class="choice" aria-pressed={selected} onclick={() => onCommand(group.cmd, track.id)}>
            <span class="track-label"><strong>{track.title || track.language || group.title + ' ' + track.id}</strong>
              {#if track.codec}<small class="codec">{track.codec.toUpperCase()}</small>{/if}
              {#if track.title && track.language}<small>{track.language}</small>{/if}
            </span>
            {#if selected}<Icon name="check" size={14} strokeWidth={2.2} />{/if}
          </button>
        {:else}<small class="detail">没有可用轨道</small>{/each}
      </div>
    </section>
  {/each}
{:else if tab === 'online'}
  <RemoteSubtitleSearch sessionId={session.sessionId} {onImported} />
{:else}
  <section><h3>自动对齐</h3>
    <div class="actions"><button type="button" disabled={alignment.busy || snap.primarySubId <= 0 || snap.secondarySubId <= 0}
      onclick={() => onAlign('dual')}>双字幕对齐</button>
      <button type="button" disabled={alignment.busy || snap.primarySubId <= 0}
        onclick={() => onAlign('audio')}>人声 VAD 对齐</button>
      {#if alignment.undo}<button type="button" disabled={alignment.busy} onclick={() => onAlign('undo')}>撤销</button>{/if}
    </div>
    <small class="detail">人声对齐会通过 FFmpeg 额外读取当前片源中最多两分钟的音频</small>
    {#if alignment.busy || alignment.summary}<output class="detail">{alignment.busy ? '正在分析时间轴…' : alignment.summary}</output>{/if}
  </section>
  <section><h3>字幕延迟</h3>
    <div class="inspector-group">
      {#each delays as delay (delay.cmd)}
        <div class="detail">
          <div class="setting"><span>{delay.title}</span><output>{delay.value > 0 ? '+' : ''}{delay.value.toFixed(2)} s</output></div>
          <div class="steps">{#each [-0.5, 0, 0.5] as step (step)}
            <button type="button" aria-label={delay.title + (step ? '延迟 ' + step + ' 秒' : '重置延迟')}
              onclick={() => onCommand(delay.cmd, step ? Math.round(Math.max(-120, Math.min(120, delay.value + step)) * 100) / 100 : 0)}>{step > 0 ? '+' : ''}{step || '重置'}{step ? ' s' : ''}</button>
          {/each}</div>
        </div>
      {/each}
    </div>
  </section>
  <section><h3>字幕样式</h3>
    <div class="inspector-group">
      {#each fields as field (field.key)}
        <InspectorControl kind="range" label={field.label} min={field.min} max={field.max} step={field.step}
          value={style[field.key]} display={field.unit === 'pct' ? Math.round(style[field.key] * 100) + '%' : style[field.key] + field.unit} {onPreview}
          onInput={value => patch(field.key, value, false)} onCommit={value => patch(field.key, value)} />
      {/each}
      <InspectorControl kind="select" label="简繁转换" value={style.zhConvert} options={[['off','关闭'],['s2t','简体 → 繁體'],['t2s','繁體 → 简体']]}
        onSelect={value => patch('zhConvert', value as SubtitleStyleConfig['zhConvert'])} />
      <InspectorControl kind="select" label="ASS 样式" value={style.overrideAss}
        options={[['no','保留原样'],['scale','仅缩放'],['force','覆盖样式'],['strip','移除样式']]} onSelect={value => patch('overrideAss', value)} />
      <label class="color-row">主字幕颜色<input type="color" value={style.primaryColor} onchange={e => patch('primaryColor', e.currentTarget.value)} /></label>
      <label class="color-row">副字幕颜色<input type="color" value={style.secondaryColor} onchange={e => patch('secondaryColor', e.currentTarget.value)} /></label>
    </div>
  </section>
{/if}

<style>
  .track-label { display: flex; align-items: baseline; flex-wrap: wrap; min-width: 0; gap: 2px 6px; }
  .track-label strong { overflow-wrap: anywhere; }
  .track-label .codec { font-size: 9px; letter-spacing: .04em; padding: 0 4px; border-radius: 4px; background: #ffffff0c; }
  .color-row { display: flex; align-items: center; justify-content: space-between; padding: 8px 12px; font-size: 12px; }
  input[type=color] { appearance: none; width: 30px; height: 20px; border-radius: 99px; background: transparent; border: 0; padding: 0; cursor: pointer; }
  input::-webkit-color-swatch-wrapper { padding: 2px; }
  input::-webkit-color-swatch { border-radius: 99px; border: .5px solid #ffffff48; }
</style>
