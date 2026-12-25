// The history of commands of a terminal: what the search leaves, and how a command of it is typed into the shell.

/** The commands that hold what is searched for, in any case of the letters. */
export function filterHistory(commands: string[], query: string): string[] {
  const q = query.trim().toLowerCase();
  return q ? commands.filter((c) => c.toLowerCase().includes(q)) : commands;
}

/** A command of several lines in one line of the list. */
export const oneLine = (command: string): string => command.replace(/\n/g, ' ⏎ ');

/**
 * What is typed into the shell for a command of the history: never an Enter, the person presses it. A shell with "bracketed
 * paste" gets the command as a paste, which keeps its lines; without it a command of several lines would run line by line, so
 * nothing is typed (null). The same for control characters.
 */
export function historyInput(command: string, bracketed: boolean): string | null {
  // eslint-disable-next-line no-control-regex
  if (/[\x00-\x08\x0b-\x1f\x7f-\x9f]/.test(command)) return null;
  if (bracketed) return `\x1b[200~${command.replace(/\n/g, '\r')}\x1b[201~`;
  return command.includes('\n') ? null : command.replace(/\t/g, ' ');
}
