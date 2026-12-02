// The list of the accounts of a server: one shape for Linux and Windows, so that both are drawn the same way (UsersView).
export interface AccountRow {
  name: string;
  /** The full name or the description; empty when there is none. */
  desc: string;
  /** The badge of the rights of an administrator; null for a plain account. */
  rights: { text: string; tone: 'warn' | 'crit' } | null;
  groups: string[];
  lastLogin: string;
  lastFrom: string;
  sessions: number;
  /** Why the account cannot sign in ("locked", "turned off"); empty when it can. */
  off: string;
  /** Another mark next to the name ("protected", "built-in administrator"). */
  mark: string;
  /** An account of the system: hidden until it is asked for. */
  system: boolean;
  /** Further facts of the dialog of the account. */
  info: { label: string; value: string; mono?: boolean }[];
}

export interface AccountSession {
  key: string;
  user: string;
  /** How and since when ("SSH · 10.0.0.2 · 02 Dec 10:15"). */
  sub: string;
  /** Ends it; absent when it cannot be ended from here. */
  end?: () => void;
}

export interface AccountFilter { admins: boolean; online: boolean; system: boolean; q: string }

/**
 * The accounts to show. The accounts of the system are left out unless they are asked for: by their chip, by a search
 * (looking for "root" finds it) or by "signed in now" (a session of root is a session).
 */
export function filterAccounts(rows: readonly AccountRow[], f: AccountFilter): AccountRow[] {
  const q = f.q.trim().toLowerCase();
  return rows.filter((r) => {
    if (r.system && !f.system && !f.online && !q) return false;
    if (f.admins && !r.rights) return false;
    if (f.online && r.sessions === 0) return false;
    return !q || `${r.name} ${r.desc} ${r.groups.join(' ')}`.toLowerCase().includes(q);
  });
}

/** The built-in accounts of Windows that stand turned off: the administrator (500), the guest (501), DefaultAccount (503), WDAG (504). */
export const windowsSystemAccount = (sid: string, enabled: boolean): boolean => !enabled && /^S-1-5-21-.*-50[0134]$/.test(sid);
