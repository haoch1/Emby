<script lang="ts">
  import { emby, errorMessage, type ServerLine, type ServerLineTest } from '../../lib/api';
  import { sessionStore } from '../../lib/stores/session.svelte';
  import { uiStore } from '../../lib/stores/ui.svelte';
  import { latencyClass } from '../../lib/utils/format';
  import Badge from '../ui/Badge.svelte';
  import Button from '../ui/Button.svelte';
  import ErrorBanner from '../ui/ErrorBanner.svelte';
  import Icon from '../ui/Icon.svelte';
  import Input from '../ui/Input.svelte';
  import Modal from '../ui/Modal.svelte';
  import ServerBadge from '../ui/ServerBadge.svelte';

  let open = $derived(Boolean(uiStore.linePickerServerId));
  let server = $derived(sessionStore.servers.find((s) => s.id === uiStore.linePickerServerId));

  let lines = $state<ServerLine[]>([]);
  let testMap = $state<Record<string, ServerLineTest>>({});
  let loading = $state(false);
  let testingAll = $state(false);
  let syncingServer = $state('');
  let switchingId = $state('');
  let removingId = $state('');
  let showAddForm = $state(false);
  let newName = $state('');
  let newAddress = $state('');
  let addBusy = $state(false);
  let errText = $state('');

  async function loadLines(serverId: string) {
    loading = true;
    errText = '';
    try {
      const result = await emby.listServerLines(serverId);
      if (uiStore.linePickerServerId === serverId) lines = result ?? [];
    } catch (err) {
      errText = errorMessage(err);
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    const sid = uiStore.linePickerServerId;
    if (sid) {
      showAddForm = false;
      testMap = {};
      void loadLines(sid);
    }
  });

  async function testAll() {
    const sid = uiStore.linePickerServerId;
    if (!sid || testingAll) return;
    testingAll = true;
    try {
      const results = (await emby.testServerLines(sid)) ?? [];
      const next: Record<string, ServerLineTest> = {};
      for (const r of results) next[r.id] = r;
      if (sid !== uiStore.linePickerServerId) return;
      testMap = next;
      const activeId = lines.find((line) => line.active)?.id;
      const latencyMs = activeId ? next[activeId]?.latencyMs : undefined;
      if (latencyMs != null) sessionStore.updateServerLatency(sid, latencyMs);
    } catch (err) {
      uiStore.showToast(errorMessage(err), 'error');
    } finally {
      testingAll = false;
    }
  }

  async function syncLines() {
    const sid = uiStore.linePickerServerId;
    if (!sid || syncingServer) return;
    syncingServer = sid;
    errText = '';
    const knownIds = new Set(lines.map((line) => line.id));
    try {
      const updated = await emby.syncServerLines(sid);
      if (sid !== uiStore.linePickerServerId) return;
      const next = updated.lines ?? lines;
      lines = next;
      sessionStore.servers = sessionStore.servers.map((profile) =>
        profile.id === sid ? { ...profile, lines: next } : profile,
      );
      if (sessionStore.session?.serverId === sid) sessionStore.activeLines = next;
      const added = next.filter((line) => !knownIds.has(line.id)).length;
      uiStore.showToast(added ? `已添加 ${added} 条备用线路` : '没有新增线路');
    } catch (err) {
      if (sid === uiStore.linePickerServerId) errText = errorMessage(err);
    } finally {
      syncingServer = '';
    }
  }

  async function pickLine(lineId: string) {
    const sid = uiStore.linePickerServerId;
    if (!sid || switchingId) return;
    switchingId = lineId;
    try {
      await sessionStore.switchLine(sid, lineId);
      uiStore.closeLinePicker();
    } catch (err) {
      errText = errorMessage(err);
    } finally {
      switchingId = '';
    }
  }

  async function addLine(e: SubmitEvent) {
    e.preventDefault();
    const sid = uiStore.linePickerServerId;
    if (!sid || addBusy || !newAddress.trim()) return;
    addBusy = true;
    errText = '';
    try {
      await emby.saveServerLine(sid, {
        id: '',
        name: newName.trim() || '备用线路',
        address: newAddress.trim(),
      });
      newName = '';
      newAddress = '';
      showAddForm = false;
      await loadLines(sid);
    } catch (err) {
      errText = errorMessage(err);
    } finally {
      addBusy = false;
    }
  }

  async function removeLine(lineId: string) {
    const sid = uiStore.linePickerServerId;
    if (!sid || removingId) return;
    removingId = lineId;
    errText = '';
    try {
      await emby.deleteServerLine(sid, lineId);
      await loadLines(sid);
    } catch (err) {
      uiStore.showToast(errorMessage(err), 'error');
    } finally {
      removingId = '';
    }
  }

  function latencyTone(cls: 'good' | 'warn' | 'bad' | 'idle') {
    if (cls === 'good') return 'ok';
    if (cls === 'warn') return 'warn';
    if (cls === 'bad') return 'danger';
    return 'neutral';
  }
</script>

<Modal
  {open}
  size="lg"
  title="线路切换与延迟"
  subtitle={server ? `${server.name} · 共 ${lines.length} 条可用线路` : ''}
  onOpenChange={(next) => {
    if (!next) uiStore.closeLinePicker();
  }}
>
  {#snippet headerLeading()}
    {#if server}
      <ServerBadge name={server.name} type={server.serverType} size={26} />
    {/if}
  {/snippet}

  {#snippet headerActions()}
    {#if server && server.serverType !== 'jellyfin'}
      <Button
        variant="subtle"
        size="sm"
        loading={Boolean(syncingServer)}
        disabled={loading || testingAll || Boolean(switchingId) || addBusy || Boolean(removingId)}
        onclick={() => void syncLines()}
      >
        {#if !syncingServer}<Icon name="refresh" size={14} />{/if}
        <span>{syncingServer ? '同步中…' : '同步线路'}</span>
      </Button>
    {/if}
    <Button
      variant="subtle"
      size="sm"
      loading={testingAll}
      disabled={loading || Boolean(syncingServer)}
      onclick={() => void testAll()}
    >
      {#if !testingAll}
        <Icon name="gauge" size={14} />
      {/if}
      <span>{testingAll ? '测试中…' : '测试延迟'}</span>
    </Button>
  {/snippet}

  {#if errText}
    <div class="lp-err">
      <ErrorBanner message={errText} />
    </div>
  {/if}

  {#if loading}
    <div class="lp-loading">
      <Icon name="spinner" size={18} class="spin" />
      <span>加载线路列表…</span>
    </div>
  {:else}
    <div class="lp-list">
      {#each lines as line (line.id)}
        {@const stat = testMap[line.id]}
        {@const cls = stat ? latencyClass(stat.error ? -1 : stat.latencyMs) : 'idle'}
        <div class="lp-row" class:active={line.active}>
          <button
            type="button"
            class="lp-row-main"
            disabled={switchingId === line.id || Boolean(syncingServer)}
            onclick={() => void pickLine(line.id)}
          >
            <div class="lp-row-top">
              <span class="lp-name">{line.name}</span>
              {#if line.primary}
                <Badge size="xs">主线</Badge>
              {/if}
              {#if line.active}
                <Badge tone="accent" size="xs">
                  <Icon name="check" size={11} strokeWidth={2.4} />
                  <span>当前使用</span>
                </Badge>
              {/if}
            </div>
            <div class="lp-addr selectable">{line.address}</div>
          </button>

          <div class="lp-row-right">
            {#if stat}
              <Badge tone={latencyTone(cls)} mono>
                {stat.error ? '连接失败' : `${stat.latencyMs} ms`}
              </Badge>
            {/if}

            {#if !line.primary && !line.active}
              <button
                type="button"
                class="lp-del-btn"
                title="移除线路"
                disabled={Boolean(syncingServer)}
                aria-label={`移除 ${line.name}`}
                onclick={() => void removeLine(line.id)}
              >
                <Icon name="trash" size={14} />
              </button>
            {/if}
          </div>
        </div>
      {/each}
    </div>
  {/if}

  {#if showAddForm}
    <form class="lp-add-form" onsubmit={addLine}>
      <div class="lp-form-grid">
        <Input placeholder="线路名称（如：香港 CMI）" bind:value={newName} />
        <Input
          type="url"
          placeholder="https://line.example.com:8920"
          bind:value={newAddress}
          required
        />
      </div>
      <div class="lp-form-actions">
        <Button variant="subtle" size="sm" onclick={() => (showAddForm = false)}>取消</Button>
        <Button type="submit" variant="primary" size="sm" loading={addBusy}>
          {addBusy ? '保存中…' : '保存线路'}
        </Button>
      </div>
    </form>
  {:else}
    <button type="button" class="lp-add-trigger" disabled={Boolean(syncingServer)} onclick={() => (showAddForm = true)}>
      <Icon name="plus" size={14} strokeWidth={2.2} />
      <span>添加备用线路</span>
    </button>
  {/if}
</Modal>

<style>
  .lp-err {
    margin-bottom: 12px;
  }

  .lp-loading {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    padding: 36px 0;
    color: var(--ink-2);
    font-size: 13px;
    font-weight: 550;
  }

  .lp-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .lp-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 11px 14px;
    border-radius: var(--r-md);
    background: var(--surface-subtle);
    border: 1px solid var(--border-subtle);
    transition:
      border-color var(--dur-fast) var(--ease-out),
      background-color var(--dur-fast) var(--ease-out);
  }

  .lp-row:hover {
    border-color: var(--border-strong);
  }

  .lp-row.active {
    border-color: var(--accent);
    background: var(--accent-soft);
  }

  .lp-row-main {
    flex: 1;
    min-width: 0;
    text-align: left;
  }

  .lp-row-top {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 6px;
  }

  .lp-name {
    font-size: 13.5px;
    font-weight: 650;
    color: var(--ink-1);
  }

  .lp-addr {
    margin-top: 3px;
    font-size: 11.5px;
    font-family: var(--font-mono);
    color: var(--ink-2);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .lp-row-right {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    flex-shrink: 0;
  }

  .lp-del-btn {
    display: inline-grid;
    place-items: center;
    width: 28px;
    height: 28px;
    border-radius: var(--r-sm);
    color: var(--ink-2);
    transition: background-color var(--dur-fast) var(--ease-out), color var(--dur-fast) var(--ease-out);
  }

  .lp-del-btn:hover {
    background: color-mix(in srgb, var(--status-danger) 12%, transparent);
    color: var(--status-danger);
  }

  .lp-add-trigger {
    margin-top: 12px;
    width: 100%;
    height: 38px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    border-radius: var(--r-md);
    border: 1px dashed var(--border-strong);
    color: var(--ink-2);
    font-size: 12.5px;
    font-weight: 600;
    transition: color var(--dur-fast) var(--ease-out), border-color var(--dur-fast) var(--ease-out);
  }

  .lp-add-trigger:hover {
    color: var(--ink-1);
    border-color: var(--accent);
  }

  .lp-add-form {
    margin-top: 12px;
    padding: 12px;
    border-radius: var(--r-md);
    background: var(--surface-subtle);
    border: 1px solid var(--border-subtle);
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .lp-form-grid {
    display: grid;
    grid-template-columns: 160px 1fr;
    gap: 8px;
  }

  .lp-form-actions {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
  }

  @media (max-width: 560px) {
    .lp-form-grid {
      grid-template-columns: 1fr;
    }
  }
</style>
