<script lang="ts">
  import { onMount } from 'svelte';
  import {
    emby,
    errorMessage,
    type CacheStats,
    type LogEntry,
    type NetworkPreferences,
  } from '../../lib/api';
  import { preferencesStore } from '../../lib/stores/preferences.svelte';
  import { uiStore } from '../../lib/stores/ui.svelte';
  import { formatBytes } from '../../lib/utils/format';
  import { createRefreshSpin } from '../../lib/utils/spin.svelte';
  import Button from '../../components/ui/Button.svelte';
  import ErrorBanner from '../../components/ui/ErrorBanner.svelte';
  import Icon from '../../components/ui/Icon.svelte';
  import Input from '../../components/ui/Input.svelte';
  import SelectMenu from '../../components/ui/SelectMenu.svelte';
  import ChoiceRow from './ChoiceRow.svelte';
  import RangeRow from './RangeRow.svelte';
  import SettingsRow from './SettingsRow.svelte';
  import SettingsSection from './SettingsSection.svelte';
  import ToggleRow from './ToggleRow.svelte';

  let p = $derived(preferencesStore.prefs.network);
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

  const spin = createRefreshSpin(() => showLogs && logBusy);

  const levels = [
    { value: '', label: '全部级别' },
    { value: 'INFO', label: '信息' },
    { value: 'WARN', label: '警告' },
    { value: 'ERROR', label: '错误' },
  ];

  function set<K extends keyof NetworkPreferences>(key: K, value: NetworkPreferences[K]) {
    void preferencesStore
      .setGroup('network', { [key]: value })
      .catch((err) => uiStore.showToast(errorMessage(err), 'error'));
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

  async function openFolder() {
    try {
      await emby.openDataDir();
    } catch (err) {
      uiStore.showToast(errorMessage(err), 'error');
    }
  }

  $effect(() => {
    if (!showLogs) return;
    const q = logQuery.trim();
    const severity = level;
    void refresh;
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
    spin.trigger();
    refresh++;
  }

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

<SettingsSection title="连接">
  <ChoiceRow
    label="代理模式"
    value={p.proxyMode}
    choices={[
      ['system', '系统代理'],
      ['direct', '直连'],
      ['custom', '自定义'],
    ]}
    onchange={(v) => set('proxyMode', v)}
  />
  {#if p.proxyMode === 'custom'}
    <SettingsRow label="代理地址">
      <div class="proxy-input-wrap">
        <Input
          type="url"
          size="sm"
          ariaLabel="代理地址"
          placeholder="http://127.0.0.1:7890"
          value={p.proxyUrl}
          onchange={(e) => {
            if (e.currentTarget.reportValidity()) set('proxyUrl', e.currentTarget.value.trim());
          }}
        />
      </div>
    </SettingsRow>
  {/if}
  <ToggleRow
    label="允许自签名证书"
    checked={p.allowInsecureTls}
    onchange={(v) => set('allowInsecureTls', v)}
  />
  <ToggleRow
    label="缓存 302 重定向"
    checked={p.redirectCacheEnabled}
    onchange={(v) => set('redirectCacheEnabled', v)}
  />
</SettingsSection>

<SettingsSection title="便携数据与缓存">
  <SettingsRow label="便携数据目录">
    <Button variant="subtle" size="sm" pill onclick={() => void openFolder()}>打开文件夹</Button>
  </SettingsRow>
  <RangeRow
    label="封面缓存上限"
    min={128}
    max={4096}
    step={128}
    value={p.imageCacheLimitMB}
    unit=" MB"
    onchange={(v) => set('imageCacheLimitMB', v)}
  />
  <SettingsRow
    label="封面磁盘缓存"
    detail={cache
      ? `${formatBytes(cache.artworkBytes)} · ${cache.artworkFiles} 张封面`
      : cacheBusy
        ? '正在读取…'
        : '占用未知'}
  >
    <Button
      variant="subtle"
      size="sm"
      pill
      disabled={cacheBusy || !cache?.artworkFiles}
      onclick={() => void loadCache(true)}
    >
      清理缓存
    </Button>
  </SettingsRow>
  {#if cacheError}
    <div class="cache-err">
      <ErrorBanner message={cacheError} onRetry={() => void loadCache()} />
    </div>
  {/if}
</SettingsSection>

<SettingsSection title="诊断">
  <SettingsRow label="运行日志">
    <Button
      variant="subtle"
      size="sm"
      pill
      ariaExpanded={showLogs}
      onclick={() => {
        showLogs = !showLogs;
        confirmClear = false;
      }}
    >
      <Icon name="terminal" size={14} />
      <span>{showLogs ? '收起日志' : '查看日志'}</span>
    </Button>
  </SettingsRow>

  {#if showLogs}
    <div class="viewer">
      <div class="toolbar">
        <SelectMenu options={levels} value={level} onchange={(v) => (level = v)} width="108px" size="s" ariaLabel="日志级别" />
        <div class="log-search-wrap">
          <Input
            size="sm"
            pill
            leadingIcon="search"
            clearable
            ariaLabel="搜索日志"
            placeholder="搜索运行日志"
            bind:value={logQuery}
          />
        </div>
        <Button variant="subtle" size="sm" pill disabled={clearing} onclick={refreshLogs}>
          <span class="refresh-glyph" style:transform={`rotate(${spin.turns * 360}deg)`}>
            <Icon name="refresh" size={13} />
          </span>
          <span>刷新</span>
        </Button>

        {#if confirmClear}
          <Button variant="subtle" size="sm" pill disabled={clearing} onclick={() => (confirmClear = false)}>
            取消
          </Button>
          <Button variant="danger" size="sm" pill loading={clearing} onclick={() => void clearLogs()}>
            确认清空
          </Button>
        {:else}
          <Button variant="subtle" size="sm" pill disabled={logBusy || clearing} onclick={() => (confirmClear = true)}>
            清空日志
          </Button>
        {/if}
      </div>

      <div class="entries app-scroll" aria-busy={logBusy}>
        {#if logError}
          <p class="log-err" role="alert">{logError}</p>
        {:else if logBusy && !logs.length}
          <p class="log-empty">正在读取日志…</p>
        {:else}
          {#each logs as entry, i (`${entry.time}:${entry.scope}:${i}`)}
            <div class="entry">
              <time>{entry.time}</time>
              <b class="level" data-level={entry.level?.toUpperCase()}>{entry.level}</b>
              <span>{entry.scope}</span>
              <pre>{entry.message}</pre>
            </div>
          {:else}
            <p class="log-empty">没有符合条件的日志</p>
          {/each}
        {/if}
      </div>
    </div>
  {/if}
</SettingsSection>

<style>
  .proxy-input-wrap {
    width: min(260px, 100%);
  }

  .cache-err {
    padding: 0 16px 14px;
  }

  .viewer {
    border-top: 1px solid var(--separator);
    padding: 12px 16px;
  }

  .toolbar {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 8px;
  }

  .log-search-wrap {
    flex: 1 1 140px;
    min-width: 0;
  }

  .refresh-glyph {
    display: inline-grid;
    place-items: center;
    transform-origin: center;
    transition: transform 960ms cubic-bezier(0.32, 0.08, 0.24, 1);
  }

  .entries {
    max-height: 320px;
    margin-top: 10px;
    user-select: text;
    background: var(--surface-subtle);
    border: 1px solid var(--border-subtle);
    border-radius: var(--r-md);
    padding: 9px 12px;
    font: 11.5px / 1.6 var(--font-mono);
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
  .log-empty {
    color: var(--ink-2);
  }

  .log-err {
    color: var(--status-danger);
  }

  .level {
    align-self: baseline;
    border-radius: 5px;
    padding: 0 5px;
    font-size: 10px;
    letter-spacing: 0.04em;
    color: var(--ink-2);
    background: var(--surface-hover);
  }

  .level[data-level='INFO'] {
    color: light-dark(#28628a, #9cd2ff);
    background: rgba(80, 151, 210, 0.12);
  }

  .level[data-level='WARN'] {
    color: light-dark(#855410, #f6c87c);
    background: rgba(196, 140, 42, 0.16);
  }

  .level[data-level='ERROR'] {
    color: light-dark(#ad304b, #ff9aae);
    background: rgba(209, 62, 96, 0.12);
  }

  .entry pre {
    font: inherit;
    flex: 1 1 100%;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    margin: 0;
  }
</style>
