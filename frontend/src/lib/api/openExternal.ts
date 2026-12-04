import { isWailsRuntime } from './index';

export function safeExternalHref(raw: string): string | null {
  try {
    const url = new URL(raw);
    return (url.protocol === 'https:' || url.protocol === 'http:') && !url.username && !url.password
      ? url.href : null;
  } catch {
    return null;
  }
}

export async function openExternal(raw: string): Promise<void> {
  const href = safeExternalHref(raw);
  if (!href) {
    throw new Error('外部链接需要有效的 HTTP 或 HTTPS 地址');
  }
  if (isWailsRuntime()) {
    const { Browser } = await import('@wailsio/runtime');
    await Browser.OpenURL(href);
  } else {
    window.open(href, '_blank', 'noopener,noreferrer');
  }
}
