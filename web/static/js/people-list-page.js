// people-list-page.js - window.PinalertPeopleListPage: the Followers and
// Following page, /u/{username}/followers and /u/{username}/following (quick
// 261201-jma). The owner, 2026-12-01: "I just checked my following list, and
// that opens like a small pop-up. What if I have like 100 people that I'm
// following? ... I think we should make sure it does something which will be
// easy to see."
//
// The server writes the head of the page (whose list, both counts with their
// words, Back, the search box) and this script reads the rows from
// GET /api/people/{username}/{kind}, 30 at a time. Amended 2026-12-07 (owner:
// "i wish it just all of them with no show more"): the next 30 load by
// themselves as the end of the list nears (an IntersectionObserver on
// #people-page-sentinel); Show more is drawn only where the browser has no
// observer, and after a read that failed, as the way to try again. A row is a
// link to the person's profile with the
// letter, the name, @username and the Reliable reporter tag, and beside it
// (never inside it) the reader's own Follow or Following button. Search this
// list asks the server (q) after a 300ms pause,
// so it finds people past the loaded rows; it never adds a history entry, so
// the browser Back always leaves the page. The server decides who is named and
// what each row may show; this script decides nothing about who may be shown.
//
// SECURITY (T-jma-04): every word reaches the page through textContent, every
// node comes from createElement, and an address is built only from a username
// passed through encodeURIComponent. No markup is ever parsed.
window.PinalertPeopleListPage = (function () {
  'use strict';

  var REQUEST_TIMEOUT_MS = 10000;
  var PAGE_SIZE = 30;
  var SEARCH_PAUSE_MS = 300;
  var PEOPLE_URL = '/api/people/';
  var REMOVE_ALL_URL = '/api/me/followers/remove-all';
  // The tag word, the same as TAG_RELIABLE in map-tools.js.
  var TAG_RELIABLE = 'Reliable reporter';
  var NO_MATCH = 'No one matches';
  var LOAD_FAILED = 'Couldn\'t load this list';
  var MESSAGE_OFFLINE = 'You\'re offline, so this wasn\'t saved. Try again when you have a signal.';
  var FOLLOW_FAILED = 'Couldn\'t follow. Try again.';
  var UNFOLLOW_FAILED = 'Couldn\'t unfollow. Try again.';
  var REMOVE_ALL_FAILED = 'Couldn\'t remove followers. Try again.';

  var els = null;
  var inited = false;
  var kind = '';
  var subject = '';
  var own = false;
  var next = '';
  var q = '';
  var loadSeq = 0;
  var inLoad = 0; // reads in flight; the observer never starts one alongside
  var startingAgain = false; // a refused cursor is being answered; a second refusal fails
  var observer = null; // the end of list watcher, null without one
  var searchTimer = null;
  var busy = false;

  function byId(id) {
    return document.getElementById(id);
  }

  function setText(node, value) {
    if (node) {
      node.textContent = value === null || value === undefined ? '' : String(value);
    }
  }

  function say(message) {
    var live = byId('notice-live');
    if (live) {
      live.textContent = message;
    }
  }

  // ---- The words of the empty states (copied from people-list.js) ------------

  // Amended 2026-12-08 (owner, on an empty Followers list: "no need of that
  // down line"): the Followers and Following empty states are the title alone;
  // their line is empty and hidden.
  function emptyWords() {
    if (kind === 'followers') {
      return { title: 'No followers yet', line: '' };
    }
    return { title: own ? 'You are not following anyone' : 'Not following anyone', line: '' };
  }

  // ---- Requests (copied from people-list.js) ----------------------------------

  // request sends one call and resolves to {status, ok, body}. A body that is
  // not JSON (a 204 has none) becomes an empty object.
  function request(address, init) {
    var controller = typeof AbortController === 'function' ? new AbortController() : null;
    if (controller !== null) {
      init.signal = controller.signal;
    }
    var timer = null;
    var expired = new Promise(function (resolve, reject) {
      timer = window.setTimeout(function () {
        timer = null;
        if (controller !== null) {
          controller.abort();
        }
        reject(new Error('no answer in time'));
      }, REQUEST_TIMEOUT_MS);
    });
    expired.catch(function () {});
    function clear() {
      if (timer !== null) {
        window.clearTimeout(timer);
        timer = null;
      }
    }
    var work = fetch(address, init).then(function (res) {
      return res.json().then(function (body) {
        return body;
      }, function () {
        return {};
      }).then(function (body) {
        return { status: res.status, ok: res.ok, body: body };
      });
    });
    return Promise.race([work, expired]).then(function (answer) {
      clear();
      return answer;
    }, function (err) {
      clear();
      throw err;
    });
  }

  function get(address) {
    return request(address, { method: 'GET', credentials: 'same-origin', headers: { Accept: 'application/json' } });
  }

  function post(address) {
    return request(address, { method: 'POST', credentials: 'same-origin', headers: { Accept: 'application/json' } });
  }

  // refusalLine is the line for a failed answer: the server's own sentence for
  // a 409 or a 429 when it sent one, the built line otherwise.
  function refusalLine(answer, fallback) {
    var error = answer && answer.body && answer.body.error;
    if ((answer.status === 409 || answer.status === 429) && error &&
        typeof error.message === 'string' && error.message !== '') {
      return error.message;
    }
    return fallback;
  }

  // rejectionLine is the line for a call that did not get an answer.
  function rejectionLine(fallback) {
    if (typeof navigator !== 'undefined' && navigator.onLine === false) {
      return MESSAGE_OFFLINE;
    }
    return fallback;
  }

  // listUrl is the address of one page of the list. limit is PAGE_SIZE unless
  // a Back is reading the rows it had again (restorePlace).
  function listUrl(after, limit) {
    var address = PEOPLE_URL + encodeURIComponent(subject) + '/' + kind + '?limit=' + (limit || PAGE_SIZE);
    if (after) {
      address += '&after=' + encodeURIComponent(after);
    }
    if (q !== '') {
      address += '&q=' + encodeURIComponent(q);
    }
    return address;
  }

  // ---- Drawing ------------------------------------------------------------------

  function showState(name) {
    els.loading.hidden = name !== 'loading';
    els.rows.hidden = name !== 'list';
    els.empty.hidden = name !== 'empty';
    els.loadError.hidden = name !== 'error';
    els.none.hidden = name !== 'none';
    if (name !== 'list') {
      els.others.hidden = true;
      els.more.hidden = true;
      // Amended 2026-12-02 (quick 261202-ral review): Remove all sits after
      // the search, so it keeps its place while loading, on an error and on No
      // one matches; only the empty list (no one follows you) drops it.
      if (name === 'empty') {
        dropRemoveAll();
      } else {
        holdRemoveAll(true);
      }
    }
  }

  // holdRemoveAll keeps Remove all's place in the head but hides it (held:
  // unseen, out of the tab order), or shows it again. It never touches the
  // hidden attribute, which means no one follows you.
  function holdRemoveAll(held) {
    if (els.removeAll) {
      els.removeAll.className = held ? 'people-page__remove-all is-held' : 'people-page__remove-all';
    }
  }

  function dropRemoveAll() {
    if (els.removeAll) {
      els.removeAll.hidden = true;
      holdRemoveAll(false);
    }
  }

  function removeAllShown() {
    return !!els.removeAll && els.removeAll.hidden === false && !/\bis-held\b/.test(els.removeAll.className);
  }

  function showError(message) {
    setText(els.error, message);
    els.error.hidden = false;
  }

  function hideError() {
    setText(els.error, '');
    els.error.hidden = true;
  }

  // initialOf is the letter of the disc: the first ASCII letter of the
  // username, as the profile's disc.
  function initialOf(name) {
    var m = /[A-Za-z]/.exec(name);
    return m ? m[0].toUpperCase() : '?';
  }

  function span(className, text) {
    var node = document.createElement('span');
    node.className = className;
    setText(node, text);
    return node;
  }

  // drawButton sets one row button to Following or Follow. The same element
  // flips, so focus stays on it. Its words say the state, as on the profile;
  // it is never a pressed toggle (quick 261201-jma review), and the live line
  // says "You followed ...". data-following keeps the state for the click.
  function drawButton(button, following) {
    var word = button.querySelector('.people-page__word');
    if (following) {
      button.className = 'btn people-page__action';
      button.setAttribute('data-following', 'true');
      setText(word, 'Following');
    } else {
      button.className = 'btn btn--primary people-page__action';
      button.setAttribute('data-following', 'false');
      setText(word, 'Follow');
    }
  }

  // followButton is the reader's own button for one row. The visually hidden
  // username names the button for a screen reader.
  function followButton(entry) {
    var name = entry.username;
    var button = document.createElement('button');
    button.type = 'button';
    button.appendChild(span('people-page__word', ''));
    button.appendChild(span('visually-hidden', ' ' + name));
    drawButton(button, entry.following === true);
    button.addEventListener('click', function () {
      toggleFollow(name, button);
    });
    return button;
  }

  // makeRow draws one named person: the link (letter, the name line, @username)
  // and, as its sibling, the button when the reader has one. The name line is
  // the name and, right after it, the Reliable reporter tag (quick 261201-ppd,
  // the owner of the wide table: "A looks good but rating is looking off"), so
  // the tag is never a column of its own far from the name.
  function makeRow(entry) {
    var name = entry.username;
    var li = document.createElement('li');
    li.className = 'people-page__row';
    li.setAttribute('data-username', name);
    var link = document.createElement('a');
    link.className = 'people-page__link';
    link.setAttribute('href', '/u/' + encodeURIComponent(name));
    var disc = span('people-page__disc', initialOf(name));
    disc.setAttribute('aria-hidden', 'true');
    link.appendChild(disc);
    var text = span('people-page__text', '');
    var shown = typeof entry.name === 'string' && entry.name !== '' ? entry.name : name;
    var line = span('people-page__line', '');
    line.appendChild(span('people-page__name', shown));
    if (entry.reliable === true) {
      line.appendChild(span('people-page__tag', TAG_RELIABLE));
    }
    text.appendChild(line);
    text.appendChild(span('people-page__handle', '@' + name));
    link.appendChild(text);
    link.addEventListener('click', function () {
      savePlace(name);
    });
    li.appendChild(link);
    if (entry.is_you !== true && (entry.following === true || entry.can_follow === true)) {
      li.appendChild(followButton(entry));
    }
    return li;
  }

  // firstNewRow is the first row the last appendRows drew, or null when it drew
  // none. Show more puts focus on its link.
  var firstNewRow = null;

  function appendRows(entries) {
    firstNewRow = null;
    for (var i = 0; i < entries.length; i++) {
      var entry = entries[i];
      if (!entry || typeof entry.username !== 'string' || entry.username === '') {
        continue;
      }
      var row = makeRow(entry);
      if (firstNewRow === null) {
        firstNewRow = row;
      }
      els.rows.appendChild(row);
    }
  }

  function clearRows() {
    while (els.rows.firstChild) {
      els.rows.removeChild(els.rows.firstChild);
    }
  }

  function showEmpty(focus) {
    var words = emptyWords();
    setText(els.emptyTitle, words.title);
    setText(els.emptyLine, words.line);
    els.emptyLine.hidden = words.line === '';
    showState('empty');
    if (focus) {
      els.emptyTitle.focus();
    }
  }

  // draw shows one page of an answer. first is true for the first page, false
  // for a Show more page that is appended.
  function draw(body, first) {
    var entries = body && Array.isArray(body.entries) ? body.entries : [];
    var othersCount = body && typeof body.others_count === 'number' ? body.others_count : 0;
    var othersText = body && typeof body.others_text === 'string' ? body.others_text : '';
    if (q !== '') {
      // The others line belongs to the whole list, never to a search.
      othersCount = 0;
    }
    if (first) {
      clearRows();
    }
    appendRows(entries);
    next = body && typeof body.next === 'string' ? body.next : '';

    var anyRows = els.rows.firstChild !== null;
    if (!anyRows && othersCount === 0) {
      if (q !== '') {
        showState('none');
        say(NO_MATCH);
      } else {
        showEmpty(false);
      }
      return;
    }
    showState('list');
    els.rows.hidden = !anyRows;
    if (othersCount > 0 && othersText !== '') {
      setText(els.others, othersText);
      els.others.hidden = false;
    } else {
      els.others.hidden = true;
    }
    els.more.hidden = next === '' || observer !== null;
    // The marker is drawn only while there is a next page to read, so it adds
    // no space under a whole list.
    if (els.sentinel) {
      els.sentinel.hidden = next === '' || observer === null;
    }
    // Remove all followers is on your own Followers page whenever someone
    // follows you, named or only counted. While searching it keeps its place,
    // held, so the search does not move (quick 261202-ral review).
    if (els.removeAll) {
      if (q !== '') {
        holdRemoveAll(true);
      } else {
        els.removeAll.hidden = !(anyRows || othersCount > 0);
        holdRemoveAll(false);
      }
    }
  }

  // ---- Loading ------------------------------------------------------------------

  // load reads one page and draws it. While it runs the end of list watcher
  // starts nothing; once it settles the watcher looks again, so a list that
  // still ends inside the screen keeps filling (quick fix 2026-12-07).
  function load(after, limit) {
    inLoad += 1;
    return read(after, limit).then(function (ok) {
      inLoad -= 1;
      watchEnd();
      return ok;
    });
  }

  // watchEnd asks the observer to report the sentinel again: observe answers
  // at once with where it is now.
  function watchEnd() {
    if (observer === null || !els.sentinel) {
      return;
    }
    observer.unobserve(els.sentinel);
    observer.observe(els.sentinel);
  }

  // onSeen reads the next page when the end of the list comes near, unless a
  // read is running, there is no next page, a remove all is running or a read
  // failed (Show more is then on the page, to try again by hand).
  function onSeen(entries) {
    var near = false;
    for (var i = 0; i < entries.length; i++) {
      if (entries[i] && entries[i].isIntersecting) {
        near = true;
      }
    }
    if (!near || inLoad > 0 || next === '' || busy || els.more.hidden === false) {
      return;
    }
    firstNewRow = null;
    load(next);
  }

  function read(after, limit) {
    var first = !after;
    loadSeq += 1;
    var seq = loadSeq;
    hideError();
    if (first && els.rows.firstChild === null) {
      showState('loading');
    }
    return get(listUrl(after, limit)).then(function (answer) {
      if (seq !== loadSeq) {
        return false;
      }
      if (!answer.ok) {
        if (!first && answer.status === 400 && !startingAgain) {
          return startAgain();
        }
        failLoad(first, refusalLine(answer, LOAD_FAILED));
        return false;
      }
      draw(answer.body, first);
      return true;
    }, function () {
      if (seq === loadSeq) {
        failLoad(first, rejectionLine(LOAD_FAILED));
      }
      return false;
    });
  }

  // startAgain answers a next page the server refused with a 400: the cursor
  // no longer opens (one issued before a server restart). Amended 2026-12-07
  // (owner: "why will i even see that page could not be read?", then "ok"):
  // the rows already drawn are read again from the top, 50 at a time, and
  // replace the old ones in place, with no line and no jump; the list then
  // goes on as before. A second refusal while this runs is a real failure and
  // shows as one (startingAgain), so it never loops.
  function startAgain() {
    startingAgain = true;
    var want = Math.min(Math.max(els.rows.children.length, PAGE_SIZE), RESTORE_MAX);
    function step(after, have) {
      return load(after, Math.min(RESTORE_PAGE, want - have)).then(function (ok) {
        var now = els.rows.children.length;
        if (!ok || now >= want || next === '' || now <= have) {
          return ok;
        }
        return step(next, now);
      });
    }
    return step('', 0).then(function (ok) {
      startingAgain = false;
      return ok;
    });
  }

  // failLoad keeps what is on the page and says why. A first read with nothing
  // drawn yet shows the error state with Try again.
  function failLoad(first, message) {
    if (first && els.rows.firstChild === null) {
      showState('error');
      if (message !== LOAD_FAILED) {
        showError(message);
      }
      return;
    }
    if (!first) {
      els.more.hidden = false;
    } else {
      els.loading.hidden = true;
    }
    showError(message);
  }

  // ---- Search this list ---------------------------------------------------------

  function cancelSearchTimer() {
    if (searchTimer !== null) {
      window.clearTimeout(searchTimer);
      searchTimer = null;
    }
  }

  // normaliseSearch reads the box as the server's people search does: control
  // characters dropped, trimmed, one leading @ dropped, runs of spaces made one
  // and lower case. So "@" alone is no search here as it is on the server,
  // which keeps the others line and Remove all (quick 261201-jma review).
  function normaliseSearch(raw) {
    var s = String(raw || '').replace(/[\u0000-\u0008\u000E-\u001F\u007F-\u0084\u0086-\u009F]/g, '');
    s = s.replace(/^\s+|\s+$/g, '');
    if (s.charAt(0) === '@') {
      s = s.slice(1);
    }
    return s.replace(/\s+/g, ' ').replace(/^ | $/g, '').toLowerCase();
  }

  // runSearch reads the list again for the box's text, from the top. A text
  // equal to the one shown sends nothing. q changes reset the cursor.
  function runSearch() {
    cancelSearchTimer();
    var text = normaliseSearch(els.search.value);
    if (text === q) {
      return;
    }
    q = text;
    next = '';
    clearRows();
    load('');
  }

  function onSearchInput() {
    els.clear.hidden = String(els.search.value || '') === '';
    cancelSearchTimer();
    searchTimer = window.setTimeout(function () {
      searchTimer = null;
      runSearch();
    }, SEARCH_PAUSE_MS);
  }

  function onSearchKeydown(evt) {
    if (evt && evt.key === 'Enter') {
      evt.preventDefault();
      runSearch();
    }
  }

  function clearSearch() {
    els.search.value = '';
    els.clear.hidden = true;
    els.search.focus();
    runSearch();
  }

  // ---- Follow and Following -----------------------------------------------------

  // drawCell writes one count cell: the number and its word. The word is the
  // server's when it sent one, else the cell's own singular or plural word the
  // server wrote on the page (data-word-one, data-word-many), so a cell never
  // reads 1 Followers or 0 Follower (quick 261201-ppd).
  function drawCell(cell, countNode, wordNode, n, word) {
    if (typeof n !== 'number') {
      return;
    }
    setText(countNode, n);
    if (typeof word !== 'string' || word === '') {
      word = cell ? cell.getAttribute(n === 1 ? 'data-word-one' : 'data-word-many') : null;
    }
    if (typeof word === 'string' && word !== '') {
      setText(wordNode, word);
    }
  }

  // redrawCount reads your own profile again after a follow change and redraws
  // both count cells from the server: on your own Followers page following
  // someone back changes the Following cell (quick 261201-ppd).
  function redrawCount() {
    if (!own) {
      return;
    }
    get(PEOPLE_URL + encodeURIComponent(subject)).then(function (answer) {
      if (!answer.ok || !answer.body) {
        return;
      }
      var b = answer.body;
      var followers = [b.followers_count, b.followers_word];
      var following = [b.following_count, b.following_word];
      var mine = kind === 'followers' ? followers : following;
      var theirs = kind === 'followers' ? following : followers;
      drawCell(els.title, els.count, els.word, mine[0], mine[1]);
      drawCell(els.other, els.otherCount, els.otherWord, theirs[0], theirs[1]);
    }, function () {});
  }

  function toggleFollow(name, button) {
    if (button.disabled) {
      return Promise.resolve(false);
    }
    var following = button.getAttribute('data-following') === 'true';
    var failed = following ? UNFOLLOW_FAILED : FOLLOW_FAILED;
    hideError();
    if (typeof navigator !== 'undefined' && navigator.onLine === false) {
      showError(MESSAGE_OFFLINE);
      return Promise.resolve(false);
    }
    button.disabled = true;
    button.setAttribute('aria-busy', 'true');
    function settle() {
      button.disabled = false;
      button.removeAttribute('aria-busy');
    }
    var path = following ? '/unfollow' : '/follow';
    return post(PEOPLE_URL + encodeURIComponent(name) + path).then(function (answer) {
      settle();
      if (!answer.ok) {
        showError(refusalLine(answer, failed));
        return false;
      }
      if (following) {
        say('You unfollowed ' + name + '.');
        // Amended 2026-12-02 (owner, quick 261202-fal): every account can be
        // followed, so the button stays and reads Follow again whatever the tag.
        drawButton(button, false);
        button.focus();
      } else {
        say('You followed ' + name + '.');
        drawButton(button, true);
        button.focus();
      }
      redrawCount();
      return true;
    }, function () {
      settle();
      showError(rejectionLine(failed));
      return false;
    });
  }

  // ---- Remove all followers (copied from people-list.js) ------------------------

  function canAskInBox() {
    return !!els.confirm && typeof els.confirm.showModal === 'function';
  }

  function askRemoveAll() {
    if (busy) {
      return;
    }
    if (!canAskInBox()) {
      if (window.confirm('Remove all followers?')) {
        runRemoveAll();
      }
      return;
    }
    setText(els.confirmError, '');
    els.confirmError.hidden = true;
    els.confirm.showModal();
    // The native box opens with focus on the question, so no button looks
    // chosen and nothing is sent until Remove all is pressed.
    els.confirmTitle.focus();
  }

  function closeConfirm() {
    if (els.confirm && els.confirm.open) {
      els.confirm.close();
    }
  }

  function runRemoveAll() {
    if (busy) {
      return Promise.resolve(false);
    }
    busy = true;
    els.confirmGo.disabled = true;
    els.confirmCancel.disabled = true;
    function settle() {
      busy = false;
      els.confirmGo.disabled = false;
      els.confirmCancel.disabled = false;
    }
    function fail(message) {
      settle();
      if (canAskInBox() && els.confirm.open) {
        setText(els.confirmError, message);
        els.confirmError.hidden = false;
        els.confirmTitle.focus();
      } else {
        showError(message);
      }
      return false;
    }
    if (typeof navigator !== 'undefined' && navigator.onLine === false) {
      return Promise.resolve(fail(MESSAGE_OFFLINE));
    }
    return post(REMOVE_ALL_URL).then(function (answer) {
      if (!answer.ok) {
        return fail(refusalLine(answer, REMOVE_ALL_FAILED));
      }
      settle();
      closeConfirm();
      clearRows();
      next = '';
      showEmpty(true);
      drawCell(els.title, els.count, els.word, 0, '');
      say('No one follows you now.');
      return true;
    }, function () {
      return fail(rejectionLine(REMOVE_ALL_FAILED));
    });
  }

  // ---- Back ---------------------------------------------------------------------

  // onBack: an unmodified click goes back in history when the page was opened
  // from this profile, so the profile comes back as it was; otherwise the link
  // is followed.
  function onBack(evt) {
    if (!evt || evt.defaultPrevented || evt.button > 0 || evt.metaKey || evt.ctrlKey || evt.shiftKey || evt.altKey) {
      return;
    }
    var href = els.back.getAttribute('href') || '';
    var from = null;
    try {
      from = new URL(document.referrer);
    } catch (e) {
      from = null;
    }
    if (!from || from.origin !== window.location.origin || from.pathname !== href) {
      return;
    }
    evt.preventDefault();
    window.history.back();
  }

  // ---- Your place, kept for Back --------------------------------------------------
  //
  // The page is never kept by the browser (Cache-Control: no-store), so Back
  // from a profile opened here loads it again. Opening a row writes the search,
  // the number of rows loaded, the person and the scroll into this history
  // entry's state (replaceState, never a new entry). Back to this entry reads
  // the same rows again, 50 at a time up to RESTORE_MAX, puts the search back
  // and puts focus on the row that was opened. A fresh visit from the profile
  // is a new entry with no state, so it starts at the top. Quick 261201-jma
  // review, the owner: "What if I have like 100 people that I'm following?"

  var PLACE_KEY = 'peopleList';
  var RESTORE_PAGE = 50;
  var RESTORE_MAX = 200;

  function pagePath() {
    return window.location && typeof window.location.pathname === 'string' ? window.location.pathname : '';
  }

  // savePlace runs on a row click, before the browser leaves the page. It
  // merges its key into whatever state the entry already holds.
  function savePlace(opened) {
    var history = window.history;
    if (!history || typeof history.replaceState !== 'function') {
      return;
    }
    var state = {};
    var old = history.state;
    if (old && typeof old === 'object') {
      for (var k in old) {
        if (Object.prototype.hasOwnProperty.call(old, k)) {
          state[k] = old[k];
        }
      }
    }
    state[PLACE_KEY] = {
      path: pagePath(),
      q: q,
      rows: els.rows.children.length,
      opened: opened,
      y: typeof window.scrollY === 'number' ? Math.round(window.scrollY) : 0
    };
    try {
      history.replaceState(state, '');
    } catch (e) {
      // A browser that refuses the state only loses the place, never the link.
    }
  }

  // savedPlace is the place kept in this entry, or null when there is none for
  // this page or it does not read as one.
  function savedPlace() {
    var state = window.history ? window.history.state : null;
    var place = state && typeof state === 'object' ? state[PLACE_KEY] : null;
    if (!place || typeof place !== 'object' || place.path !== pagePath() ||
        typeof place.q !== 'string' || typeof place.rows !== 'number' ||
        !(place.rows > 0)) {
      return null;
    }
    return {
      q: normaliseSearch(place.q),
      rows: Math.min(Math.floor(place.rows), RESTORE_MAX),
      opened: typeof place.opened === 'string' ? place.opened : '',
      y: typeof place.y === 'number' && place.y > 0 ? place.y : 0
    };
  }

  // restorePlace reads the rows the reader had, page by page from the top, and
  // then puts the scroll and the focus back. A failed read keeps what was drawn
  // and says so, as any read does.
  function restorePlace(place) {
    q = place.q;
    if (q !== '') {
      els.search.value = q;
      els.clear.hidden = false;
    }
    function step(after, have) {
      var want = Math.min(RESTORE_PAGE, place.rows - have);
      return load(after, want).then(function (ok) {
        if (!ok) {
          return false;
        }
        var now = els.rows.children.length;
        if (now >= place.rows || next === '' || now <= have) {
          return true;
        }
        return step(next, now);
      });
    }
    return step('', 0).then(function (ok) {
      if (!ok) {
        return;
      }
      if (place.y > 0 && typeof window.scrollTo === 'function') {
        window.scrollTo(0, place.y);
      }
      var rows = els.rows.children;
      for (var i = 0; i < rows.length; i++) {
        if (rows[i].getAttribute('data-username') === place.opened) {
          var link = rows[i].querySelector('a');
          if (link) {
            // Plain focus: it scrolls only when the row is out of view, so it
            // also brings the row in wherever the page scrolls.
            link.focus();
          }
          break;
        }
      }
    });
  }

  // ---- Wiring -------------------------------------------------------------------


  function on(node, type, fn) {
    if (node) {
      node.addEventListener(type, fn);
    }
  }

  function onMore() {
    if (els.more.disabled) {
      return;
    }
    els.more.disabled = true;
    els.more.setAttribute('aria-busy', 'true');
    firstNewRow = null;
    load(next).then(function (ok) {
      els.more.disabled = false;
      els.more.removeAttribute('aria-busy');
      var target = ok && firstNewRow !== null ? firstNewRow.querySelector('a') : null;
      if (target) {
        target.focus();
      } else if (els.more.hidden === false) {
        els.more.focus();
      }
    });
  }

  function init() {
    if (inited) {
      return;
    }
    var page = byId('people-page');
    if (!page) {
      return;
    }
    kind = page.getAttribute('data-kind') === 'following' ? 'following' : 'followers';
    subject = page.getAttribute('data-username') || '';
    own = page.getAttribute('data-self') === 'true';
    if (subject === '') {
      return;
    }
    inited = true;
    els = {
      page: page,
      back: byId('people-page-back'),
      title: byId('people-page-title'),
      count: byId('people-page-count'),
      word: byId('people-page-word'),
      other: byId('people-page-other'),
      otherCount: byId('people-page-other-count'),
      otherWord: byId('people-page-other-word'),
      search: byId('people-page-search'),
      clear: byId('people-page-search-clear'),
      error: byId('people-page-error'),
      loading: byId('people-page-loading'),
      rows: byId('people-page-rows'),
      none: byId('people-page-none'),
      others: byId('people-page-others'),
      more: byId('people-page-more'),
      sentinel: byId('people-page-sentinel'),
      removeAll: byId('people-page-remove-all'),
      empty: byId('people-page-empty'),
      emptyTitle: byId('people-page-empty-title'),
      emptyLine: byId('people-page-empty-line'),
      loadError: byId('people-page-load-error'),
      retry: byId('people-page-retry'),
      confirm: byId('people-page-confirm'),
      confirmTitle: byId('people-page-confirm-title'),
      confirmError: byId('people-page-confirm-error'),
      confirmCancel: byId('people-page-confirm-cancel'),
      confirmGo: byId('people-page-confirm-go')
    };
    // The end of list watcher (2026-12-07): it fires a little before the end
    // comes into view, so the next people are usually there before they are
    // needed. Without one, Show more stays.
    if (els.sentinel && typeof window.IntersectionObserver === 'function') {
      observer = new window.IntersectionObserver(onSeen, { rootMargin: '0px 0px 600px 0px' });
    }
    on(els.retry, 'click', function () { load(''); });
    on(els.back, 'click', onBack);
    on(els.search, 'input', onSearchInput);
    on(els.search, 'keydown', onSearchKeydown);
    on(els.clear, 'click', clearSearch);
    // Show more stays on the page, disabled and busy, while the next page loads,
    // so focus is never dropped. It then goes to the first new row.
    on(els.more, 'click', onMore);
    on(els.removeAll, 'click', askRemoveAll);
    on(els.confirmGo, 'click', function () { runRemoveAll(); });
    on(els.confirmCancel, 'click', function () {
      if (!busy) {
        closeConfirm();
      }
    });
    // Escape is the browser's cancel event, the same as Cancel except while the
    // call is being sent.
    on(els.confirm, 'cancel', function (evt) {
      if (busy) {
        evt.preventDefault();
      }
    });
    on(els.confirm, 'close', function () {
      if (removeAllShown()) {
        els.removeAll.focus();
      }
    });
    // The page puts the scroll back itself, after its rows are read, so the
    // browser must not jump first to a place past the rows.
    if (window.history && 'scrollRestoration' in window.history) {
      window.history.scrollRestoration = 'manual';
    }
    var place = savedPlace();
    if (place !== null) {
      restorePlace(place);
      return;
    }
    load('');
  }

  // Amended 2026-12-02 (owner, "i had to refresh to see 3 followers", then "i
  // had to refresh my followers page to see the change it dint get
  // automatically update"): the list catches up by itself when it comes back
  // into view, from the back-forward cache (pageshow with persisted) or when
  // its tab or window is shown again after a change made elsewhere. It reads
  // the counts and the rows again, as many rows as are drawn now (at most the
  // server's fifty), so Show more is not lost.
  var CATCH_UP_MAX = 50; // the server's PeopleListMaxLimit
  var hiddenAt = 0;

  function catchUp() {
    if (!inited) {
      return;
    }
    get(PEOPLE_URL + encodeURIComponent(subject)).then(function (answer) {
      if (!answer.ok || !answer.body) {
        return;
      }
      var b = answer.body;
      var followers = [b.followers_count, b.followers_word];
      var following = [b.following_count, b.following_word];
      var mine = kind === 'followers' ? followers : following;
      var theirs = kind === 'followers' ? following : followers;
      drawCell(els.title, els.count, els.word, mine[0], mine[1]);
      drawCell(els.other, els.otherCount, els.otherWord, theirs[0], theirs[1]);
    }, function () {});
    var drawn = els.rows ? els.rows.children.length : 0;
    var limit = Math.min(Math.max(drawn, PAGE_SIZE), CATCH_UP_MAX);
    clearRows();
    load('', limit);
  }

  if (typeof window !== 'undefined' && typeof window.addEventListener === 'function') {
    window.addEventListener('pageshow', function (evt) {
      if (evt && evt.persisted === true) {
        catchUp();
      }
    });
  }
  if (typeof document !== 'undefined' && typeof document.addEventListener === 'function') {
    document.addEventListener('visibilitychange', function () {
      if (document.visibilityState === 'hidden') {
        hiddenAt = Date.now();
        return;
      }
      if (hiddenAt !== 0 && Date.now() - hiddenAt >= 1000) {
        hiddenAt = 0;
        catchUp();
      }
    });
  }

  if (typeof document !== 'undefined') {
    if (document.readyState === 'loading') {
      document.addEventListener('DOMContentLoaded', init);
    } else {
      init();
    }
  }

  return {
    init: init
  };
}());
