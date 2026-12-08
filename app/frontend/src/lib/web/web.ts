// Web resources: what is the same in the section "Web", the Console and the dialog of a resource.
import type { WebResource } from '../api';
import { t } from '../i18n.svelte';

/** The pack of the icons a resource can choose (Lucide; the server keeps the same list). */
export const WEB_ICONS = [
  'globe', 'activity', 'gauge', 'chart-line', 'database', 'hard-drive', 'server', 'container', 'box', 'blocks', 'git-branch', 'bug',
  'router', 'network', 'radio', 'cctv', 'printer', 'house', 'shield-check', 'lock', 'scroll-text', 'wrench', 'cloud', 'bot',
  'mail', 'camera', 'video', 'shield', 'laptop', 'monitor-cog', 'store', 'book-open', 'calendar', 'chart-bar', 'chart-pie', 'code',
  'users', 'user', 'tv', 'speaker', 'music', 'thermometer', 'zap', 'battery-charging', 'plug', 'usb', 'bluetooth', 'antenna',
  'radio-tower', 'satellite-dish', 'workflow', 'git-merge', 'package', 'truck', 'newspaper', 'map', 'lightbulb', 'fan', 'flame', 'droplets',
  'sun', 'moon', 'alarm-clock', 'fingerprint-pattern', 'scan-line', 'qr-code', 'cable', 'server-cog', 'database-backup', 'cloud-upload', 'cloud-cog', 'folder-open',
  'files', 'table', 'layout-dashboard', 'ticket', 'message-square', 'phone', 'headphones', 'gamepad-2', 'building-2', 'factory', 'warehouse', 'microchip',
  'circuit-board', 'boxes', 'puzzle', 'rocket', 'flask-conical', 'brain', 'sparkles',
] as const;

/** The scales of a page in a tab (1 is 100%). */
export const ZOOMS = [0.5, 0.67, 0.75, 0.8, 0.9, 1, 1.1, 1.25, 1.5, 1.75, 2] as const;

/** The next scale up (dir 1) or down (dir -1) from the current one, even when the current one is not on the list. */
export function zoomStep(cur: number, dir: 1 | -1): number {
  if (dir === 1) return ZOOMS.find((z) => z > cur + 1e-9) ?? ZOOMS[ZOOMS.length - 1];
  return [...ZOOMS].reverse().find((z) => z < cur - 1e-9) ?? ZOOMS[0];
}

/** The scale at which a page that needs `need` pixels fits into `room` pixels (not below 25%), to two places. */
export function fitZoom(room: number, need: number): number {
  if (!(room > 0) || !(need > 0)) return 1;
  return Math.max(0.25, Math.min(2, Math.floor((room / need) * 100) / 100));
}

export type Level = 'ok' | 'warn' | 'crit' | 'off' | 'chk';

/** The colour of the dot of a resource: the last check; a check that has not run yet pulses. */
export function levelOf(r: Pick<WebResource, 'state'>): Level {
  switch (r.state) {
    case 'ok':
    case 'warn':
    case 'crit':
    case 'off':
      return r.state;
    default:
      return 'chk';
  }
}

/** The resource can be opened now: the intermediary of its server is on and its agent is connected. */
export const canOpen = (r: Pick<WebResource, 'online' | 'proxy_on'>): boolean => r.online && r.proxy_on;

/** Why a check had no answer, in words (the agent says "proxy_denied", "timeout", "connection refused" and so on). */
export function whyText(text: string): string {
  const known = ['proxy_denied', 'no_module', 'timeout', 'unreachable', 'cert_changed', 'cert_untrusted', 'agent_old'];
  return known.includes(text) ? t(`web.why.${text}`) : text;
}

/** The two lines of a state: its name and the detail under it. */
export function stateText(r: WebResource): { name: string; sub: string } {
  switch (levelOf(r)) {
    case 'ok':
      return { name: t('web.st.ok'), sub: `${r.kind === 'tcp' ? t('web.st.connected') : (r.code ?? '')} · ${r.ms ?? 0} ${t('web.ms')}` };
    case 'warn':
      return { name: t('web.st.warn'), sub: r.text };
    case 'crit':
      return { name: r.text === 'proxy_denied' ? t('web.st.denied') : t('web.st.crit'), sub: whyText(r.text) };
    case 'off':
      return { name: t('web.st.off'), sub: !r.proxy_on ? t('web.off.proxy') : t('web.off.offline') };
    default:
      return { name: t('web.st.chk'), sub: '' };
  }
}

/** The host and the port of the address of a TCP resource ("[::1]:22" gives "::1"). */
export function splitHostPort(address: string): { host: string; port: string } {
  const m = /^\[(.*)\]:(\d*)$/.exec(address) ?? /^([^:]*):(\d*)$/.exec(address);
  return m ? { host: m[1], port: m[2] } : { host: address, port: '' };
}

/** The address of a TCP resource from its two fields; '' when they do not make one. */
export function joinHostPort(host: string, port: string): string {
  const h = host.trim().replace(/^\[|\]$/g, '');
  const p = Number(port.trim());
  if (!h || /[\s/?#@]/.test(h) || !/^\d+$/.test(port.trim()) || p < 1 || p > 65535) return '';
  return h.includes(':') ? `[${h}]:${p}` : `${h}:${p}`;
}

/** The target of a TCP resource is the device itself, not a host behind it. */
export const isOwnHost = (host: string): boolean => host === 'localhost' || host === '::1' || /^127\./.test(host);

/** A resource matches what was typed in the search (the name, the address and the server). */
export function matches(r: WebResource, q: string): boolean {
  const v = q.trim().toLowerCase();
  return !v || `${r.name} ${r.address} ${r.server_name}`.toLowerCase().includes(v);
}
