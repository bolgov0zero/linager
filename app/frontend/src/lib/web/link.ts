// A link that a page of a resource wants to open in a new tab (no imports: the tests load this file as it is).
/** Where a link that a page of a resource wants to open in a new tab leads: a page of the same resource (its path and query, for a new tab of the Console), or another site (for the browser of the system). Null for what is not an address of the web. */
export type LinkTarget = { kind: 'page'; path: string } | { kind: 'external'; url: string };
export function linkTarget(href: string, frameOrigin: string, resourceAddress: string): LinkTarget | null {
  let u: URL, r: URL;
  try {
    u = new URL(href);
    r = new URL(resourceAddress);
  } catch {
    return null;
  }
  if (u.protocol !== 'http:' && u.protocol !== 'https:') return null;
  const port = (x: URL): string => x.port || (x.protocol === 'https:' ? '443' : '80');
  // the page itself knows only the loopback address of the proxy, but links with the real address of the resource are met too
  if (u.origin === frameOrigin || (u.hostname.toLowerCase() === r.hostname.toLowerCase() && port(u) === port(r))) return { kind: 'page', path: `${u.pathname}${u.search}` };
  return { kind: 'external', url: u.href };
}
