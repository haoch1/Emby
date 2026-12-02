<script lang="ts">
  import { onMount } from 'svelte';
  import { emby, errorMessage, type CacheStats, type LogEntry, type NetworkPreferences } from '../../lib/api';
  import { themeStore } from '../../lib/stores/theme.svelte';
  import { appStore } from '../../lib/stores/app.svelte';
  import Icon from '../../components/ui/Icon.svelte';
  import SelectMenu from '../../components/ui/SelectMenu.svelte';
  import ChoiceRow from './ChoiceRow.svelte';
  import ToggleRow from './ToggleRow.svelte';
  import RangeRow from './RangeRow.svelte';
  import PreferenceRow from './PreferenceRow.svelte';
  import { save } from './preferences';

  let p = $derived(themeStore.prefs.network);
  let cache = $state<CacheStats | null>(null);
  let cacheBusy = $state(false);
  let cacheError = $state('');
  let showLogs = $state(false);
  let logQuery = $state('');
  let level = $state('');
  let logs = $state<LogEntry[]>([]);
  let logError = $state('');
  let logBusy = $state(false);
  let clearing = $state(false);
  let confirmClear = $state(false);
  let refresh = $state(0);
  let spinTurns = $state(0);
  let spinRequest = $state<number | null>(null);
  const levels = [
    { value: '', label: '全部级别' },
    { value: 'INFO', label: '信息' },
    { value: 'WARN', label: '警告' },
    { value: 'ERROR', label: '错误' },
  ];
  function set<K extends keyof NetworkPreferences>(key: K, value: NetworkPreferences[K]) {
    void save('network', { ...themeStore.prefs.network, [key]: value });
  }
  async function loadCache(clear = false) {
    if (cacheBusy) return;
    cacheBusy = true;
    cacheError = '';
    try {
      cache = clear ? await emby.clearCache('artwork') : await emby.getCacheStats();
    } catch (err) {
      cacheError = errorMessage(err);
    } finally {
      cacheBusy = false;
    }
  }
  onMount(() => {
    void loadCache();
  });
  function size(bytes: number) {
    if (bytes < 1024) return bytes + ' B';
    if (bytes < 1048576) return (bytes / 1024).toFixed(1) + ' KB';
    if (bytes < 1073741824) return (bytes / 1048576).toFixed(1) + ' MB';
    return (bytes / 1073741824).toFixed(2) + ' GB';
  }
  async function openFolder() {
    try {
      await emby.openDataDir();
    } catch (err) {
      appStore.showToast(errorMessage(err), 'error');
    }
  }

  $effect(() => {
    if (!showLogs) return;
    const q = logQuery.trim(),
      severity = level;
    refresh;
    let current = true;
    logError = '';
    logBusy = true;
    const timer = setTimeout(async () => {
      try {
        const next = await emby.getRuntimeLogs(severity, q, 300);
        if (current) logs = next ?? [];
      } catch (err) {
        if (current) logError = errorMessage(err);
      } finally {
        if (current) logBusy = false;
      }
    }, 160);
    return () => {
      current = false;
      clearTimeout(timer);
    };
  });

  function refreshLogs() {
    spinTurns += 1;
    spinRequest = spinTurns;
    refresh++;
  }

  $effect(() => {
    if (spinRequest === null) return;
    if (!showLogs || !logBusy) {
      spinRequest = null;
      return;
    }
    const timer = setInterval(() => {
      if (showLogs && logBusy) spinTurns += 1;
    }, 920);
    return () => clearInterval(timer);
  });

  async function clearLogs() {
    clearing = true;
    try {
      await emby.clearRuntimeLogs();
      logs = [];
      confirmClear = false;
      refresh++;
    } catch (err) {
      logError = errorMessage(err);
    } finally {
      clearing = false;
    }
  }
</script>
<section class="pref-group"><h3>连接</h3><div class="pref-card">
  <ChoiceRow label="代理模式" value={p.proxyMode} choices={[['system','系统代理'],['direct','直连'],['custom','自定义']]} onchange={v => set('proxyMode',v)}/>
  {#if p.proxyMode === 'custom'}
    <PreferenceRow label="代理地址"><input class="pref-input" aria-label="代理地址" type="url" placeholder="http://127.0.0.1:7890" value={p.proxyUrl} onchange={e => { if (e.currentTarget.reportValidity()) set('proxyUrl',e.currentTarget.value.trim()); }}/></PreferenceRow>
  {/if}
  <ToggleRow label="允许自签名证书" checked={p.allowInsecureTls} onchange={v => set('allowInsecureTls',v)}/>
  <ToggleRow label="缓存 302 重定向" checked={p.redirectCacheEnabled} onchange={v => set('redirectCacheEnabled',v)}/>
</div></section>
<section class="pref-group"><h3>便携数据与缓存</h3><div class="pref-card">
  <PreferenceRow label="便携数据目录" detail="应用程序目录下的 data/"><button class="pref-button" onclick={openFolder}>打开文件夹</button></PreferenceRow>
  <RangeRow label="封面缓存上限" min={128} max={4096} step={128} value={p.imageCacheLimitMB} unit=" MB" onchange={v => set('imageCacheLimitMB',v)}/>
  <PreferenceRow label="封面磁盘缓存" detail={cache ? size(cache.artworkBytes) + ' · ' + cache.artworkFiles + ' 张封面' : cacheBusy ? '正在读取…' : '占用未知'}>
    <button class="pref-button" disabled={cacheBusy || !cache?.artworkFiles} onclick={() => loadCache(true)}>清理缓存</button>
  </PreferenceRow>
  {#if cacheError}<p class="pref-note" role="alert">{cacheError} <button class="pref-button" onclick={() => loadCache()}>重试</button></p>{/if}
</div></section>
<section class="pref-group"><h3>诊断</h3><div class="pref-card">
  <PreferenceRow label="运行日志"><button class="pref-button" aria-expanded={showLogs} onclick={() => { showLogs = !showLogs; confirmClear = false; }}><Icon name="terminal" size={14}/>{showLogs ? '收起日志' : '查看日志'}</button></PreferenceRow>
  {#if showLogs}
    <div class="viewer">
      <div class="toolbar"><SelectMenu options={levels} value={level} onchange={v => level = v} width="102px" size="s" ariaLabel="日志级别"/>
        <label class="log-search"><input class="donby-input" aria-label="搜索日志" placeholder="搜索运行日志" bind:value={logQuery}/></label>
        <button class="pref-button" disabled={clearing} onclick={refreshLogs}><span class="refresh-glyph" style:transform={`rotate(${spinTurns * 360}deg)`}><Icon name="refresh" size={14}/></span>刷新</button>
        {#if confirmClear}<button class="pref-button" disabled={clearing} onclick={() => confirmClear = false}>取消</button><button class="pref-button" disabled={clearing} onclick={clearLogs}>确认清空</button>
        {:else}<button class="pref-button" disabled={logBusy || clearing} onclick={() => confirmClear = true}>清空日志</button>{/if}
      </div>
      <div class="entries donby-scroll" aria-busy={logBusy}>
        {#if logError}<p role="alert">{logError}</p>
        {:else if logBusy && !logs.length}<p>正在读取日志…</p>
        {:else}{#each logs as entry}<div class="entry"><time>{entry.time}</time><b class="level" data-level={entry.level?.toUpperCase()}>{entry.level}</b><span>{entry.scope}</span><pre>{entry.message}</pre></div>
          {:else}<p>没有符合条件的日志</p>{/each}{/if}
      </div>
    </div>
  {/if}
</div></section>
<style>
  .viewer {
    border-top: 1px solid var(--separator);
    padding: 12px 16px;
  }
  .toolbar {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 6px;
  }
  .log-search {
    flex: 1 1 128px;
    min-width: 0;
    border: 1px solid var(--border-subtle);
    border-radius: 999px;
    background: var(--field-bg);
    transition: border-color var(--dur-fast) var(--ease-out), box-shadow var(--dur-fast) var(--ease-out);
  }
  .log-search:focus-within { border-color: var(--focus-border); box-shadow: 0 0 0 2px var(--focus-ring); }
  .log-search input, .log-search input:focus, .log-search input:focus-visible {
    width: 100%; height: 30px; padding: 0 12px; font-size: 12px; border: 0; border-radius: inherit;
    background: transparent; outline: none !important; box-shadow: none !important;
  }
  .refresh-glyph {
    display: inline-grid;
    place-items: center;
    transform-origin: center;
    transition: transform 960ms cubic-bezier(0.32, 0.08, 0.24, 1);
  }
  @media (prefers-reduced-motion: reduce) {
    .refresh-glyph { transition: none; }
  }
  .level {
    align-self: baseline; border-radius: 5px; padding: 0 5px; font-size: 10px; letter-spacing: .04em;
    color: var(--ink-2); background: var(--surface-hover);
  }
  .level[data-level="INFO"] { color: light-dark(#28628a, #9cd2ff); background: rgba(80,151,210,.12); }
  .level[data-level="WARN"] { color: light-dark(#855410, #f6c87c); background: rgba(196,140,42,.16); }
  .level[data-level="ERROR"] { color: light-dark(#ad304b, #ff9aae); background: rgba(209,62,96,.12); }
  .entries {
    max-height: 320px;
    overflow: auto;
    margin-top: 10px;
    user-select: text;
    background: var(--field-bg);
    border-radius: 9px;
    padding: 9px 12px;
    font: 11.5px/1.6 var(--font-mono, monospace);
  }
  .entry {
    display: flex;
    flex-wrap: wrap;
    gap: 0 7px;
    padding: 5px 0;
  }
  .entry + .entry {
    border-top: 1px solid var(--separator);
  }
  .entry time,
  .entry span,
  .entries p {
    color: var(--ink-2);
  }
  .entry pre {
    font: inherit;
    flex: 1 1 100%;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    margin: 0;
  }
</style>
