// Reads the text of an installation of Windows Update (PowerShell lines: "Found 3 update(s).", the titles,
// "Downloading...", "Installing...", one "<title> -> result 2 (0)" for each update) into the state of every update, so
// that the list shows it as it does the packages of apt. An update is named by its title, as the log names it. The
// iPhone reads the same text (ios/Sources/LinagerKit/AptStream.swift).

export type WinState = 'queued' | 'running' | 'done' | 'error' | 'skipped';

export interface WinRun {
  states: Record<string, WinState>;
  /** The result code of an update that failed. */
  messages: Record<string, string>;
  stage: '' | 'download' | 'setup';
  /** The words of the log that tell the job came to nothing. */
  failure: string;
  partial: string;
  listing: boolean;
}

export const newWinRun = (): WinRun => ({ states: {}, messages: {}, stage: '', failure: '', partial: '', listing: false });

const settled = (s: WinState | undefined): boolean => s === 'done' || s === 'error' || s === 'skipped';

function line(run: WinRun, raw: string): void {
  const text = raw.trim();
  if (text.startsWith('Found ') && text.endsWith('update(s).')) {
    run.listing = true;
  } else if (run.listing && raw.startsWith('  ') && text !== '' && !raw.includes(' -> result ')) {
    run.states[text] = 'queued';
  } else if (text === 'Downloading...') {
    run.listing = false;
    run.stage = 'download';
    for (const title of Object.keys(run.states)) if (!settled(run.states[title])) run.states[title] = 'running';
  } else if (text === 'Installing...') {
    run.listing = false;
    run.stage = 'setup';
  } else if (text === 'Nothing was downloaded.') {
    run.failure = text;
  } else {
    const i = text.indexOf(' -> result ');
    if (i < 0) return;
    const title = text.slice(0, i);
    const rest = text.slice(i + ' -> result '.length);
    const code = Number(/^\d*/.exec(rest)?.[0] || 0);
    // 2: succeeded, 3: succeeded with errors; 4 and above: failed or aborted
    run.states[title] = code === 2 || code === 3 ? 'done' : 'error';
    if (run.states[title] === 'error') run.messages[title] = rest;
  }
}

/** Takes a piece of the text; a line cut in two waits for its rest. */
export function feedWin(run: WinRun, chunk: string): void {
  const lines = (run.partial + chunk).replace(/\r\n?/g, '\n').split('\n');
  run.partial = lines.pop() ?? '';
  for (const l of lines) line(run, l);
}

/** The job is over: what the log never settled was not installed. */
export function endWin(run: WinRun): void {
  for (const title of Object.keys(run.states)) if (!settled(run.states[title])) run.states[title] = 'skipped';
}
