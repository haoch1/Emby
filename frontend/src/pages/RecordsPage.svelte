<script lang="ts">
  import { onMount } from 'svelte';
  import Icon from '../components/ui/Icon.svelte';
  import WindowControls from '../components/shell/WindowControls.svelte';
  import { emby, errorMessage, type WatchRecord } from '../lib/api';
  import { appStore } from '../lib/stores/app.svelte';
  import { playerStore } from '../lib/stores/player.svelte';
  import { router } from '../lib/stores/router.svelte';

  const labels = ['今天', '昨天', '近 7 天', '更早'];
  const clock = new Intl.DateTimeFormat('zh-CN', { hour: '2-digit', minute: '2-digit', hour12: false });
  const date = new Intl.DateTimeFormat('zh-CN', { year: 'numeric', month: 'short', day: 'numeric' });
  let rows = $state<WatchRecordView[]>([]);
  type WatchRecordView = ReturnType<typeof normalizeRecord>;

  function normalizeRecord(record: WatchRecord) {
    const id = record.id || JSON.stringify([record.serverId, record.itemId, record.mediaSourceId || '']);
    return {
      ...record,
      id,
      updatedAt: record.updatedAt ?? record.lastWatchedAt,
      imageUrl: record.imageUrl ?? record.posterUrl,
      positionTicks: record.positionTicks ?? record.positionSeconds * 1e7,
      durationTicks: record.durationTicks ?? record.durationSeconds * 1e7,
    };
  }
  let loading = $state(true);
  let failure = $state('');
  let busy = $state(false);
  let refresh = $state(0);
  let today = $state(new Date());
  let dialog: HTMLDialogElement;
  let loadVersion = 0;
  onMount(() => {
    const timer = setInterval(() => {
      const now = new Date();
      if (now.toDateString() !== today.toDateString()) today = now;
    }, 60000);
    return () => clearInterval(timer);
  });

  $effect(() => {
    appStore.dataRevision;
    refresh;
    const version = ++loadVersion;
    loading = true;
    failure = '';
    emby
      .listWatchRecords('all')
      .then((next) => {
        if (version === loadVersion) rows = (next ?? []).map(normalizeRecord);
      })
      .catch((err) => {
        if (version === loadVersion) failure = errorMessage(err);
      })
      .finally(() => {
        if (version === loadVersion) loading = false;
      });
    return () => {
      loadVersion++;
    };
  });

  function dayNumber(d: Date) {
    return Date.UTC(d.getFullYear(), d.getMonth(), d.getDate()) / 86400000;
  }
  let groups = $derived.by(() => {
    const buckets = labels.map((label) => ({ label, records: [] as WatchRecordView[] }));
    for (const record of [...rows].sort((a, b) => Date.parse(b.updatedAt) - Date.parse(a.updatedAt))) {
      const days = dayNumber(today) - dayNumber(new Date(record.updatedAt));
      buckets[days <= 0 ? 0 : days === 1 ? 1 : days < 7 ? 2 : 3].records.push(record);
    }
    return buckets.filter((bucket) => bucket.records.length);
  });

  async function open(record: WatchRecordView, play: boolean) {
    if (busy) return;
    busy = true;
    try {
      if (appStore.session?.serverId !== record.serverId) {
        await appStore.openServer(record.serverId);
        router.selectTab('records');
      }
      const item = {
        id: record.itemId, serverId: record.serverId, name: record.title,
        type: record.seriesName || record.episodeNumber ? 'Episode' : 'Video',
        seriesName: record.seriesName, seasonNumber: record.seasonNumber, episodeNumber: record.episodeNumber,
        primaryImageUrl: record.imageUrl, positionTicks: record.positionTicks, runtimeTicks: record.durationTicks, played: record.played,
      };
      if (play) {
        await playerStore.openPlayback(item, { mediaSourceId: record.mediaSourceId || undefined, fromBeginning: !!record.played });
        const seconds = record.positionTicks / 1e7;
        if (
          playerStore.active?.item.id === item.id &&
          !record.played &&
          seconds > 0 &&
          seconds < record.durationTicks / 1e7 &&
          Math.abs(playerStore.snapshot.positionSeconds - seconds) > 2
        ) {
          await playerStore.command('seek', seconds);
        }
      } else router.openDetail(item);
    } catch (err) {
      appStore.showToast(errorMessage(err), 'error');
    } finally {
      busy = false;
    }
  }

  async function remove(record?: WatchRecordView) {
    if (busy) return;
    busy = true;
    try {
      if (record) {
        await emby.removeWatchRecord(record.id);
        rows = rows.filter((r) => r.id !== record.id);
      } else {
        await emby.clearWatchRecords();
        rows = [];
        dialog.close();
      }
    } catch (err) {
      appStore.showToast(errorMessage(err), 'error');
    } finally {
      busy = false;
    }
  }
</script>

<div class="page-shell records">
  <header class="page-topbar bordered window-drag">
    {#if appStore.sidebarCollapsed}<button class="toolbar-circle-btn" aria-label="展开侧栏" onclick={() => appStore.toggleSidebar()}><Icon name="sidebar" size={16}/></button>{/if}
    <h1 class="page-topbar-title">观看记录</h1><span class="page-topbar-spacer"></span>
    {#if rows.length}<button class="quiet" disabled={busy || loading} onclick={() => dialog.showModal()}><Icon name="trash" size={13}/>清空记录</button>{/if}
    <WindowControls/>
  </header>
  <div class="timeline donby-scroll">
    {#if failure}<div class="empty" role="alert">{failure}<button class="quiet" onclick={() => refresh++}>重新载入</button></div>
    {:else if loading}<div class="empty" role="status">正在读取观看记录…</div>
    {:else if !groups.length}<div class="empty"><Icon name="history" size={38} strokeWidth={1.85}/><h2>还没有观看记录</h2><p>播放过的电影和剧集会出现在这里。</p></div>
    {:else}
      {#each groups as group (group.label)}
        <section><h2 class="day">{group.label}<small>{group.records.length}</small></h2>
          {#each group.records as record (record.id)}
            {@const title = record.seriesName && !record.title.includes(record.seriesName) ? `${record.seriesName} · ${record.title}` : record.title}
            {@const episodic = !!(record.seriesName || record.episodeNumber)}
            {@const season = episodic && record.seasonNumber != null ? 'S' + String(record.seasonNumber).padStart(2, '0') : ''}
            {@const episode = episodic && record.episodeNumber != null ? 'E' + String(record.episodeNumber).padStart(2, '0') : ''}
            {@const sourceServer = appStore.servers.find(s => s.id === record.serverId)}
            {@const progress = record.durationTicks > 0 ? Math.min(100, Math.max(0,record.positionTicks / record.durationTicks * 100)) : 0}
            {@const remaining = Math.max(0,Math.ceil((record.durationTicks - record.positionTicks) / 600000000))}
            {@const timestamp = new Date(record.updatedAt)}
            <article>
              <button class="record-link" disabled={busy || !sourceServer} aria-label={'查看 ' + title + ' 的详情'} onclick={() => open(record,false)}></button>
              <div class="thumbnail"><Icon name="film" size={24} strokeWidth={1.85}/>
                {#if record.imageUrl}<img alt="" src={record.imageUrl} loading="lazy" onerror={e => e.currentTarget.setAttribute('hidden','')}/>{/if}
              </div>
              <div class="details">
                <div class="heading"><h3>{title}</h3><span class="server">{sourceServer?.name ?? '服务器已移除'}</span></div>
                {#if season || episode}<p>{season}{episode}</p>{/if}
                {#if record.durationTicks > 0}
                  <progress aria-label="观看进度" max="100" value={progress}></progress>
                  <div class="time"><span>{Math.round(progress)}%</span><span>{record.played || remaining === 0 ? '已看完' : '剩余 ' + remaining + ' 分钟'}</span></div>
                {/if}
                <div class="actions"><button class="primary" disabled={busy || !sourceServer} onclick={() => open(record,true)}><Icon name="play" size={11} filled/>{record.played ? '重新播放' : '继续播放'}</button>
                  <button class="remove" disabled={busy} aria-label={'移除 ' + title} onclick={() => remove(record)}>移除</button></div>
              </div>
              {#if Number.isFinite(timestamp.getTime())}<time datetime={record.updatedAt}>{group.label === '今天' || group.label === '昨天' ? clock.format(timestamp) : date.format(timestamp)}</time>{/if}
            </article>
          {/each}
        </section>
      {/each}
    {/if}
  </div>
</div>
<dialog bind:this={dialog} aria-labelledby="clear-records-title"
  onkeydown={e => { if (e.key === 'Escape') e.stopPropagation(); }}
  oncancel={e => { if (busy) e.preventDefault(); }}>
  <h2 id="clear-records-title">清空观看记录？</h2><p>将移除此设备上的全部观看记录。此操作无法撤销。</p>
  <div><button class="quiet" disabled={busy} onclick={() => dialog.close()}>取消</button><button class="primary" disabled={busy} onclick={() => remove()}>清空记录</button></div>
</dialog>

<style>
  .records header {
    height: 52px;
  }
  .timeline {
    flex: 1;
    min-height: 0;
    overflow: auto;
    padding: 20px 24px 40px;
  }
  section {
    max-width: 1000px;
    margin: 0 auto 24px;
  }
  .day,
  .heading,
  .time,
  .actions,
  .quiet,
  .primary {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .day {
    font-size: 18px;
    letter-spacing: -0.02em;
    margin-bottom: 10px;
  }
  small,
  time,
  .server,
  .time,
  .details p,
  .remove {
    color: var(--ink-2);
    font-size: 11.5px;
    font-variant-numeric: tabular-nums;
  }
  article {
    position: relative;
    isolation: isolate;
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 14px;
    background: var(--surface);
    border: 1px solid var(--border-subtle);
    border-radius: var(--radius-card);
    box-shadow: var(--card-shadow);
    margin-bottom: 9px;
    transition: transform 180ms var(--ease-spring), box-shadow 180ms var(--ease-out);
  }
  .record-link {
    position: absolute;
    inset: 0;
    border-radius: inherit;
    z-index: 1;
  }
  article:has(.record-link:hover) {
    transform: translateY(-1px);
    box-shadow: var(--glass-shadow-hover);
  }
  .thumbnail {
    position: relative;
    width: clamp(96px, 13vw, 176px);
    aspect-ratio: 16/9;
    display: grid;
    place-items: center;
    flex-shrink: 0;
    background: var(--field-bg);
    color: var(--ink-3);
    border-radius: 10px;
    overflow: hidden;
  }
  .thumbnail img {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  .details {
    min-width: 0;
    flex: 1;
  }
  h3 {
    font-size: 15px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    letter-spacing: -0.012em;
  }
  .server {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 110px;
    border-radius: 5px;
    background: var(--surface-hover);
    padding: 2px 5px;
    font-size: 10.5px;
  }
  .details p {
    margin: 3px 0;
  }
  progress {
    display: block;
    appearance: none;
    overflow: hidden;
    width: 100%;
    height: 3.5px;
    margin-top: 9px;
    border: 0;
    border-radius: 999px;
    background: var(--surface-active);
  }
  progress::-webkit-progress-bar {
    background: var(--surface-active);
  }
  progress::-webkit-progress-value {
    background: var(--ink-1);
    border-radius: 999px;
  }
  .time {
    margin-top: 3px;
    justify-content: space-between;
  }
  .actions {
    margin-top: 8px;
  }
  .actions button {
    position: relative;
    z-index: 2;
  }
  .quiet,
  .primary,
  .remove {
    padding: 5px 11px;
    border-radius: 999px;
    font-weight: 600;
    font-size: 12px;
  }
  .quiet {
    background: var(--glass-bg);
    border: 1px solid var(--border-subtle);
  }
  .primary {
    background: var(--ink-1);
    color: var(--canvas);
  }
  .remove:hover {
    background: var(--surface-hover);
  }
  time {
    align-self: flex-start;
    white-space: nowrap;
  }
  .empty {
    min-height: 48vh;
    display: grid;
    place-content: center;
    justify-items: center;
    gap: 10px;
    color: var(--ink-2);
    text-align: center;
    font-size: 13px;
  }
  .empty h2 {
    font-size: 18px;
    color: var(--ink-1);
  }
  dialog {
    margin: auto;
    max-width: min(390px, 92vw);
    padding: 24px;
    border-radius: 20px;
    background: var(--surface-strong);
    color: var(--ink-1);
    border: 1px solid var(--border-subtle);
    box-shadow: var(--popover-shadow);
  }
  dialog::backdrop {
    background: var(--scrim-modal);
    backdrop-filter: blur(4px);
  }
  dialog h2 {
    font-size: 18px;
  }
  dialog p {
    margin: 10px 0 20px;
    font-size: 13px;
    color: var(--ink-2);
  }
  dialog div {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
  }
  @media (max-width: 780px) {
    time {
      display: none;
    }
    article {
      gap: 10px;
    }
  }
</style>
