<script lang="ts">
  import { errorMessage, type SubtitleStyleConfig } from '../../lib/api';
  import { preferencesStore } from '../../lib/stores/preferences.svelte';
  import { uiStore } from '../../lib/stores/ui.svelte';
  import Button from '../../components/ui/Button.svelte';
  import ChoiceRow from './ChoiceRow.svelte';
  import RangeRow from './RangeRow.svelte';
  import SettingsRow from './SettingsRow.svelte';
  import SettingsSection from './SettingsSection.svelte';
  import ToggleRow from './ToggleRow.svelte';

  let style = $derived(preferencesStore.prefs.subtitle);
  let showHud = $state(true);
  let sampleDual = $state(true);
  let dual = $derived(style.dualEnabled || sampleDual);

  const conversions = [
    ['off', '保留原文'],
    ['s2t', '简体转繁体'],
    ['t2s', '繁体转简体'],
  ] as const;

  const languages = [
    ['', '自动'],
    ['zh-Hans', '简体中文'],
    ['zh-Hant', '繁體中文'],
    ['en', '英语'],
    ['ja', '日语'],
    ['ko', '韩语'],
    ['fr', '法语'],
  ] as const;

  const fonts = [
    ['Segoe UI Variable Display', '系统默认'],
    ['Microsoft YaHei UI', '微软雅黑'],
    ['Noto Sans CJK SC', '思源黑体'],
    ['SimSun', '宋体'],
    ['Arial', 'Arial'],
  ] as const;

  function setStyle<K extends keyof SubtitleStyleConfig>(key: K, value: SubtitleStyleConfig[K]) {
    void preferencesStore
      .set('subtitle', { ...preferencesStore.prefs.subtitle, [key]: value })
      .catch((err) => uiStore.showToast(errorMessage(err), 'error'));
  }
</script>

<section class="preview-block">
  <div class="preview-head">
    <h3>字幕预览</h3>
    <div class="preview-toggles">
      {#if !style.dualEnabled}
        <Button
          variant={sampleDual ? 'primary' : 'subtle'}
          size="sm"
          pill
          onclick={() => (sampleDual = !sampleDual)}
        >
          双语示例
        </Button>
      {/if}
      <Button
        variant={showHud ? 'primary' : 'subtle'}
        size="sm"
        pill
        onclick={() => (showHud = !showHud)}
      >
        预览控制栏避让
      </Button>
    </div>
  </div>

  <div class="preview" aria-label="字幕画面预览">
    <div class="still" aria-hidden="true"></div>
    <div
      class="captions"
      style:bottom={Math.min(72, style.bottomMarginPct + (showHud ? style.hudLiftPct : 0)) + '%'}
      style:font-family={style.fontFamily + ', sans-serif'}
      style:gap={style.lineGapPx * 0.45 + 'px'}
      style:--outline={style.outlineWidth * 0.42 + 'px'}
      style:--shadow={style.shadowDepth * 0.55 + 'px'}
      style:--size={(style.fontSize * style.scale) / 11 + 'cqw'}
      style:--bg={style.bgOpacity}
    >
      <strong style:color={style.primaryColor}>
        – {style.zhConvert === 's2t' ? '別太興奮，魯濱遜太太。' : '别太兴奋，鲁滨逊太太。'}
      </strong>
      {#if dual}
        <span style:font-size={style.secondaryScale + 'em'} style:color={style.secondaryColor}>
          – Yeah. Easy there, Mrs. Robinson.
        </span>
      {/if}
    </div>
    {#if showHud}
      <div class="hud" aria-hidden="true">
        <span>▶</span>
        <i></i>
        <small>避让 {style.hudLiftPct}%</small>
      </div>
    {/if}
  </div>
</section>

<SettingsSection title="字幕轨道">
  <ChoiceRow
    label="首选主字幕语言"
    value={style.primaryLang}
    choices={languages}
    onchange={(v) => setStyle('primaryLang', v)}
  />
  <ChoiceRow
    label="首选副字幕语言"
    value={style.secondaryLang}
    choices={languages}
    onchange={(v) => setStyle('secondaryLang', v)}
  />
  <ToggleRow
    label="双语字幕"
    checked={style.dualEnabled}
    onchange={(v) => {
      sampleDual = false;
      setStyle('dualEnabled', v);
    }}
  />
  <ToggleRow
    label="按剧集记忆轨道"
    checked={style.rememberPerSeries}
    onchange={(v) => setStyle('rememberPerSeries', v)}
  />
</SettingsSection>

<SettingsSection title="字幕样式">
  <ChoiceRow
    label="字体"
    value={style.fontFamily}
    choices={fonts}
    onchange={(v) => setStyle('fontFamily', v)}
  />
  <RangeRow
    label="字号"
    value={style.fontSize}
    min={16}
    max={72}
    unit=" px"
    onchange={(v) => setStyle('fontSize', v)}
  />
  <RangeRow
    label="主字幕缩放"
    value={style.scale}
    min={0.5}
    max={2}
    step={0.05}
    percent
    onchange={(v) => setStyle('scale', v)}
  />
  <RangeRow
    label="副字幕比例"
    value={style.secondaryScale}
    min={0.4}
    max={1.5}
    step={0.01}
    percent
    onchange={(v) => setStyle('secondaryScale', v)}
  />
  <SettingsRow label="主字幕颜色">
    <input
      class="swatch"
      type="color"
      aria-label="主字幕颜色"
      value={style.primaryColor}
      oninput={(e) => setStyle('primaryColor', e.currentTarget.value)}
    />
  </SettingsRow>
  <SettingsRow label="副字幕颜色">
    <input
      class="swatch"
      type="color"
      aria-label="副字幕颜色"
      value={style.secondaryColor}
      oninput={(e) => setStyle('secondaryColor', e.currentTarget.value)}
    />
  </SettingsRow>
  <RangeRow
    label="字幕背景不透明度"
    value={style.bgOpacity}
    min={0}
    max={1}
    step={0.05}
    percent
    onchange={(v) => setStyle('bgOpacity', v)}
  />
  <RangeRow
    label="描边"
    value={style.outlineWidth}
    min={0}
    max={8}
    step={0.5}
    unit=" px"
    onchange={(v) => setStyle('outlineWidth', v)}
  />
  <RangeRow
    label="阴影"
    value={style.shadowDepth}
    min={0}
    max={8}
    step={0.5}
    unit=" px"
    onchange={(v) => setStyle('shadowDepth', v)}
  />
  <RangeRow
    label="底部距离"
    value={style.bottomMarginPct}
    min={0}
    max={40}
    unit="%"
    onchange={(v) => setStyle('bottomMarginPct', v)}
  />
  <RangeRow
    label="双语行距"
    value={style.lineGapPx}
    min={0}
    max={36}
    unit=" px"
    onchange={(v) => setStyle('lineGapPx', v)}
  />
  <RangeRow
    label="控制栏避让高度"
    value={style.hudLiftPct}
    min={0}
    max={32}
    unit="%"
    onchange={(v) => {
      showHud = true;
      setStyle('hudLiftPct', v);
    }}
  />
</SettingsSection>

<SettingsSection title="ASS 与自动对齐">
  <ToggleRow
    label="保留 ASS 原样式"
    checked={style.overrideAss === 'no'}
    onchange={(v) => setStyle('overrideAss', v ? 'no' : 'force')}
  />
  <ChoiceRow
    label="ASS 安全简繁转换"
    value={style.zhConvert}
    choices={conversions}
    onchange={(v) => setStyle('zhConvert', v)}
  />
  <ToggleRow
    label="默认自动对齐字幕"
    checked={style.autoAlignEnabled}
    onchange={(v) => setStyle('autoAlignEnabled', v)}
  />
</SettingsSection>

<style>
  .preview-block {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .preview-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 8px;
    padding: 0 4px;
  }

  .preview-head h3 {
    font-size: 12px;
    font-weight: 650;
    color: var(--ink-2);
  }

  .preview-toggles {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
  }

  .preview {
    position: relative;
    container-type: inline-size;
    overflow: hidden;
    border-radius: var(--r-lg);
    background: #08090B;
    aspect-ratio: 2.39 / 1;
    border: 1px solid var(--border-subtle);
    box-shadow: var(--shadow-sm);
  }

  .still {
    position: absolute;
    inset: 6% 0;
    background:
      radial-gradient(ellipse at 50% 45%, transparent 30%, #030811c9 100%),
      radial-gradient(ellipse 32% 2% at 73% 40%, #c4e6f566, transparent 85%),
      radial-gradient(ellipse 7% 6% at 75% 40%, #c6eef98a, transparent),
      radial-gradient(ellipse 40% 70% at 78% 37%, #375366, transparent),
      radial-gradient(ellipse 30% 48% at 20% 65%, #5d4541, transparent),
      linear-gradient(155deg, #121d2a, #192a37 50%, #080d16);
  }

  .swatch {
    width: 38px;
    height: 25px;
    border: 1px solid var(--border-strong);
    padding: 2px;
    background: var(--field-bg);
    border-radius: var(--r-sm);
    cursor: pointer;
  }

  .swatch::-webkit-color-swatch-wrapper {
    padding: 0;
  }

  .swatch::-webkit-color-swatch {
    border: 0;
    border-radius: 4px;
  }

  .captions {
    position: absolute;
    display: flex;
    align-items: center;
    flex-direction: column;
    text-align: center;
    width: 100%;
    padding: 0 3%;
    font-size: var(--size);
    font-weight: 650;
    line-height: 1.24;
    transition: bottom 0.22s ease-out;
    pointer-events: none;
  }

  .captions strong,
  .captions span {
    paint-order: stroke fill;
    -webkit-text-stroke: var(--outline) #141414;
    text-shadow: 0 var(--shadow) var(--shadow) #000;
    background: rgba(0, 0, 0, var(--bg));
    border-radius: 2px;
  }

  .hud {
    position: absolute;
    bottom: 2.5%;
    left: 12%;
    right: 12%;
    height: 18px;
    padding: 0 10px;
    display: flex;
    align-items: center;
    gap: 8px;
    background: rgba(20, 22, 28, 0.82);
    backdrop-filter: blur(8px);
    border: 1px solid rgba(255, 255, 255, 0.16);
    color: #FFFFFF;
    border-radius: var(--r-pill);
    font-size: 9px;
  }

  .hud small {
    font: inherit;
    font-variant-numeric: tabular-nums;
  }

  .hud i {
    height: 2px;
    flex: 1;
    background: linear-gradient(90deg, #fff 0 34%, rgba(255, 255, 255, 0.35) 34% 100%);
  }
</style>
