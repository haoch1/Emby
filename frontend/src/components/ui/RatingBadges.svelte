<script lang="ts">
  import type { MediaItem } from '../../lib/api/types';

  let {
    item,
    onDark = false,
    size = 'm',
  }: {
    item: Pick<MediaItem, 'tmdbRating' | 'imdbRating' | 'communityRating' | 'criticRating'>;
    onDark?: boolean;
    size?: 's' | 'm';
  } = $props();

  const gradientId = $props.id();
  let tmdbScore = $derived(item.tmdbRating);
  let imdbScore = $derived(item.imdbRating);
  let communityScore = $derived(item.communityRating);
  let hasAny = $derived(Boolean(tmdbScore || imdbScore || communityScore));
</script>

{#if hasAny}
  <div class="rating-strip" class:on-dark={onDark} class:compact={size === 's'}>
    {#if tmdbScore && tmdbScore > 0}
      <span class="rating-item" title="TMDB 评分">
        <svg class="tmdb-mark" viewBox="0 0 34 24" aria-hidden="true">
          <defs>
            <linearGradient id={gradientId} x1="0" y1="0" x2="1" y2="1">
              <stop offset="0%" stop-color="#90CEA1" />
              <stop offset="100%" stop-color="#01B4E4" />
            </linearGradient>
          </defs>
          <text x="0" y="7" fill={`url(#${gradientId})`} font-family="Segoe UI,Arial,sans-serif" font-size="6.8" font-weight="900">THE</text>
          <rect x="16.5" y="1.8" width="16.5" height="5.2" rx="2.6" fill={`url(#${gradientId})`} />
          <text x="0" y="14.6" fill={`url(#${gradientId})`} font-family="Segoe UI,Arial,sans-serif" font-size="6.8" font-weight="900">MOVIE</text>
          <rect x="0" y="17.2" width="15" height="5.2" rx="2.6" fill={`url(#${gradientId})`} />
          <text x="17.5" y="22.3" fill={`url(#${gradientId})`} font-family="Segoe UI,Arial,sans-serif" font-size="6.8" font-weight="900">DB</text>
        </svg>
        <span class="rating-val tnum">{tmdbScore.toFixed(1)}</span>
      </span>
    {/if}

    {#if imdbScore && imdbScore > 0}
      <span class="rating-item" title="IMDb 评分">
        <svg class="imdb-mark" viewBox="0 0 34 18" aria-hidden="true">
          <rect width="34" height="18" rx="3.8" fill="#F5C518"/>
          <text x="17" y="13.6" text-anchor="middle" fill="#141418" font-family="Arial Black,Arial,sans-serif" font-size="12.7" font-weight="900" letter-spacing="-.7">IMDb</text>
        </svg>
        <span class="rating-val tnum">{imdbScore.toFixed(1)}</span>
      </span>
    {/if}

    {#if communityScore && communityScore > 0}
      <span class="rating-item" title="社区评分">
        <span class="rating-label">社区</span>
        <span class="rating-val tnum">{communityScore.toFixed(1)}</span>
      </span>
    {/if}
  </div>
{/if}

<style>
  .rating-strip {
    display: inline-flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 12px;
    color: var(--ink-1);
  }

  .rating-strip.on-dark {
    color: #FFFFFF;
  }

  .rating-item {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  .tmdb-mark {
    width: 24px;
    height: 17px;
  }

  .rating-strip.compact .tmdb-mark {
    width: 20px;
    height: 14px;
  }

  .imdb-mark { height: 18px; width: 34px; }
  .compact .imdb-mark { height: 15px; width: 28px; }

  .rating-label { font-size: 12px; }

  .rating-val {
    font-size: 14px;
    font-weight: 750;
    letter-spacing: -0.01em;
  }

  .rating-strip.compact .rating-val {
    font-size: 12.5px;
  }
</style>
