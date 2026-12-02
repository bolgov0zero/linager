import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const css = readFileSync(new URL('../app.css', import.meta.url), 'utf8');
const loc = (l) => JSON.parse(readFileSync(new URL(`./locales/${l}.json`, import.meta.url), 'utf8'));

test('a badge in a table looks as it does on a card: the rule of the icons of a table does not reach its icon', () => {
  // ".tbl .ic" sets a grey colour, a margin and a shift for the icons of the text of a table; a badge and a tile keep their own
  assert.match(css, /\.tbl \.ic\{[^}]*margin-right:5px/);
  assert.match(css, /\.tbl \.mchip \.ic[^{]*\{display:block;margin:0;vertical-align:baseline;color:inherit\}/);
  assert.match(css, /\.tbl \.badge \.ic/);
  assert.match(css, /\.tbl \.rtile \.ic\{display:block;margin:0/);
});

test('the badge of the system in the rows is a box of 18 px like the one of a card, not a stretched inline span', () => {
  assert.match(css, /\.os\{[^}]*line-height:16px/);
  assert.match(css, /\.dl-bdg\{display:flex;align-items:center/); // a flex item, so the box is not stretched
});

test('"no issues" is the badge OK', () => {
  assert.equal(loc('ru')['tag.clean'], 'ОК');
  assert.equal(loc('en')['tag.clean'], 'OK');
});
