import { getPref, setPref } from './prefs';
import { onSection, type Place } from './section-memory';

// The page of the main window, kept in the hash: "" is the dashboard, "#/s/<server id>/<tab>" a server.
export interface Route {
  page: 'dash' | 'server';
  id: string;
  tab: string;
}

function parse(): Route {
  const m = /^#\/s\/([^/?]+)(?:\/([\w-]+))?/.exec(location.hash);
  return m ? { page: 'server', id: decodeURIComponent(m[1]), tab: m[2] ?? 'overview' } : { page: 'dash', id: '', tab: '' };
}

export const route = $state<Route>(parse());

// The section of the top bar, remembered between starts.
export type Section = 'dash' | 'console' | 'web';
const SKEY = 'linager.section';
const savedSection = getPref(SKEY);
export const nav = $state<{ section: Section }>({ section: savedSection === 'console' || savedSection === 'web' ? savedSection : 'dash' });

let left: Place | null = null; // the server to give back, see section-memory.ts
let reopened = '';

export function setSection(s: Section): void {
  const step = onSection(nav.section, s, route.page === 'server' ? { id: route.id, tab: route.tab } : null, left);
  nav.section = s;
  setPref(SKEY, s);
  left = step.left;
  if (step.show === 'list') showDashboard();
  else if (step.show !== 'same') {
    openServer(step.show.id, step.show.tab);
    Object.assign(route, parse()); // at once: the list must not show for a moment
    reopened = step.show.id;
  }
}

/** A server given back by the section that is gone by now: the list instead of the page that says so. */
export function leftServerGone(id: string): boolean {
  if (reopened !== id) return false;
  openDashboard();
  return true;
}

// What the tray menu of the application asks the main window for besides a server (it uses "#/s/…" for that):
// "#/tray/dash" is the dashboard, "#/tray/add" the dashboard with the window "Add server", "#/tray/health" the
// dashboard with Settings, Server.
// srv: the Linager server the row of the menu was of (the profile; "" when it did not say).
export const trayAsk = $state({ add: false, health: false, srv: '' });

window.addEventListener('hashchange', () => {
  const m = /^#\/tray\/(dash|add|health)(?:\?srv=([0-9a-f]*))?$/.exec(location.hash);
  const ask = m?.[1];
  trayAsk.srv = m?.[2] ?? '';
  if (!ask) {
    Object.assign(route, parse());
    return;
  }
  openDashboard(); // takes the fragment away, so that the same row of the menu works again
  setSection('dash');
  if (ask === 'add') trayAsk.add = true;
  if (ask === 'health') trayAsk.health = true;
});

export function openServer(id: string, tab = 'overview'): void {
  location.hash = `#/s/${encodeURIComponent(id)}/${tab}`;
}

/** The list of servers, asked for: nothing is given back after it. */
export function openDashboard(): void {
  left = null;
  showDashboard();
}

function showDashboard(): void {
  location.hash = '';
  history.replaceState(null, '', location.pathname + location.search);
  Object.assign(route, parse());
}
