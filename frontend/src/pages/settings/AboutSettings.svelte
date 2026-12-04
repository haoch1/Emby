<script lang="ts">
  import { onMount } from 'svelte';
  import appIcon from '../../../../assets/emby.png';
  import { emby, errorMessage, isDemoMode } from '../../lib/api';
  import { playerStore } from '../../lib/stores/player.svelte';
  import { preferencesStore } from '../../lib/stores/preferences.svelte';
  import { uiStore } from '../../lib/stores/ui.svelte';
  import { updaterStore } from '../../lib/stores/updater.svelte';
  import Button from '../../components/ui/Button.svelte';
  import SettingsRow from './SettingsRow.svelte';
  import SettingsSection from './SettingsSection.svelte';

  let status = $derived(updaterStore.status);
  let caps = $derived(playerStore.capabilities);
  onMount(() => { void updaterStore.load(); });

  function versionLabel(v: string) {
    return v.replace(/^v/i, '');
  }

  const shortcuts = [
    ['播放 / 暂停', ['Space']],
    ['快退 / 快进', ['←', '→']],
    ['调低 / 调高音量', ['↓', '↑']],
    ['弹幕开关', ['D']],
    ['媒体遥测', ['I']],
    ['切换全屏', ['F']],
    ['返回 / 退出播放', ['Esc']],
  ] as const;
</script>

<section class="about-hero">
  <img src={appIcon} alt="" width="72" height="72" />
  <h3>Emby</h3>
  {#if status.currentVersion}<p class="tnum">v{versionLabel(status.currentVersion)}</p>{/if}
</section>

<SettingsSection title="软件更新">
  <SettingsRow
    label="版本更新"
    detail={status.state === 'ready'
      ? '更新包已校验完成，重启后生效'
      : status.state === 'upToDate'
        ? '当前已为最新版本'
        : status.state === 'available'
          ? '发现新版本 v' + versionLabel(status.latestVersion)
          : ''}
  >
    {#if status.state === 'ready'}
      <Button
        variant="primary"
        size="sm"
        pill
        loading={updaterStore.restarting}
        onclick={() => void updaterStore.applyAndRestart()}
      >
        安装并重启
      </Button>
    {:else if status.state === 'available'}
      <Button variant="primary" size="sm" pill onclick={() => void updaterStore.download()}>
        下载更新
      </Button>
    {:else if status.state === 'downloading'}
      <Button
        variant="subtle"
        size="sm"
        pill
        disabled={updaterStore.cancelling}
        onclick={() => void updaterStore.cancel()}
      >
        取消下载
      </Button>
    {:else}
      <Button
        variant="subtle"
        size="sm"
        pill
        loading={status.state === 'checking'}
        onclick={() => void updaterStore.check()}
      >
        {status.state === 'checking' ? '正在检查…' : '检查更新'}
      </Button>
    {/if}
  </SettingsRow>

  {#if status.state === 'downloading'}
    <div class="download" role="status">
      <progress aria-label="更新下载进度" value={status.percent} max="100"></progress>
      <span class="tnum">{status.percent}%</span>
    </div>
  {/if}

  {#if status.error}
    <p class="update-err" role="alert">{status.error}</p>
  {/if}

  {#if status.releaseNotes && ['ready', 'available', 'downloading'].includes(status.state)}
    <details>
      <summary>更新说明</summary>
      <p>{status.releaseNotes}</p>
    </details>
  {/if}
</SettingsSection>

<SettingsSection title="快捷键">
  {#each shortcuts as [label, keys]}
    <SettingsRow {label}>
      {#each keys as key}
        <kbd>{key}</kbd>
      {/each}
    </SettingsRow>
  {/each}
</SettingsSection>

<SettingsSection title="运行环境">
  <SettingsRow label="播放内核">
    <span class="env-val tnum">
      {caps?.libmpvAvailable
        ? 'libmpv' + (caps.libmpvVersion ? ' v' + caps.libmpvVersion : '')
        : isDemoMode
          ? '演示预览模式'
          : '未就绪'}
    </span>
  </SettingsRow>
  <SettingsRow label="硬件解码">
    <span class="env-val">{preferencesStore.prefs.hardwareDecode ? '已启用 (D3D11VA)' : '软件解码'}</span>
  </SettingsRow>
  <SettingsRow label="数据目录">
    <Button
      variant="subtle"
      size="sm"
      pill
      onclick={() =>
        void emby.openDataDir().catch((err) => uiStore.showToast(errorMessage(err), 'error'))}
    >
      打开目录
    </Button>
  </SettingsRow>
</SettingsSection>

<style>
  .about-hero {
    display: grid;
    justify-items: center;
    gap: 5px;
    padding: 24px 16px;
    border-radius: var(--r-lg);
    background: var(--surface);
    border: 1px solid var(--border-subtle);
    box-shadow: var(--shadow-xs);
  }

  .about-hero img {
    border-radius: 22%;
    margin-bottom: 6px;
    box-shadow: var(--shadow-sm);
  }

  .about-hero h3 {
    font-family: var(--font-display);
    font-size: 22px;
    font-weight: 750;
    letter-spacing: -0.025em;
  }

  .about-hero p {
    color: var(--ink-2);
    font-size: 13px;
    font-weight: 600;
  }

  .env-val {
    font-size: 12.5px;
    font-weight: 600;
    color: var(--ink-2);
  }

  kbd {
    background: var(--field-bg);
    color: var(--ink-1);
    padding: 2px 7px;
    border: 1px solid var(--border-subtle);
    border-bottom-width: 2px;
    border-radius: var(--r-sm);
    font: 600 11px var(--font-mono);
  }

  .download {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 0 16px 14px;
    color: var(--ink-2);
    font-size: 12.5px;
    font-weight: 550;
  }

  progress {
    flex: 1;
    height: 5px;
    accent-color: var(--accent);
  }

  .update-err {
    padding: 10px 16px;
    border-top: 1px solid var(--separator);
    font-size: 12.5px;
    color: var(--status-danger);
    overflow-wrap: anywhere;
  }

  details {
    border-top: 1px solid var(--separator);
    padding: 10px 16px;
    color: var(--ink-2);
    font-size: 12.5px;
  }

  summary {
    width: fit-content;
    padding: 2px 4px;
    border-radius: var(--r-sm);
    font-weight: 600;
    cursor: pointer;
  }

  details p {
    white-space: pre-wrap;
    margin: 8px 0;
  }
</style>
