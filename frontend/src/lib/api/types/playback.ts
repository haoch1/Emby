import type { ChapterInfo, MediaSourceInfo } from './media';
import type { ColorPipeline } from './preferences';

export interface VideoAdjust {
  brightness: number;
  contrast: number;
  saturation: number;
  gamma: number;
}

export interface TrackInfo {
  id: number;
  title: string;
  language?: string;
  codec?: string;
  embyIndex?: number;
  type?: string;
  selected?: boolean;
}

export type PlaybackTrackInfo = TrackInfo;

export interface PlaybackCapabilities {
  libmpvAvailable: boolean;
  libmpvVersion: string;
  libmpvPath: string;
  compositionReady: boolean;
  ffmpegAvailable: boolean;
  error?: string;
}

export interface PlaybackOpenRequest {
  serverId: string;
  itemId: string;
  fromBeginning?: boolean;
  mediaSourceId?: string;
  audioStreamIndex?: number;
  subtitleStreamIndex?: number;
}

export interface PlaybackSession {
  sessionId: string;
  serverId: string;
  itemId: string;
  mediaSourceId: string;
  title: string;
  subtitle: string;
  durationSeconds: number;
  startSeconds: number;
  posterUrl: string;
  activeLineName: string;
  audioTracks: TrackInfo[];
  subtitleTracks: TrackInfo[];
  chapters: ChapterInfo[];
  activeAudioId: number;
  primarySubId: number;
  secondarySubId: number;
  skipIntroStart: number | null;
  skipIntroEnd: number | null;
  skipOutroStart: number | null;
  videoSpec: MediaSourceInfo;
}

export interface PlaybackSnapshot {
  sessionId: string;
  positionSeconds: number;
  durationSeconds: number;
  bufferedSeconds: number;
  paused: boolean;
  seeking: boolean;
  buffering: boolean;
  volume: number;
  muted: boolean;
  speed: number;
  audioTracks: TrackInfo[];
  subtitleTracks: TrackInfo[];
  chapters: ChapterInfo[];
  activeAudioId: number;
  primarySubId: number;
  secondarySubId: number;
  firstFrameReady?: boolean;
  hardwareDecode?: boolean;
  colorPipeline?: ColorPipeline;
  videoAdjust?: VideoAdjust;
  currentChapter?: number;
  primarySubDelay?: number;
  secondarySubDelay?: number;
  audioDelay?: number;
  ended?: boolean;
  endReason?: string;
  error?: string;
}

export interface PlaybackTelemetry {
  sessionId: string;
  hwdecCurrent?: string;
  videoCodec?: string;
  width?: number;
  height?: number;
  fps?: number;
  droppedFrames?: number;
  videoBitrateKbps?: number;
  audioCodec?: string;
  audioChannels?: number;
  hdrTransfer?: string;
  toneMapping?: string;
  cacheSpeedBps?: number;
  bufferedSeconds?: number;
}

export interface RemoteSubtitleOption {
  id: string;
  title: string;
  language: string;
  provider: string;
  format: string;
}

export interface LocalSubtitleSelection {
  filePath: string;
  cancelled?: boolean;
}

export interface SubtitleSyncResult {
  offsetSeconds: number;
  confidence: number;
  method: string;
  summary?: string;
  secondaryTimeScale?: number;
  secondaryOffsetSeconds?: number;
  primaryOffsetSeconds?: number;
}
