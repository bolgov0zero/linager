// Broadcast types into several shells what the person types into one. xterm reports through the same channel what the
// terminal answers by itself (where the cursor is, what it is, the mouse), and that must stay where it was asked.
const REPLIES: RegExp[] = [
  /^\x1b\[\??\d+;\d+R$/, // where the cursor is
  /^\x1b\[[?>=]?[\d;]*c$/, // what the terminal is
  /^\x1b\[\??\d+(;\d+)*n$/, // its state
  /^\x1b\[[IO]$/, // focus in and out
  /^\x1b\[<\d+;\d+;\d+[Mm]$/, // the mouse (SGR)
  /^\x1b\[M[\s\S]*$/, // the mouse (the old form)
  /^\x1b\[\d+;\d+;\d+M$/, // the mouse (urxvt)
  /^\x1b\[\??\d+;\d+\$y$/, // the state of a mode
  /^\x1b\[\d+(;\d+)*t$/, // the size of the window
  /^\x1b[P\]_^][\s\S]+/, // an answer of the DCS, OSC and APC kind (Alt+] alone is two characters and passes)
];

const PASTE = /^\x1b\[200~([\s\S]*)\x1b\[201~$/;

/** What the other shells are to get of `data`: the text typed or pasted, or null for what the person did not type. */
export function typed(data: string): { text: string; pasted: boolean } | null {
  const paste = PASTE.exec(data);
  if (paste) return { text: paste[1], pasted: true };
  if (REPLIES.some((r) => r.test(data))) return null;
  return { text: data, pasted: false };
}

/** The bytes for one shell: a paste is marked as one only where the program there asked for the marks. */
export function forShell(input: { text: string; pasted: boolean }, bracketed: boolean): string {
  return input.pasted && bracketed ? `\x1b[200~${input.text}\x1b[201~` : input.text;
}
