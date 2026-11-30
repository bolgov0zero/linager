import { native } from '../native';
import { limitOf, type PastedFile } from './rdp-files';

/**
 * The files that the clipboard of this computer holds as copied files, read by the application (the web view does not always hand them over
 * in the paste event). Throws an Error whose message is "count" or "size" when there are more than may be moved; an empty list when the
 * clipboard holds no files.
 */
export async function clipboardFilesOfThisComputer(): Promise<PastedFile[]> {
  return pastedOfReading(await native.clipFilesRead());
}

/** The files of a reading of the clipboard, fetched from the application (the same limits as above). */
export async function pastedOfReading(r: Awaited<ReturnType<typeof native.clipFilesRead>>): Promise<PastedFile[]> {
  if (r.items.length === 0) return [];
  const bad = r.truncated ? 'count' : limitOf(r.items.map((i) => ({ size: i.size, isDirectory: i.dir })));
  if (bad) throw new Error(bad);
  const out: PastedFile[] = [];
  for (let i = 0; i < r.items.length; i++) {
    const it = r.items[i];
    const parts = it.path.split('/');
    const name = parts[parts.length - 1];
    const dir = parts.slice(0, -1).join('\\');
    if (it.dir) out.push({ file: null, name, size: 0, lastModified: it.mtime * 1000, isDirectory: true, ...(dir ? { path: dir } : {}) });
    else {
      const blob = await native.clipFilesFetch(r.id, i);
      out.push({ file: new File([blob], name, { lastModified: it.mtime * 1000 }), name, size: blob.size, lastModified: it.mtime * 1000, ...(dir ? { path: dir } : {}) });
    }
  }
  return out;
}
