<script lang="ts">
  import { Dialog } from 'bits-ui';
  import { emby, errorMessage, type ServerLine, type ServerLineTest } from '../../lib/api';
  import { appStore } from '../../lib/stores/app.svelte';
  import { latencyClass } from '../../lib/utils/format';
  import Icon from '../ui/Icon.svelte';
  import ServerBadge from '../ui/ServerBadge.svelte';

  let open = $derived(Boolean(appStore.linePickerServerId));
  let server = $derived(appStore.servers.find((s) => s.id === appStore.linePickerServerId));

  let lines = $state<ServerLine[]>([]);
  let testMap = $state<Record<string, ServerLineTest>>({});
  let loading = $state(false);
  let testingAll = $state(false);
  let switchingId = $state('');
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
      if (appStore.linePickerServerId === serverId) lines = result ?? [];
    } catch (err) {
      errText = errorMessage(err);
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    const sid = appStore.linePickerServerId;
    if (sid) {
      showAddForm = false;
      testMap = {};
      void loadLines(sid);
    }
  });

  async function testAll() {
    const sid = appStore.linePickerServerId;
    if (!sid || testingAll) return;
    testingAll = true;
    try {
      const results = (await emby.testServerLines(sid)) ?? [];
      const next: Record<string, ServerLineTest> = {};
      for (const r of results) next[r.id] = r;
      if (sid !== appStore.linePickerServerId) return;
      testMap = next;
      const activeId = lines.find(line => line.active)?.id;
      const latencyMs = activeId ? next[activeId]?.latencyMs : undefined;
      if (latencyMs != null) appStore.servers = appStore.servers.map(s => s.id === sid ? { ...s, latencyMs } : s);
    } catch (err) {
      appStore.showToast(errorMessage(err), 'error');
    } finally {
      testingAll = false;
    }
  }

  async function pickLine(lineId: string) {
    const sid = appStore.linePickerServerId;
    if (!sid || switchingId) return;
    switchingId = lineId;
    try {
      await appStore.switchLine(sid, lineId);
      appStore.closeLinePicker();
    } catch (err) { errText = errorMessage(err); } finally {
      switchingId = '';
    }
  }

  async function addLine(e: SubmitEvent) {
    e.preventDefault();
    const sid = appStore.linePickerServerId;
    if (!sid || addBusy || !newAddress.trim()) return;
    addBusy = true;
    errText = '';
    try {
      await emby.saveServerLine(sid, { id: '', name: newName.trim() || '备用线路', address: newAddress.trim() });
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
    const sid = appStore.linePickerServerId;
    if (!sid) return;
    try {
      await emby.deleteServerLine(sid, lineId);
      await loadLines(sid);
    } catch (err) {
      appStore.showToast(errorMessage(err), 'error');
    }
  }
</script>

<Dialog.Root {open} onOpenChange={(next) => { if (!next) appStore.closeLinePicker(); }}>
  <Dialog.Portal>
    <Dialog.Overlay class="donby-dialog-scrim" />
    <Dialog.Content class="donby-dialog wide">
      <div class="lp-head">
        <div class="lp-heading">
          {#if server}
            <ServerBadge name={server.name} type={server.serverType} size={28} />
          {/if}
          <div class="lp-heading-text">
            <Dialog.Title class="lp-title">线路切换与延迟</Dialog.Title>
            {#if server}
              <p class="lp-sub">{server.name} · 共 {lines.length} 条可用线路</p>
            {/if}
          </div>
        </div>
        <div class="lp-head-actions">
          <button type="button" class="btn btn-sm btn-subtle" disabled={testingAll || loading} onclick={() => void testAll()}>
            {#if testingAll}
              <Icon name="spinner" size={13} class="spin" />
              <span>测试中…</span>
            {:else}
              <Icon name="gauge" size={14} />
              <span>测试延迟</span>
            {/if}
          </button>
          <button
            type="button"
            class="toolbar-circle-btn"
            aria-label="关闭窗口"
            onclick={() => appStore.closeLinePicker()}
          >
            <Icon name="x" size={14} />
          </button>
        </div>
      </div>

      {#if errText}
        <div class="error-banner" role="alert">{errText}</div>
      {/if}

      {#if loading}
        <div class="lp-loading">
          <Icon name="spinner" size={20} class="spin" />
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
                disabled={switchingId === line.id}
                onclick={() => void pickLine(line.id)}
              >
                <div class="lp-row-top">
                  <span class="lp-name">{line.name}</span>
                  {#if line.primary}
                    <span class="lp-tag">主线</span>
                  {/if}
                  {#if line.active}
                    <span class="lp-active-badge">
                      <Icon name="check" size={11} strokeWidth={2.4} />
                      <span>当前使用</span>
                    </span>
                  {/if}
                </div>
                <div class="lp-addr selectable">{line.address}</div>
              </button>

              <div class="lp-row-right">
                {#if stat}
                  <div class="lp-stat {cls} tnum">
                    {#if stat.error}
                      <span>连接失败</span>
                    {:else}
                      <span>{stat.latencyMs} ms</span>
                    {/if}
                  </div>
                {/if}

                {#if !line.primary && !line.active}
                  <button
                    type="button"
                    class="lp-del-btn"
                    title="移除线路"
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
            <input class="donby-input" type="text" placeholder={'线路名称（如：香港 CMI）'} bind:value={newName} />
            <input
              class="donby-input"
              type="url"
              placeholder={'https://line.example.com:8920'}
              bind:value={newAddress}
              required
            />
          </div>
          <div class="lp-form-actions">
            <button type="button" class="btn btn-sm btn-subtle" onclick={() => (showAddForm = false)}>取消</button>
            <button type="submit" class="btn btn-sm btn-accent" disabled={addBusy}>
              {addBusy ? '保存中…' : '保存线路'}
            </button>
          </div>
        </form>
      {:else}
        <button type="button" class="lp-add-trigger" onclick={() => (showAddForm = true)}>
          <Icon name="plus" size={14} strokeWidth={2.2} />
          <span>添加备用线路</span>
        </button>
      {/if}
    </Dialog.Content>
  </Dialog.Portal>
</Dialog.Root>

<style>
  .lp-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 16px;
  }

  .lp-heading {
    display: flex;
    align-items: center;
    gap: 10px;
    min-width: 0;
  }

  .lp-heading-text { min-width: 0; }

  :global(.lp-title) {
    font-size: 16px;
    font-weight: 700;
    color: var(--ink-1);
  }

  .lp-sub {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    margin-top: 2px;
    font-size: 12px;
    font-weight: 500;
    color: var(--ink-2);
  }

  .lp-head-actions {
    display: inline-flex;
    align-items: center;
    gap: 8px;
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
    border-radius: 12px;
    background: var(--surface);
    border: 1px solid var(--border-subtle);
    transition: border-color var(--dur-fast) var(--ease-out), background-color var(--dur-fast) var(--ease-out);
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
    gap: 7px;
  }

  .lp-name {
    font-size: 13.5px;
    font-weight: 650;
    color: var(--ink-1);
  }

  .lp-tag {
    padding: 1px 6px;
    border-radius: 5px;
    background: var(--field-bg);
    font-size: 10.5px;
    font-weight: 600;
    color: var(--ink-2);
  }

  .lp-active-badge {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    padding: 2px 7px;
    border-radius: var(--radius-pill);
    background: var(--accent);
    color: var(--accent-fg);
    font-size: 10.5px;
    font-weight: 650;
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

  .lp-stat {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    font-size: 12px;
    font-weight: 700;
  }

  .lp-stat.good {
    color: var(--ink-1);
  }

  .lp-stat.warn {
    color: var(--ink-2);
  }

  .lp-stat.bad {
    color: var(--danger);
  }

  .lp-del-btn {
    display: inline-grid;
    place-items: center;
    width: 28px;
    height: 28px;
    border-radius: 8px;
    color: var(--ink-2);
  }

  .lp-del-btn:hover {
    background: color-mix(in srgb, var(--danger) 12%, transparent);
    color: var(--danger);
  }

  .lp-add-trigger {
    margin-top: 12px;
    width: 100%;
    height: 38px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    border-radius: 10px;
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
    border-radius: 12px;
    background: var(--surface);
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
</style>
