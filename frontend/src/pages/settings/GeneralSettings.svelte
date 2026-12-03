<script lang="ts">
  import {
    emby,
    errorMessage,
    type LibraryView,
    type Preferences,
    type ThemeMode,
  } from '../../lib/api';
  import { preferencesStore } from '../../lib/stores/preferences.svelte';
  import { sessionStore } from '../../lib/stores/session.svelte';
  import { uiStore } from '../../lib/stores/ui.svelte';
  import { isLibraryHidden, toggleHiddenLibrary } from '../../lib/utils/libraries';
  import Button from '../../components/ui/Button.svelte';
  import SegmentedControl from '../../components/ui/SegmentedControl.svelte';
  import SelectMenu from '../../components/ui/SelectMenu.svelte';
  import ServerBadge from '../../components/ui/ServerBadge.svelte';
  import SettingsRow from './SettingsRow.svelte';
  import SettingsSection from './SettingsSection.svelte';
  import ToggleRow from './ToggleRow.svelte';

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

  let p = $derived(preferencesStore.prefs);
  let selectedServerId = $state(
    sessionStore.activeServer?.id ?? sessionStore.servers[0]?.id ?? '',
  );
  let selectedServer = $derived(
    sessionStore.servers.find((s) => s.id === selectedServerId) ?? null,
  );
  let serverOptions = $derived(
    sessionStore.servers.map((s) => ({ value: s.id, label: s.name })),
  );
  let libraries = $state<LibraryView[]>([]);
  let error = $state('');
  let loading = $state(false);
  let retry = $state(0);
  let confirm = $state(false);
  let resetting = $state(false);

  function save<K extends keyof Preferences>(key: K, value: Preferences[K]) {
    return preferencesStore
      .set(key, value)
      .catch((err) => uiStore.showToast(errorMessage(err), 'error'));
  }

  $effect(() => {
    const list = sessionStore.servers;
    if (!list.length) {
      selectedServerId = '';
      return;
    }
    if (!list.some((s) => s.id === selectedServerId)) {
      selectedServerId = sessionStore.activeServer?.id ?? list[0].id;
    }
  });

  $effect(() => {
    const serverId = selectedServerId;
    void retry;
    let current = true;
    error = '';
    libraries = [];
    loading = Boolean(serverId);
    if (serverId) {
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
    }
    return () => {
      current = false;
    };
  });

  async function hide(id: string, hidden: boolean) {
    if (!selectedServerId) return;
    await save(
      'hiddenLibraryIds',
      toggleHiddenLibrary(p.hiddenLibraryIds, selectedServerId, id, hidden),
    );
    if (selectedServerId === sessionStore.session?.serverId) {
      await sessionStore.refresh();
    }
  }

  async function reset() {
    resetting = true;
    try {
      await preferencesStore.reset();
      confirm = false;
      await sessionStore.refresh();
    } catch (err) {
      uiStore.showToast(errorMessage(err), 'error');
    } finally {
      resetting = false;
    }
  }
</script>

<SettingsSection title="外观">
  <SettingsRow label="外观模式">
    <SegmentedControl
      options={modes}
      value={p.theme}
      ariaLabel="外观模式"
      size="s"
      onchange={(v) => void save('theme', v)}
    />
  </SettingsRow>
  <ToggleRow
    label="折叠侧栏"
    checked={p.sidebarCollapsed}
    onchange={(v) => void save('sidebarCollapsed', v)}
  />
</SettingsSection>

<SettingsSection title="首页与海报">
  <ToggleRow
    label="首页轮播"
    checked={p.showCarousel}
    onchange={(v) => void save('showCarousel', v)}
  />
  <ToggleRow
    label="评分徽标"
    checked={p.showRatingBadges}
    onchange={(v) => void save('showRatingBadges', v)}
  />
  <ToggleRow
    label="未播角标"
    checked={p.showUnplayedBadges}
    onchange={(v) => void save('showUnplayedBadges', v)}
  />
  <SettingsRow label="海报尺寸">
    <SegmentedControl
      options={sizes}
      value={p.posterScale}
      ariaLabel="海报尺寸"
      size="s"
      onchange={(v) => void save('posterScale', v)}
    />
  </SettingsRow>
</SettingsSection>

<SettingsSection title="隐藏媒体库">
  {#snippet headerAside()}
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
  {/snippet}

  {#each libraries as lib (lib.id)}
    <ToggleRow
      label={lib.name}
      checked={isLibraryHidden(p.hiddenLibraryIds, selectedServerId, lib.id)}
      onchange={(v) => void hide(lib.id, v)}
    />
  {:else}
    <p class="row-note">
      <span>
        {error ||
          (loading
            ? '正在读取媒体库…'
            : selectedServerId
              ? '此服务器暂无媒体库'
              : '连接服务器后，可按服务器独立隐藏首页上的媒体库')}
      </span>
      {#if error}
        <Button variant="subtle" size="sm" pill onclick={() => retry++}>重试</Button>
      {/if}
    </p>
  {/each}
</SettingsSection>

<SettingsSection>
  <SettingsRow
    label="恢复默认设置"
    detail={confirm ? '所有分类的偏好将恢复为初始值' : ''}
  >
    {#if confirm}
      <div class="reset-actions">
        <Button variant="subtle" size="sm" pill disabled={resetting} onclick={() => (confirm = false)}>
          取消
        </Button>
        <Button variant="primary" size="sm" pill loading={resetting} onclick={() => void reset()}>
          确认恢复
        </Button>
      </div>
    {:else}
      <Button variant="subtle" size="sm" pill onclick={() => (confirm = true)}>恢复默认设置…</Button>
    {/if}
  </SettingsRow>
</SettingsSection>

<style>
  .server-chip {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    max-width: 220px;
    padding: 3px 9px 3px 6px;
    border-radius: var(--r-pill);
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

  .row-note {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 12px 16px;
    font-size: 12.5px;
    color: var(--ink-2);
    overflow-wrap: anywhere;
  }

  .reset-actions {
    display: flex;
    justify-content: flex-end;
    flex-wrap: wrap;
    gap: 8px;
  }
</style>
