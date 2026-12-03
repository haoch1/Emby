import type { MediaItem, PersonInfo } from '../api/types';

export const TICKS_PER_SECOND = 10_000_000;

export function mediaKey(item: Pick<MediaItem, 'id' | 'serverId'>): string {
  return JSON.stringify([item.serverId || '', item.id]);
}

export function withMediaSource(item: MediaItem, source: Pick<MediaItem, 'serverId'>): MediaItem {
  return item.serverId ? item : { ...item, serverId: source.serverId };
}

export function mediaTitle(item: MediaItem): string {
  return item.type === 'Episode' && item.seriesName ? item.seriesName : item.name;
}

export function episodeCode(item: Pick<MediaItem, 'seasonNumber' | 'episodeNumber'>): string {
  const s = item.seasonNumber;
  const e = item.episodeNumber;
  if (!e || e < 0) return '';
  if (typeof s === 'number') {
    return `S${String(s).padStart(2, '0')}E${String(e).padStart(2, '0')}`;
  }
  return `E${String(e).padStart(2, '0')}`;
}

export function episodeLabel(item: Pick<MediaItem, 'type' | 'seasonNumber' | 'episodeNumber'>): string {
  if (item.type !== 'Episode') return '';
  const season = item.seasonNumber ? `第 ${item.seasonNumber} 季` : '';
  const episode = item.episodeNumber ? `第 ${item.episodeNumber} 集` : '';
  return [season, episode].filter(Boolean).join(' · ');
}

export function episodeDetail(item: MediaItem): string {
  const label = episodeLabel(item);
  if (item.type !== 'Episode' || !item.seriesName) return label;
  const distinctTitle = item.name !== item.seriesName && !/^第\s*\d+\s*[集话]$/u.test(item.name.trim());
  return [label, distinctTitle ? item.name : ''].filter(Boolean).join(' · ');
}

export function minutesFromTicks(ticks?: number): number {
  if (!ticks || ticks <= 0) return 0;
  return Math.max(1, Math.round(ticks / TICKS_PER_SECOND / 60));
}

export function durationLabel(ticks?: number): string {
  const mins = minutesFromTicks(ticks);
  if (!mins) return '';
  const h = Math.floor(mins / 60);
  const m = mins % 60;
  if (h > 0) return m > 0 ? `${h}小时 ${m}分钟` : `${h}小时`;
  return `${m}分钟`;
}

export function remainingDurationLabel(
  item: Pick<MediaItem, 'runtimeTicks' | 'positionTicks'>,
): string {
  if (!item.runtimeTicks || item.runtimeTicks <= 0) return '';
  let remainingTicks = item.runtimeTicks;
  if (item.positionTicks && item.positionTicks > 0) {
    remainingTicks = Math.max(0, item.runtimeTicks - item.positionTicks);
  }
  return remainingTicks > 0 ? durationLabel(remainingTicks) : '';
}

export function clockTime(seconds: number): string {
  const safe = Number.isFinite(seconds) ? Math.max(0, Math.floor(seconds)) : 0;
  const h = Math.floor(safe / 3600);
  const m = Math.floor(safe / 60) % 60;
  const s = String(safe % 60).padStart(2, '0');
  return h > 0 ? `${h}:${String(m).padStart(2, '0')}:${s}` : `${String(m).padStart(2, '0')}:${s}`;
}

/** Padded cinema clock formatter (`00:14`, `1:04:22`). */
export function formatPlayerClock(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds < 0) return '00:00';
  const total = Math.floor(seconds);
  const h = Math.floor(total / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = total % 60;
  if (h > 0) {
    return `${h}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
  }
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
}

export function progressPercent(
  item: Pick<MediaItem, 'positionTicks' | 'runtimeTicks'>,
): number {
  if (item.runtimeTicks && item.positionTicks) {
    return Math.min(100, Math.max(0, Math.round((item.positionTicks / item.runtimeTicks) * 100)));
  }
  return 0;
}

export function isPlayable(item: Pick<MediaItem, 'type'>): boolean {
  return ['Movie', 'Video', 'Episode', 'MusicVideo', 'Trailer'].includes(item.type);
}

export function yearRangeLabel(item: Pick<MediaItem, 'year'>): string {
  return item.year ? String(item.year) : '';
}

export function formatDateCN(iso?: string, fallbackYear?: number): string {
  if (iso) {
    const parsed = new Date(iso);
    if (!Number.isNaN(parsed.getTime())) {
      return `${parsed.getFullYear()}年${parsed.getMonth() + 1}月${parsed.getDate()}日`;
    }
  }
  return fallbackYear ? `${fallbackYear}年` : '';
}

export function formatBytes(bytes?: number): string {
  if (!bytes || bytes <= 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let idx = 0;
  let val = bytes;
  while (val >= 1024 && idx < units.length - 1) {
    val /= 1024;
    idx++;
  }
  return idx >= 2 ? `${val.toFixed(2)} ${units[idx]}` : `${Math.round(val)} ${units[idx]}`;
}

export function formatSpeed(bps?: number): string {
  if (!bps || bps <= 0) return '0 B/s';
  return `${formatBytes(bps)}/s`;
}

export function formatBitrate(bps?: number): string {
  if (!bps || bps <= 0) return '—';
  if (bps >= 1_000_000) return `${(bps / 1_000_000).toFixed(1)} Mbps`;
  return `${Math.round(bps / 1_000)} kbps`;
}

export function formatBitrateBadge(bitrate?: number, isKbps = false): string {
  if (!bitrate || !Number.isFinite(bitrate) || bitrate <= 0) return '';
  const mbps = isKbps ? bitrate / 1000 : bitrate / 1_000_000;
  if (mbps >= 1) return `${mbps.toFixed(1)} Mbps`;
  const kbps = isKbps ? bitrate : bitrate / 1000;
  return `${Math.round(kbps)} kbps`;
}

export function formatWireSpeedMBs(bytesPerSec?: number): string {
  if (bytesPerSec == null || !Number.isFinite(bytesPerSec) || bytesPerSec < 0) return '';
  if (bytesPerSec === 0) return '0.0 MB/s';
  const mbs = bytesPerSec / (1024 * 1024);
  if (mbs >= 0.05) return `${mbs.toFixed(1)} MB/s`;
  return `${Math.round(bytesPerSec / 1024)} KB/s`;
}

export function formatVideoCodecBadge(codec?: string): string {
  if (!codec) return '';
  const uc = codec.trim().toUpperCase();
  if (!uc || uc === 'UNKNOWN') return '';
  if (uc.includes('HEVC') || uc.includes('H265') || uc.includes('H.265')) return 'HEVC';
  if (uc.includes('H264') || uc.includes('AVC') || uc.includes('H.264')) return 'AVC';
  if (uc.includes('AV1')) return 'AV1';
  if (uc.includes('VP9')) return 'VP9';
  return uc.slice(0, 8);
}

export function formatResolutionBadge(width?: number, height?: number): string {
  const w = width ?? 0;
  const h = height ?? 0;
  if (w >= 3600 || h >= 2000) return '2160P';
  if (w >= 2500 || h >= 1400) return '1440P';
  if (w >= 1800 || h >= 1000) return '1080P';
  if (w >= 1200 || h >= 700) return '720P';
  if (h > 0) return `${h}P`;
  return '';
}

export function formatDynamicRangeBadge(isDolbyVision?: boolean, isHdr?: boolean, videoRange?: string): string {
  if (isDolbyVision) return 'DOVI';
  if (videoRange) {
    const u = videoRange.toUpperCase();
    if (u.includes('DOLBY') || u.includes('DOVI') || u.includes('DV')) return 'DOVI';
    if (u.includes('HDR10+')) return 'HDR10+';
    if (u.includes('HDR')) return 'HDR10';
    if (u.includes('HLG')) return 'HLG';
    if (u.includes('SDR')) return 'SDR';
  }
  return isHdr ? 'HDR10' : isHdr === false && videoRange ? 'SDR' : '';
}

export function formatFpsBadge(fps?: number): string {
  if (!fps || !Number.isFinite(fps) || fps <= 0) return '';
  if (Math.abs(fps - 23.976) < 0.01) return '23.98FPS';
  if (Math.abs(fps - 29.97) < 0.01) return '29.97FPS';
  if (Math.abs(fps - 59.94) < 0.01) return '59.94FPS';
  return `${Math.round(fps)}FPS`;
}

export function formatChannelsLabel(channels?: number, layout?: string): string {
  if (layout) return layout;
  if (!channels || channels <= 0) return '';
  if (channels >= 8) return '7.1';
  if (channels === 6) return '5.1';
  if (channels === 2) return '2.0';
  return `${channels}ch`;
}

export function relativeTimeCN(iso?: string): string {
  if (!iso) return '';
  const ts = new Date(iso).getTime();
  if (Number.isNaN(ts)) return iso;
  const diffSec = Math.max(0, Math.floor((Date.now() - ts) / 1000));
  if (diffSec < 60) return '刚刚';
  const mins = Math.floor(diffSec / 60);
  if (mins < 60) return `${mins} 分钟前`;
  const hours = Math.floor(mins / 60);
  if (hours < 24) return `${hours} 小时前`;
  const days = Math.floor(hours / 24);
  if (days === 1) return '昨天';
  if (days < 30) return `${days} 天前`;
  return formatDateCN(iso);
}

export function itemKindLabel(type: string): string {
  const labels: Record<string, string> = {
    Movie: '电影',
    Series: '剧集',
    Episode: '单集',
    Season: '季',
    MusicVideo: '音乐视频',
    BoxSet: '合集',
    Video: '视频',
    CollectionFolder: '媒体库',
  };
  return labels[type] ?? (type || '媒体');
}

export function localizePersonRole(person: Pick<PersonInfo, 'role' | 'type'>): string {
  if (person.role && person.role.trim()) {
    const clean = person.role.trim();
    if (clean === 'Director') return '导演';
    if (clean === 'Writer') return '编剧';
    if (clean === 'Producer') return '制片';
    return clean;
  }
  const map: Record<string, string> = {
    Director: '导演',
    Writer: '编剧',
    Producer: '制片',
    GuestStar: '客串',
    Actor: '演员',
    Composer: '配乐',
  };
  return (person.type && map[person.type]) || '演职员';
}

export function resolutionTag(item: MediaItem): string {
  return [item.resolutionLabel, item.hdrLabel].filter(Boolean).join(' ');
}

export function latencyClass(ms?: number | null): 'good' | 'warn' | 'bad' | 'idle' {
  if (ms === undefined || ms === null || ms < 0) return 'idle';
  if (ms < 80) return 'good';
  if (ms < 200) return 'warn';
  return 'bad';
}
