// expired_words_test.mjs - runs the real whenWords of ended-cards.js and the
// real closedLineText of map.js (quick 261120-w7m, owner on the Phase 4 flag
// check, 2026-11-20: "it says 21 hours after 3 hours or after 5 hours. That
// after situation is really confusing and doesn't make sense"). An expired
// report reads "Expired 21 hours ago" in the Ended card and "Expired 21 hours
// ago." in the map pop-up, with no lifetime, though the server still sends
// lifetime_text. The Resolved words are unchanged.
//
// Both functions are cut out of the real file text by name and run with a fake
// Pinalert.relativeTime, so a rename fails here loudly.
//
// Run it with: node --test web/expired_words_test.mjs
// CI runs it with the other web/*.mjs files. It is not embedded in the server.

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));

// functionSource returns the text of "function name(" up to its closing brace.
function functionSource(file, name) {
  const source = fs.readFileSync(path.join(here, 'static', 'js', file), 'utf8');
  const start = source.indexOf('function ' + name + '(');
  assert.ok(start >= 0, file + ' no longer has function ' + name);
  let depth = 0;
  for (let i = source.indexOf('{', start); i < source.length; i++) {
    if (source[i] === '{') { depth++; }
    if (source[i] === '}') {
      depth--;
      if (depth === 0) { return source.slice(start, i + 1); }
    }
  }
  throw new Error('no end to function ' + name + ' in ' + file);
}

function run(file, name) {
  const sandbox = { Pinalert: { relativeTime: (at) => (at === 'AT' ? '21 hours ago' : 'just now') } };
  vm.createContext(sandbox);
  vm.runInContext(functionSource(file, name) + '\nthis.fn = ' + name + ';', sandbox);
  return sandbox.fn;
}

const whenWords = run('ended-cards.js', 'whenWords');
const closedLineText = run('map.js', 'closedLineText');

const expired = { history: { state: 'expired', at: 'AT', outcome_label: 'Expired unconfirmed', lifetime_text: 'after 3 hrs' } };
const resolved = { history: { state: 'resolved', at: 'AT', closed_text: 'Resolved by the poster', lifetime_text: 'after 5 hrs' } };

test('the Ended card says when it expired and nothing after', () => {
  assert.equal(whenWords(expired), 'Expired 21 hours ago');
  assert.equal(whenWords({ history: { state: 'expired', lifetime_text: 'after 3 hrs' } }), 'Expired');
});

test('the map pop-up says when it expired and nothing after', () => {
  assert.equal(closedLineText(expired), 'Expired 21 hours ago.');
});

test('the Resolved words are unchanged', () => {
  assert.equal(whenWords(resolved), 'Resolved 21 hours ago');
  assert.equal(closedLineText(resolved), 'Resolved by the poster, 21 hours ago.');
  assert.equal(closedLineText({ history: { state: 'resolved', at: 'AT' } }), 'Resolved, 21 hours ago.');
});

test('no lifetime word is shown for any lifetime the server sends', () => {
  for (const lifetime of ['after 1 hr', 'after 8 hrs', 'after 40 min']) {
    const r = { history: { state: 'expired', at: 'AT', lifetime_text: lifetime } };
    assert.equal(whenWords(r).includes('after'), false);
    assert.equal(closedLineText(r).includes('after'), false);
  }
});
