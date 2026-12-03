<script lang="ts">
  import { tick } from 'svelte';
  import { emby, errorMessage, type ServerProfile } from '../../lib/api';
  import { preferencesStore } from '../../lib/stores/preferences.svelte';
  import { sessionStore } from '../../lib/stores/session.svelte';
  import { uiStore } from '../../lib/stores/ui.svelte';
  import ConfirmDialog from '../ui/ConfirmDialog.svelte';
  import Icon from '../ui/Icon.svelte';
  import ServerBadge from '../ui/ServerBadge.svelte';

  let {
    inPopover = false,
    onSelect,
    onDelete,
  }: {
    inPopover?: boolean;
    onSelect?: () => void;
    onDelete?: (server: ServerProfile) => void;
  } = $props();

  let gearOpen = $state(false);
  let gearSub = $state<'sort' | 'mode' | null>(null);
  let gearBtnEl = $state<HTMLButtonElement | null>(null);
  let gearMenuEl = $state<HTMLDivElement | null>(null);
  let gearPos = $state({ left: 0, top: 0 });
  let subPos = $state({ left: 0, top: 0 });
  let sortItemEl = $state<HTMLButtonElement | null>(null);
  let modeItemEl = $state<HTMLButtonElement | null>(null);

  let menuServerId = $state<string | null>(null);
  let menuPos = $state({ left: 0, top: 0 });
  let rowMenuEl = $state<HTMLDivElement | null>(null);
  let busyId = $state('');

  let pendingDelete = $state<ServerProfile | null>(null);
  let confirmOpen = $state(false);
  let deleting = $state(false);

  let visibleServers = $derived.by(() => {
    const base = preferencesStore.showPrivateServers
      ? sessionStore.servers
      : sessionStore.servers.filter((s) => !s.private);
    if (preferencesStore.serverSortMode === 'lastWatched') {
      const map = preferencesStore.serverLastUsedAt;
      return [...base].sort((a, b) => (map[b.id] ?? 0) - (map[a.id] ?? 0));
    }
    return base;
  });

  let menuServer = $derived(
    menuServerId ? sessionStore.servers.find((s) => s.id === menuServerId) ?? null : null,
  );

  let isNarrow = $state(typeof window !== 'undefined' ? window.innerWidth < 640 : false);

  function updateNarrow() {
    if (typeof window !== 'undefined') {
      isNarrow = window.innerWidth < 640;
    }
  }

  function portalToBody(node: HTMLElement) {
    if (typeof document !== 'undefined') {
      document.body.appendChild(node);
    }
    return {
      destroy() {
        node.remove();
      },
    };
  }

  function formatLastWatched(ts?: number): string {
    if (!ts || !Number.isFinite(ts) || ts <= 0) return '尚未观看';
    const diffSec = Math.max(0, Math.floor((Date.now() - ts) / 1000));
    if (diffSec < 60) return '刚刚看过';
    const mins = Math.floor(diffSec / 60);
    if (mins < 60) return `${mins} 分钟前看过`;
    const hours = Math.floor(mins / 60);
    if (hours < 24) return `${hours} 小时前看过`;
    const days = Math.floor(hours / 24);
    if (days === 1) return '昨天看过';
    if (days < 365) return `${days} 天前看过`;
    return `${Math.floor(days / 365)} 年前看过`;
  }

  function clampMenuPos(
    anchorRect: DOMRect,
    menuW: number,
    menuH: number,
    preferRight = true,
  ): { left: number; top: number } {
    const vw = window.innerWidth;
    const vh = window.innerHeight;
    const pad = 10;
    let left = preferRight ? anchorRect.right + 8 : anchorRect.left;
    if (left + menuW > vw - pad) {
      left = Math.max(pad, anchorRect.left - menuW - 8);
    }
    if (left < pad) left = pad;
    let top = anchorRect.top;
    if (top + menuH > vh - pad) {
      top = Math.max(pad, vh - menuH - pad);
    }
    if (top < pad) top = pad;
    return { left, top };
  }

  async function toggleGear() {
    updateNarrow();
    menuServerId = null;
    if (gearOpen) {
      gearOpen = false;
      gearSub = null;
      return;
    }
    gearSub = null;
    if (gearBtnEl) {
      const rect = gearBtnEl.getBoundingClientRect();
      gearPos = isNarrow
        ? {
            left: Math.max(10, Math.min(rect.right - 210, window.innerWidth - 220)),
            top: Math.min(rect.bottom + 8, window.innerHeight - 230),
          }
        : clampMenuPos(rect, 212, 200, true);
    }
    gearOpen = true;
    await tick();
    if (gearMenuEl && gearBtnEl) {
      const menuRect = gearMenuEl.getBoundingClientRect();
      const btnRect = gearBtnEl.getBoundingClientRect();
      gearPos = isNarrow
        ? {
            left: Math.max(10, Math.min(btnRect.right - menuRect.width, window.innerWidth - menuRect.width - 10)),
            top: Math.max(10, Math.min(btnRect.bottom + 8, window.innerHeight - menuRect.height - 10)),
          }
        : clampMenuPos(btnRect, menuRect.width, menuRect.height, true);
    }
  }

  function openGearSub(kind: 'sort' | 'mode', el: HTMLButtonElement | null) {
    updateNarrow();
    if (isNarrow) {
      gearSub = gearSub === kind ? null : kind;
      return;
    }
    gearSub = kind;
    if (el) {
      const rect = el.getBoundingClientRect();
      subPos = clampMenuPos(rect, 176, 92, true);
    }
  }

  async function openRowMenu(event: MouseEvent, server: ServerProfile) {
    event.stopPropagation();
    updateNarrow();
    gearOpen = false;
    gearSub = null;
    if (menuServerId === server.id) {
      menuServerId = null;
      return;
    }
    const trigger = event.currentTarget as HTMLElement;
    const rect = trigger.getBoundingClientRect();
    menuPos = clampMenuPos(rect, 178, 280, true);
    menuServerId = server.id;
    await tick();
    if (rowMenuEl) {
      const menuRect = rowMenuEl.getBoundingClientRect();
      menuPos = clampMenuPos(rect, menuRect.width, menuRect.height, true);
    }
  }

  function closeMenus() {
    gearOpen = false;
    gearSub = null;
    menuServerId = null;
  }

  function handleWindowPointerDown(event: PointerEvent) {
    const target = event.target as Element | null;
    if (!target) return;
    if (target.closest('[data-server-panel-portal]') || target.closest('[data-server-panel-trigger]')) {
      return;
    }
    closeMenus();
  }

  function handleWindowKeydown(event: KeyboardEvent) {
    if (event.key === 'Escape' && (gearOpen || menuServerId)) {
      event.stopPropagation();
      closeMenus();
    }
  }

  async function selectServer(server: ServerProfile) {
    closeMenus();
    preferencesStore.touchServerUsed(server.id);
    onSelect?.();
    try {
      await sessionStore.openServer(server.id);
    } catch (err) {
      uiStore.showToast(errorMessage(err), 'error');
    }
  }

  async function togglePrivate(server: ServerProfile) {
    if (busyId) return;
    busyId = server.id;
    closeMenus();
    try {
      const updated = await emby.saveServer({
        id: server.id,
        name: server.name,
        address: server.address,
        username: server.username,
        password: undefined,
        serverType: server.serverType ?? 'emby',
        private: !server.private,
      });
      sessionStore.servers = sessionStore.servers.map((s) =>
        s.id === updated.id ? updated : s,
      );
    } catch (err) {
      uiStore.showToast(errorMessage(err), 'error');
    } finally {
      busyId = '';
    }
  }

  function requestDelete(server: ServerProfile) {
    closeMenus();
    if (onDelete) {
      onDelete(server);
      return;
    }
    pendingDelete = server;
    confirmOpen = true;
  }

  async function confirmDelete() {
    if (!pendingDelete || deleting) return;
    deleting = true;
    try {
      const id = pendingDelete.id;
      await emby.deleteServer(id);
      confirmOpen = false;
      pendingDelete = null;
      await sessionStore.bootstrap();
    } catch (err) {
      uiStore.showToast(errorMessage(err), 'error');
    } finally {
      deleting = false;
    }
  }
</script>

<svelte:window onpointerdown={handleWindowPointerDown} onkeydown={handleWindowKeydown} />

<div class="sp-root" class:in-popover={inPopover}>
  <div class="sp-head">
    <h2 class="sp-title">服务器</h2>
    <button
      bind:this={gearBtnEl}
      type="button"
      class="sp-gear-btn"
      class:open={gearOpen}
      data-server-panel-trigger
      aria-label="服务器列表设置"
      aria-expanded={gearOpen}
      title="服务器列表设置"
      onclick={toggleGear}
    >
      <Icon name="settings" size={15} />
    </button>
  </div>

  <div class="sp-list app-scroll" role="list" aria-label="服务器列表">
    {#if visibleServers.length}
      {#each visibleServers as server (server.id)}
        {@const active = sessionStore.activeServer?.id === server.id}
        {@const menuActive = menuServerId === server.id}
        <div class="sp-row" class:active class:menu-open={menuActive} role="listitem">
          <button
            type="button"
            class="sp-row-main"
            aria-current={active ? 'page' : undefined}
            onclick={() => void selectServer(server)}
          >
            <ServerBadge name={server.name} type={server.serverType} size={24} />
            <span class="sp-row-text">
              <span class="sp-row-name-line">
                <span class="sp-row-name">{server.name}</span>
                {#if server.private}
                  <span class="sp-private-tag" title="私密服务器">
                    <Icon name="lock" size={11} />
                  </span>
                {/if}
              </span>
              {#if !preferencesStore.hideServerLastWatched}
                <span class="sp-row-sub">
                  {formatLastWatched(preferencesStore.serverLastUsedAt[server.id])}
                </span>
              {/if}
            </span>
          </button>

          <button
            type="button"
            class="sp-row-dots"
            data-server-panel-trigger
            aria-label={`操作 ${server.name}`}
            aria-expanded={menuActive}
            disabled={busyId === server.id}
            onclick={(e) => void openRowMenu(e, server)}
          >
            <Icon name="dots" size={15} />
          </button>
        </div>
      {/each}
    {:else if sessionStore.servers.length > 0}
      <div class="sp-empty">
        <p>已隐藏全部私密服务器</p>
        <button
          type="button"
          class="sp-empty-link"
          onclick={() => preferencesStore.setShowPrivateServers(true)}
        >
          显示私密服务器
        </button>
      </div>
    {:else}
      <div class="sp-empty">
        <p>尚未添加媒体服务器</p>
      </div>
    {/if}
  </div>

  <div class="sp-foot">
    <button
      type="button"
      class="sp-add-btn"
      onclick={() => {
        closeMenus();
        onSelect?.();
        uiStore.openServerEditor();
      }}
    >
      <Icon name="plus" size={14} strokeWidth={2.2} />
      <span>添加服务器</span>
    </button>
  </div>
</div>

{#if gearOpen}
  <div
    bind:this={gearMenuEl}
    use:portalToBody
    class="emby-popover sp-flyout"
    data-server-panel-portal
    style={`left:${gearPos.left}px;top:${gearPos.top}px;`}
    role="menu"
    aria-label="服务器显示设置"
  >
    <button
      bind:this={sortItemEl}
      type="button"
      class="popover-item sp-menu-item"
      class:selected={gearSub === 'sort'}
      onmouseenter={() => {
        if (!isNarrow) openGearSub('sort', sortItemEl);
      }}
      onclick={() => openGearSub('sort', sortItemEl)}
    >
      <span class="sp-item-lead">
        <Icon name="sort" size={14} />
        <span>排序方式</span>
      </span>
      <Icon name="chevron-right" size={13} />
    </button>

    {#if isNarrow && gearSub === 'sort'}
      <div class="sp-inline-sub">
        <button
          type="button"
          class="popover-item sp-sub-item"
          class:selected={preferencesStore.serverSortMode === 'manual'}
          onclick={() => {
            preferencesStore.setServerSortMode('manual');
            closeMenus();
          }}
        >
          <span>手动排序</span>
          {#if preferencesStore.serverSortMode === 'manual'}
            <Icon name="check" size={13} />
          {/if}
        </button>
        <button
          type="button"
          class="popover-item sp-sub-item"
          class:selected={preferencesStore.serverSortMode === 'lastWatched'}
          onclick={() => {
            preferencesStore.setServerSortMode('lastWatched');
            closeMenus();
          }}
        >
          <span>按上次观看日期</span>
          {#if preferencesStore.serverSortMode === 'lastWatched'}
            <Icon name="check" size={13} />
          {/if}
        </button>
      </div>
    {/if}

    <button
      type="button"
      class="popover-item sp-menu-item"
      onmouseenter={() => {
        if (!isNarrow) gearSub = null;
      }}
      onclick={() =>
        preferencesStore.setHideServerLastWatched(!preferencesStore.hideServerLastWatched)}
    >
      <span class="sp-item-lead">
        <Icon name="history" size={14} />
        <span>隐藏上次观看日期</span>
      </span>
      {#if preferencesStore.hideServerLastWatched}
        <Icon name="check" size={13} />
      {/if}
    </button>

    <button
      type="button"
      class="popover-item sp-menu-item"
      onmouseenter={() => {
        if (!isNarrow) gearSub = null;
      }}
      onclick={() =>
        preferencesStore.setShowPrivateServers(!preferencesStore.showPrivateServers)}
    >
      <span class="sp-item-lead">
        <Icon name="lock" size={14} />
        <span>显示私密服务器</span>
      </span>
      {#if preferencesStore.showPrivateServers}
        <Icon name="check" size={13} />
      {/if}
    </button>

    <div class="popover-divider"></div>

    <button
      bind:this={modeItemEl}
      type="button"
      class="popover-item sp-menu-item"
      class:selected={gearSub === 'mode'}
      onmouseenter={() => {
        if (!isNarrow) openGearSub('mode', modeItemEl);
      }}
      onclick={() => openGearSub('mode', modeItemEl)}
    >
      <span class="sp-item-lead">
        <Icon name="sidebar" size={14} />
        <span>服务器列表模式</span>
      </span>
      <Icon name="chevron-right" size={13} />
    </button>

    {#if isNarrow && gearSub === 'mode'}
      <div class="sp-inline-sub">
        <button
          type="button"
          class="popover-item sp-sub-item"
          class:selected={preferencesStore.serverListMode === 'dropdown'}
          onclick={() => {
            preferencesStore.setServerListMode('dropdown');
            closeMenus();
            onSelect?.();
          }}
        >
          <span>顶部下拉</span>
          {#if preferencesStore.serverListMode === 'dropdown'}
            <Icon name="check" size={13} />
          {/if}
        </button>
        <button
          type="button"
          class="popover-item sp-sub-item"
          class:selected={preferencesStore.serverListMode === 'sidebar'}
          onclick={() => {
            preferencesStore.setServerListMode('sidebar');
            closeMenus();
            onSelect?.();
          }}
        >
          <span>左侧栏</span>
          {#if preferencesStore.serverListMode === 'sidebar'}
            <Icon name="check" size={13} />
          {/if}
        </button>
      </div>
    {/if}
  </div>

  {#if !isNarrow && gearSub === 'sort'}
    <div
      use:portalToBody
      class="emby-popover sp-flyout sp-sub-flyout"
      data-server-panel-portal
      style={`left:${subPos.left}px;top:${subPos.top}px;`}
      role="menu"
      aria-label="排序方式"
    >
      <button
        type="button"
        class="popover-item sp-menu-item"
        class:selected={preferencesStore.serverSortMode === 'manual'}
        onclick={() => {
          preferencesStore.setServerSortMode('manual');
          closeMenus();
        }}
      >
        <span>手动排序</span>
        {#if preferencesStore.serverSortMode === 'manual'}
          <Icon name="check" size={13} />
        {/if}
      </button>
      <button
        type="button"
        class="popover-item sp-menu-item"
        class:selected={preferencesStore.serverSortMode === 'lastWatched'}
        onclick={() => {
          preferencesStore.setServerSortMode('lastWatched');
          closeMenus();
        }}
      >
        <span>按上次观看日期</span>
        {#if preferencesStore.serverSortMode === 'lastWatched'}
          <Icon name="check" size={13} />
        {/if}
      </button>
    </div>
  {:else if !isNarrow && gearSub === 'mode'}
    <div
      use:portalToBody
      class="emby-popover sp-flyout sp-sub-flyout"
      data-server-panel-portal
      style={`left:${subPos.left}px;top:${subPos.top}px;`}
      role="menu"
      aria-label="服务器列表模式"
    >
      <button
        type="button"
        class="popover-item sp-menu-item"
        class:selected={preferencesStore.serverListMode === 'dropdown'}
        onclick={() => {
          preferencesStore.setServerListMode('dropdown');
          closeMenus();
          onSelect?.();
        }}
      >
        <span>顶部下拉</span>
        {#if preferencesStore.serverListMode === 'dropdown'}
          <Icon name="check" size={13} />
        {/if}
      </button>
      <button
        type="button"
        class="popover-item sp-menu-item"
        class:selected={preferencesStore.serverListMode === 'sidebar'}
        onclick={() => {
          preferencesStore.setServerListMode('sidebar');
          closeMenus();
          onSelect?.();
        }}
      >
        <span>左侧栏</span>
        {#if preferencesStore.serverListMode === 'sidebar'}
          <Icon name="check" size={13} />
        {/if}
      </button>
    </div>
  {/if}
{/if}

{#if menuServer}
  <div
    bind:this={rowMenuEl}
    use:portalToBody
    class="emby-popover sp-flyout sp-row-flyout"
    data-server-panel-portal
    style={`left:${menuPos.left}px;top:${menuPos.top}px;`}
    role="menu"
    aria-label={`${menuServer.name} 操作菜单`}
  >
    <button
      type="button"
      class="popover-item sp-menu-item"
      onclick={() => {
        const id = menuServer.id;
        closeMenus();
        onSelect?.();
        uiStore.openLinePicker(id);
      }}
    >
      <span class="sp-item-lead">
        <Icon name="switch-lines" size={14} />
        <span>服务器线路</span>
      </span>
    </button>

    <button
      type="button"
      class="popover-item sp-menu-item"
      onclick={() => void togglePrivate(menuServer)}
    >
      <span class="sp-item-lead">
        <Icon name={menuServer.private ? 'unlock' : 'lock'} size={14} />
        <span>{menuServer.private ? '取消私密' : '设为私密'}</span>
      </span>
    </button>

    <div class="popover-divider"></div>

    <button
      type="button"
      class="popover-item sp-menu-item"
      onclick={() => void selectServer(menuServer)}
    >
      <span class="sp-item-lead">
        <Icon name="folder" size={14} />
        <span>媒体库</span>
      </span>
    </button>

    <div class="popover-divider"></div>

    <button
      type="button"
      class="popover-item sp-menu-item"
      onclick={() => {
        const target = menuServer;
        closeMenus();
        onSelect?.();
        uiStore.openServerEditor(target);
      }}
    >
      <span class="sp-item-lead">
        <Icon name="edit" size={14} />
        <span>编辑</span>
      </span>
    </button>

    <div class="popover-divider"></div>

    <button
      type="button"
      class="popover-item sp-menu-item danger"
      onclick={() => requestDelete(menuServer)}
    >
      <span class="sp-item-lead">
        <Icon name="trash" size={14} />
        <span>删除</span>
      </span>
    </button>
  </div>
{/if}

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
  .sp-root {
    display: flex;
    flex-direction: column;
    flex: 1;
    min-height: 0;
    width: 100%;
  }

  .sp-root.in-popover {
    max-height: min(490px, calc(100dvh - 110px));
  }

  .sp-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding: 4px 4px 10px 8px;
    flex-shrink: 0;
  }

  .sp-title {
    font-family: var(--font-display);
    font-size: 16px;
    font-weight: 750;
    letter-spacing: -0.02em;
    color: var(--ink-1);
  }

  .sp-gear-btn {
    display: inline-grid;
    place-items: center;
    width: 28px;
    height: 28px;
    border-radius: var(--r-pill);
    background: var(--field-bg);
    border: 1px solid var(--border-subtle);
    color: var(--ink-2);
    transition:
      background-color var(--dur-fast) var(--ease-out),
      color var(--dur-fast) var(--ease-out),
      border-color var(--dur-fast) var(--ease-out);
  }

  .sp-gear-btn:hover,
  .sp-gear-btn.open {
    background: var(--surface-hover);
    border-color: var(--border-strong);
    color: var(--ink-1);
  }

  .sp-list {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    gap: 3px;
    padding: 2px 0;
  }

  .sp-row {
    position: relative;
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 4px 6px 4px 8px;
    border-radius: 12px;
    transition: background-color var(--dur-fast) var(--ease-out);
  }

  .sp-row:hover,
  .sp-row.menu-open {
    background: var(--surface-hover);
  }

  .sp-row.active {
    background: var(--surface-active);
    box-shadow: inset 0 0 0 1px var(--border-subtle);
  }

  .sp-row-main {
    display: flex;
    align-items: center;
    gap: 10px;
    flex: 1;
    min-width: 0;
    padding: 4px 2px;
    text-align: left;
  }

  .sp-row-text {
    display: flex;
    flex-direction: column;
    min-width: 0;
    flex: 1;
  }

  .sp-row-name-line {
    display: flex;
    align-items: center;
    gap: 5px;
    min-width: 0;
  }

  .sp-row-name {
    font-size: 13.5px;
    font-weight: 650;
    color: var(--ink-1);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .sp-private-tag {
    display: inline-grid;
    place-items: center;
    color: var(--ink-3);
    flex-shrink: 0;
  }

  .sp-row-sub {
    font-size: 11px;
    font-weight: 500;
    color: var(--ink-3);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    margin-top: 1px;
  }

  .sp-row-dots {
    display: inline-grid;
    place-items: center;
    width: 26px;
    height: 26px;
    border-radius: var(--r-pill);
    color: var(--ink-2);
    flex-shrink: 0;
    opacity: 0;
    transition:
      opacity var(--dur-fast) var(--ease-out),
      background-color var(--dur-fast) var(--ease-out),
      color var(--dur-fast) var(--ease-out);
  }

  .sp-row:hover .sp-row-dots,
  .sp-row:focus-within .sp-row-dots,
  .sp-row.menu-open .sp-row-dots {
    opacity: 1;
  }

  @media (hover: none), (max-width: 899px) {
    .sp-row-dots {
      opacity: 0.78;
    }
  }

  .sp-row-dots:hover {
    background: var(--surface-active);
    color: var(--ink-1);
  }

  .sp-empty {
    padding: 20px 10px;
    text-align: center;
    font-size: 12.5px;
    color: var(--ink-3);
  }

  .sp-empty-link {
    margin-top: 8px;
    font-size: 12px;
    font-weight: 600;
    color: var(--ink-1);
    text-decoration: underline;
    text-underline-offset: 3px;
  }

  .sp-foot {
    padding-top: 10px;
    margin-top: 6px;
    flex-shrink: 0;
  }

  .sp-add-btn {
    width: 100%;
    height: 36px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    border-radius: var(--r-pill);
    background: var(--field-bg);
    border: 1px solid var(--border);
    color: var(--ink-1);
    font-size: 13px;
    font-weight: 600;
    transition:
      background-color var(--dur-fast) var(--ease-out),
      border-color var(--dur-fast) var(--ease-out),
      transform var(--dur-fast) var(--ease-spring);
  }

  .sp-add-btn:hover {
    background: var(--surface-hover);
    border-color: var(--border-strong);
  }

  .sp-add-btn:active {
    transform: scale(0.98);
  }

  .sp-flyout {
    position: fixed;
    z-index: 110;
    min-width: 196px;
  }

  .sp-sub-flyout {
    min-width: 168px;
    z-index: 112;
  }

  .sp-row-flyout {
    min-width: 172px;
  }

  .sp-menu-item {
    font-size: 13px;
  }

  .sp-item-lead {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
  }

  .sp-menu-item.danger {
    color: var(--status-danger);
  }

  .sp-menu-item.danger:hover {
    background: color-mix(in srgb, var(--status-danger) 12%, transparent);
  }

  .sp-inline-sub {
    display: flex;
    flex-direction: column;
    gap: 2px;
    margin: 2px 0 4px 18px;
    padding-left: 8px;
    border-left: 1px solid var(--separator);
  }

  .sp-sub-item {
    font-size: 12.5px;
    padding: 6px 10px;
  }
</style>
