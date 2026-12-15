// The names of the Linager servers, for the places that are not a page of the application: the title of a window of the system. With
// one server a window is named as it always was; with several it says which server it is of ("Office · web-01").
const names = new Map<string, string>();

/** Keeps the names of the servers the application knows (a profile and the name to show for it). */
export function setServerNames(list: readonly { id: string; title: string }[]): void {
  names.clear();
  for (const s of list) names.set(s.id, s.title);
}

/** The title of a window of a device on a server: with several servers the name of the server stands before it. */
export function windowTitle(server: string, title: string): string {
  const n = names.get(server);
  return names.size > 1 && n ? `${n} · ${title}` : title;
}
