<script module lang="ts">
  import { emby, errorMessage, isDemoMode, isWailsRuntime, type UpdateStatus } from '../../lib/api';
  import { appStore } from '../../lib/stores/app.svelte';
  import { playerStore } from '../../lib/stores/player.svelte';
  import { themeStore } from '../../lib/stores/theme.svelte';

  const initial: UpdateStatus = {
    state: 'idle',
    currentVersion: '1.0.0',
    latestVersion: '',
    releaseNotes: '',
    percent: 0,
  };
  let generation = 0;
  let cancelling = $state(false);

  async function cancelDownload() {
    if (cancelling) return;
    const id = generation;
    cancelling = true;
    try {
      const status = await emby.cancelUpdate();
      if (id === generation && status.state !== 'downloading') {
        generation++;
        appStore.updateStatus = status;
      }
    } catch (err) {
      appStore.showToast(errorMessage(err), 'error');
    } finally {
      cancelling = false;
    }
  }

  async function runUpdate(action: 'check' | 'download') {
    const id = ++generation;
    const previous = appStore.updateStatus ?? initial;
    let stop: (() => void) | undefined;
    try {
      if (action === 'download') {
        appStore.updateStatus = { ...previous, state: 'downloading', percent: 0, error: '' };
        if (isWailsRuntime()) {
          const { Events, Updater } = await import('@wailsio/runtime');
          if (generation !== id) return;
          stop = Events.On(Updater.Events.DownloadProgress, (event) => {
            const p = event.data as { written: number; total: number };
            if (generation === id && p?.total > 0)
              appStore.updateStatus = {
                ...previous,
                state: 'downloading',
                percent: Math.min(99, Math.floor((100 * p.written) / p.total)),
              };
          });
        }
      } else if (action === 'check') appStore.updateStatus = { ...previous, state: 'checking', error: '' };
      const next = action === 'check' ? await emby.checkForUpdates() : await emby.downloadUpdate();
      if (generation === id) appStore.updateStatus = next;
    } catch (err) {
      if (generation === id)
        appStore.updateStatus = { ...previous, state: 'error', error: errorMessage(err) };
    } finally {
      stop?.();
    }
  }
</script>
<script lang="ts">
  import appIcon from '../../../../assets/emby.png';
  import PreferenceRow from './PreferenceRow.svelte';
  let status = $derived(appStore.updateStatus ?? initial);
  let caps = $derived(playerStore.capabilities);
  let restarting = $state(false);
  async function restart() {
    restarting = true;
    try {
      await emby.applyUpdateAndRestart();
    } catch (err) {
      appStore.showToast(errorMessage(err), 'error');
    } finally {
      restarting = false;
    }
  }
  function version(v: string) {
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

<div class="pref-card about-hero">
  <img src={appIcon} alt="" width="72" height="72" />
  <h3>Emby</h3>
  <p>v{version(status.currentVersion || '1.0.0')}</p>
</div>

<section class="pref-group">
  <h3>软件更新</h3>
  <div class="pref-card">
    <PreferenceRow
      label="版本更新"
      detail={status.state === 'ready'
        ? '更新包已校验完成，重启后生效。'
        : status.state === 'upToDate'
          ? '当前已为最新版本。'
          : status.state === 'available'
            ? '发现新版本 v' + version(status.latestVersion)
            : '安装前执行 Ed25519 签名与哈希校验。'}
    >
      {#if status.state === 'ready'}
        <button class="pref-button primary" disabled={restarting} onclick={restart}>安装并重启</button>
      {:else if status.state === 'available'}
        <button class="pref-button primary" onclick={() => runUpdate('download')}>下载更新</button>
      {:else if status.state === 'downloading'}
        <button class="pref-button" disabled={cancelling} onclick={cancelDownload}>取消下载</button>
      {:else}
        <button class="pref-button" disabled={status.state === 'checking'} onclick={() => runUpdate('check')}>
          {status.state === 'checking' ? '正在检查…' : '检查更新'}
        </button>
      {/if}
    </PreferenceRow>
    {#if status.state === 'downloading'}
      <div class="download" role="status">
        <progress aria-label="更新下载进度" value={status.percent} max="100"></progress>
        <span>{status.percent}%</span>
      </div>
    {/if}
    {#if status.error}<p class="pref-note" role="alert">{status.error}</p>{/if}
    {#if status.releaseNotes && ['ready', 'available', 'downloading'].includes(status.state)}
      <details><summary>更新说明</summary><p>{status.releaseNotes}</p></details>
    {/if}
  </div>
</section>

<section class="pref-group">
  <h3>快捷键</h3>
  <div class="pref-card">
    {#each shortcuts as [label, keys]}
      <PreferenceRow {label}>
        {#each keys as key}<kbd>{key}</kbd>{/each}
      </PreferenceRow>
    {/each}
  </div>
</section>

<section class="pref-group">
  <h3>运行环境</h3>
  <div class="pref-card">
    <PreferenceRow label="播放内核" detail="DirectComposition 单窗口原生合成">
      <span class="env-val">
        {caps?.libmpvAvailable
          ? 'libmpv' + (caps.libmpvVersion ? ' v' + caps.libmpvVersion : '')
          : isDemoMode
            ? '演示预览模式'
            : '未就绪'}
      </span>
    </PreferenceRow>
    <PreferenceRow label="硬件解码">
      <span class="env-val">{themeStore.prefs.hardwareDecode ? '已启用 (D3D11VA)' : '软件解码'}</span>
    </PreferenceRow>
    <PreferenceRow label="数据目录" detail="便携目录 data/（不可写时回退至 %APPDATA%\Emby）">
      <button
        class="pref-button"
        onclick={() => emby.openDataDir().catch((err) => appStore.showToast(errorMessage(err), 'error'))}
      >
        打开目录
      </button>
    </PreferenceRow>
  </div>
</section>

<style>
  .about-hero {
    display: grid;
    justify-items: center;
    gap: 5px;
    padding: 24px 16px;
  }
  .about-hero img {
    border-radius: 22%;
    margin-bottom: 6px;
    box-shadow: var(--glass-shadow);
  }
  .about-hero h3 {
    font-size: 22px;
    font-weight: 700;
    letter-spacing: -0.025em;
  }
  .about-hero p,
  .download,
  details {
    color: var(--ink-2);
    font-size: 12.5px;
    font-weight: 550;
  }
  .env-val {
    font-size: 12.5px;
    font-weight: 600;
    color: var(--ink-2);
    font-variant-numeric: tabular-nums;
  }
  kbd {
    background: var(--field-bg);
    color: var(--ink-1);
    padding: 2px 7px;
    border: 1px solid var(--border-subtle);
    border-bottom-width: 2px;
    border-radius: 5px;
    font: 600 11px var(--font-mono, monospace);
  }
  .download {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 0 16px 14px;
    font-variant-numeric: tabular-nums;
  }
  progress {
    flex: 1;
    height: 5px;
    accent-color: var(--ink-1);
  }
  details {
    border-top: 1px solid var(--separator);
    padding: 10px 16px;
  }
  summary {
    width: fit-content;
    padding: 2px 4px;
    border-radius: 5px;
    cursor: pointer;
  }
  details p {
    white-space: pre-wrap;
    margin: 8px 0;
  }
</style>
