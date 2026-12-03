<script lang="ts">
  import type { MediaStream } from '../../lib/api/types';

  const MAX_COLLAPSED = 6;
  const FILTER_THRESHOLD = 12;

  let {
    specs,
    audioTracks = [],
    subTracks = [],
    fallbackAudioCodec = '',
  }: {
    specs: ReadonlyArray<readonly [string, string | undefined]>;
    audioTracks?: MediaStream[];
    subTracks?: MediaStream[];
    fallbackAudioCodec?: string;
  } = $props();

  let audioExpanded = $state(false);
  let subExpanded = $state(false);
  let audioQuery = $state('');
  let subQuery = $state('');

  $effect(() => {
    void audioTracks;
    audioExpanded = false;
    audioQuery = '';
  });

  $effect(() => {
    void subTracks;
    subExpanded = false;
    subQuery = '';
  });

  function formatTrackLabel(stream: MediaStream): string {
    if (stream.displayTitle?.trim()) return stream.displayTitle.trim();
    const parts = [
      stream.title?.trim() || stream.language?.trim(),
      stream.codec?.trim().toUpperCase(),
    ].filter(Boolean);
    return parts.join(' · ') || `轨道 ${stream.index}`;
  }

  let audioLabels = $derived.by(() => {
    if (audioTracks.length) return audioTracks.map(formatTrackLabel);
    return fallbackAudioCodec ? [fallbackAudioCodec] : [];
  });

  let subLabels = $derived(subTracks.map(formatTrackLabel));

  let visibleAudio = $derived.by(() => {
    const q = audioExpanded ? audioQuery.trim().toLowerCase() : '';
    const filtered = q ? audioLabels.filter((l) => l.toLowerCase().includes(q)) : audioLabels;
    return audioExpanded ? filtered : filtered.slice(0, MAX_COLLAPSED);
  });

  let visibleSubs = $derived.by(() => {
    const q = subExpanded ? subQuery.trim().toLowerCase() : '';
    const filtered = q ? subLabels.filter((l) => l.toLowerCase().includes(q)) : subLabels;
    return subExpanded ? filtered : filtered.slice(0, MAX_COLLAPSED);
  });
</script>

<section class="specs-section">
  <h2>媒体信息</h2>

  <dl class="specs-scalars">
    {#each specs as [label, value] (label)}
      <div class="spec-card">
        <dt>{label}</dt>
        <dd class="tnum">{value || '—'}</dd>
      </div>
    {/each}
  </dl>

  {#if audioLabels.length > 0 || subLabels.length > 0}
    <div class="tracks-card">
      {#if audioLabels.length > 0}
        <div class="track-group">
          <div class="track-head">
            <div class="track-title-row">
              <span>音频轨道</span>
              <span class="track-count tnum">{audioLabels.length}</span>
            </div>
            <div class="track-tools">
              {#if audioExpanded && audioLabels.length >= FILTER_THRESHOLD}
                <input
                  type="search"
                  class="track-search"
                  placeholder="筛选音频轨道…"
                  aria-label="筛选音频轨道"
                  bind:value={audioQuery}
                />
              {/if}
              {#if audioLabels.length > MAX_COLLAPSED}
                <button
                  type="button"
                  class="track-toggle"
                  onclick={() => (audioExpanded = !audioExpanded)}
                >
                  {audioExpanded ? '收起' : `展开全部 ${audioLabels.length} 条`}
                </button>
              {/if}
            </div>
          </div>

          <div class="track-chips" class:expanded={audioExpanded} class:app-scroll={audioExpanded}>
            {#each visibleAudio as label, idx (`a-${idx}-${label}`)}
              <span class="track-chip" title={label}>{label}</span>
            {:else}
              <span class="track-empty">没有匹配的音频轨道</span>
            {/each}
          </div>
        </div>
      {/if}

      {#if subLabels.length > 0}
        <div class="track-group">
          <div class="track-head">
            <div class="track-title-row">
              <span>字幕轨道</span>
              <span class="track-count tnum">{subLabels.length}</span>
            </div>
            <div class="track-tools">
              {#if subExpanded && subLabels.length >= FILTER_THRESHOLD}
                <input
                  type="search"
                  class="track-search"
                  placeholder="筛选字幕轨道…"
                  aria-label="筛选字幕轨道"
                  bind:value={subQuery}
                />
              {/if}
              {#if subLabels.length > MAX_COLLAPSED}
                <button
                  type="button"
                  class="track-toggle"
                  onclick={() => (subExpanded = !subExpanded)}
                >
                  {subExpanded ? '收起' : `展开全部 ${subLabels.length} 条`}
                </button>
              {/if}
            </div>
          </div>

          <div class="track-chips" class:expanded={subExpanded} class:app-scroll={subExpanded}>
            {#each visibleSubs as label, idx (`s-${idx}-${label}`)}
              <span class="track-chip" title={label}>{label}</span>
            {:else}
              <span class="track-empty">没有匹配的字幕轨道</span>
            {/each}
          </div>
        </div>
      {/if}
    </div>
  {/if}
</section>

<style>
  .specs-section {
    min-width: 0;
  }

  h2 {
    font-size: 17px;
    font-weight: 700;
    letter-spacing: -0.02em;
    color: var(--ink-1);
  }

  .specs-scalars {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(136px, 1fr));
    gap: 10px;
    margin-top: 12px;
  }

  .spec-card {
    min-width: 0;
    overflow-wrap: anywhere;
    padding: 12px 14px;
    background: var(--surface);
    border: 1px solid var(--border-subtle);
    box-shadow: var(--shadow-xs);
    border-radius: var(--r-lg);
  }

  dt {
    color: var(--ink-2);
    font-size: 11.5px;
    font-weight: 550;
  }

  dd {
    margin: 5px 0 0;
    font-size: 13px;
    font-weight: 650;
    color: var(--ink-1);
    line-height: 1.4;
  }

  .tracks-card {
    margin-top: 10px;
    background: var(--surface);
    border: 1px solid var(--border-subtle);
    box-shadow: var(--shadow-xs);
    border-radius: var(--r-lg);
    overflow: hidden;
  }

  .track-group {
    padding: 13px 15px;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .track-group + .track-group {
    border-top: 1px solid var(--separator);
  }

  .track-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 8px 12px;
  }

  .track-title-row {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    color: var(--ink-2);
    font-size: 11.5px;
    font-weight: 600;
  }

  .track-count {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-width: 20px;
    height: 18px;
    padding: 0 6px;
    border-radius: var(--r-pill);
    background: var(--field-bg);
    border: 1px solid var(--border-subtle);
    color: var(--ink-1);
    font-size: 10.5px;
    font-weight: 650;
  }

  .track-tools {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }

  .track-search {
    width: 156px;
    height: 26px;
    padding: 0 9px;
    border-radius: var(--r-pill);
    border: 1px solid var(--border);
    background: var(--field-bg);
    color: var(--ink-1);
    font-size: 11.5px;
    font-weight: 550;
  }

  .track-toggle {
    height: 26px;
    padding: 0 10px;
    border-radius: var(--r-pill);
    background: var(--field-bg);
    border: 1px solid var(--border-subtle);
    color: var(--ink-1);
    font-size: 11.5px;
    font-weight: 600;
    transition: background-color var(--dur-fast) var(--ease-out);
  }

  .track-toggle:hover {
    background: var(--surface-hover);
  }

  .track-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .track-chips.expanded {
    max-height: 184px;
    padding-right: 4px;
    align-content: flex-start;
  }

  .track-chip {
    display: inline-flex;
    align-items: center;
    max-width: min(300px, 100%);
    min-height: 26px;
    padding: 3px 10px;
    border-radius: var(--r-sm);
    background: var(--surface-subtle);
    border: 1px solid var(--border-subtle);
    color: var(--ink-1);
    font-size: 12px;
    font-weight: 550;
    line-height: 1.35;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .track-empty {
    color: var(--ink-3);
    font-size: 12px;
    padding: 4px 0;
  }
</style>
