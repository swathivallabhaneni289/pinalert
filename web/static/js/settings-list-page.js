// settings-list-page.js - window.PinalertSettingsListPage: the Muted reports,
// Muted people and Blocked people pages of Settings, /settings/muted-reports,
// /settings/muted-people and /settings/blocked. The owner, 2026-12-08: "i think
// the blocked page should open in like a new page instead of pop up", then, of
// the People and reports rows: "all these should open in a new page instead of
// pop ups".
//
// The server writes the page (the title, Back, the empty and error words) and
// this script reads the rows from the list API of the page's kind and draws
// them, with the same rows, buttons, words and messages the windows had:
//
//   - Muted people and Blocked people (from people-list.js, Phase 9 plans 11
//     and 20): a plain row with the letter and the username and an outlined
//     Unmute or Unblock button that undoes it at once, with no confirmation.
//     The row leaves, the status line says "... is unmuted." or "... is
//     unblocked.", and focus moves to the next row's button, or to the empty
//     heading when the list is now empty. When the server says the tap changed
//     nothing (Pinalert-Changed 0, 09-REVIEW IN-B03) the list is read again and
//     the calm line says so.
//   - Muted reports (from settings-alerts.js, Phase 3.2 plan 12): a row with the
//     report's words, or "This report is no longer available", then Category
//     and Severity, and an Unmute this report button. A refused unmute says so
//     under its row; a done one removes the row and says so politely.
//
// The Settings counts are the server's, so this page does not count; the
// Settings page reads them again when it is shown (settings-people.js).
//
// SECURITY: every word reaches the page through textContent, every node comes
// from createElement, and an address is built only from a username passed
// through encodeURIComponent or a report id checked to be digits. No markup is
// ever parsed.
window.PinalertSettingsListPage = (function () {
  'use strict';

  var REQUEST_TIMEOUT_MS = 10000;
  var PEOPLE_URL = '/api/people/';
  var LIST_URLS = {
    'muted-reports': '/api/me/muted-reports',
    'muted-people': '/api/me/muted-people',
    blocked: '/api/me/blocked'
  };
  var MESSAGE_OFFLINE = 'You\'re offline, so this wasn\'t saved. Try again when you have a signal.';
  // The header the server's unmute and unblock answers carry (handlers.ChangedHeader).
  var CHANGED_HEADER = 'Pinalert-Changed';
  // The calm line when the server says the tap changed nothing, for example the
  // person changed their username since the list was read (09-REVIEW IN-B03).
  var NOTHING_CHANGED_LINE = 'That person is no longer listed under that name. The list is up to date now.';
  // The two people lists whose rows end in an outlined button that undoes the
  // action at once (UI-SPEC 4b). Both share one row and one focus routine.
  var UNDO = {
    blocked: { path: '/unblock', button: 'Unblock', done: ' is unblocked.', failed: 'Couldn\'t unblock. Try again.' },
    'muted-people': { path: '/unmute', button: 'Unmute', done: ' is unmuted.', failed: 'Couldn\'t unmute. Try again.' }
  };
  // The Muted reports words (Phase 3.2 plan 12, UI-SPEC E2).
  var MESSAGE_GONE = 'This report is no longer available';
  var MESSAGE_UNMUTED = 'Updates are on again for that report.';
  var MESSAGE_UNMUTE_FAILED = 'Couldn\'t turn updates back on. Try again.';
  var LABEL_UNMUTE = 'Unmute this report';
  var MIDDLE_DOT = ' · ';
  // A report id is a positive whole number of at most 18 digits. Anything else
  // never becomes part of an address.
  var REPORT_ID_PATTERN = /^[1-9][0-9]{0,17}$/;

  var els = null;
  var inited = false;
  var kind = '';
  var loadSeq = 0;
  // busy holds the people lists to one undo at a time, as the window did.
  var busy = false;
  var nextTextId = 1;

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

  // make builds one element: a class, optional text.
  function make(tag, className, text) {
    var node = document.createElement(tag);
    if (className) {
      node.className = className;
    }
    if (text !== undefined) {
      setText(node, text);
    }
    return node;
  }

  // ---- Requests -----------------------------------------------------------------

  // request sends one call and resolves to {status, ok, body, changed}. A body
  // that is not JSON (a 204 has none) becomes an empty object. changed is the
  // server's Pinalert-Changed header on an unmute or an unblock: '1' a row was
  // deleted, '0' nothing was there. Null when the header is absent.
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
        var changed = res.headers && typeof res.headers.get === 'function' ? res.headers.get(CHANGED_HEADER) : null;
        return { status: res.status, ok: res.ok, body: body, changed: changed };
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
  // a 409 or a 429 when it sent one, the built line otherwise (09-REVIEW IN-B01).
  function refusalLine(answer, fallback) {
    var error = answer && answer.body && answer.body.error;
    if ((answer.status === 409 || answer.status === 429) && error &&
        typeof error.message === 'string' && error.message !== '') {
      return error.message;
    }
    return fallback;
  }

  // rejectionLine is the line for a call that did not get an answer: the
  // offline line when the signal is gone, the built line otherwise.
  function rejectionLine(fallback) {
    if (typeof navigator !== 'undefined' && navigator.onLine === false) {
      return MESSAGE_OFFLINE;
    }
    return fallback;
  }

  // ---- Drawing ------------------------------------------------------------------

  function showState(name) {
    els.loading.hidden = name !== 'loading';
    els.rows.hidden = name !== 'list';
    els.empty.hidden = name !== 'empty';
    els.loadError.hidden = name !== 'error';
  }

  function showError(message) {
    setText(els.error, message);
    els.error.hidden = false;
  }

  function hideError() {
    setText(els.error, '');
    els.error.hidden = true;
  }

  function showEmpty(focus) {
    showState('empty');
    if (focus) {
      els.emptyTitle.focus();
    }
  }

  // initialOf is the letter of the disc: the first ASCII letter of the username.
  function initialOf(name) {
    var m = /[A-Za-z]/.exec(name);
    return m ? m[0].toUpperCase() : '?';
  }

  // undoRow has no link: the letter, the username and an outlined Unblock or
  // Unmute button, the word following the list it is drawn in.
  function undoRow(name) {
    var undo = UNDO[kind];
    var li = make('li', 'people-page__row');
    li.setAttribute('data-username', name);
    var plain = make('span', 'people-page__plain');
    var disc = make('span', 'people-page__disc', initialOf(name));
    disc.setAttribute('aria-hidden', 'true');
    plain.appendChild(disc);
    var text = make('span', 'people-page__text');
    text.appendChild(make('span', 'people-page__name', name));
    plain.appendChild(text);
    li.appendChild(plain);
    var button = make('button', 'btn people-page__action', undo.button);
    button.type = 'button';
    button.addEventListener('click', function () { undoOne(undo, name, li, button); });
    li.appendChild(button);
    return li;
  }

  function validId(value) {
    return REPORT_ID_PATTERN.test(String(value));
  }

  // mutedReportRow makes one li: a text block (the report's text or the gone
  // sentence, then Category and Severity) and the Unmute this report button.
  // The failure line for a refused unmute sits under the text, hidden.
  function mutedReportRow(report) {
    var li = make('li', 'muted-row');
    var textBlock = make('div', 'muted-row__text');
    var textId = 'settings-muted-text-' + nextTextId;
    nextTextId += 1;
    textBlock.setAttribute('id', textId);
    var hasText = report.available === true && typeof report.text === 'string' && report.text !== '';
    textBlock.appendChild(make('p', 'muted-row__title', hasText ? report.text : MESSAGE_GONE));
    if (report.available === true) {
      var category = typeof report.category === 'string' ? report.category : '';
      var severity = typeof report.severity === 'string' ? report.severity : '';
      if (category !== '' || severity !== '') {
        var what = category !== '' && severity !== '' ? category + MIDDLE_DOT + severity : category + severity;
        textBlock.appendChild(make('p', 'muted-row__what', what));
      }
    }
    var failure = make('p', 'inline-error');
    failure.setAttribute('role', 'alert');
    failure.hidden = true;
    textBlock.appendChild(failure);
    li.appendChild(textBlock);

    var button = make('button', 'btn', LABEL_UNMUTE);
    button.type = 'button';
    button.setAttribute('aria-describedby', textId);
    var rowBusy = false;
    button.addEventListener('click', function () {
      if (rowBusy) {
        return;
      }
      rowBusy = true;
      button.disabled = true;
      setText(failure, '');
      failure.hidden = true;
      unmuteReport(report.report_id, li, failure).then(function (done) {
        rowBusy = false;
        if (!done) {
          button.disabled = false;
        }
      });
    });
    li.appendChild(button);
    return li;
  }

  function clearRows() {
    while (els.rows.firstChild) {
      els.rows.removeChild(els.rows.firstChild);
    }
  }

  // draw shows the answer of the list API: the people lists send entries, the
  // muted reports list sends reports. An entry without a username, and a report
  // whose id is not digits, is never drawn.
  function draw(body) {
    clearRows();
    if (kind === 'muted-reports') {
      var reports = body && Array.isArray(body.reports) ? body.reports : [];
      for (var i = 0; i < reports.length; i++) {
        var report = reports[i];
        if (!report || typeof report !== 'object' || !validId(report.report_id)) {
          continue;
        }
        els.rows.appendChild(mutedReportRow(report));
      }
    } else {
      var entries = body && Array.isArray(body.entries) ? body.entries : [];
      for (var j = 0; j < entries.length; j++) {
        var name = entries[j] && typeof entries[j].username === 'string' ? entries[j].username : '';
        if (name !== '') {
          els.rows.appendChild(undoRow(name));
        }
      }
    }
    if (els.rows.firstChild === null) {
      showEmpty(false);
      return;
    }
    showState('list');
  }

  // ---- Loading ------------------------------------------------------------------

  // load reads the whole list (these lists have no pages) and draws it. The
  // loading rows show first; a failed read shows the error state with Try again.
  function load() {
    loadSeq += 1;
    var seq = loadSeq;
    hideError();
    showState('loading');
    return get(LIST_URLS[kind]).then(function (answer) {
      if (seq !== loadSeq) {
        return false;
      }
      var body = answer.body;
      var shaped = kind === 'muted-reports' ? body && Array.isArray(body.reports) : true;
      if (!answer.ok || !shaped) {
        showState('error');
        return false;
      }
      draw(body);
      return true;
    }, function () {
      if (seq === loadSeq) {
        showState('error');
      }
      return false;
    });
  }

  // ---- Unblock and Unmute ---------------------------------------------------------

  // undoOne sends the undo of one row (unblock or unmute, no confirmation),
  // removes the row, says the status line and moves focus to the next row's
  // button, or to the empty heading when the list is now empty.
  function undoOne(undo, name, li, button) {
    if (busy) {
      return Promise.resolve(false);
    }
    busy = true;
    hideError();
    button.disabled = true;
    button.setAttribute('aria-busy', 'true');
    function settle() {
      busy = false;
      button.disabled = false;
      button.removeAttribute('aria-busy');
    }
    if (typeof navigator !== 'undefined' && navigator.onLine === false) {
      settle();
      showError(MESSAGE_OFFLINE);
      return Promise.resolve(false);
    }
    return post(PEOPLE_URL + encodeURIComponent(name) + undo.path).then(function (answer) {
      if (!answer.ok) {
        settle();
        showError(refusalLine(answer, undo.failed));
        return false;
      }
      if (answer.changed === '0') {
        // The server found nothing to undo under this name (it was renamed since
        // the list was read, or the row is already gone). Saying "unmuted" would
        // be untrue, so the list is read again.
        settle();
        return load().then(function (read) {
          if (!read) {
            return false;
          }
          // The line goes in the page's own message place, after the read (the
          // read clears it), and no "is unmuted" sentence is said.
          showError(NOTHING_CHANGED_LINE);
          var buttons = els.rows.querySelectorAll('button');
          if (buttons.length > 0) {
            buttons[0].focus();
          } else if (!els.empty.hidden) {
            els.emptyTitle.focus();
          }
          return false;
        });
      }
      busy = false;
      var after = li.nextElementSibling || li.nextSibling;
      els.rows.removeChild(li);
      say(name + undo.done);
      if (els.rows.firstChild === null) {
        showEmpty(true);
      } else {
        var target = after && typeof after.querySelector === 'function' ? after.querySelector('button') : null;
        if (!target) {
          var buttons = els.rows.querySelectorAll('button');
          target = buttons.length > 0 ? buttons[buttons.length - 1] : null;
        }
        if (target) {
          target.focus();
        }
      }
      return true;
    }, function () {
      settle();
      showError(rejectionLine(undo.failed));
      return false;
    });
  }

  // unmuteReport posts the unmute for one report. It resolves to true when the
  // mute is cleared, and false when it failed (the failure line then says so
  // under the row). The row leaves at once on success and focus moves to the
  // next Unmute this report button or to the empty heading.
  function unmuteReport(reportId, li, failure) {
    if (!validId(reportId)) {
      return Promise.resolve(false);
    }
    var address = '/api/reports/' + encodeURIComponent(String(reportId)) + '/unmute';
    function fail() {
      if (failure) {
        setText(failure, MESSAGE_UNMUTE_FAILED);
        failure.hidden = false;
      }
      return false;
    }
    return post(address).then(function (answer) {
      if (!answer.ok) {
        return fail();
      }
      var before = els.rows.querySelectorAll('button');
      var at = 0;
      for (var i = 0; i < before.length; i++) {
        if (li.contains(before[i])) {
          at = i;
        }
      }
      if (li.parentNode) {
        li.parentNode.removeChild(li);
      }
      say(MESSAGE_UNMUTED);
      var left = els.rows.querySelectorAll('button');
      if (left.length === 0) {
        showEmpty(true);
      } else {
        left[Math.min(at, left.length - 1)].focus();
      }
      return true;
    }, fail);
  }

  // ---- Wiring -------------------------------------------------------------------

  function init() {
    if (inited) {
      return;
    }
    var page = byId('settings-list');
    if (!page) {
      return;
    }
    kind = page.getAttribute('data-kind') || '';
    if (!LIST_URLS[kind]) {
      return;
    }
    inited = true;
    els = {
      error: byId('settings-list-error'),
      loading: byId('settings-list-loading'),
      rows: byId('settings-list-rows'),
      empty: byId('settings-list-empty'),
      emptyTitle: byId('settings-list-empty-title'),
      loadError: byId('settings-list-load-error'),
      retry: byId('settings-list-retry')
    };
    if (els.retry) {
      els.retry.addEventListener('click', function () { load(); });
    }
    load();
  }

  if (typeof document !== 'undefined') {
    if (document.readyState === 'loading') {
      document.addEventListener('DOMContentLoaded', init);
    } else {
      init();
    }
  }

  return {
    init: init,
    load: load
  };
}());
