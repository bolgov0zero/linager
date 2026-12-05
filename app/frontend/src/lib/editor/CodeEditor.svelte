<script lang="ts">
  import { onMount } from 'svelte';
  import { Compartment, EditorState } from '@codemirror/state';
  import { drawSelection, EditorView, highlightActiveLine, highlightActiveLineGutter, keymap, lineNumbers } from '@codemirror/view';
  import { defaultKeymap, history, historyKeymap, indentWithTab } from '@codemirror/commands';
  import { bracketMatching, HighlightStyle, indentOnInput, indentUnit, syntaxHighlighting } from '@codemirror/language';
  import { highlightSelectionMatches, search, searchKeymap } from '@codemirror/search';
  import { tags as t } from '@lezer/highlight';
  import { HIGHLIGHT_MAX_BYTES, languageFor } from './languages';

  /**
   * The text editor of a file of a server (CodeMirror 6): syntax highlighting by the path of the file, line numbers, search, and a switch
   * that wraps long lines. The colours are the variables of the interface, so both themes work.
   */
  let { value = $bindable(), path, label, wrap = false }: {
    value: string;
    path: string;
    label: string;
    /** Wrap long lines instead of scrolling sideways. */
    wrap?: boolean;
  } = $props();

  let host = $state<HTMLDivElement | undefined>(undefined);
  let view: EditorView | undefined;
  const language = new Compartment();
  const wrapping = new Compartment();

  const theme = EditorView.theme({
    '&': { height: '100%', color: 'var(--text)', backgroundColor: 'var(--surface)', fontSize: '13px' },
    '&.cm-focused': { outline: 'none' },
    '.cm-scroller': { fontFamily: 'var(--mono)', lineHeight: '1.55', overflow: 'auto' },
    '.cm-content': { caretColor: 'var(--text)', tabSize: '4' },
    '.cm-cursor': { borderLeftColor: 'var(--text)' },
    '.cm-gutters': { backgroundColor: 'var(--bg2)', color: 'var(--text3)', border: 'none', borderRight: '1px solid var(--border)' },
    '.cm-activeLine': { backgroundColor: 'color-mix(in srgb, var(--accent) 7%, transparent)' },
    '.cm-activeLineGutter': { backgroundColor: 'color-mix(in srgb, var(--accent) 14%, transparent)', color: 'var(--text)' },
    '.cm-selectionBackground, &.cm-focused .cm-selectionBackground, ::selection': { backgroundColor: 'color-mix(in srgb, var(--accent) 30%, transparent)' },
    '.cm-selectionMatch': { backgroundColor: 'color-mix(in srgb, var(--warn) 28%, transparent)' },
    '&.cm-focused .cm-matchingBracket': { backgroundColor: 'color-mix(in srgb, var(--ok) 30%, transparent)', outline: 'none' },
    '.cm-panels': { backgroundColor: 'var(--bg2)', color: 'var(--text)', borderTop: '1px solid var(--border)' },
    '.cm-panels input, .cm-panels button': { font: 'inherit', color: 'var(--text)' },
    '.cm-searchMatch': { backgroundColor: 'color-mix(in srgb, var(--warn) 35%, transparent)' },
  });

  // the same colours as the editors of the phones: comments faint, strings green, numbers amber, words of the language blue, names red
  const highlight = HighlightStyle.define([
    { tag: [t.keyword, t.modifier, t.controlKeyword, t.operatorKeyword], color: 'var(--accent-t)' },
    { tag: [t.string, t.special(t.string), t.regexp], color: 'var(--ok-t)' },
    { tag: [t.number, t.bool, t.null, t.atom], color: 'var(--warn-t)' },
    { tag: [t.comment, t.lineComment, t.blockComment], color: 'var(--text3)', fontStyle: 'italic' },
    { tag: [t.function(t.variableName), t.function(t.propertyName), t.className, t.typeName], color: 'color-mix(in srgb, var(--accent-t) 55%, var(--crit-t))' },
    { tag: [t.tagName, t.heading, t.definition(t.variableName)], color: 'var(--crit-t)' },
    { tag: [t.attributeName, t.propertyName, t.labelName], color: 'var(--crit-t)' },
    { tag: [t.meta, t.processingInstruction, t.documentMeta], color: 'var(--text3)' },
    { tag: [t.link, t.url], color: 'var(--accent-t)', textDecoration: 'underline' },
    { tag: t.strong, fontWeight: 'bold' },
    { tag: t.emphasis, fontStyle: 'italic' },
    { tag: t.invalid, color: 'var(--crit-t)' },
  ]);

  onMount(() => {
    if (!host) return;
    view = new EditorView({
      parent: host,
      state: EditorState.create({
        doc: value,
        extensions: [
          lineNumbers(),
          highlightActiveLineGutter(),
          highlightActiveLine(),
          drawSelection(),
          history(),
          indentUnit.of('    '),
          indentOnInput(),
          bracketMatching(),
          highlightSelectionMatches(),
          search({ top: true }),
          syntaxHighlighting(highlight),
          theme,
          language.of([]),
          wrapping.of(wrap ? EditorView.lineWrapping : []),
          EditorView.contentAttributes.of({ 'aria-label': label, spellcheck: 'false', autocapitalize: 'off' }),
          keymap.of([indentWithTab, ...searchKeymap, ...historyKeymap, ...defaultKeymap]),
          EditorView.updateListener.of((u) => {
            if (u.docChanged) value = u.state.doc.toString();
          }),
        ],
      }),
    });
    view.focus();
    void loadLanguage();
    return () => view?.destroy();
  });

  async function loadLanguage(): Promise<void> {
    if (!view || value.length > HIGHLIGHT_MAX_BYTES) return;
    try {
      const ext = await languageFor(path);
      if (ext) view?.dispatch({ effects: language.reconfigure(ext) });
    } catch {
      // the part with the language could not be loaded: the file stays plain text
    }
  }

  // the switch of the wrapping changes while the editor is open
  $effect(() => {
    const on = wrap;
    view?.dispatch({ effects: wrapping.reconfigure(on ? EditorView.lineWrapping : []) });
  });
</script>

<div class="cm-host" bind:this={host}></div>

<style>
  .cm-host { flex: 1; min-width: 0; min-height: 0; overflow: hidden; }
  .cm-host :global(.cm-editor) { height: 100%; }
</style>
