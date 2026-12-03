import { getPref, setPref } from './prefs';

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

export function setSection(s: Section): void {
  nav.section = s;
  setPref(SKEY, s);
  if (route.page === 'server') openDashboard();
}

// What the tray menu of the application asks the main window for besides a server (it uses "#/s/…" for that):
// "#/tray/dash" is the dashboard, "#/tray/add" the dashboard with the window "Add server".
export const trayAsk = $state({ add: false });

window.addEventListener('hashchange', () => {
  const ask = /^#\/tray\/(dash|add)$/.exec(location.hash)?.[1];
  if (!ask) {
    Object.assign(route, parse());
    return;
  }
  openDashboard(); // takes the fragment away, so that the same row of the menu works again
  setSection('dash');
  if (ask === 'add') trayAsk.add = true;
});

export function openServer(id: string, tab = 'overview'): void {
  location.hash = `#/s/${encodeURIComponent(id)}/${tab}`;
}

export function openDashboard(): void {
  location.hash = '';
  history.replaceState(null, '', location.pathname + location.search);
  Object.assign(route, parse());
}
