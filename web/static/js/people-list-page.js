// people-list-page.js - window.PinalertPeopleListPage: the Followers and
// Following page, /u/{username}/followers and /u/{username}/following (quick
// 261201-jma). The owner, 2026-12-01: "I just checked my following list, and
// that opens like a small pop-up. What if I have like 100 people that I'm
// following? ... I think we should make sure it does something which will be
// easy to see."
//
// The server writes the head of the page (the word, the count, Back, the search
// box) and this script reads the rows from GET /api/people/{username}/{kind},
// 30 at a time, with a Show more button (never infinite scroll). A row is a link
// to the person's profile with the letter, the name, @username and the Reliable
// reporter tag, and beside it (never inside it) the reader's own Follow or
// Following button. Search this list asks the server (q) after a 300ms pause,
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
  var CURSOR_REFUSED_LINE = 'That page could not be read.';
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

  function emptyWords() {
    if (kind === 'followers') {
      return {
        title: 'No followers yet',
        line: own ? 'People who follow you will show here.' : 'Nobody follows ' + subject + ' yet.'
      };
    }
    return own
      ? { title: 'You are not following anyone', line: 'People you follow show here.' }
      : { title: 'Not following anyone', line: subject + ' does not follow anyone yet.' };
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

  function listUrl(after) {
    var address = PEOPLE_URL + encodeURIComponent(subject) + '/' + kind + '?limit=' + PAGE_SIZE;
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
      if (els.removeAll) {
        els.removeAll.hidden = true;
      }
    }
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

  // drawButton sets one row button to Following (pressed) or Follow. The same
  // element flips, so focus stays on it.
  function drawButton(button, following) {
    var word = button.querySelector('.people-page__word');
    if (following) {
      button.className = 'btn people-page__action';
      button.setAttribute('aria-pressed', 'true');
      setText(word, 'Following');
    } else {
      button.className = 'btn btn--primary people-page__action';
      button.removeAttribute('aria-pressed');
      setText(word, 'Follow');
    }
  }

  // followButton is the reader's own button for one row. The visually hidden
  // username names the button for a screen reader.
  function followButton(entry, li, link) {
    var name = entry.username;
    var button = document.createElement('button');
    button.type = 'button';
    button.appendChild(span('people-page__word', ''));
    button.appendChild(span('visually-hidden', ' ' + name));
    drawButton(button, entry.following === true);
    button.addEventListener('click', function () {
      toggleFollow(name, entry.reliable === true, button, li, link);
    });
    return button;
  }

  // makeRow draws one named person: the link (letter, name, @username, tag)
  // and, as its sibling, the button when the reader has one.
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
    text.appendChild(span('people-page__name', shown));
    text.appendChild(span('people-page__handle', '@' + name));
    link.appendChild(text);
    if (entry.reliable === true) {
      link.appendChild(span('people-page__tag', TAG_RELIABLE));
    }
    li.appendChild(link);
    if (entry.is_you !== true && (entry.following === true || entry.can_follow === true)) {
      li.appendChild(followButton(entry, li, link));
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
    els.more.hidden = next === '';
    // Remove all followers is on your own Followers page whenever someone
    // follows you, named or only counted, and not while searching.
    if (els.removeAll) {
      els.removeAll.hidden = !(q === '' && (anyRows || othersCount > 0));
    }
  }

  // ---- Loading ------------------------------------------------------------------

  function load(after) {
    var first = !after;
    loadSeq += 1;
    var seq = loadSeq;
    hideError();
    if (first && els.rows.firstChild === null) {
      showState('loading');
    }
    return get(listUrl(after)).then(function (answer) {
      if (seq !== loadSeq) {
        return false;
      }
      if (!answer.ok) {
        if (!first && answer.status === 400) {
          return startAgain(answer);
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

  // startAgain answers a Show more the server refused with a 400: the cursor no
  // longer opens (one issued before a server restart). The list is read again
  // from the top and the server's sentence is shown once after the read.
  function startAgain(answer) {
    var error = answer && answer.body && answer.body.error;
    var sentence = error && typeof error.message === 'string' && error.message !== '' ? error.message : CURSOR_REFUSED_LINE;
    clearRows();
    return load('').then(function (read) {
      if (read) {
        showError(sentence);
      }
      return read;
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

  // runSearch reads the list again for the box's text, from the top. A text
  // equal to the one shown sends nothing. q changes reset the cursor.
  function runSearch() {
    cancelSearchTimer();
    var text = String(els.search.value || '').replace(/^\s+|\s+$/g, '');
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

  // redrawCount reads your own profile again after a follow change and redraws
  // the heading count of this page's list from the server.
  function redrawCount() {
    if (!own) {
      return;
    }
    get(PEOPLE_URL + encodeURIComponent(subject)).then(function (answer) {
      if (!answer.ok || !answer.body) {
        return;
      }
      var n = kind === 'followers' ? answer.body.followers_count : answer.body.following_count;
      if (typeof n === 'number') {
        setText(els.count, n);
      }
    }, function () {});
  }

  function toggleFollow(name, reliable, button, li, link) {
    if (button.disabled) {
      return Promise.resolve(false);
    }
    var following = button.getAttribute('aria-pressed') === 'true';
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
        if (reliable) {
          drawButton(button, false);
          button.focus();
        } else {
          // A person who is not Reliable cannot be followed again from here.
          li.removeChild(button);
          link.focus();
        }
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
      setText(els.count, 0);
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
      count: byId('people-page-count'),
      search: byId('people-page-search'),
      clear: byId('people-page-search-clear'),
      error: byId('people-page-error'),
      loading: byId('people-page-loading'),
      rows: byId('people-page-rows'),
      none: byId('people-page-none'),
      others: byId('people-page-others'),
      more: byId('people-page-more'),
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
      if (els.removeAll && els.removeAll.hidden === false) {
        els.removeAll.focus();
      }
    });
    load('');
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
