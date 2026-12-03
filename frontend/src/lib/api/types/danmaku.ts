export interface DanmakuSource {
  id: string;
  name: string;
  address: string;
}

export interface DanmakuMatchStatus {
  itemId: string;
  episodeId?: number;
  sourceId?: string;
  matched: boolean;
  count: number;
}

export interface DanmakuAnimeMatch {
  episodeId: number;
  animeTitle: string;
  episodeTitle: string;
  sourceId: string;
}

export interface DanmakuComment {
  timeSeconds: number;
  mode: 'top' | 'scroll' | 'bottom';
  color: number;
  text: string;
}

export interface DanmakuPayload {
  comments: DanmakuComment[];
  heatmap: number[];
  status: DanmakuMatchStatus;
}
