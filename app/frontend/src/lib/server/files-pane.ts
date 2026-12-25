// What the window of the files asks of a panel, and what a panel tells the window: the bar of commands is common to both panels and
// works on the one that is active.

import type { SortDir, SortKey } from './files-sort';

/** How the panel stands now (the bar enables its buttons by it). */
export interface PaneState {
  /** A server (the whole set of actions) or the disk of this computer (the folders only: no renaming, deleting, clipboard, archives). */
  kind: 'server' | 'local';
  /** The entries shown, and how many of them are chosen. */
  count: number;
  selected: number;
  /** The clipboard holds something that can be pasted here. */
  canPaste: boolean;
  /** Something can be created or pasted into this folder. */
  canCreate: boolean;
  sortKey: SortKey;
  sortDir: SortDir;
  query: string;
  /** The folder shown, and the names of what is chosen (for a transfer). */
  path: string;
  names: string[];
}

/** The commands of the bar. A panel that does not have one ignores it (the bar shows it disabled by `PaneState`). */
export interface PaneApi {
  reload: () => Promise<boolean>;
  cutChosen: () => void;
  copyChosen: () => void;
  pasteHere: () => void;
  renameChosen: () => void;
  removeChosen: () => void;
  createNew: (kind: 'dir' | 'file') => void;
  chooseFiles: () => void;
  downloadChosen: () => void;
  showProps: () => void;
  setSort: (key: SortKey, dir?: SortDir) => void;
  setQuery: (q: string) => void;
  /** Turns the address line into a field (Ctrl+L, F4). */
  editAddress: () => void;
}

/** The look of the list: all the columns, or the names alone. */
export type ListView = 'details' | 'list';
