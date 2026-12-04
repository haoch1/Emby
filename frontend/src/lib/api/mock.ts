import { CINEMA_SCENES, makeBackdropArt, makePosterArt, makeClearLogoArt, makeCastPortraitArt, makeEpisodeStill, type CinemaScene } from './mockArtwork';
import nightFerry from './night-ferry.jpg';
import { isLibraryHidden } from '../utils/libraries';
import { defaultPreferences, type AggregatedServerGroup, type CacheStats, type DanmakuComment, type DanmakuPayload, type EmbyBackend,
  type LibraryView, type LogEntry, type MediaDetail, type MediaItem, type MediaSourceInfo, type PlaybackSession,
  type PlaybackSnapshot, type Preferences, type ServerLine, type ServerProfile, type UpdateStatus,
  type WatchRecord, type WindowState } from './types';

interface SeedSpec {
  id: string;
  serverId: string;
  libraryId: string;
  name: string;
  originalTitle?: string;
  type: 'Movie' | 'Series';
  year: number;
  premiereDate: string;
  tmdbRating: number;
  imdbRating: number;
  criticRating?: number;
  officialRating: string;
  tagline: string;
  overview: string;
  genres: string[];
  studios: string[];
  minutes: number;
  playedPct?: number;
  watched?: boolean;
  favorite?: boolean;
  scene: CinemaScene;
  seasons?: number;
  episodesPerSeason?: number;
  cast: Array<{ name: string; role: string; type?: string }>;
}

const SEEDS: SeedSpec[] = [
  {
    id: 'm-punisher',
    serverId: 'demo-2',
    libraryId: 'lib-global-movies',
    name: '惩罚者：最后一击',
    originalTitle: 'The Punisher: Final Strike',
    type: 'Movie',
    year: 2026,
    premiereDate: '2026-04-18',
    tmdbRating: 9.0,
    imdbRating: 7.0,
    criticRating: 88,
    officialRating: 'R',
    tagline: '在霓虹褪尽的黑夜里，正义只剩最后的枪声',
    overview: '隐姓埋名多年的弗兰克·卡斯特被迫重返风暴中心。面对盘踞港口区的跨国武装网络与层层掩盖的旧案真相，他独自踏上一场没有退路的清算之战。',
    genres: ['剧情', '动作', '犯罪'],
    studios: ['Marvel Television', 'UHD Studios'],
    minutes: 132,
    playedPct: 18,
    favorite: true,
    scene: CINEMA_SCENES.punisherNoir,
    cast: [
      { name: '雷纳尔多·马库斯', role: '导演', type: 'Director' },
      { name: '乔·博恩瑟', role: 'Frank Castle' },
      { name: '黛博拉·安·沃尔', role: 'Karen Page' },
      { name: '本·巴恩斯', role: 'Billy Russo' },
      { name: '安珀·罗丝·雷瓦', role: 'Dinah Madani' },
      { name: '杰森·R·摩尔', role: 'Curtis Hoyle' },
    ],
  },
  {
    id: 'm-outsiders',
    serverId: 'demo-2',
    libraryId: 'lib-global-movies',
    name: '局外人',
    originalTitle: 'The Outsiders',
    type: 'Movie',
    year: 1983,
    premiereDate: '1983-03-25',
    tmdbRating: 7.2,
    imdbRating: 7.0,
    criticRating: 82,
    officialRating: 'PG-13',
    tagline: 'Stay gold, Ponyboy.',
    overview: '故事发生在六十年代的塔尔萨城，在这里，学生们分为南北两个帮派，南帮的都是一些含着金汤匙出生的富家子弟，而北帮则充斥着出身贫民窟的名不见经传的穷小子们，南北两帮向来势不两立水火不容，常常发生激烈的矛盾和冲突。',
    genres: ['犯罪', '剧情'],
    studios: ['American Zoetrope', 'Warner Bros.'],
    minutes: 114,
    playedPct: 4,
    favorite: false,
    scene: CINEMA_SCENES.outsidersVintage,
    cast: [
      { name: '弗朗西斯·科波拉', role: '导演', type: 'Director' },
      { name: '克里斯托弗·托马斯', role: 'Ponyboy Curtis' },
      { name: '马特·狄龙', role: 'Dallas Winston' },
      { name: '拉尔夫·马奇奥', role: 'Johnny Cade' },
      { name: '帕特里克·斯威兹', role: 'Darrel Curtis' },
      { name: '罗伯·劳', role: 'Sodapop Curtis' },
      { name: '埃米利奥·埃斯特维兹', role: 'Two-Bit Matthews' },
      { name: '汤姆·克鲁斯', role: 'Steve Randle' },
    ],
  },
  {
    id: 'm-andor',
    serverId: 'demo-2',
    libraryId: 'lib-cloud-series',
    name: '安多',
    originalTitle: 'Andor',
    type: 'Series',
    year: 2025,
    premiereDate: '2025-04-22',
    tmdbRating: 8.6,
    imdbRating: 8.4,
    criticRating: 96,
    officialRating: 'TV-14',
    tagline: '反抗的火种总在黎明之前点燃',
    overview: '在帝国高压统治逐渐成形的年代，卡西安·安多从一名只求自保的边缘拾荒者，一步步被卷入横跨星系的秘密反抗网络之中。',
    genres: ['科幻', '剧情', '动作'],
    studios: ['Lucasfilm'],
    minutes: 48,
    playedPct: 42,
    favorite: true,
    scene: CINEMA_SCENES.bladeCyber,
    seasons: 2,
    episodesPerSeason: 6,
    cast: [
      { name: '托尼·吉尔罗伊', role: '主创', type: 'Director' },
      { name: '迭戈·卢纳', role: 'Cassian Andor' },
      { name: '斯特兰·斯卡斯加德', role: 'Luthen Rael' },
      { name: '吉娜薇·欧瑞丽', role: 'Mon Mothma' },
    ],
  },
  {
    id: 'm-severance',
    serverId: 'demo-1',
    libraryId: 'lib-cn-series',
    name: '人生切割术',
    originalTitle: 'Severance',
    type: 'Series',
    year: 2025,
    premiereDate: '2025-01-17',
    tmdbRating: 8.9,
    imdbRating: 8.7,
    criticRating: 96,
    officialRating: 'TV-MA',
    tagline: '当工作与生活的记忆被彻底分割',
    overview: '马克在卢蒙工业领导一支记忆接受了“分离手术”的团队——在公司时他们毫无外界记忆，离开公司后又彻底遗忘工作中的一切。当一位前同事以神秘方式现身，真相的裂隙悄然展开。',
    genres: ['科幻', '悬疑', '剧情'],
    studios: ['Apple TV+', 'Red Hour'],
    minutes: 52,
    playedPct: 62,
    favorite: true,
    scene: CINEMA_SCENES.severanceCyan,
    seasons: 2,
    episodesPerSeason: 8,
    cast: [
      { name: '本·斯蒂勒', role: '导演', type: 'Director' },
      { name: '亚当·斯科特', role: 'Mark Scout' },
      { name: '布里特·洛薇尔', role: 'Helly R.' },
      { name: '扎克·切利', role: 'Dylan G.' },
      { name: '约翰·特托罗', role: 'Irving B.' },
      { name: '帕特丽夏·阿奎特', role: 'Harmony Cobel' },
    ],
  },
  {
    id: 'm-dune2',
    serverId: 'demo-1',
    libraryId: 'lib-4k-dv',
    name: '沙丘 2',
    originalTitle: 'Dune: Part Two',
    type: 'Movie',
    year: 2024,
    premiereDate: '2024-03-08',
    tmdbRating: 8.4,
    imdbRating: 8.5,
    criticRating: 92,
    officialRating: 'PG-13',
    tagline: '愿你的刀锋断裂，愿王者归来',
    overview: '保罗·厄崔迪与契妮及弗雷曼人汇合，在厄拉科斯的沙海深处走上复仇与觉醒之路。面对帝国的阴谋与预言的重量，他必须在挚爱与宇宙的命运之间作出抉择。',
    genres: ['科幻', '冒险', '史诗'],
    studios: ['Legendary', 'Warner Bros.'],
    minutes: 166,
    playedPct: 36,
    favorite: true,
    scene: CINEMA_SCENES.duneAmber,
    cast: [
      { name: '丹尼斯·维伦纽瓦', role: '导演', type: 'Director' },
      { name: '提莫西·查拉梅', role: 'Paul Atreides' },
      { name: '赞达亚', role: 'Chani' },
      { name: '丽贝卡·弗格森', role: 'Lady Jessica' },
      { name: '哈维尔·巴登', role: 'Stilgar' },
      { name: '奥斯汀·巴特勒', role: 'Feyd-Rautha' },
    ],
  },
  {
    id: 'm-in-the-mood',
    serverId: 'demo-1',
    libraryId: 'lib-cn-movies',
    name: '花样年华',
    originalTitle: 'In the Mood for Love',
    type: 'Movie',
    year: 2000,
    premiereDate: '2000-09-29',
    tmdbRating: 8.6,
    imdbRating: 8.1,
    criticRating: 94,
    officialRating: 'PG',
    tagline: '如果我多一张船票，你会不会跟我走',
    overview: '1962 年的香港，报馆编辑周慕云与苏丽珍同日搬入一幢公寓成为邻居。两人先后发现彼此的配偶另有隐情，在克制与试探之间，一段欲言又止的情愫在霓虹雨夜悄然蔓延。',
    genres: ['剧情', '爱情'],
    studios: ['泽东电影'],
    minutes: 98,
    favorite: true,
    scene: CINEMA_SCENES.moodCrimson,
    cast: [
      { name: '王家卫', role: '导演', type: 'Director' },
      { name: '梁朝伟', role: '周慕云' },
      { name: '张曼玉', role: '苏丽珍' },
      { name: '潘迪华', role: '孙太太' },
      { name: '萧炳林', role: '阿炳' },
    ],
  },
  {
    id: 'm-frieren',
    serverId: 'demo-1',
    libraryId: 'lib-cn-series',
    name: '葬送的芙莉莲',
    originalTitle: "Frieren: Beyond Journey's End",
    type: 'Series',
    year: 2024,
    premiereDate: '2023-09-29',
    tmdbRating: 8.9,
    imdbRating: 8.9,
    criticRating: 98,
    officialRating: 'TV-14',
    tagline: '冒险结束之后，真正了解人类的旅程才刚开始',
    overview: '打倒魔王的勇者小队凯旋归来，精灵魔法使芙莉莲在漫长岁月中送别了昔日伙伴。为了重新理解人类短暂而耀眼的生命，她与新同伴踏上前往灵魂安眠之地的旅途。',
    genres: ['动画', '奇幻', '冒险'],
    studios: ['MADHOUSE'],
    minutes: 25,
    playedPct: 48,
    favorite: true,
    scene: CINEMA_SCENES.frierenTwilight,
    seasons: 1,
    episodesPerSeason: 12,
    cast: [
      { name: '斋藤圭一郎', role: '导演', type: 'Director' },
      { name: '种崎敦美', role: '芙莉莲' },
      { name: '市之濑加那', role: '菲伦' },
      { name: '小林千晃', role: '休塔尔克' },
      { name: '冈本信彦', role: '辛美尔' },
    ],
  },
  {
    id: 'm-bladerunner',
    serverId: 'demo-1',
    libraryId: 'lib-4k-dv',
    name: '银翼杀手 2049',
    originalTitle: 'Blade Runner 2049',
    type: 'Movie',
    year: 2017,
    premiereDate: '2017-10-06',
    tmdbRating: 7.6,
    imdbRating: 8.0,
    criticRating: 88,
    officialRating: 'R',
    tagline: '比人类更像人类',
    overview: '新一代银翼杀手 K 在执行清除任务时，意外发掘了一个尘封三十年的秘密。这桩真相足以让摇摇欲坠的人类社会彻底崩塌，也驱使他踏上寻找失踪前辈戴克的旅程。',
    genres: ['科幻', '悬疑', '赛博朋克'],
    studios: ['Alcon Entertainment', 'Sony Pictures'],
    minutes: 164,
    favorite: false,
    scene: CINEMA_SCENES.bladeCyber,
    cast: [
      { name: '丹尼斯·维伦纽瓦', role: '导演', type: 'Director' },
      { name: '瑞恩·高斯林', role: 'Officer K' },
      { name: '哈里森·福特', role: 'Rick Deckard' },
      { name: '安娜·德·阿玛斯', role: 'Joi' },
      { name: '杰瑞德·莱托', role: 'Niander Wallace' },
    ],
  },
  {
    id: 'm-planet-earth',
    serverId: 'demo-3',
    libraryId: 'lib-doc',
    name: '地球脉动 III',
    originalTitle: 'Planet Earth III',
    type: 'Series',
    year: 2023,
    premiereDate: '2023-10-22',
    tmdbRating: 8.8,
    imdbRating: 8.8,
    criticRating: 95,
    officialRating: 'TV-G',
    tagline: '以 4K 杜比视界凝视蔚蓝星球的奇迹',
    overview: '大卫·爱登堡爵士再度执声，历时五年跨越六大洲拍摄极地、深海、沙漠与密林中鲜为人知的生命奇迹，记录自然在剧变时代下的壮丽韧性。',
    genres: ['纪录片', '自然'],
    studios: ['BBC Earth'],
    minutes: 58,
    playedPct: 28,
    favorite: true,
    scene: CINEMA_SCENES.planetEmerald,
    seasons: 1,
    episodesPerSeason: 8,
    cast: [
      { name: '迈克·冈顿', role: '制片人', type: 'Producer' },
      { name: '大卫·爱登堡', role: '旁白' },
      { name: '汉斯·季默', role: '配乐', type: 'Composer' },
    ],
  },
  {
    id: 'm-spirited',
    serverId: 'demo-3',
    libraryId: 'lib-family-anime',
    name: '千与千寻',
    originalTitle: 'Spirited Away',
    type: 'Movie',
    year: 2001,
    premiereDate: '2001-07-20',
    tmdbRating: 8.9,
    imdbRating: 8.6,
    criticRating: 97,
    officialRating: 'PG',
    tagline: '不管前方的路有多苦，只要走下去，就一定会看到曙光',
    overview: '少女千寻在跟随父母搬家途中误入神灵异世界，为了救回变成猪的父母，她在汤屋里工作并结识了白龙，在奇幻旅程中找回名字与勇气。',
    genres: ['动画', '奇幻', '冒险'],
    studios: ['Studio Ghibli'],
    minutes: 125,
    playedPct: 55,
    favorite: true,
    scene: CINEMA_SCENES.frierenTwilight,
    cast: [
      { name: '宫崎骏', role: '导演', type: 'Director' },
      { name: '柊瑠美', role: '荻野千寻' },
      { name: '入野自由', role: '白龙' },
    ],
  },
  {
    id: 'm-shogun',
    serverId: 'demo-1',
    libraryId: 'lib-cn-series',
    name: '漫长的季节',
    originalTitle: 'The Long Season',
    type: 'Series',
    year: 2023,
    premiereDate: '2023-04-22',
    tmdbRating: 8.7,
    imdbRating: 8.6,
    criticRating: 94,
    officialRating: 'TV-MA',
    tagline: '往前看，别回头',
    overview: '东北小城桦林，一起套牌车意外牵出横跨十八年的尘封悬案。退休火车司机王响联手老伙计与老刑警，在金黄的玉米地与往昔回声里拼凑被岁月遮掩的真相。',
    genres: ['悬疑', '剧情', '家庭'],
    studios: ['腾讯视频', '万年影业'],
    minutes: 62,
    favorite: true,
    scene: CINEMA_SCENES.duneAmber,
    seasons: 1,
    episodesPerSeason: 12,
    cast: [
      { name: '辛爽', role: '导演', type: 'Director' },
      { name: '范伟', role: '王响' },
      { name: '秦昊', role: '龚彪' },
      { name: '陈明昊', role: '马德胜' },
      { name: '李庚希', role: '沈墨' },
    ],
  },
  {
    id: 'm-chungking',
    serverId: 'demo-1',
    libraryId: 'lib-cn-movies',
    name: '重庆森林',
    originalTitle: 'Chungking Express',
    type: 'Movie',
    year: 1994,
    premiereDate: '1994-07-14',
    tmdbRating: 8.2,
    imdbRating: 8.0,
    criticRating: 89,
    officialRating: 'PG-13',
    tagline: '不知道从什么时候开始，在什么东西上面都有个日期',
    overview: '两个失恋的香港警察与两段阴差阳错的都市奇遇：金发神秘女子与凤梨罐头、加州梦与午夜快餐店，在晃动的手持镜头里留存香港最迷人的夏夜气息。',
    genres: ['剧情', '爱情', '喜剧'],
    studios: ['泽东电影'],
    minutes: 102,
    watched: true,
    favorite: false,
    scene: CINEMA_SCENES.moodCrimson,
    cast: [
      { name: '王家卫', role: '导演', type: 'Director' },
      { name: '梁朝伟', role: '警察 663' },
      { name: '王菲', role: '阿菲' },
      { name: '金城武', role: '何志武' },
      { name: '林青霞', role: '金发女杀手' },
    ],
  },
];
SEEDS.unshift({
  id: 'night-ferry', name: '夜航', originalTitle: 'Night Ferry', serverId: 'demo-1', libraryId: 'lib-cn-movies',
  year: 2025, premiereDate: '2025-09-12', minutes: 108, type: 'Movie', officialRating: 'PG',
  tmdbRating: 8.6, imdbRating: 8.3, genres: ['剧情', '悬疑'], studios: [], tagline: '渡轮靠岸之前',
  overview: '雨季的最后一班渡轮上，录音师林澄循着一段失而复得的磁带，重访母亲年轻时工作过的码头。窗外的灯火逐渐远去，她在零散的海事广播、陌生乘客的谈话与往日的录音之间，听见了一个被遗忘的名字。',
  scene: CINEMA_SCENES.moodCrimson, cast: [{ name: '梁念', role: '导演' }, { name: '林予', role: '林澄' }, { name: '陈岸', role: '轮机长' }],
});
const ticks = 10_000_000;
const demoServers: ServerProfile[] = [
  { id: 'demo-1', name: '映海影库', username: 'cinema', address: 'https://cinema.example', serverType: 'emby', activeLineId: 'demo-1-primary', activeLineName: '主线路 · 香港 BGP', latencyMs: 24 },
  { id: 'demo-2', name: '云端剧场', username: 'theater', address: 'https://cloud.example', serverType: 'emby', activeLineId: 'demo-2-primary', activeLineName: '主线路 · 东京 CN2', latencyMs: 42 },
  { id: 'demo-3', name: '家庭影库', username: 'family', address: 'http://192.168.1.88:8096', serverType: 'jellyfin', activeLineId: 'demo-3-primary', activeLineName: '主线路 · 内网直连', latencyMs: 6 },
];
const showcase = new URLSearchParams(typeof location === 'undefined' ? '' : location.search).get('demo') === '1';
const prefix = showcase ? 'emby.showcase.' : 'emby.preview.';
function read<T>(key: string, fallback: T): T {
  try { const raw = localStorage.getItem(prefix + key); return raw ? JSON.parse(raw) as T : fallback; } catch { return fallback; }
}
function save(key: string, value: unknown) { localStorage.setItem(prefix + key, JSON.stringify(value)); }
let servers = read<ServerProfile[]>('servers', showcase ? demoServers : []);
if (showcase && servers.length === 1 && servers[0]?.id === 'demo') {
  servers = structuredClone(demoServers);
}
let activeId = read('active', servers[0]?.id ?? '');
if (activeId && !servers.some(s => s.id === activeId)) {
  activeId = servers[0]?.id ?? '';
}
let prefs = read<Preferences>('prefs', structuredClone(defaultPreferences));
const defaultLines: Record<string, ServerLine[]> = showcase
  ? {
      'demo-1': [
        { id: 'demo-1-primary', name: '主线路 · 香港 BGP', address: 'https://cinema.example', primary: true, active: true },
        { id: 'demo-1-backup', name: '备用线路 · 新加坡', address: 'https://sg.cinema.example', primary: false, active: false },
      ],
      'demo-2': [
        { id: 'demo-2-primary', name: '主线路 · 东京 CN2', address: 'https://cloud.example', primary: true, active: true },
        { id: 'demo-2-backup', name: '备用线路 · 美西', address: 'https://us.cloud.example', primary: false, active: false },
      ],
      'demo-3': [
        { id: 'demo-3-primary', name: '主线路 · 内网直连', address: 'http://192.168.1.88:8096', primary: true, active: true },
        { id: 'demo-3-backup', name: '备用线路 · 远程穿透', address: 'https://nas.family.example', primary: false, active: false },
      ],
    }
  : {};
const lines = read<Record<string, ServerLine[]>>('lines', defaultLines);
const userData = read<Record<string, Partial<MediaItem>>>('items', {});
let logs: LogEntry[] = [{ time: new Date().toISOString(), level: 'INFO', scope: 'preview', message: '媒体库已就绪' }];
let cache: CacheStats = { artworkBytes: 24_915_200, artworkFiles: 46, playbackBytes: 0, playbackFiles: 0 };
const windowState: WindowState = { maximized: false, fullscreen: false, alwaysOnTop: false, focused: true };
let update: UpdateStatus = { state: 'idle', currentVersion: '1.0.0', latestVersion: '1.0.0', releaseNotes: '', percent: 0 };
const server = (id = activeId) => {
  const value = servers.find(s => s.id === id);
  if (!value) throw Error('服务器不存在');
  return value;
};
function serverLines(id: string) {
  return lines[id] ??= [{ id: 'primary', name: '主线路', address: server(id).address, primary: true, active: true }];
}
function persistServers() { save('servers', servers); save('lines', lines); save('active', activeId); }
function session() {
  const currentServer = servers.find(s => s.id === activeId);
  return { serverId: activeId, serverName: currentServer?.name ?? '', username: currentServer?.username ?? '' };
}
const source: MediaSourceInfo = {
  id: 'ultra', name: '2160p · Dolby Vision', container: 'mkv', width: 3840, height: 2160, sizeBytes: 17_276_485_632,
  bitrate: 42_600_000, videoCodec: 'HEVC', fps: 23.976, hdrLabel: 'Dolby Vision', resolutionLabel: '4K',
  mediaStreams: [
    { index: 1, type: 'Audio', codec: 'TrueHD', displayTitle: '原声 · Dolby Atmos' },
    { index: 2, type: 'Audio', codec: 'AC3', displayTitle: '国语 · 5.1' },
    { index: 3, type: 'Subtitle', codec: 'ASS', displayTitle: '简体中文 · ASS' },
    { index: 4, type: 'Subtitle', codec: 'SRT', displayTitle: 'English · SRT' },
  ],
};
const chapters = [{ name: '序幕', startTicks: 0 }, { name: '第一章', startTicks: 180 * ticks }, { name: '尾声', startTicks: 2300 * ticks }];
const catalog: MediaItem[] = [];
const details = new Map<string, MediaDetail>();
const members = new Map<string, string[]>();
for (const seed of SEEDS) {
  const photo = seed.id === 'night-ferry';
  const backdrop = photo ? nightFerry : makeBackdropArt(seed.name, seed.tagline, seed.scene);
  const item: MediaItem = {
    id: seed.id, serverId: seed.serverId, name: seed.name, type: seed.type, originalTitle: seed.originalTitle, year: seed.year,
    premiereDate: seed.premiereDate, overview: seed.overview, runtimeTicks: seed.minutes * 60 * ticks,
    positionTicks: seed.minutes * 60 * ticks * (seed.playedPct ?? 0) / 100, played: !!seed.watched, isFavorite: !!seed.favorite,
    genres: seed.genres, tmdbRating: seed.tmdbRating, imdbRating: seed.imdbRating, taglines: [seed.tagline],
    primaryImageUrl: photo ? nightFerry : makePosterArt(seed.name, seed.originalTitle ?? '', seed.scene),
    backdropImageUrl: backdrop, thumbImageUrl: backdrop, logoImageUrl: makeClearLogoArt(seed.name, seed.originalTitle),
    unplayedCount: seed.type === 'Series' && !seed.watched ? (seed.episodesPerSeason ?? 6) : 0, resolutionLabel: '4K', hdrLabel: 'DV',
    fileSizeBytes: source.sizeBytes, container: 'mkv', videoCodec: 'HEVC', audioCodec: 'TrueHD', frameRate: 23.976,
  };
  catalog.push(item);
  members.set(seed.libraryId, [...(members.get(seed.libraryId) ?? []), seed.id]);
  const detail: MediaDetail = { item, mediaSources: [source, { ...source, id: 'hd', name: '1080p · SDR',
    width: 1920, height: 1080, resolutionLabel: '1080p', hdrLabel: 'SDR', sizeBytes: 4_500_000_000, bitrate: 11_000_000 }],
    gallery: [{ url: backdrop, type: 'Backdrop' }],
    studios: seed.studios.map(name => ({ id: 'studio-' + name, name })),
    externalUrls: seed.id === 'm-bladerunner' ? [{ name: 'IMDb', url: 'https://www.imdb.com/title/tt1856101/' }] : [],
    chapters, seasons: [], similar: [], externalIds: {}, people: seed.cast.map((p, index) => ({
      ...p, id: 'person-' + p.name, primaryImageUrl: makeCastPortraitArt(p.name, index),
    })) };
  details.set(seed.id, detail);
  if (seed.type === 'Series') {
    for (let n = 1; n <= (seed.seasons ?? 1); n++) {
      const season = { ...item, id: seed.id + '-s' + n, name: '第 ' + n + ' 季', seriesId: seed.id, type: 'Season', seasonNumber: n, isFavorite: false };
      detail.seasons.push(season);
      for (let e = 1; e <= (seed.episodesPerSeason ?? 6); e++) {
        const episode = { ...season, id: season.id + '-e' + e, name: '第 ' + e + ' 集', seriesName: item.name,
          type: 'Episode', episodeNumber: e, seasonId: season.id, isFavorite: false, unplayedCount: 0, played: e === 1, positionTicks: e === 2 ? 630 * ticks : 0,
          thumbImageUrl: makeEpisodeStill('E' + e, item.name, seed.scene, e) };
        details.set(episode.id, { ...detail, item: episode, seasons: [] });
      }
    }
  }
}
function episodeContext(item?: MediaItem) {
  return { seriesName: item?.seriesName, seasonNumber: item?.seasonNumber, episodeNumber: item?.episodeNumber };
}

function demoWatchRecords(): WatchRecord[] {
  if (!showcase || servers.length === 0) return [];
  const now = Date.now();
  const seeds: Array<[string, string]> = [
    ['demo-1', 'm-severance-s2-e2'],
    ['demo-1', 'm-frieren-s1-e2'],
    ['demo-2', 'm-punisher'],
    ['demo-3', 'm-spirited'],
  ];
  return seeds.flatMap(([serverId, itemId], index) => {
    if (!servers.some(s => s.id === serverId)) return [];
    const entry = details.get(itemId);
    if (!entry) return [];
    const { item, mediaSources } = entry;
    const positionTicks = item.positionTicks ?? 0;
    const durationTicks = item.runtimeTicks ?? 0;
    return [{
      id: serverId + ':' + itemId, serverId, itemId, title: item.name, ...episodeContext(item),
      mediaSourceId: mediaSources[0]?.id, posterUrl: item.thumbImageUrl, played: item.played,
      positionTicks, durationTicks, positionSeconds: positionTicks / ticks, durationSeconds: durationTicks / ticks,
      lastWatchedAt: new Date(now - index * 86_400_000).toISOString(),
    }];
  });
}

let records: WatchRecord[] = read('records', demoWatchRecords()).map(record => ({
  ...episodeContext(details.get(record.itemId)?.item),
  ...record,
}));

function view(item: MediaItem, id = activeId): MediaItem { return { ...item, ...userData[id + ':' + item.id], serverId: id }; }
function mutate(id: string, data: Partial<MediaItem>) {
  const key = activeId + ':' + id;
  userData[key] = { ...userData[key], ...data };
  save('items', userData);
}
const serverShelves: Record<string, Array<[string, string, string]>> = {
  'demo-1': [
    ['lib-cn-movies', '华语电影', 'Chinese Cinema'],
    ['lib-cn-series', '剧集', 'TV Series'],
    ['lib-4k-dv', '杜比视界', 'Dolby Vision'],
  ],
  'demo-2': [
    ['lib-global-movies', '欧美电影', 'World Cinema'],
    ['lib-cloud-series', '海外热剧', 'Global Series'],
  ],
  'demo-3': [
    ['lib-doc', '纪录片', 'Documentaries'],
    ['lib-family-anime', '动画精选', 'Anime Collection'],
  ],
};
const allShelves: Array<[string, string, string]> = Object.values(serverShelves).flat();
function shelvesForServer(sid: string) { return serverShelves[sid] ?? allShelves; }
function serverCatalog(sid = activeId): MediaItem[] {
  return serverShelves[sid] ? catalog.filter(item => item.serverId === sid) : catalog;
}
function serverDetails(sid = activeId): MediaItem[] {
  const scoped = !!serverShelves[sid];
  return [...details.values()].map(d => d.item).filter(item => !scoped || item.serverId === sid);
}
function serverResumeItems(sid = activeId): MediaItem[] {
  return serverDetails(sid)
    .map(item => view(item, sid))
    .filter(item => item.type !== 'Series' && !item.played && (item.positionTicks ?? 0) > 0);
}
function serverFavoriteItems(sid = activeId, type = ''): MediaItem[] {
  return serverDetails(sid)
    .map(item => view(item, sid))
    .filter(item => item.isFavorite && (!type || item.type === type));
}
function libraryItems(id: string, sid = activeId) {
  return serverCatalog(sid).filter(item => !id || members.get(id)?.includes(item.id)).map(item => view(item, sid));
}
function libraries(sid = activeId): LibraryView[] {
  return shelvesForServer(sid).map(([id, name, originalTitle]) => ({
    id, name, originalTitle, serverId: sid,
    itemCount: members.get(id)?.length ?? 0, backdropImageUrl: libraryItems(id, sid)[0]?.backdropImageUrl,
  }));
}
function similar(id: string, limit: number) { return serverCatalog().filter(i => i.id !== id && i.id !== details.get(id)?.item.seriesId).slice(0, limit).map(i => view(i)); }
function detail(id: string): MediaDetail {
  const d = details.get(id);
  if (!d) throw Error('未找到该媒体');
  return { ...d, item: view(d.item), seasons: d.seasons.map(s => view(s)), similar: similar(id, 8) };
}
function tracks(src: MediaSourceInfo, type: string) {
  return src.mediaStreams.filter(t => t.type === type).map(t => ({ id: t.index, embyIndex: t.index, title: t.displayTitle, codec: t.codec }));
}
let playing: PlaybackSession | null = null;
let snapshot: PlaybackSnapshot;
let lastClock = 0;
function current(id: string) {
  if (playing?.sessionId !== id) throw Error('播放已结束');
  const now = performance.now();
  if (!snapshot.paused) snapshot.positionSeconds = Math.min(snapshot.durationSeconds, snapshot.positionSeconds + (now - lastClock) / 1000 * snapshot.speed);
  lastClock = now;
  snapshot.bufferedSeconds = Math.min(snapshot.durationSeconds, snapshot.positionSeconds + 60);
  if (snapshot.endReason !== 'stop') {
    snapshot.ended = snapshot.positionSeconds >= snapshot.durationSeconds;
    snapshot.endReason = snapshot.ended ? 'eof' : undefined;
  }
  return snapshot;
}
const bindings: Record<string, DanmakuPayload> = {};
function payload(itemId: string, comments: DanmakuComment[], episodeId = 0, sourceId = ''): DanmakuPayload {
  const heatmap = Array<number>(24).fill(0);
  for (const c of comments) heatmap[Math.min(23, Math.max(0, Math.floor(c.timeSeconds / 60)))]++;
  return bindings[itemId] = { comments, heatmap, status: { itemId, episodeId, sourceId, matched: true, count: comments.length } };
}
export const mockAdapter: EmbyBackend = {
  getWindowState: async () => ({ ...windowState }),
  windowMinimize: async () => {},
  windowToggleMaximize: async () => { windowState.maximized = !windowState.maximized; },
  windowToggleFullscreen: async () => { windowState.fullscreen = !windowState.fullscreen; },
  windowSetAlwaysOnTop: async on => { windowState.alwaysOnTop = on; },
  windowClose: async () => {},
  getPlaybackCapabilities: async () => ({ libmpvAvailable: false, libmpvVersion: '', libmpvPath: '', compositionReady: false, ffmpegAvailable: false }),
  getSession: async () => session(),
  listServers: async () => structuredClone(servers),
  saveServer: async input => {
    const url = new URL(input.address);
    if (!['http:', 'https:'].includes(url.protocol)) throw Error('请输入 HTTP 或 HTTPS 地址');
    const id = input.id || crypto.randomUUID();
    const profile: ServerProfile = { ...servers.find(s => s.id === id), id, name: input.name || url.hostname, address: input.address,
      username: input.username, private: input.private, serverType: input.serverType, activeLineId: 'primary', activeLineName: '主线路' };
    servers = [...servers.filter(s => s.id !== id), profile];
    if (!activeId) activeId = id;
    const primary = serverLines(id).find(line => line.primary);
    if (primary) primary.address = input.address;
    persistServers();
    return profile;
  },
  deleteServer: async id => {
    servers = servers.filter(s => s.id !== id);
    delete lines[id];
    if (activeId === id) activeId = servers[0]?.id ?? '';
    persistServers();
  },
  switchServer: async id => { server(id); activeId = id; persistServers(); return session(); },
  listServerLines: async id => structuredClone(serverLines(id)),
  syncServerLines: async id => structuredClone({ ...server(id), lines: serverLines(id) }),
  saveServerLine: async (id, line) => {
    const address = new URL(line.address);
    if (!['http:', 'https:'].includes(address.protocol)) throw Error('地址无效');
    const next = { id: line.id || crypto.randomUUID(), name: line.name, address: address.href, primary: !!line.primary, active: !!line.active };
    lines[id] = [...serverLines(id).filter(l => l.id !== next.id), next];
    persistServers();
    return server(id);
  },
  deleteServerLine: async (id, lineId) => {
    if (serverLines(id).some(l => l.id === lineId && (l.primary || l.active))) throw Error('请保留主线路及正在使用的线路');
    lines[id] = lines[id].filter(l => l.id !== lineId);
    persistServers();
    return server(id);
  },
  switchServerLine: async (id, lineId) => {
    const selected = serverLines(id).find(l => l.id === lineId);
    if (!selected) throw Error('找不到线路');
    lines[id].forEach(l => { l.active = l.id === lineId; });
    Object.assign(server(id), { activeLineId: lineId, activeLineName: selected.name });
    persistServers();
    return server(id);
  },
  testServerLines: async id => {
    const base = server(id).latencyMs ?? 22;
    return serverLines(id).map((l, i) => ({ id: l.id, latencyMs: base + i * 19 }));
  },
  getHomeData: async () => {
    const visible = libraries(activeId).filter(l => !isLibraryHidden(prefs.hiddenLibraryIds, activeId, l.id));
    return {
      server: server(), libraries: visible, heroItems: serverCatalog(activeId).slice(0, 6).map(i => view(i)),
      continueWatching: serverResumeItems(activeId).slice(0, 10),
      latestShelves: visible.slice(0, 2).map(l => ({ libraryId: l.id, title: l.name, items: libraryItems(l.id, activeId) })),
    };
  },
  getLibraries: async (serverId?: string) => libraries(serverId || activeId),
  getResumeItems: async serverId => serverResumeItems(serverId).slice(0, 24),
  getLatestShelf: async (serverId, libraryId) => libraryItems(libraryId, serverId),
  getLibraryItems: async q => {
    const items = libraryItems(q.libraryId).filter(i => (!q.genre || i.genres?.includes(q.genre)) && (!q.year || q.year === i.year)
      && (!q.favorite || i.isFavorite) && (q.played == null || q.played === !!i.played)
      && (!q.mediaType || i.type === q.mediaType) && (!q.query || i.name.toLowerCase().includes(q.query.toLowerCase())));
    if (q.sortBy === 'name' || q.sortBy === 'SortName') items.sort((a,b) => a.name.localeCompare(b.name));
    else if (q.sortBy === 'rating' || q.sortBy === 'CommunityRating') items.sort((a, b) => (a.tmdbRating ?? 0) - (b.tmdbRating ?? 0));
    else if (q.sortBy === 'premiere' || q.sortBy === 'year' || q.sortBy === 'PremiereDate') {
      items.sort((a,b) => (a.premiereDate || String(a.year ?? 0)).localeCompare(b.premiereDate || String(b.year ?? 0)));
    }
    if (q.sortOrder === 'desc') items.reverse();
    return { items: items.slice(q.start ?? 0, (q.start ?? 0) + (q.limit ?? 100)), total: items.length };
  },
  getLibraryFilters: async id => {
    const items = libraryItems(id);
    return { genres: [...new Set(items.flatMap(i => i.genres ?? []))], years: [...new Set(items.map(i => i.year ?? 0))], types: [...new Set(items.map(i => i.type))] };
  },
  getItemDetail: async id => detail(id),
  getItemDetailOverview: async id => ({ ...detail(id), seasons: [], similar: [] }),
  getItemCredits: async id => detail(id).people,
  getEpisodeDetailForSeason: async id => detail(id),
  getEpisodeDetail: async id => detail(id),
  getSeasons: async id => detail(id).seasons,
  getEpisodes: async (seriesId, seasonId) => [...details.values()].filter(d => d.item.seriesId === seriesId && d.item.seasonId === seasonId).map(d => view(d.item)),
  getSimilarItems: async (id, limit) => similar(id, limit),
  getItemGallery: async id => detail(id).gallery,
  getStudioItems: async (id, limit) => serverCatalog().filter(i => details.get(i.id)?.studios.some(s => s.id === id)).slice(0, limit).map(i => view(i)),
  getStudioItemsByName: async (name, limit) => serverCatalog().filter(i => details.get(i.id)?.studios.some(s => s.name === name)).slice(0, limit).map(i => view(i)),
  getPersonItems: async (id, limit) => serverCatalog().filter(i => details.get(i.id)?.people.some(p => p.id === id)).slice(0, limit).map(i => view(i)),
  getPersonItemsByName: async (name, limit) => serverCatalog().filter(i => details.get(i.id)?.people.some(p => p.name === name)).slice(0, limit).map(i => view(i)),
  searchMedia: async (q, scope, limit) => servers.filter(s => scope === 'all' ? !s.private || s.id === activeId : s.id === (scope || activeId)).map(s => ({
    serverId: s.id, serverName: s.name, items: serverCatalog(s.id).filter(i => [i.name, i.originalTitle].join(' ').toLowerCase().includes(q.trim().toLowerCase())).slice(0, limit).map(i => view(i, s.id)),
  })),
  searchPeople: async (q, scope, limit) => {
    const people = new Map([...details.values()].flatMap(d => d.people.map(p => [p.id, p] as const)));
    const matches = [...people.values()].filter(p => p.name.toLowerCase().includes(q.trim().toLowerCase()));
    return servers.filter(s => scope === 'all' ? !s.private || s.id === activeId : s.id === (scope || activeId)).map(s => ({
      serverId: s.id, serverName: s.name, total: matches.length,
      items: matches.slice(0, limit).map(p => ({ ...p, type: 'Person', serverId: s.id })),
    }));
  },
  getAggregatedView: async (section, includePrivate = false): Promise<AggregatedServerGroup[]> => {
    const visibleServers = servers.filter(s => includePrivate || !s.private || s.id === activeId);
    return visibleServers.map(s => {
      const sid = s.id;
      const serverType = s.serverType ?? 'emby';
      if (section === 'libraries') {
        return {
          serverId: sid,
          serverName: s.name,
          serverType,
          items: [],
          libraries: libraries(sid).filter(l => !isLibraryHidden(prefs.hiddenLibraryIds, sid, l.id)),
        };
      }
      if (section === 'favorites') {
        return {
          serverId: sid,
          serverName: s.name,
          serverType,
          items: serverFavoriteItems(sid).slice(0, 48),
          libraries: [],
        };
      }
      return {
        serverId: sid,
        serverName: s.name,
        serverType,
        items: serverResumeItems(sid).slice(0, 16),
        libraries: [],
      };
    });
  },
  toggleFavorite: async (id, isFavorite) => { mutate(id, { isFavorite }); return isFavorite; },
  markPlayed: async (id, played) => { mutate(id, { played, positionTicks: 0 }); return played; },
  resetProgress: async id => { mutate(id, { positionTicks: 0 }); },
  getFavorites: async (type, limit) => serverFavoriteItems(activeId, type).slice(0, limit),
  openPlayback: async req => {
    const { item, mediaSources } = detail(req.itemId);
    const src = mediaSources.find(s => s.id === req.mediaSourceId) ?? mediaSources[0];
    playing = { sessionId: crypto.randomUUID(), serverId: req.serverId, itemId: item.id, mediaSourceId: src.id, title: item.name,
      subtitle: item.seriesName ?? '', durationSeconds: (item.runtimeTicks ?? 0) / ticks,
      startSeconds: req.fromBeginning ? 0 : (item.positionTicks ?? 0) / ticks, posterUrl: item.backdropImageUrl ?? '',
      activeLineName: server().activeLineName ?? '', audioTracks: tracks(src, 'Audio'), subtitleTracks: tracks(src, 'Subtitle'), chapters,
      activeAudioId: req.audioStreamIndex ?? 1, primarySubId: req.subtitleStreamIndex ?? 3, secondarySubId: -1,
      skipIntroStart: 8, skipIntroEnd: 66, skipOutroStart: (item.runtimeTicks ?? 0) / ticks - 90, videoSpec: src };
    snapshot = { ...playing, positionSeconds: playing.startSeconds, bufferedSeconds: Math.min(playing.durationSeconds, playing.startSeconds + 60), paused: false, seeking: false,
      buffering: false, volume: 80, muted: false, speed: prefs.defaultSpeed };
    lastClock = performance.now();
    return playing;
  },
  playbackCommand: async (id, cmd, json) => {
    const s = current(id);
    const value = json ? JSON.parse(json) : null;
    switch (cmd) {
      case 'play': s.paused = false; break;
      case 'pause': s.paused = true; break;
      case 'toggle-pause': s.paused = !s.paused; break;
      case 'seek': s.positionSeconds = Number(value); break;
      case 'seek-rel': s.positionSeconds += Number(value); break;
      case 'set-volume': s.volume = Number(value); break;
      case 'set-mute': s.muted = Boolean(value); break;
      case 'set-speed': s.speed = Number(value); break;
      case 'set-audio': s.activeAudioId = Number(value); break;
      case 'set-sub-primary': s.primarySubId = Number(value); break;
      case 'set-sub-secondary': s.secondarySubId = Number(value); break;
      case 'set-sub-delay': s.primarySubDelay = Number(value); break;
      case 'set-sub-secondary-delay': s.secondarySubDelay = Number(value); break;
      case 'set-audio-delay': s.audioDelay = Number(value); break;
      case 'set-hwdec': s.hardwareDecode = Boolean(value); break;
      case 'set-color-pipeline': s.colorPipeline = value; break;
      case 'set-video-adjust': s.videoAdjust = value; break;
      case 'set-chapter': s.currentChapter = Number(value); s.positionSeconds = (chapters[Number(value)]?.startTicks ?? 0) / ticks; break;
      case 'undo-subtitle-sync': s.primarySubDelay = 0; s.secondarySubDelay = 0; break;
      case 'stop': s.paused = true; s.ended = true; s.endReason = 'stop'; break;
    }
    s.positionSeconds = Math.min(s.durationSeconds, Math.max(0, s.positionSeconds));
    return { ...current(id) };
  },
  applySubtitleStyle: async () => {},
  setNativeVideoBounds: async () => {},
  getPlaybackSnapshot: async id => ({ ...current(id) }),
  closePlayback: async (id, positionSeconds) => {
    if (!playing || playing.sessionId !== id) return;
    const played = positionSeconds >= playing.durationSeconds * 0.95;
    mutate(playing.itemId, { positionTicks: played ? 0 : positionSeconds * ticks, played });
    const record: WatchRecord = { id: playing.serverId + ':' + playing.itemId, itemId: playing.itemId, serverId: playing.serverId,
      title: playing.title, ...episodeContext(details.get(playing.itemId)?.item), mediaSourceId: playing.mediaSourceId, played, positionTicks: positionSeconds * ticks, durationTicks: playing.durationSeconds * ticks,
      positionSeconds, durationSeconds: playing.durationSeconds, lastWatchedAt: new Date().toISOString(), posterUrl: playing.posterUrl };
    records = [record, ...records.filter(r => r.id !== record.id)];
    save('records', records);
    playing = null;
  },
  refreshPlaybackStats: async sessionId => ({ sessionId, videoCodec: 'HEVC', width: 3840, height: 2160, fps: 23.976, droppedFrames: 0, hwdecCurrent: 'preview', bufferedSeconds: 60 }),
  searchRemoteSubtitles: async (_id, language) => [{ id: 'preview-sub', title: '官方字幕', language, provider: '媒体库', format: 'srt' }],
  loadRemoteSubtitle: (id, subtitle, secondary) => mockAdapter.addExternalSubtitle(id, subtitle.title, secondary),
  pickLocalSubtitleFile: async () => ({ filePath: '', cancelled: true }),
  addExternalSubtitle: async (id, path, secondary) => {
    const s = current(id);
    const track = { id: 100 + s.subtitleTracks.length, title: path.split(/[\\/]/).at(-1) ?? path };
    s.subtitleTracks = [...s.subtitleTracks, track];
    if (secondary) s.secondarySubId = track.id; else s.primarySubId = track.id;
    return { ...s };
  },
  syncDualSubtitles: async () => ({ offsetSeconds: 0, confidence: 1, method: 'preview' }),
  syncAudioSubtitle: async () => ({ offsetSeconds: 0, confidence: 1, method: 'preview' }),
  getDanmakuStatus: async itemId => bindings[itemId]?.status ?? { itemId, matched: false, count: 0 },
  rematchDanmaku: itemId => mockAdapter.getDanmakuStatus(itemId),
  searchDanmaku: async (keyword, sourceId) => (prefs.danmaku.sources ?? []).filter(s => !sourceId || s.id === sourceId)
    .map(s => ({ episodeId: 101, animeTitle: keyword, episodeTitle: '第 1 集', sourceId: s.id })),
  loadDanmakuComments: async (id, episode, sourceId) => payload(id, ['这个镜头很美', '原来伏笔藏在这里', '喜欢这段配乐'].map((text,i) => ({ timeSeconds: 3 + i * 9, mode: 'scroll', color: 0xffffff, text })), episode, sourceId),
  importDanmakuXML: async (id, xml) => {
    const doc = new DOMParser().parseFromString(xml, 'text/xml');
    if (doc.querySelector('parsererror')) throw Error('XML 格式无效');
    return payload(id, Array.from(doc.querySelectorAll('d'), node => {
      const [time, mode, , color] = (node.getAttribute('p') ?? '').split(',');
      return { timeSeconds: Number(time) || 0, color: Number(color) || 0xffffff,
        mode: mode === '5' ? 'top' : mode === '4' ? 'bottom' : 'scroll', text: node.textContent ?? '' };
    }));
  },
  listDanmakuSources: async () => prefs.danmaku.sources,
  saveDanmakuSources: async sources => { prefs.danmaku.sources = sources; save('prefs', prefs); return sources; },
  listWatchRecords: async filter => records.filter(r => !filter || filter === 'all' || r.serverId === filter || (filter === 'played' && r.played) || (filter === 'unplayed' && !r.played) || (filter === 'resume' && !r.played && r.positionSeconds > 0)),
  removeWatchRecord: async id => { records = records.filter(r => r.id !== id); save('records', records); },
  clearWatchRecords: async () => { records = []; save('records', records); },
  getPreferences: async () => structuredClone(prefs),
  savePreferences: async value => { save('prefs', value); prefs = structuredClone(value); return prefs; },
  resetPreferences: async () => { prefs = structuredClone(defaultPreferences); save('prefs', prefs); return prefs; },
  getCacheStats: async () => ({ ...cache }),
  clearCache: async scope => { if (scope !== 'playback') cache = { ...cache, artworkBytes: 0, artworkFiles: 0 }; return cache; },
  openDataDir: async () => { throw Error('数据目录仅在桌面应用中可用'); },
  getRuntimeLogs: async (level, query, limit) => logs.filter(l => (!level || level === 'all' || l.level === level) && l.message.includes(query)).slice(-limit),
  clearRuntimeLogs: async () => { logs = []; },
  getUpdateStatus: async () => ({ ...update }),
  checkForUpdates: async () => update = { ...update, state: 'upToDate' },
  downloadUpdate: async () => update = { ...update, state: 'upToDate' },
  applyUpdateAndRestart: async () => { throw Error('浏览器预览没有可安装的更新'); },
  cancelUpdate: async () => update = { ...update, state: 'idle' },
};
