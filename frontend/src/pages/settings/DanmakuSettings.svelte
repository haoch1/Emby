<script lang="ts">
  import { onMount } from 'svelte';
  import { emby, errorMessage, type DanmakuPreferences, type DanmakuSource } from '../../lib/api';
  import { preferencesStore } from '../../lib/stores/preferences.svelte';
  import { uiStore } from '../../lib/stores/ui.svelte';
  import { parseDanmakuBlockRules } from '../../lib/utils/danmakuDisplay';
  import Button from '../../components/ui/Button.svelte';
  import ErrorBanner from '../../components/ui/ErrorBanner.svelte';
  import Icon from '../../components/ui/Icon.svelte';
  import Input from '../../components/ui/Input.svelte';
  import ChoiceRow from './ChoiceRow.svelte';
  import RangeRow from './RangeRow.svelte';
  import SettingsRow from './SettingsRow.svelte';
  import SettingsSection from './SettingsSection.svelte';
  import ToggleRow from './ToggleRow.svelte';

  const conversions = [
    ['off', '保留原文'],
    ['s2t', '简体转繁体'],
    ['t2s', '繁体转简体'],
  ] as const;

  let p = $derived(preferencesStore.prefs.danmaku);
  let blockRules = $derived(parseDanmakuBlockRules(p.blockKeywords));
  let invalidRules = $derived(blockRules.filter((r) => r.error));

  let sources = $state<DanmakuSource[]>([]);
  let busy = $state(false);
  let loaded = $state(false);
  let error = $state('');
  let editing = $state<string | null>(null);
  let name = $state('');
  let address = $state('');
  let pendingDelete = $state('');

  function set<K extends keyof DanmakuPreferences>(key: K, value: DanmakuPreferences[K]) {
    return preferencesStore
      .set('danmaku', { ...preferencesStore.prefs.danmaku, [key]: value })
      .catch((err) => uiStore.showToast(errorMessage(err), 'error'));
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
      error = '请输入有效的 HTTP 或 HTTPS 地址';
      return;
    }
    const source = {
      id: editing || crypto.randomUUID(),
      name: name.trim(),
      address: address.trim(),
    };
    void persist(editing ? sources.map((s) => (s.id === editing ? source : s)) : [...sources, source]);
  }
</script>

<SettingsSection title="弹幕播放">
  <ToggleRow label="启用弹幕" checked={p.enabled} onchange={(v) => void set('enabled', v)} />
  <ToggleRow label="自动匹配剧集" checked={p.autoMatch} onchange={(v) => void set('autoMatch', v)} />
  <ChoiceRow
    label="简繁转换"
    value={p.zhConvert}
    choices={conversions}
    onchange={(v) => void set('zhConvert', v)}
  />
</SettingsSection>

<SettingsSection title="外观与时间">
  <RangeRow
    label="不透明度"
    value={p.opacity}
    min={0.1}
    max={1}
    step={0.05}
    percent
    onchange={(v) => void set('opacity', v)}
  />
  <RangeRow
    label="字号"
    value={p.fontSize}
    min={12}
    max={64}
    unit=" px"
    onchange={(v) => void set('fontSize', v)}
  />
  <RangeRow
    label="滚动速度"
    value={p.speed}
    min={0.5}
    max={3}
    step={0.1}
    unit="×"
    onchange={(v) => void set('speed', v)}
  />
  <RangeRow
    label="显示区域"
    value={p.displayArea}
    min={0.1}
    max={1}
    step={0.05}
    percent
    onchange={(v) => void set('displayArea', v)}
  />
  <RangeRow
    label="最大行数"
    value={p.maxLines}
    min={1}
    max={30}
    unit=" 行"
    onchange={(v) => void set('maxLines', v)}
  />
  <ToggleRow label="粗体" checked={p.bold} onchange={(v) => void set('bold', v)} />
  <ToggleRow
    label="进度条热力图"
    checked={p.showHeatmap}
    onchange={(v) => void set('showHeatmap', v)}
  />
  <RangeRow
    label="时间偏移"
    value={p.offsetSeconds}
    min={-30}
    max={30}
    step={0.5}
    unit=" 秒"
    onchange={(v) => void set('offsetSeconds', v)}
  />
</SettingsSection>

<SettingsSection title="屏蔽规则">
  <div class="rules-box">
    <label for="block-rules">关键词或 /正则表达式/，用逗号或换行分隔</label>
    <textarea
      class="rules-textarea"
      id="block-rules"
      rows="2"
      value={p.blockKeywords}
      placeholder={'剧透, 打卡, /^.{1,2}$/'}
      onchange={(e) => void set('blockKeywords', e.currentTarget.value)}
    ></textarea>
    {#each invalidRules as rule (rule.raw)}
      <p class="rule-warn" role="alert">正则表达式无效 · {rule.raw}</p>
    {/each}
  </div>
</SettingsSection>

<SettingsSection title="弹弹play v2 弹幕源">
  {#each sources as source (source.id)}
    <SettingsRow label={source.name} detail={source.address}>
      {#if pendingDelete === source.id}
        <Button variant="subtle" size="sm" pill disabled={busy} onclick={() => (pendingDelete = '')}>
          取消
        </Button>
        <Button
          variant="danger"
          size="sm"
          pill
          loading={busy}
          onclick={() => void persist(sources.filter((s) => s.id !== source.id))}
        >
          确认移除
        </Button>
      {:else}
        <Button
          variant="subtle"
          size="sm"
          pill
          disabled={busy}
          ariaLabel={'编辑 ' + source.name}
          onclick={() => edit(source)}
        >
          <Icon name="edit" size={13} />
        </Button>
        <Button
          variant="subtle"
          size="sm"
          pill
          disabled={busy}
          ariaLabel={'移除 ' + source.name}
          onclick={() => {
            pendingDelete = source.id;
            editing = null;
          }}
        >
          <Icon name="trash" size={13} />
        </Button>
      {/if}
    </SettingsRow>
  {/each}

  {#if editing !== null}
    <form class="source-form" onsubmit={submit}>
      <div class="source-inputs">
        <Input ariaLabel="源名称" placeholder="源名称" required bind:value={name} />
        <Input type="url" ariaLabel="API 地址" placeholder="https://…/api/v2" required bind:value={address} />
      </div>
      <div class="source-form-actions">
        <Button variant="subtle" size="sm" pill disabled={busy} onclick={() => (editing = null)}>
          取消
        </Button>
        <Button type="submit" variant="primary" size="sm" pill loading={busy}>保存</Button>
      </div>
    </form>
  {:else}
    <div class="source-footer">
      <Button variant="subtle" size="sm" pill disabled={busy || !loaded} onclick={() => edit()}>
        <Icon name="plus" size={12} strokeWidth={2.2} />
        <span>添加弹幕源</span>
      </Button>
    </div>
  {/if}

  {#if error}
    <div class="source-error">
      <ErrorBanner message={error} onRetry={!loaded ? () => void load() : undefined} />
    </div>
  {/if}
</SettingsSection>

<style>
  .rules-box {
    display: grid;
    gap: 8px;
    padding: 14px 16px;
  }

  .rules-box label {
    color: var(--ink-2);
    font-size: 12px;
    font-weight: 550;
  }

  .rules-textarea {
    resize: vertical;
    width: 100%;
    min-height: 70px;
    padding: 8px 11px;
    border-radius: var(--r-md);
    border: 1px solid var(--border);
    background: var(--field-bg);
    color: var(--ink-1);
    font-size: 12.5px;
    font-weight: 550;
    line-height: 1.55;
  }

  .rule-warn {
    font-size: 12px;
    color: var(--status-danger);
    font-weight: 550;
  }

  .source-form {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 12px 16px;
    border-top: 1px solid var(--separator);
  }

  .source-inputs {
    display: grid;
    grid-template-columns: 160px 1fr;
    gap: 8px;
  }

  .source-form-actions {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
  }

  .source-footer {
    display: flex;
    align-items: center;
    padding: 12px 16px;
    border-top: 1px solid var(--separator);
  }

  .source-error {
    padding: 0 16px 14px;
  }

  @media (max-width: 560px) {
    .source-inputs {
      grid-template-columns: 1fr;
    }
  }
</style>
