<script lang="ts">
  import InspectorControl from './InspectorControl.svelte';
  import { errorMessage } from '../../lib/api';
  import { uiStore } from '../../lib/stores/ui.svelte';
  import { preferencesStore } from '../../lib/stores/preferences.svelte';
  import { parseDanmakuBlockRules } from '../../lib/utils/danmakuDisplay';

  let prefs = $derived(preferencesStore.prefs.danmaku);
  let rules = $derived(parseDanmakuBlockRules(prefs.blockKeywords));
  let ranges = [
    { key: 'opacity', name: '不透明度', min: 0.1, max: 1, step: 0.05, unit: '%' },
    { key: 'fontSize', name: '字号', min: 12, max: 64, step: 1, unit: ' px' },
    { key: 'speed', name: '滚动速度', min: 0.5, max: 2.5, step: 0.05, unit: '×' },
    { key: 'displayArea', name: '显示区域', min: 0.1, max: 1, step: 0.05, unit: '%' },
    { key: 'maxLines', name: '最大行数', min: 1, max: 20, step: 1, unit: ' 行' },
    { key: 'offsetSeconds', name: '时间偏移', min: -120, max: 120, step: 0.1, unit: ' s' },
  ] as const;
  function change(patch: Partial<typeof prefs>) {
    void preferencesStore.set('danmaku', { ...prefs, ...patch }).catch(err => uiStore.showToast(errorMessage(err), 'error'));
  }
</script>

<section><h3>显示设置</h3>
  <div class="inspector-group">
    {#each ranges as field}
      <InspectorControl kind="range" label={field.name} min={field.min} max={field.max} step={field.step}
        value={prefs[field.key]} display={(field.unit === '%' ? Math.round(prefs[field.key] * 100) : prefs[field.key]) + field.unit}
        onInput={value => change({ [field.key]: value })} />
    {/each}
    <InspectorControl kind="switch" label="密度热力图" checked={prefs.showHeatmap} onToggle={showHeatmap => change({ showHeatmap })} />
    <InspectorControl kind="switch" label="粗体" checked={prefs.bold} onToggle={bold => change({ bold })} />
  </div>
</section>
<section><h3><label for="dm-blocklist">屏蔽词与正则表达式</label></h3>
  <textarea id="dm-blocklist" rows="2" placeholder={'剧透, 打卡, /^.{1,2}$/'} value={prefs.blockKeywords}
    oninput={e => change({ blockKeywords: e.currentTarget.value })}></textarea>
  {#each rules.filter(rule => rule.error) as rule}<small role="alert">表达式无效 · {rule.raw}</small>{/each}
</section>
