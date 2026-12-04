<script lang="ts">
  import { emby, errorMessage } from '../../lib/api';
  import { sessionStore } from '../../lib/stores/session.svelte';
  import { uiStore } from '../../lib/stores/ui.svelte';
  import Button from '../ui/Button.svelte';
  import ErrorBanner from '../ui/ErrorBanner.svelte';
  import Input from '../ui/Input.svelte';
  import Modal from '../ui/Modal.svelte';
  import ServerBadge from '../ui/ServerBadge.svelte';

  let open = $derived(uiStore.serverEditor.open);
  let editing = $derived(uiStore.serverEditor.server);

  let name = $state('');
  let address = $state('');
  let port = $state('');
  let path = $state('');
  let username = $state('');
  let password = $state('');
  let serverType = $state<'emby' | 'jellyfin'>('emby');
  let busy = $state(false);
  let errText = $state('');

  function splitServerUrl(raw: string): { base: string; port: string; path: string } {
    const trimmed = raw.trim();
    if (!trimmed) return { base: '', port: '', path: '' };
    try {
      const u = new URL(trimmed);
      const base = `${u.protocol}//${u.hostname}`;
      const parsedPort = u.port || '';
      const parsedPath = u.pathname && u.pathname !== '/' ? `${u.pathname}${u.search}` : '';
      return { base, port: parsedPort, path: parsedPath };
    } catch {
      return { base: trimmed, port: '', path: '' };
    }
  }

  function composeServerUrl(rawAddress: string, rawPort: string, rawPath: string): string {
    let addr = rawAddress.trim();
    if (!addr) return '';
    if (!/^[a-zA-Z][a-zA-Z0-9+.-]*:\/\//.test(addr)) {
      addr = `https://${addr}`;
    }
    try {
      const u = new URL(addr);
      const cleanPort = rawPort.trim().replace(/^:/, '');
      if (cleanPort) {
        u.port = cleanPort;
      }
      const cleanPath = rawPath.trim();
      if (cleanPath) {
        const qIndex = cleanPath.indexOf('?');
        const pathname = qIndex >= 0 ? cleanPath.slice(0, qIndex) : cleanPath;
        const search = qIndex >= 0 ? cleanPath.slice(qIndex) : '';
        u.pathname = pathname.startsWith('/') ? pathname : `/${pathname}`;
        if (search) u.search = search;
      }
      let out = u.toString();
      if (u.pathname === '/' && !u.search && !u.hash && out.endsWith('/')) {
        out = out.slice(0, -1);
      }
      return out;
    } catch {
      return addr;
    }
  }

  $effect(() => {
    if (open) {
      errText = '';
      if (editing) {
        const split = splitServerUrl(editing.address);
        name = editing.name;
        address = split.base;
        port = split.port;
        path = split.path;
        username = editing.username;
        password = '';
        serverType = editing.serverType ?? 'emby';
      } else {
        name = '';
        address = '';
        port = '';
        path = '';
        username = '';
        password = '';
        serverType = 'emby';
      }
    }
  });

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    if (busy) return;
    const finalAddress = composeServerUrl(address, port, path);
    if (!finalAddress) {
      errText = '请输入服务器地址';
      return;
    }
    busy = true;
    errText = '';
    try {
      const saved = await emby.saveServer({
        id: editing?.id,
        name: name.trim(),
        address: finalAddress,
        username: username.trim(),
        password,
        serverType,
        private: editing?.private ?? false,
      });
      sessionStore.updateServer(saved);
      password = '';
      uiStore.closeServerEditor();
      await sessionStore
        .openServer(saved.id)
        .catch((err) => uiStore.showToast(errorMessage(err), 'error'));
    } catch (err) {
      errText = errorMessage(err);
    } finally {
      busy = false;
    }
  }
</script>

<Modal
  {open}
  title={editing ? '编辑服务器' : '添加服务器'}
  onOpenChange={(next) => {
    if (!next) uiStore.closeServerEditor();
  }}
>
  <form id="server-editor-form" class="se-form" onsubmit={submit}>
    <div class="se-type-pills" role="radiogroup" aria-label="服务器类型">
      <button
        type="button"
        role="radio"
        aria-checked={serverType === 'emby'}
        class="se-type-pill"
        class:active={serverType === 'emby'}
        onclick={() => (serverType = 'emby')}
      >
        <ServerBadge name="Emby" type="emby" size={16} />
        <span>Emby</span>
      </button>
      <button
        type="button"
        role="radio"
        aria-checked={serverType === 'jellyfin'}
        class="se-type-pill"
        class:active={serverType === 'jellyfin'}
        onclick={() => (serverType = 'jellyfin')}
      >
        <ServerBadge name="Jellyfin" type="jellyfin" size={16} />
        <span>Jellyfin</span>
      </button>
    </div>

    <label class="se-field">
      <span>显示名称</span>
      <Input placeholder="选填（自动获取）" bind:value={name} />
    </label>

    <label class="se-field">
      <span>服务器地址</span>
      <Input type="text" placeholder="例：https://emby.example.com" bind:value={address} required />
    </label>

    <div class="se-row">
      <label class="se-field">
        <span>端口</span>
        <Input placeholder="选填" bind:value={port} />
      </label>
      <label class="se-field">
        <span>路径</span>
        <Input placeholder="选填" bind:value={path} />
      </label>
    </div>

    <label class="se-field">
      <span>用户名</span>
      <Input
        autocomplete="username"
        placeholder="必填"
        bind:value={username}
        required
      />
    </label>

    <div class="se-field">
      <label for="server-password">密码</label>
      <Input
        id="server-password"
        type="password"
        autocomplete="current-password"
        secretToggle
        placeholder={editing ? '留空保留当前密码' : '选填'}
        bind:value={password}
      />
    </div>

    {#if errText}
      <ErrorBanner message={errText} />
    {/if}

    <div class="se-actions">
      <Button variant="subtle" pill onclick={() => uiStore.closeServerEditor()}>取消</Button>
      <Button type="submit" variant="primary" pill loading={busy}>
        {busy ? (editing ? '保存中…' : '登录中…') : editing ? '保存' : '登录'}
      </Button>
    </div>
  </form>
</Modal>

<style>
  .se-form {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .se-type-pills {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
  }

  .se-type-pill {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    height: 38px;
    padding: 0 14px;
    border-radius: var(--r-pill);
    background: var(--field-bg);
    border: 1px solid var(--border-subtle);
    color: var(--ink-2);
    font-size: 13.5px;
    font-weight: 650;
    transition:
      background-color var(--dur-fast) var(--ease-out),
      border-color var(--dur-fast) var(--ease-out),
      color var(--dur-fast) var(--ease-out),
      box-shadow var(--dur-fast) var(--ease-out),
      transform var(--dur-fast) var(--ease-spring);
  }

  .se-type-pill:hover:not(.active) {
    background: var(--surface-hover);
    border-color: var(--border-strong);
    color: var(--ink-1);
  }

  .se-type-pill.active {
    background: var(--accent);
    border-color: transparent;
    color: var(--accent-fg);
    box-shadow: var(--shadow-sm);
  }

  .se-type-pill:active {
    transform: scale(0.98);
  }

  .se-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1.25fr);
    gap: 10px;
  }

  .se-field {
    display: flex;
    flex-direction: column;
    gap: 6px;
    font-size: 12px;
    font-weight: 600;
    color: var(--ink-2);
    min-width: 0;
  }

  .se-actions {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 8px;
    padding-top: 14px;
    margin-top: 2px;
    border-top: 1px solid var(--separator);
  }
</style>
