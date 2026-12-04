export interface WindowState {
  maximized: boolean;
  fullscreen: boolean;
  alwaysOnTop: boolean;
  focused: boolean;
}

export interface ServerLine {
  id: string;
  name: string;
  address: string;
  primary?: boolean;
  active?: boolean;
  password?: string;
}

export interface ServerLineTest {
  id: string;
  latencyMs: number;
  error?: string;
}

export interface ServerProfile {
  id: string;
  name: string;
  address: string;
  username: string;
  serverType?: 'emby' | 'jellyfin';
  lines?: ServerLine[];
  activeLineId?: string;
  activeLineName?: string;
  latencyMs?: number;
  private?: boolean;
}

export interface ServerInput extends Omit<ServerProfile, 'id'> {
  id?: string;
  password?: string;
  token?: string;
  userId?: string;
}

export interface SessionState {
  serverId?: string;
  serverName?: string;
  username?: string;
  userId?: string;
}
