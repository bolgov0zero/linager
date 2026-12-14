// What the column "Type" of a file list says, as in the Explorer of Windows: "Folder", "Text document", "ZIP archive", "PHP file".

export type TypeKind = 'dir' | 'link' | 'other' | 'file' | 'text' | 'archive' | 'ext';

const ARCHIVES = new Set(['zip', 'gz', 'tgz', 'bz2', 'xz', '7z', 'rar', 'tar']);

/** The kind of a type and its extension in capitals ('' when there is none). A name that only starts with a dot (".env") has the rest as its extension. */
export function typeOf(name: string, kind: 'dir' | 'file' | 'link' | 'other'): { kind: TypeKind; ext: string } {
  if (kind !== 'file') return { kind, ext: '' };
  const dot = name.lastIndexOf('.');
  if (dot < 0 || dot === name.length - 1) return { kind: 'file', ext: '' };
  const ext = name.slice(dot + 1).toLowerCase();
  if (ext === 'txt') return { kind: 'text', ext: 'TXT' };
  return { kind: ARCHIVES.has(ext) ? 'archive' : 'ext', ext: ext.toUpperCase() };
}

/** The words of the column; `t` is the translation (the keys are files.type.*). */
export function typeLabel(name: string, kind: 'dir' | 'file' | 'link' | 'other', t: (key: string, p?: Record<string, string | number>) => string): string {
  const { kind: k, ext } = typeOf(name, kind);
  return k === 'ext' || k === 'archive' ? t(`files.type.${k}`, { ext }) : t(`files.type.${k}`);
}
