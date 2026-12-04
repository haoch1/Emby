<script lang="ts">
  import InspectorControl from './InspectorControl.svelte';
  import { errorMessage, type Preferences } from '../../lib/api';
  import { playerStore } from '../../lib/stores/player.svelte';
  import DanmakuSearch from './DanmakuSearch.svelte';
  import DanmakuDisplayMenu from './DanmakuDisplayMenu.svelte';

  type DanmakuOptions = Preferences['danmaku'];

  let {
    title,
    enabled,
    onToggle,
    preview,
    count,
    options,
    onOptions,
  }: {
    title: string;
    preview: boolean;
    count: number;
    enabled: boolean;
    onToggle: () => void;
    options: DanmakuOptions;
    onOptions: (patch: Partial<DanmakuOptions>, commit: boolean) => void;
  } = $props();

  let picker = $state<HTMLInputElement>();
  let searching = $state(false);
  let matching = $state(false);
  let error = $state('');

  async function importXML(file?: File) {
    if (!file) return;
    const session = playerStore.active?.session.sessionId;
    error = '';
    try {
      if (file.size > 32 * 1024 * 1024) throw new Error('弹幕 XML 文件超过 32 MiB');
      const xml = await file.text();
      if (session && playerStore.active?.session.sessionId === session) await playerStore.importDanmakuXML(xml);
    } catch (err) {
      if (session && playerStore.active?.session.sessionId === session) error = errorMessage(err);
    } finally {
      if (picker) picker.value = '';
    }
  }

  async function rematch() {
    if (matching) return;
    const session = playerStore.active?.session.sessionId;
    matching = true;
    error = '';
    try {
      await playerStore.syncDanmaku(true);
    } catch (err) {
      if (session && playerStore.active?.session.sessionId === session) error = errorMessage(err);
    } finally {
      matching = false;
    }
  }
</script>

<section><h3>弹幕播放</h3>
  <div class="inspector-group">
    <InspectorControl kind="switch" label="显示弹幕" checked={enabled} {onToggle} />
    <InspectorControl kind="switch" label="自动匹配" checked={options.autoMatch}
      onToggle={autoMatch => onOptions({ autoMatch }, true)} />
  </div>
</section>
<section><h3>DandanPlay v2</h3>
  <div class="inspector-group">
    <small class="detail" role="status">{playerStore.danmakuBusy ? '正在载入…' : preview ? '演示弹幕' : playerStore.danmaku?.matched ? '已匹配' : '尚未匹配'} · {count} 条</small>
    <div class="actions detail"><button type="button" disabled={matching || playerStore.danmakuBusy} onclick={rematch}>{matching ? '匹配中…' : '重新匹配'}</button>
      <button type="button" aria-expanded={searching} onclick={() => searching = !searching}>手动搜索</button>
      <button type="button" disabled={playerStore.danmakuBusy} onclick={() => picker?.click()}>导入 XML</button></div>
  </div>
  <input hidden type="file" accept=".xml,text/xml,application/xml" bind:this={picker} onchange={e => importXML(e.currentTarget.files?.[0])} />
  {#if error}<small role="alert">{error}</small>{/if}
</section>
{#if searching}<DanmakuSearch {title} onLoaded={() => searching = false} />{/if}
<DanmakuDisplayMenu {options} onChange={onOptions} />
