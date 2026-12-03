<script module lang="ts">
  export type IconName =
    | 'sidebar'
    | 'menu'
    | 'search'
    | 'server'
    | 'history'
    | 'settings'
    | 'refresh'
    | 'switch-lines'
    | 'heart'
    | 'dots'
    | 'home'
    | 'chevron-left'
    | 'chevron-right'
    | 'chevron-down'
    | 'chevrons-up-down'
    | 'play'
    | 'pause'
    | 'restart'
    | 'check'
    | 'check-circle'
    | 'film'
    | 'audio'
    | 'subtitles'
    | 'danmaku'
    | 'globe'
    | 'info'
    | 'alert-circle'
    | 'sliders'
    | 'gauge'
    | 'plus'
    | 'x'
    | 'trash'
    | 'edit'
    | 'filter'
    | 'sort'
    | 'clipboard'
    | 'star'
    | 'arrow-up-right'
    | 'skip-back'
    | 'skip-forward'
    | 'volume-high'
    | 'volume-low'
    | 'volume-mute'
    | 'pin'
    | 'monitor'
    | 'list'
    | 'expand'
    | 'compress'
    | 'play-circle'
    | 'folder'
    | 'arrow-left'
    | 'fast-forward'
    | 'text-aa'
    | 'eye'
    | 'eye-off'
    | 'spinner'
    | 'terminal'
    | 'sun'
    | 'moon'
    | 'laptop'
    | 'infinity'
    | 'lock'
    | 'unlock';
</script>

<script lang="ts">
  let {
    name,
    size = 16,
    filled = false,
    strokeWidth = 2.05,
    class: className = '',
  }: {
    name: IconName;
    size?: number;
    filled?: boolean;
    strokeWidth?: number;
    class?: string;
  } = $props();
</script>

<svg
  class={'emby-glyph ' + className}
  width={size}
  height={size}
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width={strokeWidth}
  stroke-linecap="round"
  stroke-linejoin="round"
  aria-hidden="true"
>
  {#if name === 'sidebar'}
    <rect x="3" y="4.5" width="18" height="15" rx="3.2" />
    <path d="M9.2 4.5v15" />
    <path d="M5.6 8.6h1.4M5.6 11.8h1.4" />
  {:else if name === 'menu'}
    <path d="M4 7h16M4 12h16M4 17h16" />
  {:else if name === 'search'}
    <circle cx="10.8" cy="10.8" r="6.6" />
    <path d="M15.8 15.8L20.4 20.4" />
  {:else if name === 'server'}
    <rect x="3.5" y="4.5" width="17" height="6.2" rx="2.2" />
    <rect x="3.5" y="13.3" width="17" height="6.2" rx="2.2" />
    <circle cx="7.2" cy="7.6" r="1.15" fill="currentColor" stroke="none" />
    <circle cx="7.2" cy="16.4" r="1.15" fill="currentColor" stroke="none" />
    <path d="M11.8 7.6h5.2M11.8 16.4h5.2" />
  {:else if name === 'history'}
    <path d="M3.8 12a8.2 8.2 0 1 0 2.4-5.8L3.8 8.6" />
    <path d="M3.8 4.4v4.2H8" />
    <path d="M12 7.8v4.5l3 1.8" />
  {:else if name === 'settings'}
    <circle cx="12" cy="12" r="3.1" />
    <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09a1.65 1.65 0 0 0-1-1.51 1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09a1.65 1.65 0 0 0 1.51-1 1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33h.01a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82v.01a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1Z" />
  {:else if name === 'refresh'}
    <path d="M20.2 12a8.2 8.2 0 1 1-2.4-5.8L20.2 8.6" />
    <path d="M20.2 4.4v4.2H16" />
  {:else if name === 'switch-lines'}
    <path d="M6 8.5h12l-3.1-3.1" />
    <path d="M18 15.5H6l3.1 3.1" />
  {:else if name === 'heart'}
    <path
      d="M12 20.1s-7.2-4.65-8.95-8.7C1.9 8.75 3.45 5.4 6.85 5c1.95-.23 3.8.75 5.15 2.45C13.35 5.75 15.2 4.77 17.15 5c3.4.4 4.95 3.75 3.8 6.4-1.75 4.05-8.95 8.7-8.95 8.7Z"
      fill={filled ? 'currentColor' : 'none'}
      stroke={filled ? 'none' : 'currentColor'}
    />
  {:else if name === 'dots'}
    <circle cx="5.5" cy="12" r="1.6" fill="currentColor" stroke="none" />
    <circle cx="12" cy="12" r="1.6" fill="currentColor" stroke="none" />
    <circle cx="18.5" cy="12" r="1.6" fill="currentColor" stroke="none" />
  {:else if name === 'home'}
    <path d="M3.8 10.6 12 4l8.2 6.6v8.2a1.7 1.7 0 0 1-1.7 1.7H5.5a1.7 1.7 0 0 1-1.7-1.7Z" />
    <path d="M9.6 20.5v-5.6a1.4 1.4 0 0 1 1.4-1.4h2a1.4 1.4 0 0 1 1.4 1.4v5.6" />
  {:else if name === 'chevron-left'}
    <path d="M14.8 5.8 8.6 12l6.2 6.2" />
  {:else if name === 'chevron-right'}
    <path d="M9.2 5.8 15.4 12l-6.2 6.2" />
  {:else if name === 'chevron-down'}
    <path d="M6.2 9.4 12 15.2l5.8-5.8" />
  {:else if name === 'chevrons-up-down'}
    <path d="m7.5 14.5 4.5 4.5 4.5-4.5M7.5 9.5 12 5l4.5 4.5" />
  {:else if name === 'play'}
    <path
      d="M7.3 5.35a1.15 1.15 0 0 1 1.72-.99l10.35 6.65a1.15 1.15 0 0 1 0 1.98L9.02 19.64a1.15 1.15 0 0 1-1.72-.99Z"
      fill={filled ? 'currentColor' : 'none'}
      stroke={filled ? 'none' : 'currentColor'}
    />
  {:else if name === 'pause'}
    <rect x="6.5" y="5" width="4" height="14" rx="1.35" fill="currentColor" stroke="none" />
    <rect x="13.5" y="5" width="4" height="14" rx="1.35" fill="currentColor" stroke="none" />
  {:else if name === 'restart'}
    <path d="M4.2 12a7.8 7.8 0 1 0 2.3-5.5L4.2 8.8" />
    <path d="M4.2 4.6v4.2h4.2" />
  {:else if name === 'check'}
    <path d="M5.2 12.6 9.8 17.2 18.8 7.4" />
  {:else if name === 'check-circle'}
    <circle cx="12" cy="12" r="8.6" fill={filled ? 'currentColor' : 'none'} stroke={filled ? 'none' : 'currentColor'} />
    {#if filled}
      <path d="M8.4 12.3 10.9 14.8 15.8 9.4" stroke="var(--canvas, #121318)" stroke-width="2.2" />
    {:else}
      <path d="M8.4 12.3 10.9 14.8 15.8 9.4" />
    {/if}
  {:else if name === 'film'}
    <rect x="3.5" y="4.5" width="17" height="15" rx="2.8" />
    <path d="M8 4.5v15M16 4.5v15M3.5 9.5h4.5M16 9.5h4.5M3.5 14.5h4.5M16 14.5h4.5" />
  {:else if name === 'audio'}
    <path d="M4.5 14v-2a7.5 7.5 0 0 1 15 0v2" />
    <rect x="3.5" y="13.5" width="3.5" height="6" rx="1.6" />
    <rect x="17" y="13.5" width="3.5" height="6" rx="1.6" />
  {:else if name === 'subtitles'}
    <rect x="3" y="5" width="18" height="14" rx="3" />
    <path d="M7.3 13.1h4.6M14.3 13.1h2.4M7.3 16h2.6M12.3 16h4.4" />
  {:else if name === 'danmaku'}
    <path d="M4.5 6.2a2.2 2.2 0 0 1 2.2-2.2h10.6a2.2 2.2 0 0 1 2.2 2.2v8.1a2.2 2.2 0 0 1-2.2 2.2H10l-4.2 3.3v-3.3H6.7a2.2 2.2 0 0 1-2.2-2.2Z" />
    <circle cx="8.6" cy="10.2" r="1.1" fill="currentColor" stroke="none" />
    <circle cx="12" cy="10.2" r="1.1" fill="currentColor" stroke="none" />
    <circle cx="15.4" cy="10.2" r="1.1" fill="currentColor" stroke="none" />
  {:else if name === 'globe'}
    <circle cx="12" cy="12" r="8.6" />
    <path d="M3.6 12h16.8M12 3.4a13 13 0 0 1 0 17.2M12 3.4a13 13 0 0 0 0 17.2" />
  {:else if name === 'info'}
    <circle cx="12" cy="12" r="8.6" fill={filled ? 'currentColor' : 'none'} stroke={filled ? 'none' : 'currentColor'} />
    {#if filled}
      <path d="M12 11.4v4.6" stroke="var(--canvas, #121318)" stroke-width="2.1" />
      <circle cx="12" cy="8" r="1.15" fill="var(--canvas, #121318)" stroke="none" />
    {:else}
      <path d="M12 11.2v4.8" />
      <circle cx="12" cy="7.9" r="1.15" fill="currentColor" stroke="none" />
    {/if}
  {:else if name === 'alert-circle'}
    <circle cx="12" cy="12" r="8.6" fill={filled ? 'currentColor' : 'none'} stroke={filled ? 'none' : 'currentColor'} />
    {#if filled}
      <path d="M12 7.8v5" stroke="var(--canvas, #121318)" stroke-width="2.1" />
      <circle cx="12" cy="16.1" r="1.15" fill="var(--canvas, #121318)" stroke="none" />
    {:else}
      <path d="M12 7.8v5" />
      <circle cx="12" cy="16.1" r="1.15" fill="currentColor" stroke="none" />
    {/if}
  {:else if name === 'sliders'}
    <path d="M4 7.5h10M18 7.5h2M4 16.5h2M10 16.5h10" />
    <circle cx="16" cy="7.5" r="2.1" />
    <circle cx="8" cy="16.5" r="2.1" />
  {:else if name === 'gauge'}
    <path d="M5.2 17.6a8.6 8.6 0 1 1 13.6 0" />
    <path d="M12 13.5 15.8 9.2" />
    <circle cx="12" cy="14" r="1.35" fill="currentColor" stroke="none" />
  {:else if name === 'plus'}
    <path d="M12 5v14M5 12h14" />
  {:else if name === 'x'}
    <path d="M6.4 6.4 17.6 17.6M17.6 6.4 6.4 17.6" />
  {:else if name === 'trash'}
    <path d="M4.5 6.8h15M9.5 6.8V4.6a1 1 0 0 1 1-1h3a1 1 0 0 1 1 1v2.2M6.8 6.8l.8 12a1.7 1.7 0 0 0 1.7 1.6h5.4a1.7 1.7 0 0 0 1.7-1.6l.8-12" />
    <path d="M10.2 10.6v5.8M13.8 10.6v5.8" />
  {:else if name === 'edit'}
    <path d="M4.5 19.5h3.4l9.9-9.9a2.1 2.1 0 0 0-3-3l-9.9 9.9Z" />
    <path d="m13.3 8.1 2.6 2.6" />
  {:else if name === 'filter'}
    <path d="M4.2 5.5h15.6l-5.8 6.9v5.4l-4 1.9v-7.3Z" />
  {:else if name === 'sort'}
    <path d="M7.5 5.5v13m0 0-3-3m3 3 3-3M16.5 18.5v-13m0 0-3 3m3-3 3 3" />
  {:else if name === 'clipboard'}
    <rect x="5.5" y="5" width="13" height="15.2" rx="2.2" />
    <path d="M9 5V3.9a.9.9 0 0 1 .9-.9h4.2a.9.9 0 0 1 .9.9V5" />
    <path d="M9 11.2h6M9 14.8h4" />
  {:else if name === 'star'}
    <path
      d="m12 3.6 2.55 5.2 5.7.83-4.12 4.02.97 5.68L12 16.65l-5.1 2.68.97-5.68-4.12-4.02 5.7-.83Z"
      fill={filled ? 'currentColor' : 'none'}
      stroke={filled ? 'none' : 'currentColor'}
    />
  {:else if name === 'arrow-up-right'}
    <path d="M7.5 16.5 16.5 7.5M9.5 7.5h7v7" />
  {:else if name === 'skip-back'}
    <path d="M6 5.8v12.4" />
    <path
      d="M18.2 6.5a1 1 0 0 0-1.54-.84L9.2 11.16a1 1 0 0 0 0 1.68l7.46 5.5a1 1 0 0 0 1.54-.84Z"
      fill="currentColor"
      stroke="none"
    />
  {:else if name === 'skip-forward'}
    <path d="M18 5.8v12.4" />
    <path
      d="M5.8 6.5a1 1 0 0 1 1.54-.84l7.46 5.5a1 1 0 0 1 0 1.68l-7.46 5.5a1 1 0 0 1-1.54-.84Z"
      fill="currentColor"
      stroke="none"
    />
  {:else if name === 'volume-high'}
    <path d="M4.5 9.6h3.2L12.5 5.8v12.4L7.7 14.4H4.5a1.2 1.2 0 0 1-1.2-1.2v-2.4a1.2 1.2 0 0 1 1.2-1.2Z" />
    <path d="M16 9a4.4 4.4 0 0 1 0 6M18.5 6.4a8 8 0 0 1 0 11.2" />
  {:else if name === 'volume-low'}
    <path d="M4.5 9.6h3.2L12.5 5.8v12.4L7.7 14.4H4.5a1.2 1.2 0 0 1-1.2-1.2v-2.4a1.2 1.2 0 0 1 1.2-1.2Z" />
    <path d="M16 9.2a4 4 0 0 1 0 5.6" />
  {:else if name === 'volume-mute'}
    <path d="M4.5 9.6h3.2L12.5 5.8v12.4L7.7 14.4H4.5a1.2 1.2 0 0 1-1.2-1.2v-2.4a1.2 1.2 0 0 1 1.2-1.2Z" />
    <path d="m16.4 9.6 4.2 4.8M20.6 9.6l-4.2 4.8" />
  {:else if name === 'pin'}
    <path
      d="M14.8 4.4 19.6 9.2l-1.9 1.9-3.7 1.1-2.8 2.8.4 3-1.4 1.4-2.8-2.8L4 20l3.4-3.4-2.8-2.8 1.4-1.4 3 .4 2.8-2.8 1.1-3.7Z"
      fill={filled ? 'currentColor' : 'none'}
    />
  {:else if name === 'monitor'}
    <rect x="3.5" y="4.5" width="17" height="12" rx="2.2" />
    <path d="M8.5 20h7M12 16.5V20" />
  {:else if name === 'list'}
    <path d="M8.8 7h11M8.8 12h11M8.8 17h11" />
    <circle cx="4.8" cy="7" r="1.2" fill="currentColor" stroke="none" />
    <circle cx="4.8" cy="12" r="1.2" fill="currentColor" stroke="none" />
    <circle cx="4.8" cy="17" r="1.2" fill="currentColor" stroke="none" />
  {:else if name === 'expand'}
    <path d="M14.8 4.5h4.7v4.7M9.2 19.5H4.5v-4.7M19.5 4.5l-5.6 5.6M4.5 19.5l5.6-5.6" />
  {:else if name === 'compress'}
    <path d="M14.2 9.8h4.7V5.1M9.8 14.2H5.1v4.7M14.2 9.8l5.3-5.3M9.8 14.2l-5.3 5.3" />
  {:else if name === 'play-circle'}
    <circle cx="12" cy="12" r="8.6" />
    <path d="M10.2 8.7a.7.7 0 0 1 1.05-.6l4.9 3.3a.7.7 0 0 1 0 1.2l-4.9 3.3a.7.7 0 0 1-1.05-.6Z" fill="currentColor" stroke="none" />
  {:else if name === 'folder'}
    <path d="M3.5 7.2a2.2 2.2 0 0 1 2.2-2.2h3.9l2 2.3h6.7a2.2 2.2 0 0 1 2.2 2.2v7.3a2.2 2.2 0 0 1-2.2 2.2H5.7a2.2 2.2 0 0 1-2.2-2.2Z" />
  {:else if name === 'arrow-left'}
    <path d="M19 12H5.4M10.8 6.4 5.2 12l5.6 5.6" />
  {:else if name === 'fast-forward'}
    <path d="M4.2 6.8a.9.9 0 0 1 1.4-.74l6.5 4.5a.9.9 0 0 1 0 1.48l-6.5 4.5a.9.9 0 0 1-1.4-.74Z" fill="currentColor" stroke="none" />
    <path d="M12.5 6.8a.9.9 0 0 1 1.4-.74l6.5 4.5a.9.9 0 0 1 0 1.48l-6.5 4.5a.9.9 0 0 1-1.4-.74Z" fill="currentColor" stroke="none" />
  {:else if name === 'text-aa'}
    <path d="M4.2 17.5 8.5 6.5l4.3 11M5.6 14h5.8" />
    <path d="M15 11.8c.6-.7 1.4-1 2.4-1 1.6 0 2.6.9 2.6 2.5v4.2" />
    <path d="M20 14.3h-2.5c-1.4 0-2.3.7-2.3 1.7s.8 1.6 2 1.6c1.2 0 2.2-.7 2.8-1.6" />
  {:else if name === 'eye'}
    <path d="M2.6 12s3.5-6 9.4-6 9.4 6 9.4 6-3.5 6-9.4 6-9.4-6-9.4-6Z" />
    <circle cx="12" cy="12" r="2.7" />
  {:else if name === 'eye-off'}
    <path d="M9.9 5.3A10 10 0 0 1 12 5c5.9 0 9.4 7 9.4 7a17 17 0 0 1-2.5 3.4M6.6 6.7C4.1 8.4 2.6 12 2.6 12s3.5 6 9.4 6c1.7 0 3.2-.4 4.5-1" />
    <path d="m4 4 16 16" />
  {:else if name === 'spinner'}
    <path d="M12 3.5a8.5 8.5 0 1 1-6.2 2.7" />
  {:else if name === 'terminal'}
    <rect x="3" y="4.5" width="18" height="15" rx="3" />
    <path d="m7.5 10 3 2.5-3 2.5M12.8 15h3.7" />
  {:else if name === 'sun'}
    <circle cx="12" cy="12" r="4.2" />
    <path d="M12 2.8v2.2M12 19v2.2M4.9 4.9l1.6 1.6M17.5 17.5l1.6 1.6M2.8 12H5M19 12h2.2M4.9 19.1l1.6-1.6M17.5 6.5l1.6-1.6" />
  {:else if name === 'moon'}
    <path d="M20.2 14.3A8.2 8.2 0 0 1 9.7 3.8a8.4 8.4 0 1 0 10.5 10.5Z" />
  {:else if name === 'laptop'}
    <rect x="4" y="5" width="16" height="11" rx="2" />
    <path d="M2.5 19h19" />
  {:else if name === 'infinity'}
    <path d="M18.178 8c5.096 0 5.096 8 0 8-5.095 0-7.133-8-12.739-8-4.585 0-4.585 8 0 8 5.606 0 7.644-8 12.74-8z" />
  {:else if name === 'lock'}
    <rect x="4.5" y="10.5" width="15" height="9.5" rx="2.2" />
    <path d="M7.8 10.5V7.6a4.2 4.2 0 0 1 8.4 0v2.9" />
  {:else if name === 'unlock'}
    <rect x="4.5" y="10.5" width="15" height="9.5" rx="2.2" />
    <path d="M7.8 10.5V7.6a4.2 4.2 0 0 1 7.9-2" />
  {/if}
</svg>

<style>
  .emby-glyph {
    display: block;
    flex-shrink: 0;
  }
</style>
