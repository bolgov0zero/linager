// What the application remembers about the window of a remote screen, per device (kept in the preferences of the application, never on
// the Linager server) and about the sidebar of the page of a server (one choice for all the servers).
//
// The key holds the plain id of the device: with several Linager servers an id of the lists carries its server too, and the same
// device must find its choice from the Console, from its page and from a window of its own. (The id of both together would also be
// over the length of a key that the application takes.)
import { splitId } from './fleet.ts';

const deviceKey = (name: string, id: string): string => `linager.${name}.${splitId(id).id}`;
export type AsstDisplay = 'fit' | 'fill' | 'real';
export type RdpScale = 'fit' | 'real';

export const asstDisplayKey = (id: string): string => deviceKey('asst.display', id);
export const asstMonitorKey = (id: string): string => deviceKey('asst.monitor', id);
export const rdpScaleKey = (id: string): string => deviceKey('rdp.scale', id);
export const rdpAutoKey = (id: string): string => deviceKey('rdp.auto', id);
export const rdpLoginKey = (id: string): string => deviceKey('desktop.login', id);
/** One key for every server: a folded sidebar is folded on all the pages of servers. */
export const SIDEBAR_KEY = 'linager.sp.collapsed';

export const parseAsstDisplay = (v: string | null): AsstDisplay => (v === 'fill' || v === 'real' ? v : 'fit');
export const parseRdpScale = (v: string | null): RdpScale => (v === 'real' ? 'real' : 'fit');
/** The monitor of the Assistant: its index, -1 for all as one picture; null when nothing was chosen. */
export const parseMonitor = (v: string | null): number | null => (v !== null && /^(-1|\d{1,2})$/.test(v) ? Number(v) : null);
/** A flag stored as "1" or "0"; anything else (nothing stored) is the default. */
export const parseFlag = (v: string | null, fallback: boolean): boolean => (v === '1' ? true : v === '0' ? false : fallback);
export const flagValue = (on: boolean): string => (on ? '1' : '0');
