// people-list-page.js - window.PinalertPeopleListPage: the Followers and
// Following page, /u/{username}/followers and /u/{username}/following (quick
// 261201-jma). The owner, 2026-12-01: "I just checked my following list, and
// that opens like a small pop-up. What if I have like 100 people that I'm
// following? ... I think we should make sure it does something which will be
// easy to see."
//
// The server writes the head of the page (the word, the count, Back, the search
// box) and this script reads the rows from GET /api/people/{username}/{kind},
// 30 at a time. A row is a link to the person's profile with the letter, the
// name, @username and the Reliable reporter tag, and beside it (never inside
// it) the reader's own Follow or Following button. The server decides who is
// named and what each row may show; this script decides nothing about who may
// be shown.
//
// SECURITY (T-jma-04): every word reaches the page through textContent, every
// node comes from createElement, and an address is built only from a username
// passed through encodeURIComponent. No markup is ever parsed.
window.PinalertPeopleListPage = (function () {
  'use strict';

  var REQUEST_TIMEOUT_MS = 10000;
  var PAGE_SIZE = 30;
  var PEOPLE_URL = '/api/people/';
  // The tag word, the same as TAG_RELIABLE in map-tools.js.
  var TAG_RELIABLE = 'Reliable reporter';

  var els = null;
  var inited = false;
  var kind = '';
  var subject = '';
  var own = false;
  var next = '';
  var loadSeq = 0;

  function byId(id) {
    return document.getElementById(id);
  }

  function setText(node, value) {
    if (node) {
      node.textContent = value === null || value === undefined ? '' : String(value);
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

  // ---- Requests -----------------------------------------------------------------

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

  function listUrl(after) {
    var address = PEOPLE_URL + encodeURIComponent(subject) + '/' + kind + '?limit=' + PAGE_SIZE;
    if (after) {
      address += '&after=' + encodeURIComponent(after);
    }
    return address;
  }

  // ---- Drawing ------------------------------------------------------------------

  function showState(name) {
    els.loading.hidden = name !== 'loading';
    els.rows.hidden = name !== 'list';
    els.empty.hidden = name !== 'empty';
    els.loadError.hidden = name !== 'error';
    els.none.hidden = true;
    if (name !== 'list') {
      els.others.hidden = true;
      els.more.hidden = true;
    }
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

  // followButton is the reader's own button for one row: Following (pressed)
  // for a person the reader follows, Follow for one the reader may follow. The
  // visually hidden username names the button for a screen reader.
  function followButton(name, following) {
    var button = document.createElement('button');
    button.type = 'button';
    button.appendChild(span('people-page__word', ''));
    button.appendChild(span('visually-hidden', ' ' + name));
    drawButton(button, following);
    return button;
  }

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
      li.appendChild(followButton(name, entry.following === true));
    }
    return li;
  }

  // firstNewRow is the first row the last appendRows drew, or null when it drew
  // none.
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
    if (first) {
      clearRows();
    }
    appendRows(entries);
    next = body && typeof body.next === 'string' ? body.next : '';

    var anyRows = els.rows.firstChild !== null;
    if (!anyRows && othersCount === 0) {
      showEmpty(false);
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
  }

  // ---- Loading ------------------------------------------------------------------

  function load(after) {
    var first = !after;
    loadSeq += 1;
    var seq = loadSeq;
    if (first) {
      showState('loading');
    }
    return request(listUrl(after), {
      method: 'GET',
      credentials: 'same-origin',
      headers: { Accept: 'application/json' }
    }).then(function (answer) {
      if (seq !== loadSeq) {
        return false;
      }
      if (!answer.ok) {
        showState('error');
        return false;
      }
      draw(answer.body, first);
      return true;
    }, function () {
      if (seq === loadSeq) {
        showState('error');
      }
      return false;
    });
  }

  // ---- Wiring -------------------------------------------------------------------

  function on(node, type, fn) {
    if (node) {
      node.addEventListener(type, fn);
    }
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
      loading: byId('people-page-loading'),
      rows: byId('people-page-rows'),
      none: byId('people-page-none'),
      others: byId('people-page-others'),
      more: byId('people-page-more'),
      empty: byId('people-page-empty'),
      emptyTitle: byId('people-page-empty-title'),
      emptyLine: byId('people-page-empty-line'),
      loadError: byId('people-page-load-error'),
      retry: byId('people-page-retry')
    };
    on(els.retry, 'click', function () { load(''); });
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
