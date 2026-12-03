<script lang="ts">
  import { Dialog } from 'bits-ui';
  import { emby, errorMessage } from '../../lib/api';
  import { appStore } from '../../lib/stores/app.svelte';
  import Icon from '../ui/Icon.svelte';
  import SegmentedControl from '../ui/SegmentedControl.svelte';

  let open = $derived(appStore.serverEditorState.open);
  let editing = $derived(appStore.serverEditorState.server);

  let name = $state('');
  let address = $state('');
  let username = $state('');
  let password = $state('');
  let imported = $state<{address: string; username: string; token: string; userId?: string} | null>(null);
  let useImport = $derived(imported?.address === address.trim() && imported?.username === username.trim() && !password);
  let showPassword = $state(false);
  let serverType = $state<'emby' | 'jellyfin'>('emby');
  let busy = $state(false);
  let errText = $state('');

  $effect(() => {
    if (open) {
      errText = '';
      showPassword = false;
      imported = null;
      if (editing) {
        name = editing.name;
        address = editing.address;
        username = editing.username;
        password = '';
        serverType = editing.serverType ?? 'emby';
      } else {
        name = '';
        address = '';
        username = '';
        password = '';
        serverType = 'emby';
      }
    }
  });

  async function pasteAndParse() {
    try {
      const text = await navigator.clipboard.readText();
      const hint = await emby.parseServerText(text);
      address = hint.address || address;
      username = hint.username || username;
      password = hint.password || password;
      imported = hint.accessToken ? {address: address.trim(), username: username.trim(), token: hint.accessToken, userId: hint.userId} : null;
      name = hint.name || name;
      serverType = hint.serverType ?? serverType;
    } catch (err) { errText = errorMessage(err); }
  }

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    if (busy) return;
    busy = true;
    errText = '';
    try {
      const saved = await emby.saveServer({ id: editing?.id, name: name.trim(), address: address.trim(), username: username.trim(),
        password, token: useImport ? imported?.token : undefined, userId: useImport ? imported?.userId : undefined, serverType, private: editing?.private ?? false });
      password = '';
      appStore.closeServerEditor();
      await appStore.openServer(saved.id).catch(err => appStore.showToast(errorMessage(err), 'error'));
    } catch (err) {
      errText = errorMessage(err);
    } finally {
      busy = false;
    }
  }
</script>

<Dialog.Root {open} onOpenChange={(next) => { if (!next) appStore.closeServerEditor(); }}>
  <Dialog.Portal>
    <Dialog.Overlay class="donby-dialog-scrim" />
    <Dialog.Content class="donby-dialog">
      <div class="se-head">
        <Dialog.Title class="se-title">{editing ? '编辑服务器' : '添加 Emby / Jellyfin 服务器'}</Dialog.Title>
        <button
          type="button"
          class="toolbar-circle-btn"
          aria-label="关闭窗口"
          onclick={() => appStore.closeServerEditor()}
        >
          <Icon name="x" size={14} />
        </button>
      </div>

      {#if !editing}
        <button type="button" class="se-paste-btn" onclick={() => void pasteAndParse()}>
          <Icon name="clipboard" size={14} />
          <span>从剪贴板智能解析地址与账号</span>
        </button>
      {/if}

      <form class="se-form" onsubmit={submit}>
        <SegmentedControl fullWidth options={[{ value: 'emby', label: 'Emby' }, { value: 'jellyfin', label: 'Jellyfin' }]}
          value={serverType} onchange={v => serverType = v} ariaLabel="服务器类型"/>
        <label class="se-field">
          <span>服务器名称</span>
          <input class="donby-input" type="text" placeholder={'例如：UHDNow / 家庭影库'} bind:value={name} />
        </label>

        <label class="se-field">
          <span>服务器地址</span>
          <input class="donby-input" type="url" placeholder="https://emby.example.com:8920" bind:value={address} required />
        </label>

        <label class="se-field">
          <span>用户名</span>
          <input class="donby-input" type="text" autocomplete="username" placeholder="输入服务器账号" bind:value={username} required={!useImport} />
        </label>

        <div class="se-field">
          <label for="server-password">密码</label>
          <div class="secret">
            <input id="server-password" class="donby-input" type={showPassword ? 'text' : 'password'} autocomplete="current-password"
              placeholder={useImport ? '已导入访问令牌' : editing ? '留空保留当前密码' : '服务器密码'} bind:value={password} />
            <button type="button" aria-label="显示密码" aria-pressed={showPassword} aria-controls="server-password"
              title={showPassword ? '隐藏密码' : '显示密码'} onclick={() => showPassword = !showPassword}>
              <Icon name={showPassword ? 'eye-off' : 'eye'} size={16} />
            </button>
          </div>
        </div>

        {#if errText}
          <div class="error-banner" role="alert">{errText}</div>
        {/if}

        <div class="se-actions">
          <button type="button" class="btn btn-subtle" onclick={() => appStore.closeServerEditor()}>取消</button>
          <button type="submit" class="btn btn-accent" disabled={busy}>
            {#if busy}
              <Icon name="spinner" size={14} class="spin" />
              <span>连接中...</span>
            {:else}
              <span>{editing ? '保存修改' : '添加服务器'}</span>
            {/if}
          </button>
        </div>
      </form>
    </Dialog.Content>
  </Dialog.Portal>
</Dialog.Root>

<style>
  .secret { position: relative; }
  .secret input { padding-right: 42px; }
  .secret input::-ms-reveal { display: none; }
  .secret button {
    position: absolute;
    inset: 4px 5px 4px auto;
    width: 28px;
    display: grid;
    place-items: center;
    border-radius: 50%;
    color: var(--ink-2);
    transition: color var(--dur-fast), background-color var(--dur-fast), transform var(--dur-fast) var(--ease-spring);
  }
  .secret button:hover { background: var(--surface-hover); color: var(--ink-1); }
  .secret button:active { transform: scale(0.95); }
  .secret button:focus-visible { outline: none; box-shadow: inset 0 0 0 1.5px var(--focus-border); }
  @media (forced-colors: active) {
    .secret button:focus-visible { outline: 2px solid Highlight; outline-offset: -2px; }
  }

  .se-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 16px;
  }

  :global(.se-title) {
    font-size: 17px;
    font-weight: 700;
    letter-spacing: -0.025em;
    color: var(--ink-1);
  }
  .se-paste-btn {
    min-height: 30px;
    padding: 0 10px;
    margin-bottom: 16px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    border-radius: var(--radius-pill);
    background: var(--field-bg);
    border: 1px solid var(--border-subtle);
    color: var(--ink-2);
    font-size: 12px;
    font-weight: 550;
    transition: color var(--dur-fast), background-color var(--dur-fast), border-color var(--dur-fast);
  }

  .se-paste-btn:hover {
    color: var(--ink-1);
    background: var(--surface);
    border-color: var(--border-strong);
  }

  .se-form {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .se-field {
    display: flex;
    flex-direction: column;
    gap: 6px;
    font-size: 12px;
    font-weight: 600;
    color: var(--ink-2);
  }
  .se-actions {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    padding-top: 16px;
    margin-top: 2px;
    border-top: 1px solid var(--separator);
  }
</style>
