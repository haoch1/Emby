import type { DanmakuSource } from './danmaku';

export type ThemeMode = 'system' | 'light' | 'dark';

export interface ColorPipeline {
  dynamicRange: 'auto' | 'hdr' | 'sdr';
  toneMapping: 'auto' | 'bt.2446a' | 'spline' | 'hable';
  rangeBoost: 'off' | 'low' | 'medium' | 'high';
  colorMode: 'standard' | 'vivid' | 'cinema';
  deinterlace: boolean;
}

export interface SubtitleStyleConfig {
  primaryLang: string;
  secondaryLang: string;
  dualEnabled: boolean;
  rememberPerSeries: boolean;
  fontFamily: string;
  fontSize: number;
  scale: number;
  secondaryScale: number;
  primaryColor: string;
  secondaryColor: string;
  outlineWidth: number;
  shadowDepth: number;
  bgOpacity: number;
  bottomMarginPct: number;
  lineGapPx: number;
  hudLiftPct: number;
  overrideAss: string;
  zhConvert: 'off' | 's2t' | 't2s';
  autoAlignEnabled: boolean;
}

export interface DanmakuPreferences {
  enabled: boolean;
  autoMatch: boolean;
  zhConvert: 'off' | 's2t' | 't2s';
  opacity: number;
  fontSize: number;
  speed: number;
  displayArea: number;
  maxLines: number;
  bold: boolean;
  showHeatmap: boolean;
  offsetSeconds: number;
  blockKeywords: string;
  sources: DanmakuSource[];
}

export interface NetworkPreferences {
  proxyMode: 'system' | 'direct' | 'custom';
  proxyUrl: string;
  allowInsecureTls: boolean;
  redirectCacheEnabled: boolean;
  prefetchConcurrency: number;
  imageCacheLimitMB: number;
}

export interface Preferences {
  theme: ThemeMode;
  sidebarCollapsed: boolean;
  showCarousel: boolean;
  showRatingBadges: boolean;
  showUnplayedBadges: boolean;
  posterScale: 'compact' | 'standard' | 'large';
  hiddenLibraryIds: string[];
  hardwareDecode: boolean;
  colorPipeline: ColorPipeline;
  defaultSpeed: number;
  seekStepSeconds: number;
  autoPlayNext: boolean;
  skipIntroOutro: boolean;
  subtitle: SubtitleStyleConfig;
  danmaku: DanmakuPreferences;
  network: NetworkPreferences;
  updateChannel: 'stable' | 'prerelease';
}

export const defaultPreferences: Preferences = {
  theme: 'system',
  sidebarCollapsed: false,
  showCarousel: false,
  showRatingBadges: true,
  showUnplayedBadges: true,
  posterScale: 'standard',
  hiddenLibraryIds: [],
  hardwareDecode: true,
  colorPipeline: {
    dynamicRange: 'auto',
    toneMapping: 'auto',
    rangeBoost: 'off',
    colorMode: 'standard',
    deinterlace: false,
  },
  defaultSpeed: 1,
  seekStepSeconds: 10,
  autoPlayNext: true,
  skipIntroOutro: false,
  subtitle: {
    primaryLang: 'zh-Hans',
    secondaryLang: 'en',
    dualEnabled: false,
    rememberPerSeries: true,
    fontFamily: 'Segoe UI Variable Display',
    fontSize: 36,
    scale: 1,
    secondaryScale: 0.68,
    primaryColor: '#FFFFFF',
    secondaryColor: '#F5A623',
    outlineWidth: 3,
    shadowDepth: 2,
    bgOpacity: 0,
    bottomMarginPct: 8,
    lineGapPx: 6,
    hudLiftPct: 8,
    overrideAss: 'no',
    zhConvert: 'off',
    autoAlignEnabled: false,
  },
  danmaku: {
    enabled: false,
    autoMatch: true,
    zhConvert: 'off',
    opacity: 0.8,
    fontSize: 24,
    speed: 1,
    displayArea: 0.5,
    maxLines: 10,
    bold: false,
    showHeatmap: true,
    offsetSeconds: 0,
    blockKeywords: '',
    sources: [
      { id: 'dandan-official', name: '弹弹Play 官方源', address: 'https://api.dandanplay.net/api/v2' },
    ],
  },
  network: {
    proxyMode: 'system',
    proxyUrl: '',
    allowInsecureTls: false,
    redirectCacheEnabled: true,
    prefetchConcurrency: 0,
    imageCacheLimitMB: 512,
  },
  updateChannel: 'stable',
};
