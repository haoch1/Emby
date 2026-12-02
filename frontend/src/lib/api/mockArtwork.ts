/* Generated browser-preview artwork, night-ferry.jpg. ImageGen prompt:
 * Create a photorealistic 35mm cinematic still for the fictional film Night Ferry. Widescreen
 * 2.39:1. A young East Asian woman in a long dark wool coat, on the right third of a rain-streaked
 * night ferry window in Hong Kong. Profile reflected in the wet glass, clear expressive eyes. Deep
 * teal water, soft amber practical light, textured wood, out-of-focus shoreline lanterns on the
 * left, daylight-blue dusk sky above. Natural film grain, cinematic composition, layered
 * atmosphere. No lettering, no logos, no badges, no borders.
 */
// Editorial Cinema Mock Artwork Engine — High-Craft Posters, Backdrops, ClearLogos, Library Covers & Rounded-Rect Studio Portraits

export interface CinemaScene {
  skyTop: string;
  skyMid: string;
  skyBot: string;
  keyLight: string;
  rimLight: string;
  accent: string;
  ink: string;
  motif: 'noir' | 'desert' | 'neon' | 'lumon' | 'alpine' | 'twilight' | 'cyber' | 'vintage';
}

export const CINEMA_SCENES = {
  punisherNoir: {
    skyTop: '#0E0F12',
    skyMid: '#1C1E24',
    skyBot: '#09090B',
    keyLight: '#6E737D',
    rimLight: '#CBD2DC',
    accent: '#E2E6EC',
    ink: '#F8F9FA',
    motif: 'noir',
  },
  outsidersVintage: {
    skyTop: '#2E2A28',
    skyMid: '#6E6359',
    skyBot: '#1E1A18',
    keyLight: '#E5B97C',
    rimLight: '#F2D7B1',
    accent: '#FFD9A8',
    ink: '#FFF8EF',
    motif: 'vintage',
  },
  duneAmber: {
    skyTop: '#1A1109',
    skyMid: '#7C4B1D',
    skyBot: '#21130A',
    keyLight: '#E89B42',
    rimLight: '#FFD28A',
    accent: '#FFE2AC',
    ink: '#FFF8ED',
    motif: 'desert',
  },
  moodCrimson: {
    skyTop: '#1E0810',
    skyMid: '#69182D',
    skyBot: '#12050A',
    keyLight: '#E04D6B',
    rimLight: '#FF9BB0',
    accent: '#FFD0DB',
    ink: '#FFF5F7',
    motif: 'neon',
  },
  severanceCyan: {
    skyTop: '#071B24',
    skyMid: '#13495E',
    skyBot: '#08141B',
    keyLight: '#35A9CC',
    rimLight: '#9BE5FA',
    accent: '#CEF4FF',
    ink: '#F2FBFF',
    motif: 'lumon',
  },
  planetEmerald: {
    skyTop: '#081D17',
    skyMid: '#1B5A49',
    skyBot: '#0A1613',
    keyLight: '#49C79B',
    rimLight: '#A8F5DA',
    accent: '#D5FFEF',
    ink: '#F2FFF9',
    motif: 'alpine',
  },
  frierenTwilight: {
    skyTop: '#141530',
    skyMid: '#3C3678',
    skyBot: '#161428',
    keyLight: '#8E7BFF',
    rimLight: '#D4CBFF',
    accent: '#EFEAFF',
    ink: '#F8F6FF',
    motif: 'twilight',
  },
  bladeCyber: {
    skyTop: '#120D1E',
    skyMid: '#3D2754',
    skyBot: '#0D131D',
    keyLight: '#E86A33',
    rimLight: '#58D6E8',
    accent: '#FFB585',
    ink: '#FFF8F3',
    motif: 'cyber',
  },
} as const satisfies Record<string, CinemaScene>;

function esc(value: string): string {
  return value.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
}

function toDataUri(svg: string): string {
  return `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`;
}

function motifLayer(scene: CinemaScene, w: number, h: number): string {
  switch (scene.motif) {
    case 'noir':
      return `
        <radialGradient id="noirSpot" cx="62%" cy="32%" r="48%">
          <stop offset="0%" stop-color="${scene.rimLight}" stop-opacity="0.34"/>
          <stop offset="55%" stop-color="${scene.keyLight}" stop-opacity="0.14"/>
          <stop offset="100%" stop-color="#09090B" stop-opacity="0"/>
        </radialGradient>
        <rect width="${w}" height="${h}" fill="url(#noirSpot)"/>
        <polygon points="${w * 0.44},0 ${w * 0.72},0 ${w * 0.56},${h} ${w * 0.28},${h}" fill="${scene.rimLight}" opacity="0.08"/>
        <polygon points="${w * 0.74},0 ${w * 0.88},0 ${w * 0.72},${h} ${w * 0.58},${h}" fill="${scene.rimLight}" opacity="0.05"/>
        <path d="M 0 ${h * 0.76} L ${w * 0.18} ${h * 0.58} L ${w * 0.36} ${h * 0.64} L ${w * 0.58} ${h * 0.48} L ${w * 0.82} ${h * 0.62} L ${w} ${h * 0.52} L ${w} ${h} L 0 ${h} Z" fill="#0A0B0E" opacity="0.82"/>
        <rect x="0" y="0" width="${w}" height="${h}" fill="url(#rainLines)" opacity="0.22"/>
      `;
    case 'desert':
      return `
        <circle cx="${w * 0.68}" cy="${h * 0.34}" r="${Math.min(w, h) * 0.24}" fill="${scene.keyLight}" opacity="0.55"/>
        <circle cx="${w * 0.68}" cy="${h * 0.34}" r="${Math.min(w, h) * 0.38}" fill="${scene.rimLight}" opacity="0.14"/>
        <path d="M0 ${h * 0.68} Q ${w * 0.32} ${h * 0.50} ${w * 0.62} ${h * 0.66} T ${w} ${h * 0.58} L ${w} ${h} L 0 ${h} Z" fill="#3D220D" opacity="0.82"/>
        <path d="M0 ${h * 0.78} Q ${w * 0.42} ${h * 0.64} ${w * 0.76} ${h * 0.78} T ${w} ${h * 0.72} L ${w} ${h} L 0 ${h} Z" fill="#1E1006" opacity="0.92"/>
      `;
    case 'neon':
      return `
        <rect x="${w * 0.62}" y="${h * 0.12}" width="${w * 0.26}" height="${h * 0.64}" rx="6" fill="${scene.keyLight}" opacity="0.22"/>
        <line x1="${w * 0.65}" y1="${h * 0.16}" x2="${w * 0.65}" y2="${h * 0.74}" stroke="${scene.rimLight}" stroke-width="2" opacity="0.45"/>
        <line x1="${w * 0.74}" y1="${h * 0.16}" x2="${w * 0.74}" y2="${h * 0.74}" stroke="${scene.rimLight}" stroke-width="2" opacity="0.32"/>
        <line x1="${w * 0.83}" y1="${h * 0.16}" x2="${w * 0.83}" y2="${h * 0.74}" stroke="${scene.rimLight}" stroke-width="2" opacity="0.22"/>
        <ellipse cx="${w * 0.58}" cy="${h * 0.42}" rx="${w * 0.24}" ry="${h * 0.32}" fill="${scene.keyLight}" opacity="0.28"/>
      `;
    case 'lumon':
      return `
        <polygon points="${w * 0.38},0 ${w * 0.66},0 ${w * 0.92},${h} ${w * 0.16},${h}" fill="${scene.keyLight}" opacity="0.14"/>
        <rect x="${w * 0.44}" y="${h * 0.18}" width="${w * 0.18}" height="${h * 0.42}" rx="4" fill="none" stroke="${scene.rimLight}" stroke-opacity="0.34" stroke-width="2"/>
        <rect x="${w * 0.48}" y="${h * 0.24}" width="${w * 0.10}" height="${h * 0.30}" rx="2" fill="${scene.rimLight}" opacity="0.16"/>
        <line x1="0" y1="${h * 0.68}" x2="${w}" y2="${h * 0.68}" stroke="${scene.rimLight}" stroke-opacity="0.22" stroke-width="1.5"/>
      `;
    case 'alpine':
      return `
        <path d="M0 ${h * 0.62} L ${w * 0.24} ${h * 0.34} L ${w * 0.46} ${h * 0.56} L ${w * 0.72} ${h * 0.26} L ${w} ${h * 0.54} L ${w} ${h} L 0 ${h} Z" fill="#10362C" opacity="0.78"/>
        <path d="M0 ${h * 0.74} L ${w * 0.34} ${h * 0.48} L ${w * 0.64} ${h * 0.68} L ${w * 0.88} ${h * 0.44} L ${w} ${h * 0.62} L ${w} ${h} L 0 ${h} Z" fill="#091D17" opacity="0.90"/>
        <path d="M ${w * 0.12} ${h * 0.22} Q ${w * 0.48} ${h * 0.06} ${w * 0.88} ${h * 0.24}" stroke="${scene.rimLight}" stroke-width="18" stroke-linecap="round" fill="none" opacity="0.18"/>
      `;
    case 'twilight':
      return `
        <circle cx="${w * 0.72}" cy="${h * 0.28}" r="${Math.min(w, h) * 0.16}" fill="${scene.rimLight}" opacity="0.45"/>
        <line x1="${w * 0.86}" y1="${h * 0.12}" x2="${w * 0.34}" y2="${h * 0.56}" stroke="${scene.accent}" stroke-width="3" opacity="0.55"/>
        <circle cx="${w * 0.26}" cy="${h * 0.24}" r="2.2" fill="#FFFFFF" opacity="0.8"/>
        <circle cx="${w * 0.42}" cy="${h * 0.16}" r="1.8" fill="#FFFFFF" opacity="0.7"/>
        <circle cx="${w * 0.62}" cy="${h * 0.19}" r="2.6" fill="#FFFFFF" opacity="0.85"/>
        <path d="M0 ${h * 0.74} Q ${w * 0.5} ${h * 0.62} ${w} ${h * 0.76} L ${w} ${h} L 0 ${h} Z" fill="#110E22" opacity="0.86"/>
      `;
    case 'cyber':
      return `
        <rect x="${w * 0.66}" y="${h * 0.14}" width="${w * 0.07}" height="${h * 0.68}" fill="#0A0E17" opacity="0.72"/>
        <rect x="${w * 0.76}" y="${h * 0.22}" width="${w * 0.09}" height="${h * 0.60}" fill="#0A0E17" opacity="0.78"/>
        <rect x="${w * 0.56}" y="${h * 0.28}" width="${w * 0.08}" height="${h * 0.54}" fill="#0A0E17" opacity="0.64"/>
        <ellipse cx="${w * 0.68}" cy="${h * 0.36}" rx="${w * 0.28}" ry="${h * 0.30}" fill="${scene.keyLight}" opacity="0.30"/>
        <ellipse cx="${w * 0.36}" cy="${h * 0.58}" rx="${w * 0.22}" ry="${h * 0.24}" fill="${scene.rimLight}" opacity="0.22"/>
      `;
    case 'vintage':
    default:
      return `
        <radialGradient id="goldHour" cx="64%" cy="46%" r="48%">
          <stop offset="0%" stop-color="${scene.rimLight}" stop-opacity="0.48"/>
          <stop offset="50%" stop-color="${scene.keyLight}" stop-opacity="0.24"/>
          <stop offset="100%" stop-color="${scene.skyBot}" stop-opacity="0"/>
        </radialGradient>
        <rect width="${w}" height="${h}" fill="url(#goldHour)"/>
        <line x1="0" y1="${h * 0.62}" x2="${w}" y2="${h * 0.62}" stroke="${scene.rimLight}" stroke-opacity="0.28" stroke-width="1.5"/>
        <path d="M 0 ${h * 0.64} Q ${w * 0.28} ${h * 0.55} ${w * 0.58} ${h * 0.63} T ${w} ${h * 0.58} L ${w} ${h} L 0 ${h} Z" fill="#2A221D" opacity="0.82"/>
        <path d="M 0 ${h * 0.78} L ${w * 0.46} ${h * 0.70} L ${w} ${h * 0.80} L ${w} ${h} L 0 ${h} Z" fill="#181310" opacity="0.92"/>
      `;
  }
}

export function makeBackdropArt(title: string, tagline: string, scene: CinemaScene): string {
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1280 720" width="1280" height="720">
  <defs>
    <linearGradient id="bg" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0%" stop-color="${scene.skyTop}"/>
      <stop offset="52%" stop-color="${scene.skyMid}"/>
      <stop offset="100%" stop-color="${scene.skyBot}"/>
    </linearGradient>
    <radialGradient id="key" cx="66%" cy="34%" r="54%">
      <stop offset="0%" stop-color="${scene.keyLight}" stop-opacity="0.62"/>
      <stop offset="58%" stop-color="${scene.skyMid}" stop-opacity="0.18"/>
      <stop offset="100%" stop-color="${scene.skyBot}" stop-opacity="0"/>
    </radialGradient>
    <pattern id="rainLines" width="24" height="24" patternUnits="userSpaceOnUse" patternTransform="rotate(14)">
      <line x1="0" y1="0" x2="0" y2="24" stroke="#FFFFFF" stroke-opacity="0.16" stroke-width="1"/>
    </pattern>
  </defs>
  <rect width="1280" height="720" fill="url(#bg)"/>
  <rect width="1280" height="720" fill="url(#key)"/>
  ${motifLayer(scene, 1280, 720)}
  <title>${esc(title)} ${esc(tagline)}</title>
</svg>`;
  return toDataUri(svg);
}

export function makePosterArt(title: string, subtitle: string, scene: CinemaScene): string {
  const safeTitle = esc(title.slice(0, 14));
  const safeSub = esc(subtitle.slice(0, 26));
  const titleSize = title.length > 8 ? 28 : 34;
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 600" width="400" height="600">
  <defs>
    <linearGradient id="pbg" x1="0" y1="0" x2="0.8" y2="1">
      <stop offset="0%" stop-color="${scene.skyTop}"/>
      <stop offset="50%" stop-color="${scene.skyMid}"/>
      <stop offset="100%" stop-color="${scene.skyBot}"/>
    </linearGradient>
    <radialGradient id="pglow" cx="55%" cy="28%" r="58%">
      <stop offset="0%" stop-color="${scene.keyLight}" stop-opacity="0.72"/>
      <stop offset="65%" stop-color="${scene.skyMid}" stop-opacity="0.2"/>
      <stop offset="100%" stop-color="${scene.skyBot}" stop-opacity="0"/>
    </radialGradient>
    <linearGradient id="pbtm" x1="0" y1="0.38" x2="0" y2="1">
      <stop offset="0%" stop-color="${scene.skyBot}" stop-opacity="0"/>
      <stop offset="68%" stop-color="${scene.skyBot}" stop-opacity="0.82"/>
      <stop offset="100%" stop-color="${scene.skyBot}" stop-opacity="0.96"/>
    </linearGradient>
    <pattern id="rainLines" width="20" height="20" patternUnits="userSpaceOnUse" patternTransform="rotate(14)">
      <line x1="0" y1="0" x2="0" y2="20" stroke="#FFFFFF" stroke-opacity="0.16" stroke-width="1"/>
    </pattern>
  </defs>
  <rect width="400" height="600" fill="url(#pbg)"/>
  <rect width="400" height="600" fill="url(#pglow)"/>
  ${motifLayer(scene, 400, 600)}
  <rect width="400" height="600" fill="url(#pbtm)"/>
  <line x1="28" y1="364" x2="88" y2="364" stroke="${scene.rimLight}" stroke-opacity="0.62" stroke-width="2"/>
  <text x="28" y="394" fill="${scene.accent}" font-family="Segoe UI,PingFang SC,sans-serif" font-size="14" font-weight="600" letter-spacing="1.6" opacity="0.92">${safeSub}</text>
  <text x="28" y="438" fill="${scene.ink}" font-family="Segoe UI,PingFang SC,sans-serif" font-size="${titleSize}" font-weight="800" letter-spacing="-0.6">${safeTitle}</text>
</svg>`;
  return toDataUri(svg);
}

export function makeClearLogoArt(title: string, subtitle = ''): string {
  const trimmed = title.trim();
  const safeSub = esc(subtitle.trim().slice(0, 32).toUpperCase());
  const colonIdx = trimmed.indexOf(':');
  const hasTwoLineSplit = trimmed.length > 16 && colonIdx > 3 && colonIdx < trimmed.length - 3;

  let line1 = trimmed;
  let line2 = '';
  if (hasTwoLineSplit) {
    line1 = trimmed.slice(0, colonIdx).trim();
    line2 = trimmed.slice(colonIdx + 1).trim();
  }

  const maxChars = Math.max(line1.length, line2.length);
  const fontSize = hasTwoLineSplit
    ? Math.max(30, Math.min(44, Math.floor(520 / Math.max(8, maxChars * 0.62))))
    : Math.max(28, Math.min(54, Math.floor(580 / Math.max(8, maxChars * 0.62))));
  const viewH = hasTwoLineSplit ? 148 : 120;
  const viewW = 640;

  const textBody = hasTwoLineSplit
    ? `${safeSub ? `<text x="4" y="24" fill="rgba(255,255,255,0.88)" filter="url(#logoShadow)" font-family="Segoe UI,PingFang SC,sans-serif" font-size="12.5" font-weight="700" letter-spacing="3.5">${safeSub}</text>` : ''}
  <text x="2" y="${safeSub ? 76 : 64}" fill="url(#logoFill)" filter="url(#logoShadow)" font-family="Georgia,Segoe UI Variable Display,PingFang SC,serif" font-size="${fontSize}" font-weight="900" letter-spacing="-0.6">${esc(line1)}</text>
  <text x="2" y="${safeSub ? 124 : 114}" fill="url(#logoFill)" filter="url(#logoShadow)" font-family="Georgia,Segoe UI Variable Display,PingFang SC,serif" font-size="${Math.round(fontSize * 0.84)}" font-weight="800" letter-spacing="0.4" opacity="0.94">${esc(line2)}</text>`
    : `${safeSub ? `<text x="4" y="30" fill="rgba(255,255,255,0.88)" filter="url(#logoShadow)" font-family="Segoe UI,PingFang SC,sans-serif" font-size="13" font-weight="700" letter-spacing="3.8">${safeSub}</text>` : ''}
  <text x="2" y="${safeSub ? 88 : 78}" fill="url(#logoFill)" filter="url(#logoShadow)" font-family="Georgia,Segoe UI Variable Display,PingFang SC,serif" font-size="${fontSize}" font-weight="900" letter-spacing="-0.8">${esc(line1)}</text>`;

  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${viewW} ${viewH}" width="${viewW}" height="${viewH}">
  <defs>
    <linearGradient id="logoFill" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0%" stop-color="#FFFFFF"/>
      <stop offset="100%" stop-color="#E4E7EE"/>
    </linearGradient>
    <filter id="logoShadow" x="-10%" y="-10%" width="120%" height="140%">
      <feDropShadow dx="0" dy="3" stdDeviation="4" flood-color="#000000" flood-opacity="0.45"/>
    </filter>
  </defs>
  ${textBody}
</svg>`;
  return toDataUri(svg);
}

export function makeLibraryCoverArt(title: string, englishTag: string, scene: CinemaScene): string {
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 440 240" width="440" height="240">
  <defs>
    <linearGradient id="lbg" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0%" stop-color="${scene.skyTop}"/>
      <stop offset="56%" stop-color="${scene.skyMid}"/>
      <stop offset="100%" stop-color="${scene.skyBot}"/>
    </linearGradient>
    <radialGradient id="lglow" cx="72%" cy="38%" r="58%">
      <stop offset="0%" stop-color="${scene.keyLight}" stop-opacity="0.68"/>
      <stop offset="100%" stop-color="${scene.skyBot}" stop-opacity="0"/>
    </radialGradient>
    <linearGradient id="lscrim" x1="0" y1="0" x2="1" y2="0">
      <stop offset="0%" stop-color="#0A0B0E" stop-opacity="0.72"/>
      <stop offset="55%" stop-color="#0A0B0E" stop-opacity="0.22"/>
      <stop offset="100%" stop-color="#0A0B0E" stop-opacity="0.06"/>
    </linearGradient>
    <pattern id="rainLines" width="16" height="16" patternUnits="userSpaceOnUse" patternTransform="rotate(14)">
      <line x1="0" y1="0" x2="0" y2="16" stroke="#FFFFFF" stroke-opacity="0.14" stroke-width="1"/>
    </pattern>
  </defs>
  <rect width="440" height="240" fill="url(#lbg)"/>
  <rect width="440" height="240" fill="url(#lglow)"/>
  ${motifLayer(scene, 440, 240)}
  <rect width="440" height="240" fill="url(#lscrim)"/>
  <title>${esc(title)} ${esc(englishTag)}</title>
</svg>`;
  return toDataUri(svg);
}

export function makeEpisodeStill(code: string, title: string, scene: CinemaScene, idx: number): string {
  const shift = (idx % 4) * 32;
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 640 360" width="640" height="360">
  <defs>
    <linearGradient id="ebg" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0%" stop-color="${scene.skyTop}"/>
      <stop offset="55%" stop-color="${scene.skyMid}"/>
      <stop offset="100%" stop-color="${scene.skyBot}"/>
    </linearGradient>
    <radialGradient id="eglow" cx="${52 + (idx % 3) * 14}%" cy="38%" r="55%">
      <stop offset="0%" stop-color="${scene.keyLight}" stop-opacity="0.62"/>
      <stop offset="100%" stop-color="${scene.skyBot}" stop-opacity="0"/>
    </radialGradient>
    <pattern id="rainLines" width="18" height="18" patternUnits="userSpaceOnUse" patternTransform="rotate(14)">
      <line x1="0" y1="0" x2="0" y2="18" stroke="#FFFFFF" stroke-opacity="0.14" stroke-width="1"/>
    </pattern>
  </defs>
  <rect width="640" height="360" fill="url(#ebg)"/>
  <rect width="640" height="360" fill="url(#eglow)"/>
  <g transform="translate(${shift - 48}, 0)">${motifLayer(scene, 640, 360)}</g>
  <title>${esc(code)} ${esc(title)}</title>
</svg>`;
  return toDataUri(svg);
}

// Refined rounded-rectangle studio portrait artwork for mock cast cards (NEVER a colored single-letter circle!)
const STUDIO_PORTRAIT_TONES = [
  { bg1: '#595958', bg2: '#222222', rim: '#d0d0cc', skin: '#c4c0bc', hair: '#333333', coat: '#393939' },
  { bg1: '#b1b0ab', bg2: '#61605e', rim: '#f3f1e9', skin: '#c2bcb5', hair: '#404040', coat: '#27272a' },
  { bg1: '#656666', bg2: '#343536', rim: '#cbcbc8', skin: '#afada9', hair: '#292929', coat: '#404142' },
];

export function makeCastPortraitArt(name: string, seedIndex: number): string {
  const tone = STUDIO_PORTRAIT_TONES[Math.abs(seedIndex) % STUDIO_PORTRAIT_TONES.length];
  const hairVariant = Math.abs(seedIndex) % 3;
  const hairPath =
    hairVariant === 0
      ? 'M 64 96 C 64 56, 136 56, 136 96 C 134 74, 118 68, 100 68 C 82 68, 66 74, 64 96 Z'
      : hairVariant === 1
        ? 'M 60 112 C 58 52, 142 52, 140 112 C 136 72, 122 64, 100 64 C 78 64, 64 72, 60 112 Z'
        : 'M 66 90 C 68 58, 132 58, 134 90 C 126 70, 74 70, 66 90 Z';

  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 260" width="200" height="260">
  <defs>
    <linearGradient id="sbg" x1="0" y1="0" x2="0.8" y2="1">
      <stop offset="0%" stop-color="${tone.bg1}"/>
      <stop offset="100%" stop-color="${tone.bg2}"/>
    </linearGradient>
    <radialGradient id="skey" cx="35%" cy="28%" r="62%">
      <stop offset="0%" stop-color="${tone.rim}" stop-opacity="0.34"/>
      <stop offset="100%" stop-color="${tone.bg2}" stop-opacity="0"/>
    </radialGradient>
    <linearGradient id="skinG" x1="0.2" y1="0" x2="0.85" y2="1">
      <stop offset="0%" stop-color="${tone.skin}"/>
      <stop offset="100%" stop-color="${tone.coat}"/>
    </linearGradient>
    <linearGradient id="vign" x1="0" y1="0.65" x2="0" y2="1">
      <stop offset="0%" stop-color="#0B0C0F" stop-opacity="0"/>
      <stop offset="100%" stop-color="#0B0C0F" stop-opacity="0.46"/>
    </linearGradient>
  </defs>
  <rect width="200" height="260" fill="url(#sbg)"/>
  <rect width="200" height="260" fill="url(#skey)"/>
  <!-- Shoulders & Collar -->
  <path d="M 18 260 C 24 202, 58 182, 100 182 C 142 182, 176 202, 182 260 Z" fill="${tone.coat}"/>
  <path d="M 78 184 L 100 214 L 122 184 Z" fill="${tone.rim}" opacity="0.24"/>
  <!-- Neck -->
  <rect x="85" y="150" width="30" height="38" rx="12" fill="${tone.skin}" opacity="0.88"/>
  <!-- Head Contour -->
  <ellipse cx="100" cy="112" rx="35" ry="44" fill="url(#skinG)"/>
  <ellipse cx="94" cy="108" rx="28" ry="36" fill="${tone.skin}" opacity="0.72"/>
  <!-- Subtle Hairline -->
  <path d="${hairPath}" fill="${tone.hair}"/>
  <!-- Subtle Rim Light Highlight -->
  <path d="M 67 110 C 67 84, 82 68, 100 68" stroke="${tone.rim}" stroke-opacity="0.45" stroke-width="2" fill="none"/>
  <rect width="200" height="260" fill="url(#vign)"/>
  <title>${esc(name)}</title>
</svg>`;
  return toDataUri(svg);
}
