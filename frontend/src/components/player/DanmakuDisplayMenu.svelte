<script lang="ts">
  import { onMount } from 'svelte';
  import InspectorControl from './InspectorControl.svelte';
  import type { Preferences } from '../../lib/api';
  import { parseDanmakuBlockRules } from '../../lib/utils/danmakuDisplay';

  type DanmakuOptions = Preferences['danmaku'];

  let {
    options,
    onChange,
  }: {
    options: DanmakuOptions;
    onChange: (patch: Partial<DanmakuOptions>, commit: boolean) => void;
  } = $props();

  let blockInput = $state<string | null>(null);
  let blockValue = $derived(blockInput ?? options.blockKeywords);
  let invalidRules = $derived(parseDanmakuBlockRules(blockValue).filter(rule => rule.error));
  let blockTimer: ReturnType<typeof setTimeout> | undefined;

  const ranges = [
    { key: 'opacity', name: '不透明度', min: 0.1, max: 1, step: 0.05, unit: '%' },
    { key: 'fontSize', name: '字号', min: 12, max: 64, step: 1, unit: ' px' },
    { key: 'speed', name: '滚动速度', min: 0.5, max: 2.5, step: 0.05, unit: '×' },
    { key: 'displayArea', name: '显示区域', min: 0.1, max: 1, step: 0.05, unit: '%' },
    { key: 'maxLines', name: '最大行数', min: 1, max: 20, step: 1, unit: ' 行' },
    { key: 'offsetSeconds', name: '时间偏移', min: -120, max: 120, step: 0.1, unit: ' s' },
  ] as const;

  function flushBlockKeywords(next: string) {
    clearTimeout(blockTimer);
    blockTimer = undefined;
    blockInput = null;
    if (next !== options.blockKeywords) onChange({ blockKeywords: next }, true);
  }

  onMount(() => {
    return () => {
      if (blockTimer !== undefined) {
        clearTimeout(blockTimer);
        if (blockInput !== null && blockInput !== options.blockKeywords) {
          onChange({ blockKeywords: blockInput }, true);
        }
      }
    };
  });
</script>

<section><h3>显示设置</h3>
  <div class="inspector-group">
    {#each ranges as field (field.key)}
      <InspectorControl kind="range" label={field.name} min={field.min} max={field.max} step={field.step}
        value={options[field.key]} display={(field.unit === '%' ? Math.round(options[field.key] * 100) : options[field.key]) + field.unit}
        onInput={value => onChange({ [field.key]: value }, false)}
        onCommit={value => onChange({ [field.key]: value }, true)} />
    {/each}
    <InspectorControl kind="switch" label="密度热力图" checked={options.showHeatmap} onToggle={showHeatmap => onChange({ showHeatmap }, true)} />
    <InspectorControl kind="switch" label="粗体" checked={options.bold} onToggle={bold => onChange({ bold }, true)} />
  </div>
</section>
<section><h3><label for="dm-blocklist">屏蔽词与正则表达式</label></h3>
  <textarea id="dm-blocklist" rows="2" placeholder={'剧透, 打卡, /^.{1,2}$/'} value={blockValue}
    oninput={e => {
      const value = e.currentTarget.value;
      blockInput = value;
      clearTimeout(blockTimer);
      blockTimer = setTimeout(() => flushBlockKeywords(value), 450);
    }}
    onchange={e => flushBlockKeywords(e.currentTarget.value)}></textarea>
  {#each invalidRules as rule (rule.raw)}<small role="alert">表达式无效 · {rule.raw}</small>{/each}
</section>
