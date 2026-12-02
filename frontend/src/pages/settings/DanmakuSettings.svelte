<script lang="ts">
  import { onMount } from 'svelte';
  import Icon from '../../components/ui/Icon.svelte';
  import { emby, errorMessage, type DanmakuSource, type DanmakuPreferences } from '../../lib/api';
  import { themeStore } from '../../lib/stores/theme.svelte';
  import ToggleRow from './ToggleRow.svelte';
  import RangeRow from './RangeRow.svelte';
  import ChoiceRow from './ChoiceRow.svelte';
  import PreferenceRow from './PreferenceRow.svelte';
  import { conversions, save } from './preferences';

  let p = $derived(themeStore.prefs.danmaku);
  let sources = $state<DanmakuSource[]>([]);
  let busy = $state(false);
  let loaded = $state(false);
  let error = $state('');
  let editing = $state<string | null>(null);
  let name = $state('');
  let address = $state('');
  let pendingDelete = $state('');
  function set<K extends keyof DanmakuPreferences>(key: K, value: DanmakuPreferences[K]) {
    return save('danmaku', { ...themeStore.prefs.danmaku, [key]: value });
  }
  async function load() {
    busy = true;
    error = '';
    try {
      sources = (await emby.listDanmakuSources()) ?? [];
      loaded = true;
    } catch (err) {
      error = errorMessage(err);
    } finally {
      busy = false;
    }
  }
  onMount(() => {
    void load();
  });
  function edit(source?: DanmakuSource) {
    editing = source?.id ?? '';
    name = source?.name ?? '';
    address = source?.address ?? '';
    error = '';
    pendingDelete = '';
  }
  async function persist(next: DanmakuSource[]) {
    if (busy) return;
    busy = true;
    error = '';
    try {
      sources = (await emby.saveDanmakuSources(next)) ?? [];
      await set('sources', sources);
      editing = null;
      pendingDelete = '';
    } catch (err) {
      error = errorMessage(err);
    } finally {
      busy = false;
    }
  }
  function submit(e: SubmitEvent) {
    e.preventDefault();
    if (!name.trim() || !address.trim()) return;
    try {
      if (!['http:', 'https:'].includes(new URL(address).protocol)) throw new Error();
    } catch {
      error = '请输入有效的 HTTP 或 HTTPS 地址。';
      return;
    }
    const source = { id: editing || crypto.randomUUID(), name: name.trim(), address: address.trim() };
    void persist(editing ? sources.map((s) => (s.id === editing ? source : s)) : [...sources, source]);
  }
</script>
<section class="pref-group"><h3>弹幕播放</h3><div class="pref-card">
  <ToggleRow label="启用弹幕" checked={p.enabled} onchange={v => set('enabled',v)}/>
  <ToggleRow label="自动匹配剧集" checked={p.autoMatch} onchange={v => set('autoMatch',v)}/>
  <ChoiceRow label="简繁转换" value={p.zhConvert} choices={conversions} onchange={v => set('zhConvert',v)}/>
</div></section>
<section class="pref-group"><h3>外观与时间</h3><div class="pref-card">
  <RangeRow label="不透明度" value={p.opacity} min={0.1} max={1} step={0.05} percent onchange={v => set('opacity',v)}/>
  <RangeRow label="字号" value={p.fontSize} min={12} max={64} unit=" px" onchange={v => set('fontSize',v)}/>
  <RangeRow label="滚动速度" value={p.speed} min={0.5} max={3} step={0.1} unit="×" onchange={v => set('speed',v)}/>
  <RangeRow label="显示区域" value={p.displayArea} min={0.1} max={1} step={0.05} percent onchange={v => set('displayArea',v)}/>
  <RangeRow label="最大行数" value={p.maxLines} min={1} max={30} unit=" 行" onchange={v => set('maxLines',v)}/>
  <ToggleRow label="粗体" checked={p.bold} onchange={v => set('bold',v)}/>
  <ToggleRow label="进度条热力图" checked={p.showHeatmap} onchange={v => set('showHeatmap',v)}/>
  <RangeRow label="时间偏移" value={p.offsetSeconds} min={-30} max={30} step={0.5} unit=" 秒" onchange={v => set('offsetSeconds',v)}/>
</div></section>
<section class="pref-group"><h3>屏蔽规则</h3><div class="pref-card rules">
  <label for="block-rules">关键词或 /正则表达式/，用逗号分隔</label>
  <textarea class="pref-input" id="block-rules" rows="2" value={p.blockKeywords} placeholder={'剧透, 打卡, /^.{1,2}$/'} onchange={e => set('blockKeywords',e.currentTarget.value)}></textarea>
</div></section>
<section class="pref-group"><h3>弹弹play v2 弹幕源</h3><div class="pref-card">
  {#each sources as source (source.id)}
    <PreferenceRow label={source.name} detail={source.address}>
      {#if pendingDelete === source.id}<button class="pref-button" disabled={busy} onclick={() => pendingDelete = ''}>取消</button><button class="pref-button" disabled={busy} onclick={() => persist(sources.filter(s => s.id !== source.id))}>确认移除</button>
      {:else}<button class="pref-button" disabled={busy} aria-label={'编辑 ' + source.name} onclick={() => edit(source)}><Icon name="edit" size={13}/></button>
        <button class="pref-button" disabled={busy} aria-label={'移除 ' + source.name} onclick={() => { pendingDelete = source.id; editing = null; }}><Icon name="trash" size={13}/></button>{/if}
    </PreferenceRow>
  {/each}
  {#if editing !== null}
    <form onsubmit={submit}><input class="pref-input" aria-label="源名称" placeholder="源名称" required bind:value={name}/>
      <input class="pref-input" type="url" aria-label="API 地址" placeholder="https://…/api/v2" required bind:value={address}/>
      <button class="pref-button" type="button" disabled={busy} onclick={() => editing = null}>取消</button><button class="pref-button primary" disabled={busy}>保存</button></form>
  {:else}<div class="source-footer"><button class="pref-button" disabled={busy || !loaded} onclick={() => edit()}><Icon name="plus" size={12} strokeWidth={2.2}/>添加弹幕源</button></div>{/if}
  {#if error}<p class="pref-note" role="alert">{error} {#if !loaded}<button class="pref-button" onclick={load}>重试</button>{/if}</p>{/if}
</div></section>
<style>
  .rules {
    display: grid;
    gap: 8px;
    padding: 12px 16px;
  }
  .rules label {
    color: var(--ink-2);
    font-size: 12px;
  }
  textarea {
    resize: vertical;
    width: 100%;
    line-height: 1.55;
  }
  form,
  .source-footer {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 7px;
    padding: 12px 16px;
  }
  form input {
    flex: 1 1 128px;
    min-width: 0;
  }
</style>
