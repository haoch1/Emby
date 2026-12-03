<script lang="ts">
  import { tick } from 'svelte';
  import {
    emby,
    errorMessage,
    type ServerLine,
    type ServerLineTest,
    type ServerProfile,
  } from '../lib/api';
  import { sessionStore } from '../lib/stores/session.svelte';
  import { uiStore } from '../lib/stores/ui.svelte';
  import { latencyClass } from '../lib/utils/format';
  import PageHeader from '../components/shell/PageHeader.svelte';
  import Badge from '../components/ui/Badge.svelte';
  import Button from '../components/ui/Button.svelte';
  import ConfirmDialog from '../components/ui/ConfirmDialog.svelte';
  import ErrorBanner from '../components/ui/ErrorBanner.svelte';
  import Icon from '../components/ui/Icon.svelte';
  import ServerBadge from '../components/ui/ServerBadge.svelte';
  import Switch from '../components/ui/Switch.svelte';

  let inspected = $state('');
  let server = $derived(sessionStore.servers.find((s) => s.id === inspected));
  let targetId = $derived(server?.id);
  let lines = $state<ServerLine[]>([]);
  let lineRequest: Promise<void> | undefined;
  let results = $state<ServerLineTest[]>([]);
  let measurements = $state<Record<string, Record<string, ServerLineTest>>>({});
  let busy = $state(false);
  let loading = $state(false);
  let problem = $state('');
  let autoSwitch = $state(false);
  let revision = $state(0);
  let panel = $state<HTMLElement>();
  let pendingDelete = $state<ServerProfile | null>(null);
  let confirmOpen = $state(false);
  let deleting = $state(false);
  let entering = $state('');

  let fastest = $derived(
    results
      .filter((r) => !r.error && r.latencyMs >= 0 && lines.some((l) => l.id === r.id))
      .sort((a, b) => a.latencyMs - b.latencyMs)[0],
  );

  $effect(() => {
    const id = targetId;
    void revision;
    if (uiStore.linePickerServerId) return;
    lines = [];
    problem = '';
    if (!id) return;
    let current = true;
    loading = true;
    lineRequest = emby
      .listServerLines(id)
      .then((value) => {
        if (current) lines = value ?? [];
      })
      .catch((err) => {
        if (current) problem = errorMessage(err);
      })
      .finally(() => {
        if (current) loading = false;
      });
    return () => {
      current = false;
    };
  });

  async function inspect(id: string) {
    if (id !== inspected) results = [];
    inspected = id;
    await tick();
    panel?.scrollIntoView({ block: 'nearest' });
    await testAllLines(id);
  }

  async function enter(id: string) {
    entering = id;
    try {
      await sessionStore.openServer(id);
    } catch (err) {
      uiStore.showToast(errorMessage(err), 'error');
    } finally {
      entering = '';
    }
  }

  async function switchTo(id: string, lineId: string) {
    await sessionStore.switchLine(id, lineId);
    const updated = await emby.listServerLines(id);
    if (inspected === id) lines = updated ?? [];
  }

  async function testAllLines(id: string) {
    if (!id) return;
    if (busy && inspected === id && results.length === 0) return;
    busy = true;
    problem = '';
    try {
      const [samples] = await Promise.all([emby.testServerLines(id), lineRequest]);
      if (inspected !== id) return;
      results = samples ?? [];
      measurements[id] = Object.fromEntries(results.map((sample) => [sample.id, sample]));
      const activeLineId = lines.find((l) => l.active)?.id || server?.activeLineId;
      const activeSample = activeLineId ? measurements[id][activeLineId] : undefined;
      if (activeSample && !activeSample.error && activeSample.latencyMs >= 0) {
        sessionStore.updateServerLatency(id, activeSample.latencyMs);
      }
      if (
        autoSwitch &&
        fastest &&
        server?.activeLineId !== fastest.id &&
        !lines.find((l) => l.id === fastest.id)?.active
      ) {
        await switchTo(id, fastest.id);
      }
    } catch (err) {
      problem = errorMessage(err);
    } finally {
      busy = false;
    }
  }

  async function chooseLine(line: ServerLine) {
    if (busy) return;
    busy = true;
    problem = '';
    try {
      await switchTo(inspected, line.id);
    } catch (err) {
      problem = errorMessage(err);
    } finally {
      busy = false;
    }
  }

  async function confirmDelete() {
    if (!pendingDelete || deleting) return;
    deleting = true;
    try {
      const id = pendingDelete.id;
      await emby.deleteServer(id);
      if (inspected === id) inspected = '';
      confirmOpen = false;
      pendingDelete = null;
      await sessionStore.bootstrap();
    } catch (err) {
      uiStore.showToast(errorMessage(err), 'error');
    } finally {
      deleting = false;
    }
  }

  function latencyTone(cls: 'good' | 'warn' | 'bad' | 'idle') {
    if (cls === 'good') return 'ok';
    if (cls === 'warn') return 'warn';
    if (cls === 'bad') return 'danger';
    return 'neutral';
  }
</script>

<div class="page-shell">
  <PageHeader title="服务器" bordered>
    {#snippet actions()}
      {#if sessionStore.servers.length > 0}
        <Button variant="primary" size="sm" pill onclick={() => uiStore.openServerEditor()}>
          <Icon name="plus" size={13} strokeWidth={2.2} />
          <span>添加服务器</span>
        </Button>
      {/if}
    {/snippet}
  </PageHeader>

  {#if sessionStore.servers.length === 0}
    <div class="welcome app-scroll">
      <div class="welcome-inner">
        <div class="welcome-icon">
          <Icon name="server" size={34} strokeWidth={1.85} />
        </div>
        <h2>添加你的第一个 Emby / Jellyfin 服务器</h2>
        <p>连接你的媒体库，开始流畅的桌面观影体验</p>
        <Button variant="primary" size="lg" pill onclick={() => uiStore.openServerEditor()}>
          <Icon name="plus" size={15} strokeWidth={2.2} />
          <span>添加服务器</span>
        </Button>
      </div>
    </div>
  {:else}
    <div class="servers-body app-scroll">
      <div class="server-grid">
        {#each sessionStore.servers as s (s.id)}
          {@const active = sessionStore.activeServer?.id === s.id}
          {@const sample =
            measurements[s.id]?.[
              s.activeLineId || (s.id === inspected ? lines.find((l) => l.active)?.id ?? '' : '')
            ]}
          {@const ms = sample?.latencyMs ?? s.latencyMs ?? (active ? sessionStore.activeLatencyMs : null)}
          {@const cls = latencyClass(sample?.error ? -1 : ms)}
          <article class="server-card" class:active>
            <div class="card-top">
              <ServerBadge name={s.name} type={s.serverType} size={30} />
              {#if active}
                <Badge tone="accent" size="xs">
                  <Icon name="check-circle" size={11} filled />
                  <span>当前使用</span>
                </Badge>
              {/if}
              <div class="card-tools">
                <button
                  type="button"
                  class="tool-btn"
                  aria-label={'编辑 ' + s.name}
                  title="编辑服务器"
                  onclick={() => uiStore.openServerEditor(s)}
                >
                  <Icon name="edit" size={14} />
                </button>
                <button
                  type="button"
                  class="tool-btn danger"
                  disabled={busy}
                  aria-label={'删除 ' + s.name}
                  title="删除服务器"
                  onclick={() => {
                    pendingDelete = s;
                    confirmOpen = true;
                  }}
                >
                  <Icon name="trash" size={14} />
                </button>
              </div>
            </div>

            <h2 class="card-name">{s.name}</h2>
            <p class="card-address selectable" title={s.address}>{s.address}</p>

            <div class="card-meta">
              <span class={`latency-dot ${cls}`}></span>
              <span class="tnum">
                {ms != null && ms > 0 ? `${ms} ms` : sample?.error ? '连接失败' : '尚未测试'}
              </span>
              {#if s.activeLineName}
                <span class="line-sep">·</span>
                <span class="line-tag">{s.activeLineName}</span>
              {/if}
            </div>

            <div class="card-actions">
              <Button
                variant="primary"
                size="sm"
                pill
                loading={entering === s.id}
                disabled={Boolean(entering) || busy}
                onclick={() => void enter(s.id)}
              >
                进入媒体库
              </Button>
              <Button
                variant="subtle"
                size="sm"
                pill
                disabled={busy}
                onclick={() => void inspect(s.id)}
              >
                <Icon name="gauge" size={14} />
                <span>延迟测试</span>
              </Button>
            </div>
          </article>
        {/each}

        <button type="button" class="add-card" onclick={() => uiStore.openServerEditor()}>
          <Icon name="plus" size={22} strokeWidth={1.95} />
          <span>添加服务器</span>
        </button>
      </div>

      {#if server}
        <section class="line-panel" bind:this={panel}>
          <div class="line-head">
            <div>
              <p class="panel-kicker">{server.name}</p>
              <h2>服务器线路延迟</h2>
            </div>
            <div class="panel-actions">
              <Button
                variant="subtle"
                size="sm"
                pill
                disabled={busy}
                onclick={() => uiStore.openLinePicker(inspected)}
              >
                管理线路
              </Button>
              <Button
                variant="primary"
                size="sm"
                pill
                loading={busy}
                disabled={loading || !lines.length}
                onclick={() => void testAllLines(inspected)}
              >
                {#if !busy}
                  <Icon name="gauge" size={14} />
                {/if}
                <span>{busy ? '测试中…' : '一键测延迟'}</span>
              </Button>
            </div>
          </div>

          <div class="auto-row">
            <span>测试后自动切换至最低延迟线路</span>
            <Switch
              label="测试后自动切换最低延迟线路"
              checked={autoSwitch}
              disabled={busy}
              onchange={(v) => (autoSwitch = v)}
            />
          </div>

          {#if loading}
            <p class="notice">正在读取线路…</p>
          {/if}

          {#if problem}
            <div class="panel-err">
              <ErrorBanner message={problem} onRetry={() => revision++} />
            </div>
          {/if}

          {#each lines as line (line.id)}
            {@const result = results.find((r) => r.id === line.id)}
            {@const isActive = line.active || server?.activeLineId === line.id}
            {@const cls = result ? latencyClass(result.error ? -1 : result.latencyMs) : 'idle'}
            <div class="line-row">
              <div class="line-info">
                <strong>{line.name}</strong>
                <small class="selectable">{line.address}</small>
              </div>
              <div class="line-metrics">
                {#if result}
                  <Badge tone={latencyTone(cls)} mono>
                    {result.error ? result.error : `${result.latencyMs} ms`}
                  </Badge>
                {:else}
                  <span class="idle-metric">{busy ? '测试中…' : '尚未测试'}</span>
                {/if}
              </div>
              <Button
                variant={isActive ? 'secondary' : 'subtle'}
                size="sm"
                pill
                disabled={busy || isActive}
                onclick={() => void chooseLine(line)}
              >
                {isActive ? '使用中' : fastest?.id === line.id ? '切换最低延迟' : '切换'}
              </Button>
            </div>
          {:else}
            {#if !loading && !problem}
              <p class="notice">尚未配置线路</p>
            {/if}
          {/each}
        </section>
      {/if}
    </div>
  {/if}
</div>

<ConfirmDialog
  bind:open={confirmOpen}
  title="删除服务器？"
  description={`确定要从此设备移除「${pendingDelete?.name ?? ''}」的连接信息吗？`}
  confirmLabel="删除服务器"
  danger
  busy={deleting}
  onConfirm={() => void confirmDelete()}
  onCancel={() => (pendingDelete = null)}
/>

<style>
  .welcome {
    flex: 1;
    display: grid;
    place-items: center;
    text-align: center;
    padding: 32px 20px 8vh;
  }

  .welcome-inner {
    display: flex;
    flex-direction: column;
    align-items: center;
  }

  .welcome-icon {
    display: grid;
    place-items: center;
    width: 78px;
    height: 78px;
    border-radius: 22px;
    margin-bottom: 22px;
    background: var(--surface);
    border: 1px solid var(--border);
    box-shadow: var(--shadow-md);
    color: var(--ink-1);
  }

  .welcome h2 {
    font-family: var(--font-display);
    font-size: clamp(20px, 2.3vw, 28px);
    font-weight: 750;
    letter-spacing: -0.024em;
    line-height: 1.3;
  }

  .welcome p {
    margin: 8px 0 22px;
    font-size: 13.5px;
    color: var(--ink-2);
  }

  .servers-body {
    flex: 1;
    min-height: 0;
    padding: 20px var(--page-pad-x) 40px;
  }

  .server-grid {
    display: grid;
    gap: 16px;
    grid-template-columns: repeat(auto-fill, minmax(min(256px, 100%), 1fr));
  }

  .server-card {
    padding: 18px;
    min-width: 0;
    background: var(--surface);
    border: 1px solid var(--border-subtle);
    box-shadow: var(--shadow-sm);
    border-radius: var(--r-lg);
    transition:
      transform var(--dur-fast) var(--ease-spring),
      border-color var(--dur-fast) var(--ease-out),
      box-shadow var(--dur-fast) var(--ease-out);
  }

  .server-card.active {
    border-color: var(--border-strong);
  }

  .server-card:hover {
    transform: translateY(-1px);
    box-shadow: var(--shadow-md);
  }

  .card-top {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .card-tools {
    margin-left: auto;
    display: inline-flex;
    align-items: center;
    gap: 2px;
  }

  .tool-btn {
    display: inline-grid;
    place-items: center;
    width: 28px;
    height: 28px;
    border-radius: var(--r-sm);
    color: var(--ink-2);
    transition: background-color var(--dur-fast) var(--ease-out), color var(--dur-fast) var(--ease-out);
  }

  .tool-btn:hover:not(:disabled) {
    background: var(--surface-hover);
    color: var(--ink-1);
  }

  .tool-btn.danger:hover:not(:disabled) {
    background: color-mix(in srgb, var(--status-danger) 12%, transparent);
    color: var(--status-danger);
  }

  .card-name {
    font-size: 17px;
    font-weight: 700;
    letter-spacing: -0.02em;
    margin: 14px 0 3px;
    overflow-wrap: anywhere;
  }

  .card-address {
    font-size: 12px;
    font-family: var(--font-mono);
    color: var(--ink-2);
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  .card-meta {
    display: flex;
    align-items: center;
    gap: 6px;
    min-height: 28px;
    margin-top: 4px;
    color: var(--ink-2);
    font-size: 12px;
    min-width: 0;
  }

  .latency-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--ink-3);
    flex-shrink: 0;
  }

  .latency-dot.good {
    background: var(--status-ok);
  }

  .latency-dot.warn {
    background: var(--status-warn);
  }

  .latency-dot.bad {
    background: var(--status-danger);
  }

  .line-sep {
    opacity: 0.5;
  }

  .line-tag {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .card-actions {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
    margin-top: 12px;
  }

  .add-card {
    border: 1px dashed var(--border-strong);
    border-radius: var(--r-lg);
    min-height: 152px;
    display: grid;
    gap: 8px;
    place-content: center;
    justify-items: center;
    color: var(--ink-2);
    font-size: 13.5px;
    font-weight: 600;
    transition:
      background-color var(--dur-fast) var(--ease-out),
      border-color var(--dur-fast) var(--ease-out),
      color var(--dur-fast) var(--ease-out);
  }

  .add-card:hover {
    background: var(--surface-hover);
    border-color: var(--accent);
    color: var(--ink-1);
  }

  .line-panel {
    margin-top: 24px;
    padding: 20px;
    max-width: 1020px;
    background: var(--surface);
    border: 1px solid var(--border-subtle);
    box-shadow: var(--shadow-sm);
    border-radius: var(--r-lg);
  }

  .line-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 12px;
  }

  .panel-kicker {
    font-size: 12px;
    color: var(--ink-2);
    font-weight: 550;
  }

  .line-head h2 {
    font-size: 17px;
    font-weight: 700;
    letter-spacing: -0.02em;
    margin-top: 2px;
  }

  .panel-actions {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }

  .auto-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 14px 0;
    font-size: 12.5px;
    font-weight: 600;
    color: var(--ink-1);
  }

  .notice {
    padding: 10px 0;
    font-size: 12.5px;
    color: var(--ink-2);
  }

  .panel-err {
    margin-bottom: 12px;
  }

  .line-row {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 12px;
    border-top: 1px solid var(--separator);
    padding: 13px 0;
  }

  .line-info {
    flex: 1 1 160px;
    min-width: 0;
  }

  .line-info strong {
    display: block;
    font-size: 13.5px;
    font-weight: 650;
  }

  .line-info small {
    display: block;
    margin-top: 2px;
    font-size: 11.5px;
    font-family: var(--font-mono);
    color: var(--ink-2);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .line-metrics {
    display: flex;
    align-items: center;
  }

  .idle-metric {
    font-size: 12px;
    color: var(--ink-3);
  }
</style>
