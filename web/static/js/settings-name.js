// settings-name.js: the Name row of Settings for a moderator account and its
// Name window (owner 2026-11-24, quick 261124-v8n). A moderator account has no
// profile page, so its name is changed here. The row and the window are drawn
// by settings.html.tmpl only for such an account; on any other page this file
// leaves quietly.
//
// The window works like the other windows of the app (window.css): the X and
// Escape close it, there is no backdrop handler, the page behind is silenced
// while it is open, and focus goes back to the row when it closes. Save sends
// one PATCH /api/me/profile with display_name alone; the server keeps the rule
// that a name is never emptied. Every string reaches the page through
// textContent.
(function () {
  'use strict';

  var row = document.getElementById('settings-name-row');
  var win = document.getElementById('settings-name-window');
  if (!row || !win) {
    return;
  }

  var PROFILE_URL = '/api/me/profile';
  var SAVE_TIMEOUT_MS = 10000;
  var MESSAGE_NAME_EMPTY = "Your name can't be empty.";
  var MESSAGE_SAVE_FAILED = 'Could not save. Try again in a moment.';
  var MESSAGE_SESSION_ENDED = 'Your session has ended. Reload the page and log in again.';
  var MESSAGE_SAVED = 'Name saved.';
  var FOCUSABLE_SELECTOR = 'button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])';

  function el(id) {
    return document.getElementById(id);
  }

  var value = el('settings-name-value');
  var form = el('settings-name-form');
  var input = el('settings-name-input');
  var error = el('settings-name-error');
  var save = el('settings-name-save');
  var close = el('settings-name-close');
  var title = el('settings-name-title');
  var live = el('notice-live');
  if (!form || !input || !error || !save || !close) {
    return;
  }

  var saving = false;
  var locked = [];

  function setText(node, text) {
    node.textContent = text === null || text === undefined ? '' : String(text);
  }

  function showError(message) {
    setText(error, message);
    error.hidden = false;
  }

  function hideError() {
    setText(error, '');
    error.hidden = true;
  }

  // lockPage silences every child of the body except the window, so Tab and a
  // screen reader stay inside it, and marks the root so the page stops
  // scrolling (window.css).
  function lockPage() {
    unlockPage();
    var kids = Array.prototype.slice.call(document.body.children);
    for (var i = 0; i < kids.length; i++) {
      var node = kids[i];
      if (node === win || node.tagName === 'SCRIPT') {
        continue;
      }
      if ('inert' in node) {
        if (node.inert === true) {
          continue;
        }
        node.inert = true;
        locked.push({ node: node, attr: 'inert' });
      } else if (node.getAttribute('aria-hidden') !== 'true') {
        node.setAttribute('aria-hidden', 'true');
        locked.push({ node: node, attr: 'aria-hidden' });
      }
    }
    document.documentElement.setAttribute('data-modal-open', 'true');
  }

  function unlockPage() {
    for (var i = 0; i < locked.length; i++) {
      var entry = locked[i];
      if (entry.attr === 'inert') {
        entry.node.inert = false;
        entry.node.removeAttribute('inert');
      } else {
        entry.node.removeAttribute('aria-hidden');
      }
    }
    locked = [];
    document.documentElement.removeAttribute('data-modal-open');
  }

  function focusables() {
    var all = win.querySelectorAll(FOCUSABLE_SELECTOR);
    var out = [];
    for (var i = 0; i < all.length; i++) {
      if (!all[i].disabled && !all[i].hidden) {
        out.push(all[i]);
      }
    }
    return out;
  }

  function open() {
    input.value = value ? value.textContent.trim() : '';
    hideError();
    win.hidden = false;
    lockPage();
    input.focus();
  }

  function shut() {
    if (win.hidden) {
      return;
    }
    win.hidden = true;
    unlockPage();
    row.focus();
  }

  function submit(e) {
    if (e) {
      e.preventDefault();
    }
    if (saving) {
      return;
    }
    var name = input.value.trim();
    if (!/[\p{L}\p{N}]/u.test(name)) {
      showError(MESSAGE_NAME_EMPTY);
      input.focus();
      return;
    }
    saving = true;
    save.disabled = true;
    hideError();
    var controller = typeof AbortController === 'function' ? new AbortController() : null;
    var timer = window.setTimeout(function () {
      if (controller !== null) {
        controller.abort();
      }
    }, SAVE_TIMEOUT_MS);
    var init = {
      method: 'PATCH',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ display_name: name })
    };
    if (controller !== null) {
      init.signal = controller.signal;
    }
    fetch(PROFILE_URL, init).then(function (res) {
      return res.json().then(function (body) { return body; }, function () { return {}; }).then(function (body) {
        return { status: res.status, ok: res.ok, body: body };
      });
    }).then(function (answer) {
      window.clearTimeout(timer);
      saving = false;
      save.disabled = false;
      if (answer.ok) {
        var stored = answer.body && typeof answer.body.display_name === 'string' ? answer.body.display_name : name;
        if (value) {
          setText(value, stored);
        }
        shut();
        if (live) {
          setText(live, MESSAGE_SAVED);
        }
        return;
      }
      var sentence = answer.body && answer.body.error && typeof answer.body.error.message === 'string' ? answer.body.error.message : '';
      showError(answer.status === 401 ? MESSAGE_SESSION_ENDED : (answer.status === 400 && sentence !== '' ? sentence : MESSAGE_SAVE_FAILED));
      input.focus();
    }, function () {
      window.clearTimeout(timer);
      saving = false;
      save.disabled = false;
      showError(MESSAGE_SAVE_FAILED);
      input.focus();
    });
  }

  function onKeydown(e) {
    if (win.hidden) {
      return;
    }
    if (e.key === 'Escape' || e.key === 'Esc') {
      e.preventDefault();
      shut();
      return;
    }
    if (e.key !== 'Tab') {
      return;
    }
    var items = focusables();
    if (items.length === 0) {
      return;
    }
    var first = items[0];
    var last = items[items.length - 1];
    var active = document.activeElement;
    if (e.shiftKey && (active === first || !win.contains(active))) {
      e.preventDefault();
      last.focus();
    } else if (!e.shiftKey && (active === last || !win.contains(active))) {
      e.preventDefault();
      first.focus();
    }
  }

  row.addEventListener('click', open);
  close.addEventListener('click', shut);
  form.addEventListener('submit', submit);
  document.addEventListener('keydown', onKeydown);
  if (title && !title.hasAttribute('tabindex')) {
    title.setAttribute('tabindex', '-1');
  }
}());
