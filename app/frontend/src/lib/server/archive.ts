// Zip archives of the file manager: what can be tested without a page.

/** One line of the answer of the server while it packs or unpacks. */
export interface ArchiveLine {
  done: number;
  total: number;
  current?: string;
  ok?: boolean;
  /** The archive or the folder that was made. */
  name?: string;
  skipped?: number;
  error?: string;
}

/** Takes the whole lines out of what has come so far; the rest waits for the next piece. */
export function takeLines(buf: string): { lines: ArchiveLine[]; rest: string } {
  const parts = buf.split('\n');
  const rest = parts.pop() ?? '';
  return { lines: parts.filter((p) => p.trim()).map((p) => JSON.parse(p) as ArchiveLine), rest };
}

export const isZip = (name: string): boolean => /.\.zip$/i.test(name);

/** The folder "unpack into" makes: the archive without its extension. */
export const folderOf = (archive: string): string => archive.replace(/\.zip$/i, '');

/** The name offered for a new archive: of the one entry, or of the folder; a taken one gets a number. */
export function archiveName(chosen: { name: string; dir: boolean }[], folder: string, taken: string[]): string {
  const one = chosen.length === 1 ? chosen[0] : null;
  const stem = (one ? (one.dir ? one.name : one.name.replace(/(.)\.[^.]*$/, '$1')) : folder.split('/').filter(Boolean).pop()?.replace(/:$/, '')) || 'archive';
  let name = `${stem}.zip`;
  for (let i = 2; taken.includes(name); i++) name = `${stem} (${i}).zip`;
  return name;
}

/** The words for a failure; '' when there are none of its own. */
export function archiveErrorKey(status: number, code: string | undefined): string {
  // an agent without these commands says "module disabled"; an older server has no such address at all
  if (status === 501 || (status === 404 && !code)) return 'files.zip.err.update';
  switch (code) {
    case 'not enough disk space': return 'files.zip.err.space';
    case 'not a zip archive': return 'files.zip.err.notZip';
    case 'archive is damaged': return 'files.zip.err.damaged';
    case 'archive is encrypted': return 'files.zip.err.encrypted';
    case 'unsupported compression method': return 'files.zip.err.method';
    case 'unsafe path in the archive': return 'files.zip.err.unsafe';
    case 'file too large': return 'files.zip.err.tooMany';
    case 'already exists': return 'files.zip.exists';
    default: return '';
  }
}
