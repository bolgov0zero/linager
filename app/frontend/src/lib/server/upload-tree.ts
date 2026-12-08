// What a drop from the computer carries: files, and folders walked through so that they arrive as folders.

export interface TreeFile {
  file: File;
  /** Where it goes under the folder of the drop, with slashes: "photos/2026/a.jpg". */
  path: string;
}

export interface Dropped {
  /** The folders to make, a parent before its children; empty ones are among them. */
  dirs: string[];
  files: TreeFile[];
}

/** An entry of the File System Access of a web view (webkitGetAsEntry). */
export interface DropEntry {
  isFile: boolean;
  isDirectory: boolean;
  name: string;
  file?: (ok: (f: File) => void, err: (e: unknown) => void) => void;
  createReader?: () => { readEntries: (ok: (list: DropEntry[]) => void, err: (e: unknown) => void) => void };
}

export const MAX_DROPPED = 20000;
const MAX_DEPTH = 64;

export const plainFiles = (files: File[]): Dropped => ({ dirs: [], files: files.map((file) => ({ file, path: file.name })) });

/** The names at the top of a drop that are folders. */
export const topFolders = (d: Dropped): string[] => d.dirs.filter((p) => !p.includes('/'));

/** Walks the entries of a drop. Throws when there is more than can be sent in one go. */
export async function walkEntries(entries: DropEntry[], limit = MAX_DROPPED): Promise<Dropped> {
  const out: Dropped = { dirs: [], files: [] };
  const walk = async (e: DropEntry, dir: string, depth: number): Promise<void> => {
    if (out.dirs.length + out.files.length >= limit || depth > MAX_DEPTH) throw new Error('too many');
    const path = dir ? `${dir}/${e.name}` : e.name;
    if (e.isFile && e.file) {
      const file = await new Promise<File>((ok, err) => e.file!(ok, err));
      out.files.push({ file, path });
    } else if (e.isDirectory && e.createReader) {
      out.dirs.push(path);
      const reader = e.createReader();
      // the reader gives the content in portions, until an empty one
      for (;;) {
        const batch = await new Promise<DropEntry[]>((ok, err) => reader.readEntries(ok, err));
        if (batch.length === 0) break;
        for (const child of batch) await walk(child, path, depth + 1);
      }
    }
  };
  for (const e of entries) await walk(e, '', 0);
  return out;
}

/** The items of a drop stop being valid when its handler returns, so they are taken at once and read afterwards. */
export function readDrop(dt: DataTransfer): Promise<Dropped> {
  const plain = [...dt.files];
  const entries: DropEntry[] = [];
  for (const i of [...(dt.items ?? [])]) {
    if (i.kind !== 'file') continue;
    const e = (i as unknown as { webkitGetAsEntry?: () => DropEntry | null }).webkitGetAsEntry?.();
    if (e) entries.push(e);
  }
  if (!entries.some((e) => e.isDirectory)) return Promise.resolve(plainFiles(plain));
  return walkEntries(entries);
}
