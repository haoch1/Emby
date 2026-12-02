<script lang="ts">
  import SegmentedControl from '../../components/ui/SegmentedControl.svelte';
  import SelectMenu from '../../components/ui/SelectMenu.svelte';
  import ServerBadge from '../../components/ui/ServerBadge.svelte';
  import { themeStore } from '../../lib/stores/theme.svelte';
  import { appStore } from '../../lib/stores/app.svelte';
  import { emby, errorMessage, type LibraryView, type ThemeMode, type Preferences } from '../../lib/api';
  import { isLibraryHidden, toggleHiddenLibrary } from '../../lib/utils/libraries';
  import PreferenceRow from './PreferenceRow.svelte';
  import ToggleRow from './ToggleRow.svelte';
  import { save } from './preferences';

  const modes: { value: ThemeMode; label: string }[] = [
    { value: 'system', label: '跟随系统' },
    { value: 'light', label: '浅色' },
    { value: 'dark', label: '深色' },
  ];
  const sizes: { value: Preferences['posterScale']; label: string }[] = [
    { value: 'compact', label: '紧凑' },
    { value: 'standard', label: '标准' },
    { value: 'large', label: '大' },
  ];
  let p = $derived(themeStore.prefs);
  let selectedServerId = $state(appStore.activeServer?.id ?? appStore.servers[0]?.id ?? '');
  let selectedServer = $derived(appStore.servers.find((s) => s.id === selectedServerId) ?? null);
  let serverOptions = $derived(appStore.servers.map((s) => ({ value: s.id, label: s.name })));
  let libraries = $state<LibraryView[]>([]);
  let error = $state('');
  let loading = $state(false);
  let retry = $state(0);
  let confirm = $state(false);
  let resetting = $state(false);

  $effect(() => {
    const list = appStore.servers;
    if (!list.length) {
      selectedServerId = '';
      return;
    }
    if (!list.some((s) => s.id === selectedServerId)) {
      selectedServerId = appStore.activeServer?.id ?? list[0].id;
    }
  });

  $effect(() => {
    const serverId = selectedServerId;
    retry;
    let current = true;
    error = '';
    libraries = [];
    loading = !!serverId;
    if (serverId)
      emby
        .getLibraries(serverId)
        .then((list) => {
          if (current) libraries = list ?? [];
        })
        .catch((err) => {
          if (current) error = errorMessage(err);
        })
        .finally(() => {
          if (current) loading = false;
        });
    return () => {
      current = false;
    };
  });

  async function hide(id: string, hidden: boolean) {
    if (!selectedServerId) return;
    await save('hiddenLibraryIds', toggleHiddenLibrary(p.hiddenLibraryIds, selectedServerId, id, hidden));
    if (selectedServerId === appStore.session?.serverId) {
      await appStore.refresh();
    }
  }

  async function reset() {
    resetting = true;
    try {
      await themeStore.reset();
      confirm = false;
      await appStore.refresh();
    } catch (err) {
      appStore.showToast(errorMessage(err), 'error');
    } finally {
      resetting = false;
    }
  }
</script>
<section class="pref-group"><h3>外观</h3><div class="pref-card">
  <PreferenceRow label="外观模式"><SegmentedControl options={modes} value={p.theme} ariaLabel="外观模式" size="s" onchange={v => save('theme',v)}/></PreferenceRow>
  <ToggleRow label="折叠侧栏" checked={p.sidebarCollapsed} onchange={v => save('sidebarCollapsed',v)}/>
</div></section>
<section class="pref-group"><h3>首页与海报</h3><div class="pref-card">
  <ToggleRow label="首页轮播" checked={p.showCarousel} onchange={v => save('showCarousel',v)}/>
  <ToggleRow label="评分徽标" checked={p.showRatingBadges} onchange={v => save('showRatingBadges',v)}/>
  <ToggleRow label="未播角标" checked={p.showUnplayedBadges} onchange={v => save('showUnplayedBadges',v)}/>
  <PreferenceRow label="海报尺寸"><SegmentedControl options={sizes} value={p.posterScale} ariaLabel="海报尺寸" size="s" onchange={v => save('posterScale',v)}/></PreferenceRow>
</div></section>
<section class="pref-group">
  <div class="group-head">
    <h3>隐藏媒体库</h3>
    {#if serverOptions.length > 1}
      <SelectMenu
        size="s"
        width="168px"
        options={serverOptions}
        value={selectedServerId}
        onchange={(v) => (selectedServerId = v)}
        ariaLabel="选择服务器"
      />
    {:else if selectedServer}
      <span class="server-chip">
        <ServerBadge name={selectedServer.name} type={selectedServer.serverType} size={14} />
        <span>{selectedServer.name}</span>
      </span>
    {/if}
  </div>
  <div class="pref-card">
    {#each libraries as lib (lib.id)}
      <ToggleRow
        label={lib.name}
        checked={isLibraryHidden(p.hiddenLibraryIds, selectedServerId, lib.id)}
        onchange={(v) => hide(lib.id, v)}
      />
    {:else}
      <p class="pref-note">
        {error || (loading ? '正在读取媒体库…' : selectedServerId ? '此服务器暂无媒体库。' : '连接服务器后，可按服务器独立隐藏首页上的媒体库。')}
        {#if error}<button class="pref-button" onclick={() => retry++}>重试</button>{/if}
      </p>
    {/each}
  </div>
</section>
<section class="pref-group"><div class="pref-card">
  <PreferenceRow label="恢复默认设置" detail={confirm ? '所有分类的偏好将恢复为初始值。' : ''}>
    {#if confirm}<div class="reset-actions">
      <button class="pref-button" disabled={resetting} onclick={() => confirm = false}>取消</button>
      <button class="pref-button primary" disabled={resetting} onclick={reset}>确认恢复</button>
    </div>
    {:else}<button class="pref-button" onclick={() => confirm = true}>恢复默认设置…</button>{/if}
  </PreferenceRow>
</div></section>
<style>
  .group-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 0 4px;
  }
  .group-head h3 {
    margin: 0;
    color: var(--ink-2);
    font-size: 12.5px;
    line-height: 1.5;
    font-weight: 600;
  }
  .server-chip {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    max-width: 220px;
    padding: 3px 9px 3px 6px;
    border-radius: 999px;
    background: var(--surface);
    border: 1px solid var(--border-subtle);
    color: var(--ink-2);
    font-size: 12px;
    font-weight: 600;
  }
  .server-chip span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .reset-actions { display: flex; justify-content: flex-end; flex-wrap: wrap; gap: 8px; }
</style>
