// The web resources the user may open, kept in one place for the section "Web" and the Console.
import { api, type WebResource } from '../api';

export const web = $state<{ list: WebResource[]; loaded: boolean; failed: boolean }>({ list: [], loaded: false, failed: false });

export async function loadWeb(): Promise<void> {
  try {
    web.list = await api.webList();
    web.failed = false;
  } catch {
    web.failed = true;
  } finally {
    web.loaded = true;
  }
}

/** Checks every resource (the button "Check") and shows the answers. */
export async function checkWeb(): Promise<void> {
  web.list = await api.webCheck();
}

/** One resource came back from the server: it takes the place of the old one. */
export function putWeb(r: WebResource): void {
  const i = web.list.findIndex((x) => x.id === r.id);
  if (i < 0) web.list = [...web.list, r];
  else web.list[i] = r;
}

export function dropWeb(id: number): void {
  web.list = web.list.filter((x) => x.id !== id);
}

export const resource = (id: number): WebResource | undefined => web.list.find((x) => x.id === id);
