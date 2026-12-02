/**
 * Donby cinema-style padded clock formatter (`00:14`, `1:04:22`).
 */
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

export function formatChannelsLabel(channels?: number, layout?: string): string {
  if (layout) return layout;
  if (!channels || channels <= 0) return '';
  if (channels >= 8) return '7.1';
  if (channels === 6) return '5.1';
  if (channels === 2) return '2.0';
  return `${channels}ch`;
}
