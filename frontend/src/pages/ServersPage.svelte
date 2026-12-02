<script lang="ts">
  import { tick } from 'svelte';
  import WindowControls from '../components/shell/WindowControls.svelte';
  import Icon from '../components/ui/Icon.svelte';
  import ServerBadge from '../components/ui/ServerBadge.svelte';
  import Switch from '../components/ui/Switch.svelte';
  import { emby, errorMessage, type ServerProfile, type ServerLine, type ServerLineTest } from '../lib/api';
  import { appStore } from '../lib/stores/app.svelte';

  let inspected = $state('');
  let server = $derived(appStore.servers.find((s) => s.id === inspected));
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
  let dialog: HTMLDialogElement;
  let deleting = $state(false);
  let entering = $state('');
  let fastest = $derived(
    results
      .filter((r) => !r.error && r.latencyMs >= 0 && lines.some((l) => l.id === r.id))
      .sort((a, b) => a.latencyMs - b.latencyMs)[0],
  );

  $effect(() => {
    const id = targetId;
    revision;
    if (appStore.linePickerServerId) return;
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
      await appStore.openServer(id);
    } catch (err) {
      appStore.showToast(errorMessage(err), 'error');
    } finally {
      entering = '';
    }
  }

  async function switchTo(id: string, lineId: string) {
    await appStore.switchLine(id, lineId);
    const updated = await emby.listServerLines(id);
    if (inspected === id) lines = updated ?? [];
  }

  async function testAllLines(id: string) {
    if (!id || busy) return;
    busy = true;
    problem = '';
    try {
      const [samples] = await Promise.all([emby.testServerLines(id), lineRequest]);
      if (inspected !== id) return;
      results = samples ?? [];
      measurements[id] = Object.fromEntries(results.map((sample) => [sample.id, sample]));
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

  async function remove() {
    if (!pendingDelete || deleting) return;
    deleting = true;
    try {
      const id = pendingDelete.id;
      await emby.deleteServer(id);
      if (inspected === id) inspected = '';
      dialog.close();
      await appStore.bootstrap();
    } catch (err) {
      appStore.showToast(errorMessage(err), 'error');
    } finally {
      deleting = false;
    }
  }
</script>

<div class="page-shell servers">
  <header class="page-topbar bordered window-drag">
    {#if appStore.sidebarCollapsed}<button class="toolbar-circle-btn" aria-label="展开侧栏" onclick={() => appStore.toggleSidebar()}><Icon name="sidebar" size={16}/></button>{/if}
    <h1 class="page-topbar-title">服务器</h1><span class="page-topbar-spacer"></span><WindowControls/>
  </header>
  {#if appStore.servers.length === 0}
    <div class="servers-body donby-scroll welcome">
      <div class="welcome-inner">
        <div class="welcome-icon"><Icon name="server" size={38} strokeWidth={1.85}/></div>
        <h2>添加你的第一个 Emby / Jellyfin 服务器</h2>
        <p>连接你的媒体库，从这里继续观看。</p>
        <button class="primary add" onclick={() => appStore.openServerEditor()}><Icon name="plus" size={15} strokeWidth={2.2}/>添加服务器</button>
        <small><Icon name="clipboard" size={14}/>添加时可直接粘贴服务器地址或分享文本</small>
      </div>
    </div>
  {:else}
    <div class="servers-body donby-scroll">
      <div class="server-grid">
        {#each appStore.servers as s (s.id)}
          {@const active = appStore.activeServer?.id === s.id}
          {@const sample = measurements[s.id]?.[s.activeLineId || (s.id === inspected ? lines.find(l => l.active)?.id ?? '' : '')]}
          {@const ms = sample?.latencyMs ?? s.latencyMs ?? (active ? appStore.activeLatencyMs : null)}
          <article class="server-card">
            <div class="card-top"><ServerBadge name={s.name} type={s.serverType} size={32}/>
              {#if active}<span class="active"><Icon name="check-circle" size={13} filled/>当前服务器</span>{/if}
              <span class="tools">
                <button class="icon" aria-label={'编辑 ' + s.name} onclick={() => appStore.openServerEditor(s)}><Icon name="edit" size={14}/></button>
                <button class="icon" disabled={busy} aria-label={'删除 ' + s.name} onclick={() => { pendingDelete = s; dialog.showModal(); }}><Icon name="trash" size={14}/></button>
              </span>
            </div>
            <h2>{s.name}</h2><p class="address" title={s.address}>{s.address}</p>
            <div class="metadata"><i class:online={ms != null && ms > 0}></i>{ms != null && ms > 0 ? ms + ' ms' : sample?.error ? '连接失败' : '尚未测试'}<span>{s.activeLineName || ''}</span></div>
            <div class="actions"><button class="primary" disabled={!!entering || busy} onclick={() => enter(s.id)}>进入媒体库</button>
              <button class="quiet" disabled={busy} onclick={() => inspect(s.id)}><Icon name="gauge" size={14}/>延迟测试</button></div>
          </article>
        {/each}
        <button class="dashed" onclick={() => appStore.openServerEditor()}><Icon name="plus" size={22} strokeWidth={1.95}/>添加服务器</button>
      </div>
      {#if server}
        <section class="line-panel" bind:this={panel}>
          <div class="line-head"><div><p>{server.name}</p><h2>服务器线路</h2></div>
            <button class="quiet" disabled={busy} onclick={() => appStore.openLinePicker(inspected)}>管理线路</button>
            <button class="primary" disabled={busy || loading || !lines.length} onclick={() => testAllLines(inspected)}><Icon name="gauge" size={14}/>{busy ? '测试中…' : '一键测延迟'}</button>
          </div>
          <div class="auto"><span>测试后自动切换至最低延迟线路</span><Switch label="自动切换最低延迟线路" checked={autoSwitch} disabled={busy} onchange={v => autoSwitch = v}/></div>
          {#if loading}<p class="notice">正在读取线路…</p>{/if}
          {#if problem}<p class="notice" role="alert">{problem} <button disabled={busy} onclick={() => revision++}>重新读取</button></p>{/if}
          {#each lines as line (line.id)}
            {@const result = results.find(r => r.id === line.id)}
            {@const isActive = line.active || server?.activeLineId === line.id}
            <div class="line">
              <div class="line-name"><strong>{line.name}</strong><small>{line.address}</small></div>
              <div class="metrics">
                {#if result}
                  {#if result.error}<span>{result.error}</span>{/if}
                  <span>延迟 <b>{result.latencyMs >= 0 ? result.latencyMs + ' ms' : '—'}</b></span>
                {:else}<span>{busy ? '测试中…' : '尚未测试'}</span>{/if}
              </div>
              <button class="quiet" disabled={busy || isActive} onclick={() => chooseLine(line)}>{isActive ? '使用中' : fastest?.id === line.id ? '切换最低延迟' : '切换'}</button>
            </div>
          {:else}{#if !loading && !problem}<p class="notice">尚未配置线路</p>{/if}{/each}
        </section>
      {/if}
    </div>
  {/if}
</div>

<dialog bind:this={dialog} onclose={() => pendingDelete = null}
  onkeydown={e => { if (e.key === 'Escape') e.stopPropagation(); }}
  oncancel={e => { if (deleting) e.preventDefault(); }} aria-labelledby="delete-server-title">
  <h2 id="delete-server-title">删除服务器？</h2><p>从此设备移除「{pendingDelete?.name}」的连接。</p>
  <div class="actions"><button class="quiet" disabled={deleting} onclick={() => dialog.close()}>取消</button><button class="primary" disabled={deleting} onclick={remove}>删除服务器</button></div>
</dialog>

<style>
  .servers header {
    height: 52px;
  }
  .welcome {
    flex: 1;
    display: grid;
    place-items: center;
    text-align: center;
    padding: 32px 20px 9vh;
    background: radial-gradient(ellipse at 50% 42%, var(--surface-hover), transparent 55%);
  }
  .welcome-inner {
    display: flex;
    flex-direction: column;
    align-items: center;
  }
  .welcome-icon {
    display: grid;
    place-items: center;
    background: linear-gradient(150deg, var(--surface-strong), var(--glass-bg));
    border: 1px solid var(--glass-border);
    box-shadow:
      inset 0 0.5px 0 #ffffff90,
      var(--glass-shadow);
    backdrop-filter: blur(24px) saturate(180%);
  }
  .welcome-icon {
    width: 84px;
    height: 84px;
    border-radius: 25px;
    margin-bottom: 24px;
  }
  h2 {
    margin: 0;
    letter-spacing: -0.024em;
  }
  .welcome h2 {
    font-size: clamp(20px, 2.35vw, 32px);
    line-height: 1.35;
  }
  p {
    margin: 0;
    color: var(--ink-2);
  }
  .welcome p {
    margin: 10px 0 25px;
    font-size: 14px;
  }
  small {
    color: var(--ink-3);
    font-size: 11.5px;
  }
  .welcome small,
  .primary,
  .quiet,
  .active,
  .metadata,
  .icon,
  .tools,
  .actions,
  .card-top,
  .auto,
  .line-head {
    display: flex;
    align-items: center;
    gap: 7px;
  }
  .welcome small {
    margin-top: 15px;
  }
  .primary,
  .quiet {
    justify-content: center;
    padding: 7px 12px;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 600;
    white-space: nowrap;
  }
  .primary {
    color: var(--canvas);
    background: var(--ink-1);
  }
  .quiet,
  .icon:hover {
    background: var(--surface-hover);
  }
  .primary:hover,
  .quiet:hover {
    filter: brightness(0.91);
  }
  .add {
    padding: 11px 22px;
    font-size: 13.5px;
    box-shadow: var(--glass-shadow);
  }
  .servers-body:not(.welcome) {
    flex: 1;
    min-height: 0;
    overflow: auto;
    padding: 20px 24px 40px;
  }
  .server-grid {
    display: grid;
    gap: 18px;
    grid-template-columns: repeat(auto-fill, minmax(min(248px, 100%), 1fr));
  }
  .server-card,
  .line-panel,
  dialog {
    background: var(--surface);
    color: var(--ink-1);
    border: 1px solid var(--border-subtle);
    box-shadow: var(--card-shadow);
    border-radius: var(--radius-card);
  }
  .server-card {
    padding: 18px;
    min-width: 0;
    transition: transform 200ms var(--ease-spring), box-shadow 200ms var(--ease-out);
  }
  .server-card:hover {
    transform: translateY(-1px);
    box-shadow: var(--glass-shadow-hover);
  }
  .active {
    font-size: 11px;
    color: var(--ink-2);
  }
  .tools {
    margin-left: auto;
    gap: 2px;
  }
  .icon {
    justify-content: center;
    width: 27px;
    height: 27px;
    border-radius: 50%;
    color: var(--ink-2);
  }
  .server-card h2 {
    font-size: 18px;
    margin: 15px 0 3px;
    overflow-wrap: anywhere;
  }
  .address,
  .line-name small {
    display: block;
    font-size: 12px;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .metadata {
    min-height: 32px;
    gap: 6px;
    color: var(--ink-2);
    font-size: 11.5px;
    font-variant-numeric: tabular-nums;
  }
  i {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--ink-3);
  }
  i.online {
    background: var(--success, #439969);
  }
  .actions {
    gap: 8px;
    margin-top: 10px;
    flex-wrap: wrap;
  }
  .dashed {
    border: 1px dashed var(--border-strong);
    border-radius: var(--radius-card);
    min-height: 144px;
    display: grid;
    gap: 9px;
    place-content: center;
    justify-items: center;
    color: var(--ink-2);
    font-size: 13.5px;
    font-weight: 600;
    transition: background-color 180ms var(--ease-out), border-color 180ms var(--ease-out);
  }
  .dashed:hover {
    background: var(--surface-hover);
  }
  .line-panel {
    margin-top: 24px;
    padding: 20px;
    max-width: 1040px;
  }
  .line-head {
    flex-wrap: wrap;
  }
  .line-head div {
    margin-right: auto;
  }
  .line-head p,
  .notice {
    color: var(--ink-2);
    font-size: 12.5px;
    font-weight: 500;
  }
  .line-head h2 {
    font-size: 18px;
    font-weight: 700;
    margin-top: 2px;
  }
  .auto {
    gap: 14px;
    padding: 16px 0;
    font-size: 12.5px;
    font-weight: 600;
  }
  .line {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 12px;
    border-top: 1px solid var(--separator);
    padding: 14px 0;
  }
  .line-name {
    flex: 1 1 150px;
    min-width: 0;
    font-size: 13.5px;
  }
  .metrics {
    display: flex;
    flex-wrap: wrap;
    gap: 12px;
    align-items: center;
    color: var(--ink-2);
    font-size: 12px;
    font-weight: 550;
    font-variant-numeric: tabular-nums;
  }
  .metrics b {
    font-weight: 650;
    color: var(--ink-1);
  }
  dialog {
    margin: auto;
    padding: 24px;
    max-width: min(380px, 92vw);
    background: var(--surface-strong);
  }
  dialog h2 {
    font-size: 18px;
  }
  dialog p {
    margin: 12px 0 20px;
    font-size: 13px;
  }
  dialog .actions {
    justify-content: flex-end;
  }
  dialog::backdrop {
    background: var(--scrim-modal);
    backdrop-filter: blur(4px);
  }
</style>
