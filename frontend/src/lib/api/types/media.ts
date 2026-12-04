import type { ServerProfile } from './server';

export interface LibraryView {
  id: string;
  name: string;
  serverId?: string;
  originalTitle?: string;
  collectionType?: string;
  itemCount?: number;
  primaryImageUrl?: string;
  backdropImageUrl?: string;
}

export interface MediaItem {
  id: string;
  name: string;
  type: string;
  serverId: string;
  originalTitle?: string;
  overview?: string;
  year?: number;
  premiereDate?: string;
  runtimeTicks?: number;
  positionTicks?: number;
  played?: boolean;
  isFavorite?: boolean;
  communityRating?: number;
  criticRating?: number;
  tmdbRating?: number;
  imdbRating?: number;
  genres?: string[];
  taglines?: string[];
  seriesId?: string;
  seriesName?: string;
  seasonId?: string;
  seasonNumber?: number;
  episodeNumber?: number;
  unplayedCount?: number;
  primaryImageUrl?: string;
  backdropImageUrl?: string;
  thumbImageUrl?: string;
  logoImageUrl?: string;
  mediaBadges?: string[];
  resolutionLabel?: string;
  hdrLabel?: string;
  fileSizeBytes?: number;
  container?: string;
  videoCodec?: string;
  audioCodec?: string;
  frameRate?: number;
}

export interface HomeShelf {
  libraryId: string;
  title: string;
  items: MediaItem[];
}

export interface HomeData {
  server: ServerProfile;
  heroItems: MediaItem[];
  libraries: LibraryView[];
  continueWatching: MediaItem[];
  latestShelves: HomeShelf[];
  shelfError?: string;
}

export interface LibraryQuery {
  libraryId: string;
  start?: number;
  limit?: number;
  query?: string;
  sortBy?: string;
  sortOrder?: string;
  genre?: string;
  year?: number;
  played?: boolean;
  favorite?: boolean;
  mediaType?: string;
  startIndex?: number;
  searchTerm?: string;
  unplayedOnly?: boolean;
  favoritesOnly?: boolean;
  order?: string;
  search?: string;
  filters?: { genre?: string; year?: number; watched?: string; favorite?: boolean };
}

export interface MediaPage {
  items: MediaItem[];
  total: number;
}

export interface LibraryFilterOptions {
  genres: string[];
  years: number[];
  types: string[];
}

export interface SearchGroup {
  serverId: string;
  serverName: string;
  items: MediaItem[];
  total?: number;
  error?: string;
}

export type AggregatedSection = 'resume' | 'favorites' | 'libraries';

export interface AggregatedServerGroup {
  serverId: string;
  serverName: string;
  serverType: string;
  items: MediaItem[];
  libraries: LibraryView[];
  error?: string;
}

export interface MediaStream {
  index: number;
  type: string;
  codec: string;
  displayTitle: string;
  title?: string;
  language?: string;
  isDefault?: boolean;
}

export interface MediaSourceInfo {
  id: string;
  name: string;
  container?: string;
  sizeBytes?: number;
  bitrate?: number;
  videoCodec?: string;
  audioCodec?: string;
  width?: number;
  height?: number;
  fps?: number;
  hdrLabel?: string;
  resolutionLabel?: string;
  mediaStreams: MediaStream[];
}

export interface PersonInfo {
  id: string;
  name: string;
  role?: string;
  type?: string;
  primaryImageUrl?: string;
}

export interface ChapterInfo {
  name: string;
  startTicks: number;
  imageUrl?: string;
}

export interface GalleryImage {
  url: string;
  type: string;
}

export interface MediaDetail {
  item: MediaItem;
  mediaSources: MediaSourceInfo[];
  chapters: ChapterInfo[];
  people: PersonInfo[];
  similar: MediaItem[];
  similarError?: string;
  gallery: GalleryImage[];
  studios: { id: string; name: string }[];
  externalUrls: { name: string; url: string }[];
  seasons: MediaItem[];
  externalIds: Record<string, string>;
  peopleError?: string;
  seasonsError?: string;
}

export interface WatchRecord {
  id: string;
  serverId: string;
  itemId: string;
  title: string;
  positionSeconds: number;
  durationSeconds: number;
  lastWatchedAt: string;
  posterUrl?: string;
  seriesName?: string;
  seasonNumber?: number;
  episodeNumber?: number;
  played?: boolean;
  mediaSourceId?: string;
  updatedAt?: string;
  imageUrl?: string;
  positionTicks?: number;
  durationTicks?: number;
}
