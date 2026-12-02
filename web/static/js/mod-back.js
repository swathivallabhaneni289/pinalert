// Pinalert mod-back.js: the Back to list button of the top bar (quick
// 261126-vx7, owner 2026-11-26, "i think we should have like have an option
// get me back to the list", then "do it but dont add too much text").
//
// The server draws the button hidden, and loads this file, only for a listed
// moderator on the map page and My activity. View on the main page on the
// moderator screen adds list=<part> to its link. This file shows the button
// only when that word is one of the moderator screen's closed list, and points
// it at the base the server wrote plus ?part= and the word. Anything else
// leaves it hidden. Nothing read from the address is written as markup.
//
// Once shown it stays for the life of the page: while reports open and close,
// the map moves, or the address loses list. It runs once, as soon as it
// loads; the tag is deferred and comes after app.js and before feed.js.
//
// Amended 2026-12-01 (owner, quick 261201-mbu: "when we click the back option
// it should move us back to the list"): map.js sends the report Back to the
// same address.
(function () {
  'use strict';

  // The same nine words in the same order as PARTS in moderate.js
  // (web/mod_back_test.mjs pins that the two lists are equal).
  // Amended 2026-11-27 (owner, quick 261127-kn7): nine words, History after
  // Removed.
  var PARTS = ['people', 'check', 'comments', 'asks', 'pending', 'removed', 'history', 'find', 'ratings'];

  // A base is a plain path: one leading slash, no second one, no query and no
  // fragment.
  function plainPath(base) {
    return typeof base === 'string' && base.charAt(0) === '/' && base.charAt(1) !== '/' &&
      base.indexOf('?') === -1 && base.indexOf('#') === -1 && base.indexOf('\\') === -1;
  }

  var button = document.getElementById('mod-back');
  if (!button) {
    return;
  }
  var word = new URLSearchParams(window.location.search).get('list');
  if (word === null || PARTS.indexOf(word) === -1) {
    return;
  }
  // The attribute as the server wrote it, never .href, which a browser
  // reports as a whole address.
  var base = button.getAttribute('href');
  if (!plainPath(base)) {
    return;
  }
  button.setAttribute('href', base + '?part=' + word);
  button.hidden = false;
  // For feed.js: a link to a report that ended in between keeps the word
  // across its redirect to the ended view. Amended 2026-12-01 (owner, quick
  // 261201-mbu): href, the button's address, for map.js, whose report Back
  // goes there too.
  window.PinalertModBack = Object.freeze({ word: word, href: base + '?part=' + word });
})();
