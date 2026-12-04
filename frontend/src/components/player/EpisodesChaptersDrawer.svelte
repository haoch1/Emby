<script lang="ts">
  import Icon from '../ui/Icon.svelte';
  import type { ChapterInfo, MediaItem } from '../../lib/api/types';
  import { formatPlayerClock } from '../../lib/utils/format';


  let {
    currentItemId,
    seasons = [],
    selectedSeasonId = '',
    episodes = [],
    episodesLoading = false,
    episodesError = '',
    episodeBusy = false,
    chapters = [],
    currentChapterIndex = -1,
    currentTime = 0,
    onSelectSeason,
    onSelectEpisode,
    onSelectChapter,
  }: {
    currentItemId: string;
    seasons?: MediaItem[];
    selectedSeasonId?: string;
    episodes?: MediaItem[];
    episodesLoading?: boolean;
    episodesError?: string;
    episodeBusy?: boolean;
    chapters?: ChapterInfo[];
    currentChapterIndex?: number;
    currentTime?: number;
    onSelectSeason?: (seasonId: string) => void;
    onSelectEpisode: (episode: MediaItem) => void;
    onSelectChapter: (index: number, seconds: number) => void;
  } = $props();

  let tab = $state<'episodes' | 'chapters'>('episodes');

  $effect(() => {
    if (episodes.length === 0 && chapters.length > 0 && !episodesLoading) {
      tab = 'chapters';
    }
  });

  function isChapterActive(idx: number): boolean {
    if (currentChapterIndex >= 0) return idx === currentChapterIndex;
    const ch = chapters[idx];
    if (!ch) return false;
    const start = (ch.startTicks / 10_000_000);
    const nextStart = chapters[idx + 1] ? chapters[idx + 1].startTicks / 10_000_000 : Infinity;
    return currentTime >= start - 0.3 && currentTime < nextStart;
  }
</script>

<div class="ep-drawer">
  <div class="segments" role="group" aria-label="选集与章节">
    <button
      type="button"
      aria-pressed={tab === 'episodes'}
      class:chosen={tab === 'episodes'}
      onclick={() => (tab = 'episodes')}
    >
      选集 {episodes.length > 0 ? `(${episodes.length})` : ''}
    </button>
    <button
      type="button"
      aria-pressed={tab === 'chapters'}
      class:chosen={tab === 'chapters'}
      onclick={() => (tab = 'chapters')}
    >
      章节 {chapters.length > 0 ? `(${chapters.length})` : ''}
    </button>
  </div>

  {#if tab === 'episodes'}
    {#if seasons.length > 1 && onSelectSeason}
      <div class="season-pills">
        {#each seasons as season (season.id)}
          <button
            type="button"
            class="season-pill"
            aria-pressed={season.id === selectedSeasonId}
            onclick={() => onSelectSeason(season.id)}
          >
            {season.name}
          </button>
        {/each}
      </div>
    {/if}

    {#if episodesLoading}
      <div class="state-box">
        <Icon name="spinner" size={16} class="spin" />
        <span>正在加载剧集列表...</span>
      </div>
    {:else if episodesError}
      <div class="state-box err">{episodesError}</div>
    {:else if episodes.length === 0}
      <div class="state-box">当前影片为单集或独立电影</div>
    {:else}
      <div class="inspector-group">
        {#each episodes as ep (ep.id)}
          {@const active = ep.id === currentItemId}
          {@const code = ep.episodeNumber ? 'E' + String(ep.episodeNumber).padStart(2, '0') : ''}
          {@const mins = Math.round((ep.runtimeTicks ?? 0) / 600_000_000)}
          {@const pct = Math.min(100, Math.round((ep.positionTicks ?? 0) / (ep.runtimeTicks || Infinity) * 100))}
          <button
            type="button"
            class="choice"
            aria-pressed={active}
            disabled={episodeBusy}
            onclick={() => onSelectEpisode(ep)}
          >
            <div class="ep-meta">
              <strong title={ep.name}>{code ? `${code} · ${ep.name}` : ep.name}</strong>
              <div class="ep-sub tnum">
                {#if mins > 0}
                  <span>{mins} 分钟</span>
                {/if}
                {#if pct > 0 && pct < 98}
                  <span>已看 {pct}%</span>
                {:else if ep.played || pct >= 98}
                  <span>已看完</span>
                {/if}
              </div>
              {#if pct > 0 && pct < 98}
                <div class="ep-bar"><span style:width={pct + '%'}></span></div>
              {/if}
            </div>
            {#if active}<Icon name="check" size={14} strokeWidth={2.2} />{/if}
          </button>
        {/each}
      </div>
    {/if}
  {:else if chapters.length === 0}
    <div class="state-box">该媒体未包含章节标记</div>
  {:else}
    <div class="inspector-group">
      {#each chapters as ch, idx (idx + ':' + (ch.startTicks / 10_000_000))}
        {@const sec = (ch.startTicks / 10_000_000)}
        {@const active = isChapterActive(idx)}
        <button
          type="button"
          class="choice"
          aria-pressed={active}
          onclick={() => onSelectChapter(idx, sec)}
        >
          <span class="chapter-time tnum">{formatPlayerClock(sec)}</span>
          <span class="chapter-title" title={ch.name}>{ch.name || `第 ${idx + 1} 章`}</span>
          {#if active}<Icon name="check" size={14} strokeWidth={2.2} />{/if}
        </button>
      {/each}
    </div>
  {/if}
</div>

<style>
  .ep-drawer { display: grid; gap: 12px; }
  .season-pills { display: flex; align-items: center; flex-wrap: wrap; gap: 4px; }
  .season-pill { padding: 4px 8px; border-radius: var(--r-pill); color: var(--hud-ink-2); font-size: 11px; font-weight: 550; }
  .season-pill:hover, .season-pill[aria-pressed=true] { color: #FFFFFF; background: var(--hud-control-hover); }
  .state-box { display: flex; align-items: center; justify-content: center; gap: 8px; padding: 20px 8px;
    text-align: center; color: var(--hud-ink-2); font-size: 12px; font-weight: 500; }
  .state-box.err { color: #ffb4aa; }
  .ep-meta { min-width: 0; flex: 1; display: grid; gap: 2px; }
  .ep-meta strong, .chapter-title { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .ep-sub { display: flex; gap: 7px; color: var(--hud-ink-2); font-size: 11px; font-weight: 500; }
  .ep-bar { margin-top: 3px; width: 48px; height: 2px; border-radius: 3px; background: rgba(255, 255, 255, 0.14); overflow: hidden; }
  .ep-bar span { display: block; height: 100%; background: rgba(255, 255, 255, 0.72); }
  .chapter-time { color: var(--hud-ink-2); font-size: 10.5px; font-variant-numeric: tabular-nums; }
  .chapter-title { flex: 1; min-width: 0; }
</style>
