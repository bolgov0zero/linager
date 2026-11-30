// Files through the clipboard of a remote desktop (RDP). From this computer to the remote one: the files that were pasted are offered to the
// remote desktop, which reads them when the person pastes there. From the remote computer to this one: the files that were copied there
// are fetched and put on the clipboard of this computer by the application (a web view cannot do that itself), so they can be pasted into
// a folder. This holds what does not need the window: the limits, the names, and the walk through the pasted folders.

/** Files up to this size are fetched when they are copied on the remote computer; bigger ones are asked about first. */
export const FILES_AUTO = 32 << 20;
/** The most that is moved in one go (the same limit the file manager has for one file). */
export const FILES_MAX = 512 << 20;
/** The most files and folders in one go. */
export const FILES_COUNT = 2000;

/** A file or a folder of a copy on the remote computer (what the RDP client tells). */
export interface RemoteFile {
  name: string;
  /** The folders above it, with backslashes. */
  path?: string;
  size: number;
  isDirectory?: boolean;
}

/** A file or a folder that was pasted here, in the form the RDP client takes it (`path` with backslashes). */
export interface PastedFile {
  file: File | null;
  name: string;
  size: number;
  lastModified: number;
  path?: string;
  isDirectory?: boolean;
}

/** The path of an item in the copy, with slashes: "folder/inner/name". */
export const relOf = (f: RemoteFile): string => [f.path, f.name].filter(Boolean).join('\\').replace(/\\/g, '/');

/** What a list holds: the files (not the folders), their bytes and the name of the first, for the message and for the audit log. */
export function summarize(list: { name: string; size: number; isDirectory?: boolean }[]): { files: number; bytes: number; first: string } {
  const files = list.filter((f) => !f.isDirectory);
  return { files: files.length, bytes: files.reduce((n, f) => n + f.size, 0), first: files[0]?.name ?? '' };
}

/** Whether a list may be moved: not too many, not too big. The text is what to say when it may not. */
export function limitOf(list: { size: number; isDirectory?: boolean }[]): '' | 'count' | 'size' {
  if (list.length > FILES_COUNT) return 'count';
  return list.reduce((n, f) => n + (f.isDirectory ? 0 : f.size), 0) > FILES_MAX ? 'size' : '';
}

/** How to treat a copy made on the remote computer: take it, ask first, or leave it. */
export function remotePlan(bytes: number): 'take' | 'ask' | 'skip' {
  return bytes > FILES_MAX ? 'skip' : bytes > FILES_AUTO ? 'ask' : 'take';
}

type Entry = {
  isFile: boolean;
  isDirectory: boolean;
  name: string;
  file?: (ok: (f: File) => void, err: (e: unknown) => void) => void;
  createReader?: () => { readEntries: (ok: (list: Entry[]) => void, err: (e: unknown) => void) => void };
};

const MAX_DEPTH = 16;

/**
 * The files of a paste or a drop, folders walked through. The entries are taken at once (the items of the event stop being valid when its
 * handler returns); the folders are read afterwards. A browser without folder entries gives the plain files.
 */
export function collectPasted(dt: DataTransfer): Promise<PastedFile[]> {
  const items = [...dt.items].filter((i) => i.kind === 'file');
  const plain = [...dt.files];
  const entries: Entry[] = [];
  for (const i of items) {
    const e = (i as unknown as { webkitGetAsEntry?: () => Entry | null }).webkitGetAsEntry?.();
    if (e) entries.push(e);
  }
  if (entries.length === 0 || entries.every((e) => e.isFile)) {
    // only files: they are what the event carries
    return Promise.resolve(plain.map((f) => ({ file: f, name: f.name, size: f.size, lastModified: f.lastModified })));
  }
  const out: PastedFile[] = [];
  const walk = async (e: Entry, dir: string, depth: number): Promise<void> => {
    if (out.length > FILES_COUNT || depth > MAX_DEPTH) return;
    if (e.isFile && e.file) {
      const f = await new Promise<File>((ok, err) => e.file!(ok, err));
      out.push({ file: f, name: f.name, size: f.size, lastModified: f.lastModified, ...(dir ? { path: dir } : {}) });
      return;
    }
    if (e.isDirectory && e.createReader) {
      out.push({ file: null, name: e.name, size: 0, lastModified: 0, isDirectory: true, ...(dir ? { path: dir } : {}) });
      const reader = e.createReader();
      const inner = dir ? `${dir}\\${e.name}` : e.name;
      for (;;) {
        const batch = await new Promise<Entry[]>((ok, err) => reader.readEntries(ok, err));
        if (batch.length === 0) break;
        for (const c of batch) await walk(c, inner, depth + 1);
      }
    }
  };
  return (async () => {
    for (const e of entries) await walk(e, '', 0);
    return out;
  })();
}
