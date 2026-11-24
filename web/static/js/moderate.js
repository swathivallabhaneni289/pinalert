// moderate.js: the client half of the moderator screen (04-26, D-08). Only
// listed moderators ever reach this page; everyone else gets the server's
// plain 404, so this file holds no authority and adds no check of its own.
// It loads the lists, writes each heading count from the server's counts
// object, finds a report by id or pasted link, keeps a report at once,
// removes one only after the Why remove? box has a reason (quick 261118-rz6,
// which replaced the inline confirmation), restores a removed report or keeps
// it removed for an ask for review, and refreshes on demand.
// There is no polling and nothing is saved for a later retry.
//
// SECURITY (T-04-01): every string reaches the DOM through Pinalert.setText,
// a text node assignment. Report text, server words, flag reason labels and
// score keys are never parsed as markup, so a link inside a report stays
// inert. No server message is shown: every sentence here is client copy.

(function () {
  'use strict';

  var root = document.querySelector('.mod-page');
  if (!root || !window.Pinalert || !window.PinalertTrust) {
    // Guard the whole module behind the page frame, so it is inert elsewhere.
    return;
  }

  var REQUEST_TIMEOUT_MS = 10000;
  var TOAST_MS = 3000;
  var TOP_SCORES = 3;
  var REPORT_ID_MAX_DIGITS = 15;
  var REPORT_ID_PATTERN = /^[0-9]+$/;
  var REPORT_PARAM_PATTERN = /(?:^|[?&#])report=([0-9]+)/;
  // The views a link can be built for. active and disputed reports open on
  // Nearby (All shows a disputed report in its last group); resolved and past
  // reports open on My activity, Ended nearby (Phase 3.4 D-18).
  var NEARBY_VIEWS = ['active', 'disputed'];
  var ENDED_VIEWS = ['resolved', 'past'];

  // The thirteen provider category keys in the order of their plain words.
  var SCORE_ORDER = [
    'hate', 'hate/threatening', 'harassment', 'harassment/threatening',
    'illicit', 'illicit/violent', 'self-harm', 'self-harm/intent',
    'self-harm/instructions', 'sexual', 'sexual/minors', 'violence',
    'violence/graphic'
  ];
  var SCORE_WORDS = {
    'hate': 'Hate',
    'hate/threatening': 'Hate with threats',
    'harassment': 'Harassment',
    'harassment/threatening': 'Harassment with threats',
    'illicit': 'Illicit',
    'illicit/violent': 'Illicit and violent',
    'self-harm': 'Self harm',
    'self-harm/intent': 'Self harm intent',
    'self-harm/instructions': 'Self harm instructions',
    'sexual': 'Sexual',
    'sexual/minors': 'Sexual involving minors',
    'violence': 'Violence',
    'violence/graphic': 'Graphic violence'
  };

  // The lists: the key the server uses, the slug the page ids use and the
  // sentence that says what the actions do for a report in the list. hint
  // marks the three lists of Phase 4 that the Nothing needs a decision line
  // speaks for. Quick 261118-rz6 added asks first (the open asks for review,
  // with Restore and Keep removed) and removed last (reports removed in the
  // last 30 days, with Restore); find never lists them. Those two carry no
  // does sentence: the owner's agreed rows are the report, Why, the note and
  // the buttons, nothing more (review fix, 2026-11-18).
  var LISTS = [
    {
      key: 'asks',
      slug: 'asks',
      answers: true
    },
    {
      key: 'review',
      slug: 'auto',
      hint: true,
      does: 'Keep report clears the flag. The report stays. Remove report hides it from everyone and tells the author.'
    },
    {
      key: 'flagged',
      slug: 'people',
      hint: true,
      does: 'Keep report clears the flags on it. The report stays. Remove report hides it from everyone and tells the author.'
    },
    {
      key: 'pending',
      slug: 'pending',
      hint: true,
      does: 'Keep report accepts the text as it is and lets the report through the normal rules. Remove report hides it from everyone and tells the author.'
    },
    {
      key: 'removed',
      slug: 'removed',
      answers: true
    }
  ];

  // Quick 261118-rz6: the words of the five reasons a moderator picks, and of
  // the late text check's own reason, keyed by the closed slugs the server
  // stores. A slug not listed here shows no Why line.
  var REASON_WORDS = {
    'spam': 'Spam',
    'abusive': 'Abusive',
    'false': 'False',
    'dangerous': 'Dangerous',
    'other': 'Other',
    'text_check': 'Text check'
  };
  var WHY_PREFIX = 'Why: ';
  // The words of a past decision before the moderator's name (quick
  // 261124-v8n), keyed by the action the server stores.
  var DECIDED_WORDS = {
    'keep': 'Kept by ',
    'remove': 'Removed by ',
    'restore': 'Restored by ',
    'keep_removed': 'Kept removed by '
  };
  var NOTE_PREFIX = 'Note: ';
  var RESTORE_LABEL = 'Restore';
  var KEEP_REMOVED_LABEL = 'Keep removed';
  // The address suffix of each action the row buttons send.
  var ACTION_SUFFIX = {
    'keep': '/keep',
    'remove': '/remove',
    'restore': '/restore',
    'keep-removed': '/keep-removed'
  };

  var FIND_EMPTY_MESSAGE = 'Enter a report id or a link that includes report=.';
  var FIND_FAILED_MESSAGE = "Couldn't look that up. Try again.";
  var FIND_OFFLINE_MESSAGE = 'No signal. Try again when you have a signal.';
  var ACTION_FAILED_MESSAGE = "Couldn't save that. Try again.";
  var ACTION_OFFLINE_MESSAGE = 'No signal. Nothing changed. Try again.';
  // Amended 2026-11-24 (owner, quick 261124-v8n, more than one moderator): a
  // 404 or 409 on a decision means another moderator handled the item first.
  // The row says so in two words and the lists are read again, so the stale row
  // is replaced by what is true now.
  var ACTION_HANDLED_MESSAGE = 'Already handled.';
  var REFRESHED_TOAST = 'Lists refreshed.';
  var HINT_TEXT = 'Nothing needs a decision here. Use Find a report to look up a post by id.';
  var KEEP_LABEL = 'Keep report';
  var REMOVE_LABEL = 'Remove report';
  var SENDING_LABEL = 'Sending';
  var SHOW_ALL_SCORES = 'Show all scores';
  var MAIN_PAGE_LINK_TEXT = 'View on the main page';
  var HELD_WORD = 'Held, shown to no one';
  var REMOVED_WORD = 'Removed after review';
  // Quick 261117-vvb: a report that flags from three places hid until a
  // moderator acts. It comes first in the flagged list.
  var HIDDEN_BY_FLAGS_WORD = 'Hidden by flags';
  var HIDDEN_BY_FLAGS_DOES = "Keep report shows it again, and flags can't hide it again. Remove report hides it from everyone and tells the author.";
  // Quick 261118-saj: a Critical report flags marked Being checked instead of
  // hiding it. It comes first in the flagged list with the hidden ones.
  var STILL_SHOWING_WORD = 'Still showing';
  var REMOVED_SENTENCE = 'Removed after review.';
  var SCORED_INTRO = 'The check scored this text:';
  var UNFINISHED_INTRO = "The text check hasn't finished.";
  // The line above the notes people wrote when they flagged (plan 04-31).
  var NOTES_HEAD = 'What people wrote:';
  var HELD_LINE = "Held. It isn't shown to anyone until the check finishes or you keep it.";
  var SERIOUS_PENDING_LINE = 'Serious report, already published while the check waits.';
  var NOT_LISTED_DOES = 'Remove report hides it from everyone and tells the author.';
  // The Comments section (Phase 8 plan 18, D-14). Flagged, near the line and
  // unchecked comments, each with Keep and Remove. The sentences are client
  // copy, like every other sentence on this screen.
  var COMMENT_KEEP_LABEL = 'Keep comment';
  var COMMENT_REMOVE_LABEL = 'Remove comment';
  var COMMENT_DOES = 'Keep comment clears the flags. The comment stays. Remove comment hides it from everyone.';
  var COMMENT_HANDLED_MESSAGE = ACTION_HANDLED_MESSAGE;
  var REASON_JOINER = ' · ';
  // The Ratings section (Phase 9 plan 15, D-14, UI-SPEC P9-C30). Client copy
  // like every other sentence here; the server's words are never shown.
  var RATINGS_URL = '/api/moderation/people/';
  var RATERS_URL = '/api/moderation/raters/';
  var RATINGS_EMPTY_MESSAGE = 'No ratings for this person.';
  var RATINGS_FAILED_MESSAGE = "Couldn't load ratings. Try again.";
  var RATINGS_NO_PERSON_MESSAGE = 'No such person.';
  var RATINGS_NAME_MESSAGE = "Enter the reporter's username.";
  var RATING_REMOVED_WORD = 'Removed';
  var RATING_CLEARED_WORD = 'Cleared by the rater';
  var RATING_REMOVE_LABEL = 'Remove';
  var RATING_BOX_GO_LABEL = 'Remove all';
  var RATING_BOX_GO_BUSY = 'Removing';

  // The page elements this module drives. If one is missing, nothing is wired.
  var refreshBtn = document.getElementById('mod-refresh');
  var refreshError = document.getElementById('mod-refresh-error');
  var findForm = document.getElementById('mod-find-form');
  var findInput = document.getElementById('mod-find');
  var findResult = document.getElementById('mod-find-result');
  var sections = {};
  var complete = !!(refreshBtn && refreshError && findForm && findInput && findResult);
  // Amended 2026-11-23 (quick 261123-q7r, owner on the moderator screen: "Use
  // the whole screen"): a heading now sits in the section's head wrapper, so
  // the section is the nearest section element, not the heading's parent, and
  // aria-busy stays on the section.
  LISTS.forEach(function (list) {
    var heading = document.getElementById('mod-h-' + list.slug);
    var count = document.getElementById('mod-count-' + list.slug);
    var listEl = document.getElementById('mod-list-' + list.slug);
    var empty = document.getElementById('mod-empty-' + list.slug);
    if (!heading || !count || !listEl || !empty || !heading.closest('section')) {
      // The two lists of quick 261118-rz6 are wired only when their parts are
      // on the page, like the Comments section; the three Phase 4 lists must be.
      if (!list.answers) {
        complete = false;
      }
      return;
    }
    sections[list.key] = { heading: heading, count: count, list: listEl, empty: empty, section: heading.closest('section') };
  });
  LISTS = LISTS.filter(function (list) {
    return Object.prototype.hasOwnProperty.call(sections, list.key);
  });
  if (!complete) {
    return;
  }

  // The Comments section is wired only when its four parts are all on the page.
  var commentsUi = null;
  (function () {
    var heading = document.getElementById('mod-h-comments');
    var total = document.getElementById('mod-count-comments');
    var listEl = document.getElementById('mod-list-comments');
    var empty = document.getElementById('mod-empty-comments');
    if (heading && total && listEl && empty && heading.closest('section')) {
      commentsUi = { heading: heading, total: total, list: listEl, empty: empty, section: heading.closest('section') };
    }
  }());
  var commentEntries = {};
  var commentTotal = 0;

  // The Ratings section (Phase 9 plan 15) is wired only when all its parts are
  // on the page, so a page without it is unchanged.
  var ratingsUi = null;
  (function () {
    var parts = {
      form: document.getElementById('mod-ratings-form'),
      input: document.getElementById('mod-ratings-name'),
      error: document.getElementById('mod-ratings-error'),
      status: document.getElementById('mod-ratings-status'),
      list: document.getElementById('mod-ratings-list'),
      box: document.getElementById('mod-ratings-confirm'),
      boxTitle: document.getElementById('mod-ratings-confirm-title'),
      boxError: document.getElementById('mod-ratings-confirm-error'),
      boxCancel: document.getElementById('mod-ratings-confirm-cancel'),
      boxGo: document.getElementById('mod-ratings-confirm-go')
    };
    var whole = true;
    Object.keys(parts).forEach(function (key) {
      if (!parts[key]) {
        whole = false;
      }
    });
    if (whole) {
      ratingsUi = parts;
    }
  }());
  // reporter is the username whose ratings are on the page, raterAsked is the
  // rater the open box is about, and busy holds off a second request.
  var ratingsState = { reporter: '', raterAsked: '', busy: false };

  // The Why remove? box (quick 261118-rz6). Every Remove report button opens
  // this one box; entry is the row that opened it and reason the picked slug.
  // Without the box on the page Remove report does nothing.
  var removeBox = null;
  (function () {
    var box = document.getElementById('mod-remove-confirm');
    var title = document.getElementById('mod-remove-title');
    var group = document.getElementById('mod-remove-reasons');
    var cancel = document.getElementById('mod-remove-cancel');
    var go = document.getElementById('mod-remove-go');
    if (box && title && group && cancel && go) {
      removeBox = {
        box: box,
        title: title,
        reasons: Array.prototype.slice.call(group.querySelectorAll('[data-mod-reason]')),
        cancel: cancel,
        go: go,
        entry: null,
        reason: ''
      };
    }
  }());

  // The state. counts holds the server's numbers and only dropReport lowers
  // them. membership maps a report id to the list keys it was in at the last
  // load. entries maps a row key to its entry object.
  var counts = { asks: 0, review: 0, flagged: 0, pending: 0, removed: 0 };
  var membership = {};
  var entries = {};
  var findState = null;
  var refreshing = false;
  var finding = false;
  var hintEl = null;

  // apiRequest sends one moderation request. A timeoutMs above 0 gives it the
  // shared time limit of app.js (Pinalert.requestTimeout): the page's own
  // timer raced against the request and its body read, so a read whose
  // aborted request never ends (WebKit can leave one unsettled) still fails
  // as no answer at the limit. A body that stalls lands in the body fallback,
  // as an aborted body read did. A timeoutMs of 0 sends with no limit. A payload
  // (Phase 9 plan 15, the one rating removal) is sent as a JSON body; every
  // other call leaves it out and sends none.
  function apiRequest(method, path, timeoutMs, payload) {
    var options = {
      method: method,
      credentials: 'same-origin',
      cache: 'no-store',
      headers: { 'Accept': 'application/json' }
    };
    if (payload !== undefined) {
      options.headers['Content-Type'] = 'application/json';
      options.body = JSON.stringify(payload);
    }
    var limit = null;
    if (timeoutMs > 0) {
      limit = Pinalert.requestTimeout(timeoutMs, 'moderation');
      if (limit.signal) {
        options.signal = limit.signal;
      }
    }
    var withinLimit = function (promise) {
      return limit !== null ? Promise.race([promise, limit.expired]) : promise;
    };
    var clearLimit = function () {
      if (limit !== null) {
        limit.clear();
      }
    };
    return withinLimit(fetch(path, options)).then(function (res) {
      if (!res.ok) {
        clearLimit();
        return { status: res.status, ok: false, body: null };
      }
      return withinLimit(res.json()).then(function (body) {
        clearLimit();
        return { status: res.status, ok: true, body: body };
      }, function () {
        clearLimit();
        return { status: res.status, ok: true, body: null };
      });
    }, function () {
      clearLimit();
      return Promise.reject({ noAnswer: true });
    });
  }

  function toCount(value) {
    if (typeof value === 'number' && isFinite(value) && value >= 0 && Math.floor(value) === value) {
      return value;
    }
    return 0;
  }

  function isReportId(value) {
    return typeof value === 'number' && isFinite(value) && Math.floor(value) === value && value > 0;
  }

  function parseReportId(text) {
    var value = String(text || '').trim();
    var digits = '';
    if (REPORT_ID_PATTERN.test(value)) {
      digits = value;
    } else {
      var match = REPORT_PARAM_PATTERN.exec(value);
      if (match) {
        digits = match[1];
      }
    }
    digits = digits.replace(/^0+/, '');
    if (digits === '' || digits.length > REPORT_ID_MAX_DIGITS) {
      return null;
    }
    return digits;
  }

  function notFoundMessage(id) {
    return 'No report found with id ' + id + '. Check the id and try again.';
  }

  function foundMessage(id) {
    return 'Found report ' + id + '.';
  }

  function keptToast(id) {
    return 'Report ' + id + ' kept.';
  }

  function removedToast(id) {
    return 'Report ' + id + ' removed.';
  }

  function flaggedLine(total) {
    if (total === 1) {
      return '1 person flagged this.';
    }
    return total + ' people flagged this.';
  }

  function postedLine(report) {
    return 'Posted ' + Pinalert.relativeTime(report.created_at) + '.';
  }

  function scoreWord(key) {
    if (Object.prototype.hasOwnProperty.call(SCORE_WORDS, key)) {
      return SCORE_WORDS[key];
    }
    return String(key);
  }

  function scoreRank(key) {
    var at = SCORE_ORDER.indexOf(key);
    return at === -1 ? SCORE_ORDER.length : at;
  }

  // sortedScores keeps the finite numbers, highest first, ties in the order of
  // the plain words (an unknown key sorts last, then by its own name).
  function sortedScores(scores) {
    var items = [];
    if (scores && typeof scores === 'object') {
      Object.keys(scores).forEach(function (key) {
        var value = scores[key];
        if (typeof value === 'number' && isFinite(value)) {
          items.push({ key: key, value: value });
        }
      });
    }
    items.sort(function (a, b) {
      if (b.value !== a.value) {
        return b.value - a.value;
      }
      var rankA = scoreRank(a.key);
      var rankB = scoreRank(b.key);
      if (rankA !== rankB) {
        return rankA - rankB;
      }
      if (a.key === b.key) {
        return 0;
      }
      return a.key < b.key ? -1 : 1;
    });
    return items;
  }

  function scoreLine(item) {
    return scoreWord(item.key) + ' ' + item.value.toFixed(2);
  }

  function moderationWord(report) {
    if (report.moderation === 'removed') {
      return REMOVED_WORD;
    }
    if (report.moderation === 'review') {
      return HIDDEN_BY_FLAGS_WORD;
    }
    if (report.moderation === 'pending' && report.serious !== true) {
      return HELD_WORD;
    }
    return '';
  }

  // mainPageHref is the only place a link is built: a closed set of view words
  // and a numeric id, and none at all for a report no view shows.
  function mainPageHref(report) {
    if (!isReportId(report.id) || moderationWord(report) !== '') {
      return '';
    }
    if (NEARBY_VIEWS.indexOf(report.view) !== -1) {
      return '/?report=' + report.id;
    }
    if (ENDED_VIEWS.indexOf(report.view) !== -1) {
      return '/profile?part=ended&report=' + report.id;
    }
    return '';
  }

  function clearChildren(el) {
    while (el.firstChild) {
      el.removeChild(el.firstChild);
    }
  }

  function listByKey(key) {
    for (var i = 0; i < LISTS.length; i += 1) {
      if (LISTS[i].key === key) {
        return LISTS[i];
      }
    }
    return null;
  }

  function makeEl(tag, className) {
    var el = document.createElement(tag);
    el.className = className;
    return el;
  }

  function makeButton(className, action, label, ariaLabel) {
    var button = makeEl('button', className);
    button.setAttribute('type', 'button');
    button.setAttribute('data-mod-action', action);
    button.setAttribute('aria-label', ariaLabel);
    Pinalert.setText(button, label);
    return button;
  }

  function buildIdLine(entry, report) {
    var line = makeEl('p', 'mod-row__idline');
    var name = makeEl('span', 'mod-row__id');
    name.id = 'mod-' + entry.slug + '-' + entry.id + '-name';
    Pinalert.setText(name, 'Report ' + entry.id);
    line.appendChild(name);

    var label = PinalertTrust.createSeverityLabel();
    PinalertTrust.updateSeverityLabel(label, report);
    line.appendChild(label);

    var visibility = report.visibility_word;
    // Quick 261118-saj: a Critical report flags marked Being checked is still
    // showing to everyone; its tag says so in place of the showing word.
    if (report.being_checked === true && (report.view === 'active' || report.view === 'disputed')) {
      visibility = STILL_SHOWING_WORD;
    }
    if (typeof visibility === 'string' && visibility !== '') {
      var visibilityEl = makeEl('span', 'mod-row__state');
      Pinalert.setText(visibilityEl, visibility);
      line.appendChild(visibilityEl);
    }
    var moderation = moderationWord(report);
    if (moderation !== '') {
      var moderationEl = makeEl('span', 'mod-row__state');
      Pinalert.setText(moderationEl, moderation);
      line.appendChild(moderationEl);
    }
    return line;
  }

  function buildScores(report) {
    var items = sortedScores(report.scores);
    if (items.length === 0) {
      return null;
    }
    var block = makeEl('div', 'mod-row__why');
    var intro = makeEl('p', 'mod-row__why-line');
    Pinalert.setText(intro, SCORED_INTRO);
    block.appendChild(intro);

    var top = makeEl('ul', 'mod-scores');
    items.slice(0, TOP_SCORES).forEach(function (item) {
      var li = document.createElement('li');
      Pinalert.setText(li, scoreLine(item));
      top.appendChild(li);
    });
    block.appendChild(top);

    var details = document.createElement('details');
    details.className = 'mod-row__all-scores';
    var summary = document.createElement('summary');
    Pinalert.setText(summary, SHOW_ALL_SCORES);
    details.appendChild(summary);
    var all = makeEl('ul', 'mod-scores');
    items.forEach(function (item) {
      var li = document.createElement('li');
      Pinalert.setText(li, scoreLine(item));
      all.appendChild(li);
    });
    details.appendChild(all);
    block.appendChild(details);
    return block;
  }

  // buildFlags reads the total and each reason's label and count, and nothing
  // else: no name, email or account of anyone who flagged (open item 12).
  function buildFlags(report) {
    var flags = report.flags || {};
    var block = makeEl('div', 'mod-row__why');
    var line = makeEl('p', 'mod-row__why-line');
    Pinalert.setText(line, flaggedLine(toCount(flags.total)));
    block.appendChild(line);

    var reasons = Array.isArray(flags.reasons) ? flags.reasons : [];
    var list = makeEl('ul', 'mod-scores');
    reasons.forEach(function (reason) {
      if (!reason || typeof reason.label !== 'string') {
        return;
      }
      var n = toCount(reason.count);
      if (n < 1) {
        return;
      }
      var li = document.createElement('li');
      Pinalert.setText(li, reason.label + ': ' + n);
      list.appendChild(li);
    });
    if (list.firstChild) {
      block.appendChild(list);
    }
    var notes = buildFlagNotes(flags.notes);
    if (notes) {
      block.appendChild(notes);
    }
    return block;
  }

  // buildFlagNotes lists the notes people wrote when they flagged (plan
  // 04-31), newest first, each with the reasons the same flag gave. The note
  // is the flagger's own text and reaches the page only through setText, so
  // it is never read as markup. Nothing names who wrote it.
  function buildFlagNotes(notes) {
    if (!Array.isArray(notes)) {
      return null;
    }
    var list = makeEl('ul', 'mod-flag-notes');
    notes.forEach(function (n) {
      if (!n || typeof n.note !== 'string' || n.note === '') {
        return;
      }
      var labels = [];
      (Array.isArray(n.reasons) ? n.reasons : []).forEach(function (r) {
        var label = r && typeof r.label === 'string' ? r.label : '';
        if (label !== '') {
          labels.push(label);
        }
      });
      var li = makeEl('li', 'mod-flag-note');
      if (labels.length) {
        var reasons = makeEl('p', 'mod-flag-note__reasons');
        Pinalert.setText(reasons, labels.join(', '));
        li.appendChild(reasons);
      }
      var text = makeEl('p', 'mod-flag-note__text');
      Pinalert.setText(text, n.note);
      li.appendChild(text);
      list.appendChild(li);
    });
    if (!list.firstChild) {
      return null;
    }
    var wrap = makeEl('div', 'mod-flag-notes-block');
    var head = makeEl('p', 'mod-row__why-line mod-flag-notes__head');
    Pinalert.setText(head, NOTES_HEAD);
    wrap.appendChild(head);
    wrap.appendChild(list);
    return wrap;
  }

  function buildUnfinished(report) {
    var block = makeEl('div', 'mod-row__why');
    var intro = makeEl('p', 'mod-row__why-line');
    Pinalert.setText(intro, UNFINISHED_INTRO);
    block.appendChild(intro);
    var posted = makeEl('p', 'mod-row__why-line');
    Pinalert.setText(posted, postedLine(report));
    block.appendChild(posted);
    var state = makeEl('p', 'mod-row__why-line');
    if (moderationWord(report) === HELD_WORD) {
      Pinalert.setText(state, HELD_LINE);
    } else {
      Pinalert.setText(state, SERIOUS_PENDING_LINE);
    }
    block.appendChild(state);
    return block;
  }

  // buildWhy returns the why blocks of a row: its own list's block, or for a
  // found report one block per list it is in, in the order of LISTS.
  function buildWhy(listKey, report, lists) {
    var wanted = listKey === 'find' ? (lists || []) : [listKey];
    var blocks = [];
    LISTS.forEach(function (list) {
      if (list.answers || wanted.indexOf(list.key) === -1) {
        return;
      }
      var block;
      if (list.key === 'review') {
        block = buildScores(report);
      } else if (list.key === 'flagged') {
        block = buildFlags(report);
      } else {
        block = buildUnfinished(report);
      }
      if (block) {
        blocks.push(block);
      }
    });
    return blocks;
  }

  // whyLine is "Why: False" for a known reason slug, and empty otherwise
  // (quick 261118-rz6).
  function whyLine(report) {
    var slug = typeof report.removed_reason === 'string' ? report.removed_reason : '';
    if (!Object.prototype.hasOwnProperty.call(REASON_WORDS, slug)) {
      return '';
    }
    return WHY_PREFIX + REASON_WORDS[slug];
  }

  // decidedLine is "Removed by Asha" for the newest decision on a report when
  // the server names the moderator, and empty otherwise (quick 261124-v8n). The
  // name goes through setText only.
  function decidedLine(report) {
    var action = typeof report.decided_action === 'string' ? report.decided_action : '';
    var name = typeof report.decided_by === 'string' ? report.decided_by.trim() : '';
    if (name === '' || !Object.prototype.hasOwnProperty.call(DECIDED_WORDS, action)) {
      return '';
    }
    return DECIDED_WORDS[action] + name;
  }

  // buildAnswerParts adds the rows of the asks and removed lists: the Why line
  // when the reason is known, the author's note on an ask when they wrote one
  // (their own words, through setText only, naming nobody), then Restore, and
  // Keep removed on an ask.
  function buildAnswerParts(entry, report, list) {
    var why = whyLine(report);
    if (why !== '') {
      var whyEl = makeEl('p', 'mod-row__reason');
      Pinalert.setText(whyEl, why);
      entry.row.appendChild(whyEl);
    }
    if (list.key === 'asks' && typeof report.ask_note === 'string' && report.ask_note !== '') {
      var note = makeEl('p', 'mod-row__ask-note');
      Pinalert.setText(note, NOTE_PREFIX + report.ask_note);
      entry.row.appendChild(note);
    }
    var actions = makeEl('div', 'mod-row__actions');
    entry.restoreBtn = makeButton('btn', 'restore', RESTORE_LABEL, 'Restore report ' + report.id);
    actions.appendChild(entry.restoreBtn);
    if (list.key === 'asks') {
      entry.keepRemovedBtn = makeButton('btn', 'keep-removed', KEEP_REMOVED_LABEL, 'Keep report ' + report.id + ' removed');
      actions.appendChild(entry.keepRemovedBtn);
    }
    entry.actions = actions;
    entry.row.appendChild(actions);
  }

  function buildRow(report, listKey, lists) {
    var list = listByKey(listKey);
    var slug = list ? list.slug : 'find';
    var isFind = slug === 'find';
    var key = slug + ':' + report.id;

    var row = document.createElement(isFind ? 'div' : 'li');
    row.className = 'mod-row';
    if (isFind) {
      row.setAttribute('role', 'group');
    }
    row.setAttribute('data-mod-key', key);
    row.setAttribute('aria-labelledby', 'mod-' + slug + '-' + report.id + '-name');

    var entry = {
      id: report.id,
      slug: slug,
      listKey: listKey,
      lists: lists || [],
      row: row,
      actions: null,
      keepBtn: null,
      removeBtn: null,
      restoreBtn: null,
      keepRemovedBtn: null,
      error: null,
      busy: false,
      // Quick 261124-v8n: the newest decision id the server sent, sent back
      // with the next decision; null from an older answer without it.
      lastAction: typeof report.last_action_id === 'number' ? report.last_action_id : null
    };
    entries[key] = entry;

    row.appendChild(buildIdLine(entry, report));

    var meta = makeEl('p', 'mod-row__meta');
    var category = String(report.category || '');
    if (Object.prototype.hasOwnProperty.call(Pinalert.CATEGORY_LABELS, category)) {
      category = Pinalert.CATEGORY_LABELS[category];
    }
    Pinalert.setText(meta, category + ' · ' + Pinalert.relativeTime(report.created_at));
    row.appendChild(meta);

    var written = Pinalert.writtenLine(report);
    if (written !== '') {
      var writtenEl = makeEl('p', 'mod-row__written');
      Pinalert.setText(writtenEl, written);
      row.appendChild(writtenEl);
    }

    var text = makeEl('p', 'mod-row__text');
    Pinalert.setText(text, report.description);
    row.appendChild(text);

    buildWhy(listKey, report, entry.lists).forEach(function (block) {
      row.appendChild(block);
    });

    // Quick 261124-v8n (owner 2026-11-24, more than one moderator): a past
    // decision says who made it, on the Review asks and Removed lists and the
    // Find a report result. Only this screen shows it.
    var decided = decidedLine(report);
    if (decided !== '' && (isFind || (list && list.answers))) {
      var decidedEl = makeEl('p', 'mod-row__by');
      Pinalert.setText(decidedEl, decided);
      row.appendChild(decidedEl);
    }

    if (list && list.answers) {
      buildAnswerParts(entry, report, list);
    } else if (report.moderation === 'removed') {
      var done = makeEl('p', 'mod-row__done');
      Pinalert.setText(done, REMOVED_SENTENCE);
      row.appendChild(done);
    } else {
      var actions = makeEl('div', 'mod-row__actions');
      if (!isFind || entry.lists.length > 0) {
        entry.keepBtn = makeButton('btn', 'keep', KEEP_LABEL, 'Keep report ' + report.id);
        actions.appendChild(entry.keepBtn);
      }
      entry.removeBtn = makeButton('btn', 'remove', REMOVE_LABEL, 'Remove report ' + report.id);
      entry.removeBtn.setAttribute('aria-haspopup', 'dialog');
      actions.appendChild(entry.removeBtn);
      entry.actions = actions;
      row.appendChild(actions);

      var does = makeEl('p', 'mod-row__does');
      var doesText = NOT_LISTED_DOES;
      if (!isFind) {
        doesText = list.does;
      } else {
        for (var i = 0; i < LISTS.length; i += 1) {
          if (LISTS[i].does && entry.lists.indexOf(LISTS[i].key) !== -1) {
            doesText = LISTS[i].does;
            break;
          }
        }
      }
      if (report.moderation === 'review') {
        doesText = HIDDEN_BY_FLAGS_DOES;
      }
      Pinalert.setText(does, doesText);
      row.appendChild(does);
    }

    var href = mainPageHref(report);
    if (href !== '') {
      var link = makeEl('a', 'mod-row__link');
      link.setAttribute('href', href);
      Pinalert.setText(link, MAIN_PAGE_LINK_TEXT);
      row.appendChild(link);
    }
    return entry;
  }

  function renderList(list, reports) {
    var listEl = sections[list.key].list;
    clearChildren(listEl);
    Object.keys(entries).forEach(function (key) {
      if (key.indexOf(list.slug + ':') === 0) {
        delete entries[key];
      }
    });
    reports.forEach(function (report) {
      if (!report || !isReportId(report.id)) {
        return;
      }
      listEl.appendChild(buildRow(report, list.key, null).row);
    });
  }

  function renderCounts() {
    LISTS.forEach(function (list) {
      Pinalert.setText(sections[list.key].count, '(' + counts[list.key] + ')');
    });
  }

  function renderEmpties() {
    var firstShown = null;
    LISTS.forEach(function (list) {
      var section = sections[list.key];
      var isEmpty = section.list.firstChild === null;
      section.empty.hidden = !isEmpty;
      if (isEmpty && list.hint && firstShown === null) {
        firstShown = section.empty;
      }
    });
    if (!hintEl) {
      hintEl = makeEl('p', 'mod-hint');
      Pinalert.setText(hintEl, HINT_TEXT);
      hintEl.hidden = true;
    }
    if (firstShown === null) {
      hintEl.hidden = true;
      return;
    }
    firstShown.parentNode.insertBefore(hintEl, firstShown.nextSibling);
    hintEl.hidden = false;
  }

  function applyQueue(data) {
    LISTS.forEach(function (list) {
      counts[list.key] = toCount(data.counts && data.counts[list.key]);
    });
    membership = {};
    LISTS.forEach(function (list) {
      var reports = Array.isArray(data[list.key]) ? data[list.key] : [];
      renderList(list, reports);
      reports.forEach(function (report) {
        if (!report || !isReportId(report.id)) {
          return;
        }
        if (!membership[report.id]) {
          membership[report.id] = {};
        }
        membership[report.id][list.key] = true;
      });
    });
    renderCounts();
    renderEmpties();
  }

  function loadLists(manual) {
    if (refreshing) {
      return Promise.resolve();
    }
    refreshing = true;
    LISTS.forEach(function (list) {
      sections[list.key].section.setAttribute('aria-busy', 'true');
    });
    refreshBtn.setAttribute('aria-disabled', 'true');
    // Amended 2026-10-29 by Phase 8 plan 18 (D-14): the Comments list loads
    // right after the report queue, and the refresh line and toast speak for
    // both loads together.
    var queueOk = false;
    return apiRequest('GET', '/api/moderation/queue', REQUEST_TIMEOUT_MS).then(function (res) {
      if (res.ok && res.body) {
        applyQueue(res.body);
        queueOk = true;
      }
    }, function () {
      queueOk = false;
    }).then(loadComments).then(function (commentsOk) {
      if (queueOk && commentsOk) {
        refreshError.hidden = true;
        if (manual) {
          Pinalert.showToast(REFRESHED_TOAST, null, TOAST_MS);
        }
      } else {
        refreshError.hidden = false;
      }
      LISTS.forEach(function (list) {
        sections[list.key].section.removeAttribute('aria-busy');
      });
      refreshBtn.removeAttribute('aria-disabled');
      refreshing = false;
    });
  }

  // showFindMessage puts one note or error in the polite result region. It
  // sets no role: the region already announces, so a role would say it twice.
  function showFindMessage(text, look) {
    clearChildren(findResult);
    findState = null;
    Object.keys(entries).forEach(function (key) {
      if (key.indexOf('find:') === 0) {
        delete entries[key];
      }
    });
    var message = document.createElement('p');
    message.className = look === 'error' ? 'inline-error' : 'inline-note';
    Pinalert.setText(message, text);
    findResult.appendChild(message);
  }

  function renderFindResult(report, lists) {
    if (!report || !isReportId(report.id)) {
      showFindMessage(FIND_FAILED_MESSAGE, 'error');
      return;
    }
    var kept = [];
    (Array.isArray(lists) ? lists : []).forEach(function (key) {
      if (listByKey(key) && kept.indexOf(key) === -1) {
        kept.push(key);
      }
    });
    Object.keys(entries).forEach(function (key) {
      if (key.indexOf('find:') === 0) {
        delete entries[key];
      }
    });
    findState = { id: report.id, lists: kept };
    clearChildren(findResult);
    var status = makeEl('p', 'mod-find__status');
    Pinalert.setText(status, foundMessage(report.id));
    findResult.appendChild(status);
    findResult.appendChild(buildRow(report, 'find', kept).row);
  }

  function finishFind() {
    finding = false;
    var submit = findForm.querySelector('button[type="submit"]');
    if (submit) {
      submit.removeAttribute('aria-disabled');
    }
  }

  function onFindSubmit(evt) {
    evt.preventDefault();
    if (finding) {
      return;
    }
    var id = parseReportId(findInput.value);
    if (id === null) {
      showFindMessage(FIND_EMPTY_MESSAGE, 'note');
      return;
    }
    finding = true;
    var submit = findForm.querySelector('button[type="submit"]');
    if (submit) {
      submit.setAttribute('aria-disabled', 'true');
    }
    apiRequest('GET', '/api/moderation/reports/' + id, REQUEST_TIMEOUT_MS).then(function (res) {
      if (res.ok && res.body && res.body.report) {
        renderFindResult(res.body.report, res.body.lists);
      } else if (res.status === 404) {
        showFindMessage(notFoundMessage(id), 'note');
      } else {
        showFindMessage(FIND_FAILED_MESSAGE, 'error');
      }
    }, function () {
      showFindMessage(FIND_OFFLINE_MESSAGE, 'error');
    }).then(finishFind);
  }

  // ---- The Why remove? box (quick 261118-rz6) ------------------------------

  // setRemoveReason marks one reason as picked (or none for the empty slug)
  // and turns Remove on only when one is. The picked reason, or the first one
  // when none is, is the only reason in the tab order (one radio group).
  function setRemoveReason(slug) {
    removeBox.reason = '';
    removeBox.reasons.forEach(function (button) {
      var on = button.getAttribute('data-mod-reason') === slug;
      button.setAttribute('aria-checked', on ? 'true' : 'false');
      if (on) {
        removeBox.reason = slug;
      }
    });
    removeBox.reasons.forEach(function (button, i) {
      var picked = button.getAttribute('aria-checked') === 'true';
      button.setAttribute('tabindex', picked || (removeBox.reason === '' && i === 0) ? '0' : '-1');
    });
    setButtonOff(removeBox.go, removeBox.reason === '');
  }

  // openRemoveConfirm opens the box for the row whose Remove report was
  // pressed, with no reason picked. The title takes the first focus, so no
  // button looks chosen.
  function openRemoveConfirm(entry) {
    if (!removeBox) {
      return;
    }
    removeBox.entry = entry;
    setRemoveReason('');
    if (typeof removeBox.box.showModal === 'function') {
      removeBox.box.showModal();
    } else {
      removeBox.box.setAttribute('open', '');
    }
    removeBox.title.focus();
  }

  // closeRemoveConfirm closes the box. With returnFocus, focus goes back to
  // the Remove report button that opened it.
  function closeRemoveConfirm(returnFocus) {
    var entry = removeBox.entry;
    removeBox.entry = null;
    if (typeof removeBox.box.close === 'function') {
      if (removeBox.box.open) {
        removeBox.box.close();
      }
    } else {
      removeBox.box.removeAttribute('open');
    }
    if (returnFocus && entry && entry.removeBtn && entry.removeBtn.parentNode) {
      entry.removeBtn.focus();
    }
  }

  // confirmRemove sends the Remove of the row that opened the box with the
  // picked reason. Without a reason it does nothing: Remove is off.
  function confirmRemove() {
    var entry = removeBox.entry;
    var reason = removeBox.reason;
    if (!entry || reason === '' || entry.busy) {
      return;
    }
    closeRemoveConfirm(false);
    sendAction(entry, 'remove', reason);
  }

  // onRemoveBoxClick answers the box's own buttons: a reason, Cancel and
  // Remove. A press anywhere else in the box does nothing.
  function onRemoveBoxClick(target) {
    var reasonButton = target.closest('[data-mod-reason]');
    if (reasonButton) {
      setRemoveReason(reasonButton.getAttribute('data-mod-reason'));
      return;
    }
    var boxButton = target.closest('[data-mod-remove-box]');
    if (!boxButton) {
      return;
    }
    if (boxButton.getAttribute('data-mod-remove-box') === 'cancel') {
      closeRemoveConfirm(true);
    } else {
      confirmRemove();
    }
  }

  // onRemoveBoxKeydown moves the pick with the arrow keys, as in any radio
  // group, and wraps at the ends.
  function onRemoveBoxKeydown(evt) {
    var current = evt.target.closest('[data-mod-reason]');
    if (!current) {
      return;
    }
    var step = 0;
    if (evt.key === 'ArrowRight' || evt.key === 'ArrowDown') {
      step = 1;
    } else if (evt.key === 'ArrowLeft' || evt.key === 'ArrowUp') {
      step = -1;
    }
    if (step === 0) {
      return;
    }
    var at = removeBox.reasons.indexOf(current);
    var next = removeBox.reasons[(at + step + removeBox.reasons.length) % removeBox.reasons.length];
    setRemoveReason(next.getAttribute('data-mod-reason'));
    next.focus();
    evt.preventDefault();
  }

  // onRemoveBoxCancel is the browser's cancel event (Escape): the same as
  // Cancel, so focus goes back to the row's Remove report.
  function onRemoveBoxCancel(evt) {
    evt.preventDefault();
    closeRemoveConfirm(true);
  }

  // ---- Sending an action ---------------------------------------------------

  // The button that sent an action, the one a failure puts focus back on.
  function starterOf(entry, action) {
    if (action === 'remove') {
      return entry.removeBtn;
    }
    if (action === 'restore') {
      return entry.restoreBtn;
    }
    if (action === 'keep-removed') {
      return entry.keepRemovedBtn;
    }
    return entry.keepBtn;
  }

  function setBusy(entry, busy, action) {
    entry.busy = busy;
    if (busy) {
      entry.row.setAttribute('aria-busy', 'true');
      if (entry.error) {
        entry.error.hidden = true;
      }
    } else {
      entry.row.removeAttribute('aria-busy');
    }
    Array.prototype.forEach.call(entry.row.querySelectorAll('button'), function (button) {
      if (busy) {
        button.setAttribute('aria-disabled', 'true');
      } else {
        button.removeAttribute('aria-disabled');
      }
    });
    if (action === 'remove' && entry.removeBtn) {
      if (busy) {
        Pinalert.setText(entry.removeBtn, SENDING_LABEL);
        entry.removeBtn.setAttribute('aria-label', 'Sending, remove report ' + entry.id);
      } else {
        Pinalert.setText(entry.removeBtn, REMOVE_LABEL);
        entry.removeBtn.setAttribute('aria-label', 'Remove report ' + entry.id);
      }
    }
  }

  function showRowError(entry, message) {
    if (!entry.error) {
      entry.error = document.createElement('p');
      entry.error.className = 'inline-error mod-row__error';
      entry.error.setAttribute('role', 'alert');
      var after = entry.actions;
      if (after && after.parentNode === entry.row) {
        entry.row.insertBefore(entry.error, after.nextSibling);
      } else {
        entry.row.appendChild(entry.error);
      }
    }
    Pinalert.setText(entry.error, message);
    entry.error.hidden = false;
  }

  // firstRowButton is the first button of a row's shown actions, else
  // nothing.
  function firstRowButton(row) {
    var scope = row.querySelector('.mod-row__actions:not([hidden])');
    return scope ? scope.querySelector('button') : null;
  }

  // focusTargetAfter picks where focus goes when a list row leaves: the next
  // row's first button, else the previous row's, else the section heading.
  function focusTargetAfter(entry) {
    var next = entry.row.nextElementSibling;
    var prev = entry.row.previousElementSibling;
    var target = next ? firstRowButton(next) : null;
    if (!target && prev) {
      target = firstRowButton(prev);
    }
    if (!target) {
      target = sections[entry.listKey].heading;
      target.setAttribute('tabindex', '-1');
    }
    return target;
  }

  // dropReport lowers the count of each list that held the report, once per
  // list, with a floor of 0, and takes the report's rows off the page. With
  // onlyKeys (quick 261118-rz6, Keep removed) only those lists lose it; the
  // report stays on the others.
  function dropReport(id, extraKeys, onlyKeys) {
    var seen = {};
    Object.keys(membership[id] || {}).forEach(function (key) {
      seen[key] = true;
    });
    (extraKeys || []).forEach(function (key) {
      seen[key] = true;
    });
    LISTS.forEach(function (list) {
      if (onlyKeys && onlyKeys.indexOf(list.key) === -1) {
        return;
      }
      if (seen[list.key]) {
        counts[list.key] = Math.max(0, counts[list.key] - 1);
      }
      if (membership[id]) {
        delete membership[id][list.key];
      }
      var rowKey = list.slug + ':' + id;
      var entry = entries[rowKey];
      if (entry) {
        if (entry.row.parentNode) {
          entry.row.parentNode.removeChild(entry.row);
        }
        delete entries[rowKey];
      }
    });
    if (!onlyKeys) {
      delete membership[id];
    }
    renderCounts();
    renderEmpties();
  }

  function actionToast(action, id) {
    if (action === 'remove') {
      return removedToast(id);
    }
    if (action === 'restore') {
      return 'Report ' + id + ' restored.';
    }
    if (action === 'keep-removed') {
      return 'Report ' + id + ' stays removed.';
    }
    return keptToast(id);
  }

  function actionDone(entry, action, body) {
    var report = body && body.report;
    var shownInFind = !!findState && String(findState.id) === String(entry.id);
    // Quick v8n (owner, 2026-11-24): this decision is now the newest one on the
    // report, so every row of it that stays (the Removed row after Keep removed
    // on the asks row, say) sends the new id next, not a stale one.
    if (report && typeof report.last_action_id === 'number') {
      Object.keys(entries).forEach(function (key) {
        var other = entries[key];
        if (other && String(other.id) === String(entry.id)) {
          other.lastAction = report.last_action_id;
        }
      });
    }
    if (entry.slug === 'find') {
      dropReport(entry.id, entry.lists);
      if (report && isReportId(report.id)) {
        renderFindResult(report, []);
        var made = entries['find:' + report.id];
        var first = made ? firstRowButton(made.row) : null;
        (first || findInput).focus();
      } else {
        clearChildren(findResult);
        findState = null;
        findInput.focus();
      }
    } else {
      var target = focusTargetAfter(entry);
      if (action === 'keep-removed') {
        // The report stays removed, so it stays on the Removed list.
        dropReport(entry.id, [], ['asks']);
      } else {
        dropReport(entry.id, shownInFind ? findState.lists : []);
      }
      if (shownInFind && report && isReportId(report.id)) {
        renderFindResult(report, []);
      }
      target.focus();
    }
    Pinalert.showToast(actionToast(action, entry.id), null, TOAST_MS);
  }

  function actionFailed(entry, action, message) {
    setBusy(entry, false, action);
    showRowError(entry, message);
    var starter = starterOf(entry, action);
    if (starter) {
      starter.focus();
    }
  }

  // refreshAfterHandled is what a 404 or 409 on a decision does after the row
  // says Already handled (quick 261124-v8n): the toast says it too, because the
  // refresh may take the row away, and the lists are read again. When the
  // refresh took away the control that had focus, focus goes to Refresh lists.
  function refreshAfterHandled() {
    Pinalert.showToast(ACTION_HANDLED_MESSAGE, null, TOAST_MS);
    Promise.resolve(loadLists(false)).then(function () {
      var active = document.activeElement;
      var lost = !active || active === document.body || active.isConnected === false;
      if (refreshBtn && lost) {
        refreshBtn.focus();
      }
    });
  }

  // sendAction posts Keep, Remove (with the picked reason), Restore or Keep
  // removed. It carries no client timer: a timeout after the server committed
  // would make "Nothing changed" false, and a lost answer is safe because a
  // retry is answered as already handled.
  function sendAction(entry, action, reason) {
    if (entry.busy || !Object.prototype.hasOwnProperty.call(ACTION_SUFFIX, action)) {
      return;
    }
    setBusy(entry, true, action);
    // Quick 261124-v8n: the decision id the row was drawn with goes back as
    // seen_action, so a decision another moderator made since is answered 409.
    var payload = action === 'remove' ? { reason: reason } : undefined;
    if (typeof entry.lastAction === 'number') {
      payload = payload || {};
      payload.seen_action = entry.lastAction;
    }
    apiRequest('POST', '/api/moderation/reports/' + entry.id + ACTION_SUFFIX[action], 0, payload).then(function (res) {
      if (res.ok) {
        actionDone(entry, action, res.body);
      } else if (res.status === 404 || res.status === 409) {
        actionFailed(entry, action, ACTION_HANDLED_MESSAGE);
        refreshAfterHandled();
      } else {
        actionFailed(entry, action, ACTION_FAILED_MESSAGE);
      }
    }, function () {
      actionFailed(entry, action, ACTION_OFFLINE_MESSAGE);
    });
  }

  // The Comments section (Phase 8 plan 18, D-14). A row shows the reason words
  // the server sends, the comment words, the report it belongs to and the time,
  // with Keep and Remove. Every server string goes through Pinalert.setText. The
  // list carries no author, flagger, email or account, so the row names none.

  function makeCommentButton(action, label, ariaLabel) {
    var button = makeEl('button', 'btn');
    button.setAttribute('type', 'button');
    button.setAttribute('data-mod-comment-action', action);
    button.setAttribute('aria-label', ariaLabel);
    Pinalert.setText(button, label);
    return button;
  }

  function commentMetaLine(item) {
    var category = String(item.category || '');
    if (Object.prototype.hasOwnProperty.call(Pinalert.CATEGORY_LABELS, category)) {
      category = Pinalert.CATEGORY_LABELS[category];
    }
    return category + ' report ' + item.report_id + REASON_JOINER + Pinalert.relativeTime(item.at);
  }

  function buildCommentFlags(item) {
    var total = toCount(item.flags);
    if (total < 1) {
      return null;
    }
    var block = makeEl('div', 'mod-row__why');
    var line = makeEl('p', 'mod-row__why-line');
    Pinalert.setText(line, flaggedLine(total));
    block.appendChild(line);
    var given = Array.isArray(item.flag_reasons) ? item.flag_reasons : [];
    var list = makeEl('ul', 'mod-scores');
    given.forEach(function (reason) {
      if (typeof reason !== 'string' || reason === '') {
        return;
      }
      var li = document.createElement('li');
      Pinalert.setText(li, reason);
      list.appendChild(li);
    });
    if (list.firstChild) {
      block.appendChild(list);
    }
    return block;
  }

  function buildCommentRow(item) {
    var id = item.id;
    var row = document.createElement('li');
    row.className = 'mod-row';
    row.setAttribute('data-mod-comment-key', String(id));
    row.setAttribute('aria-labelledby', 'mod-comment-' + id + '-name');

    var entry = { id: id, row: row, keepBtn: null, removeBtn: null, actions: null, error: null, busy: false,
      lastAction: typeof item.last_action_id === 'number' ? item.last_action_id : null };
    commentEntries[String(id)] = entry;

    var idLine = makeEl('p', 'mod-row__idline');
    var name = makeEl('span', 'mod-row__id');
    name.id = 'mod-comment-' + id + '-name';
    Pinalert.setText(name, 'Comment ' + id);
    idLine.appendChild(name);
    var words = [];
    (Array.isArray(item.reasons) ? item.reasons : []).forEach(function (reason) {
      if (typeof reason === 'string' && reason !== '') {
        words.push(reason);
      }
    });
    if (words.length > 0) {
      var state = makeEl('span', 'mod-row__state');
      Pinalert.setText(state, words.join(REASON_JOINER));
      idLine.appendChild(state);
    }
    row.appendChild(idLine);

    var meta = makeEl('p', 'mod-row__meta');
    Pinalert.setText(meta, commentMetaLine(item));
    row.appendChild(meta);

    var text = makeEl('p', 'mod-row__text mod-row__text--comment');
    Pinalert.setText(text, typeof item.words === 'string' ? item.words : '');
    row.appendChild(text);

    var flags = buildCommentFlags(item);
    if (flags) {
      row.appendChild(flags);
    }

    var actions = makeEl('div', 'mod-row__actions');
    entry.keepBtn = makeCommentButton('keep', COMMENT_KEEP_LABEL, 'Keep comment ' + id);
    entry.removeBtn = makeCommentButton('remove', COMMENT_REMOVE_LABEL, 'Remove comment ' + id);
    actions.appendChild(entry.keepBtn);
    actions.appendChild(entry.removeBtn);
    entry.actions = actions;
    row.appendChild(actions);

    var does = makeEl('p', 'mod-row__does');
    Pinalert.setText(does, COMMENT_DOES);
    row.appendChild(does);
    return entry;
  }

  function renderCommentCount() {
    Pinalert.setText(commentsUi.total, '(' + commentTotal + ')');
    commentsUi.empty.hidden = commentTotal > 0;
  }

  function applyComments(items) {
    clearChildren(commentsUi.list);
    commentEntries = {};
    commentTotal = 0;
    items.forEach(function (item) {
      if (!item || !isReportId(item.id)) {
        return;
      }
      commentsUi.list.appendChild(buildCommentRow(item).row);
      commentTotal += 1;
    });
    renderCommentCount();
  }

  // loadComments fetches the comment queue and answers true when it was shown.
  // A page without the section answers true and does nothing.
  function loadComments() {
    if (!commentsUi) {
      return Promise.resolve(true);
    }
    commentsUi.section.setAttribute('aria-busy', 'true');
    return apiRequest('GET', '/api/moderation/comments', REQUEST_TIMEOUT_MS).then(function (res) {
      if (res.ok && res.body && Array.isArray(res.body.comments)) {
        applyComments(res.body.comments);
        return true;
      }
      return false;
    }, function () {
      return false;
    }).then(function (shown) {
      commentsUi.section.removeAttribute('aria-busy');
      return shown;
    });
  }

  function setCommentBusy(entry, busy) {
    entry.busy = busy;
    if (busy) {
      entry.row.setAttribute('aria-busy', 'true');
      if (entry.error) {
        entry.error.hidden = true;
      }
    } else {
      entry.row.removeAttribute('aria-busy');
    }
    [entry.keepBtn, entry.removeBtn].forEach(function (button) {
      if (busy) {
        button.setAttribute('aria-disabled', 'true');
        button.classList.add('btn--off');
      } else {
        button.removeAttribute('aria-disabled');
        button.classList.remove('btn--off');
      }
    });
  }

  function showCommentError(entry, message) {
    if (!entry.error) {
      entry.error = document.createElement('p');
      entry.error.className = 'inline-error mod-row__error';
      entry.error.setAttribute('role', 'alert');
      entry.row.insertBefore(entry.error, entry.actions.nextSibling);
    }
    Pinalert.setText(entry.error, message);
    entry.error.hidden = false;
  }

  // commentFocusTarget picks where focus goes when a comment row leaves: the
  // next row's first button, else the previous row's, else the section heading.
  function commentFocusTarget(entry) {
    var next = entry.row.nextElementSibling;
    var prev = entry.row.previousElementSibling;
    var target = next ? firstRowButton(next) : null;
    if (!target && prev) {
      target = firstRowButton(prev);
    }
    if (!target) {
      target = commentsUi.heading;
      target.setAttribute('tabindex', '-1');
    }
    return target;
  }

  function commentActionDone(entry, action) {
    var target = commentFocusTarget(entry);
    if (entry.row.parentNode) {
      entry.row.parentNode.removeChild(entry.row);
    }
    delete commentEntries[String(entry.id)];
    commentTotal = Math.max(0, commentTotal - 1);
    renderCommentCount();
    target.focus();
    Pinalert.showToast('Comment ' + entry.id + (action === 'remove' ? ' removed.' : ' kept.'), null, TOAST_MS);
  }

  function commentActionFailed(entry, message) {
    setCommentBusy(entry, false);
    showCommentError(entry, message);
  }

  // sendCommentAction posts Keep or Remove. Like the report action it carries
  // no client timer, and a repeat is answered as already handled.
  function sendCommentAction(entry, action) {
    if (entry.busy) {
      return;
    }
    setCommentBusy(entry, true);
    // The caller passes only keep or remove, the two comment routes.
    // Quick 261124-v8n: the decision id the row was drawn with, as for reports.
    var payload = typeof entry.lastAction === 'number' ? { seen_action: entry.lastAction } : undefined;
    apiRequest('POST', '/api/moderation/comments/' + entry.id + '/' + action, 0, payload).then(function (res) {
      if (res.ok) {
        commentActionDone(entry, action);
      } else if (res.status === 404 || res.status === 409) {
        commentActionFailed(entry, COMMENT_HANDLED_MESSAGE);
        refreshAfterHandled();
      } else {
        commentActionFailed(entry, ACTION_FAILED_MESSAGE);
      }
    }, function () {
      commentActionFailed(entry, ACTION_OFFLINE_MESSAGE);
    });
  }

  function onCommentButton(button) {
    var rowEl = button.closest('[data-mod-comment-key]');
    var entry = rowEl ? commentEntries[rowEl.getAttribute('data-mod-comment-key')] : null;
    if (!entry || entry.busy) {
      return;
    }
    var action = button.getAttribute('data-mod-comment-action');
    if (action === 'keep' || action === 'remove') {
      sendCommentAction(entry, action);
    }
  }

  // The Ratings section (Phase 9 plan 15, D-14). A moderator types a reporter's
  // username and reads one row per rating: who gave how many stars, when, and
  // whether it was removed or taken back. Remove stops one rating counting, and
  // Remove all by a rater, after a box that asks first, stops every rating that
  // person gave. Every name and number reaches the page through Pinalert.setText,
  // never as markup. A rater's username is shown here and on no other screen.

  function ratingStarsLine(rater, stars) {
    return rater + ' gave ' + stars + (stars === 1 ? ' star' : ' stars');
  }

  function removedRatingsLine(n, rater) {
    return 'Removed ' + n + (n === 1 ? ' rating' : ' ratings') + ' by ' + rater + '.';
  }

  function removedOneRatingLine(rater) {
    return 'Removed the rating by ' + rater + '.';
  }

  // ratingsStatus puts one note in the polite region, or empties it.
  function ratingsStatus(text) {
    clearChildren(ratingsUi.status);
    if (text === '') {
      return;
    }
    var note = makeEl('p', 'mod-find__status');
    Pinalert.setText(note, text);
    ratingsUi.status.appendChild(note);
  }

  function ratingsError(text) {
    if (text === '') {
      ratingsUi.error.hidden = true;
      return;
    }
    Pinalert.setText(ratingsUi.error, text);
    ratingsUi.error.hidden = false;
  }

  function setButtonOff(button, off) {
    if (off) {
      button.setAttribute('aria-disabled', 'true');
      button.classList.add('btn--off');
    } else {
      button.removeAttribute('aria-disabled');
      button.classList.remove('btn--off');
    }
  }

  function setRatingsBusy(busy) {
    ratingsState.busy = busy;
    if (busy) {
      ratingsUi.list.setAttribute('aria-busy', 'true');
    } else {
      ratingsUi.list.removeAttribute('aria-busy');
    }
    var submit = ratingsUi.form.querySelector('button[type="submit"]');
    var buttons = [submit];
    Array.prototype.forEach.call(ratingsUi.list.querySelectorAll('button'), function (button) {
      buttons.push(button);
    });
    buttons.forEach(function (button) {
      if (button) {
        setButtonOff(button, busy);
      }
    });
  }

  function setRatingsBoxBusy(busy) {
    setButtonOff(ratingsUi.boxCancel, busy);
    setButtonOff(ratingsUi.boxGo, busy);
    Pinalert.setText(ratingsUi.boxGo, busy ? RATING_BOX_GO_BUSY : RATING_BOX_GO_LABEL);
  }

  function makeRatingButton(action, label, ariaLabel) {
    var button = makeEl('button', 'btn');
    button.setAttribute('type', 'button');
    button.setAttribute('data-mod-rating-action', action);
    button.setAttribute('aria-label', ariaLabel);
    Pinalert.setText(button, label);
    return button;
  }

  function buildRatingRow(rating, index) {
    var rater = typeof rating.rater === 'string' ? rating.rater : '';
    var stars = toCount(rating.stars);
    var row = document.createElement('li');
    row.className = 'mod-row';
    row.setAttribute('data-mod-rating-rater', rater);
    row.setAttribute('aria-labelledby', 'mod-rating-' + index + '-name');

    var idLine = makeEl('p', 'mod-row__idline');
    var name = makeEl('span', 'mod-row__id');
    name.id = 'mod-rating-' + index + '-name';
    Pinalert.setText(name, ratingStarsLine(rater, stars));
    idLine.appendChild(name);
    var removed = rating.removed === true;
    var cleared = rating.cleared === true;
    if (removed || cleared) {
      var state = makeEl('span', 'mod-row__state');
      Pinalert.setText(state, removed ? RATING_REMOVED_WORD : RATING_CLEARED_WORD);
      idLine.appendChild(state);
    }
    row.appendChild(idLine);

    var meta = makeEl('p', 'mod-row__meta');
    Pinalert.setText(meta, Pinalert.relativeTime(rating.updated_at));
    row.appendChild(meta);

    if (!removed && !cleared) {
      var actions = makeEl('div', 'mod-row__actions');
      actions.appendChild(makeRatingButton('remove', RATING_REMOVE_LABEL, 'Remove the rating by ' + rater));
      var allLabel = 'Remove all by ' + rater;
      actions.appendChild(makeRatingButton('remove-all', allLabel, allLabel));
      row.appendChild(actions);
    }
    return row;
  }

  // renderRatings redraws the list and answers how many rows it drew.
  function renderRatings(ratings) {
    clearChildren(ratingsUi.list);
    var drawn = 0;
    ratings.forEach(function (rating) {
      if (!rating || typeof rating.rater !== 'string' || rating.rater === '') {
        return;
      }
      ratingsUi.list.appendChild(buildRatingRow(rating, drawn));
      drawn += 1;
    });
    return drawn;
  }

  // focusRatingsFrom puts focus on the first button at or after a row index,
  // else the last one before it, else the username field.
  function focusRatingsFrom(index) {
    var rows = ratingsUi.list.children;
    var target = null;
    var i;
    for (i = index; i < rows.length && !target; i += 1) {
      target = rows[i].querySelector('button');
    }
    for (i = Math.min(index, rows.length) - 1; i >= 0 && !target; i -= 1) {
      target = rows[i].querySelector('button');
    }
    (target || ratingsUi.input).focus();
  }

  // loadRatings fetches one reporter's ratings and answers true when they were
  // shown. An unknown person is a plain note, anything else the error line.
  function loadRatings(name) {
    setRatingsBusy(true);
    ratingsError('');
    ratingsStatus('');
    return apiRequest('GET', RATINGS_URL + encodeURIComponent(name) + '/ratings', REQUEST_TIMEOUT_MS).then(function (res) {
      if (res.ok && res.body && Array.isArray(res.body.ratings)) {
        ratingsState.reporter = name;
        if (renderRatings(res.body.ratings) === 0) {
          ratingsStatus(RATINGS_EMPTY_MESSAGE);
        }
        return true;
      }
      ratingsState.reporter = '';
      clearChildren(ratingsUi.list);
      if (res.status === 404) {
        ratingsStatus(RATINGS_NO_PERSON_MESSAGE);
      } else {
        ratingsError(RATINGS_FAILED_MESSAGE);
      }
      return false;
    }, function () {
      ratingsState.reporter = '';
      clearChildren(ratingsUi.list);
      ratingsError(RATINGS_FAILED_MESSAGE);
      return false;
    }).then(function (shown) {
      setRatingsBusy(false);
      return shown;
    });
  }

  function onRatingsSubmit(evt) {
    evt.preventDefault();
    if (ratingsState.busy) {
      return;
    }
    var name = String(ratingsUi.input.value || '').trim();
    if (name === '') {
      ratingsError('');
      ratingsStatus(RATINGS_NAME_MESSAGE);
      return;
    }
    loadRatings(name);
  }

  // removeOneRating posts the one removal and redraws the list from the answer,
  // so the row reads Removed from what is stored. It carries no client timer,
  // like the report actions, and a repeat of a removal changes nothing.
  function removeOneRating(rater, rowEl) {
    if (ratingsState.busy || ratingsState.reporter === '') {
      return;
    }
    var at = Array.prototype.indexOf.call(ratingsUi.list.children, rowEl);
    setRatingsBusy(true);
    ratingsError('');
    var path = RATINGS_URL + encodeURIComponent(ratingsState.reporter) + '/ratings/remove';
    apiRequest('POST', path, 0, { rater: rater }).then(function (res) {
      if (res.ok && res.body && Array.isArray(res.body.ratings)) {
        renderRatings(res.body.ratings);
        ratingsStatus(removedOneRatingLine(rater));
        focusRatingsFrom(at);
      } else if (res.ok) {
        ratingsError(RATINGS_FAILED_MESSAGE);
      } else {
        ratingsError(ACTION_FAILED_MESSAGE);
      }
    }, function () {
      ratingsError(ACTION_OFFLINE_MESSAGE);
    }).then(function () {
      setRatingsBusy(false);
    });
  }

  // openRatingsBox asks before Remove all by one rater. The native box opens with
  // focus on its question, so no button looks chosen and nothing is sent until
  // Remove all is pressed. A browser with no native box asks with confirm.
  function openRatingsBox(rater) {
    if (ratingsState.busy) {
      return;
    }
    ratingsState.raterAsked = rater;
    var question = 'Remove all ratings by ' + rater + '?';
    Pinalert.setText(ratingsUi.boxTitle, question);
    ratingsUi.boxError.hidden = true;
    if (typeof ratingsUi.box.showModal !== 'function') {
      if (window.confirm(question)) {
        sendRemoveAll();
      }
      return;
    }
    ratingsUi.box.showModal();
    ratingsUi.boxTitle.focus();
  }

  function closeRatingsBox() {
    if (ratingsUi.box.open && typeof ratingsUi.box.close === 'function') {
      ratingsUi.box.close();
    }
  }

  // sendRemoveAll removes every rating the asked about rater gave, closes the
  // box, reads the list again and says how many the server removed. A failure
  // keeps the box open with its own line.
  function sendRemoveAll() {
    var rater = ratingsState.raterAsked;
    if (ratingsState.busy || rater === '') {
      return;
    }
    setRatingsBusy(true);
    setRatingsBoxBusy(true);
    apiRequest('POST', RATERS_URL + encodeURIComponent(rater) + '/remove-ratings', 0).then(function (res) {
      if (res.ok && res.body && typeof res.body.removed === 'number') {
        var removed = toCount(res.body.removed);
        ratingsState.raterAsked = '';
        closeRatingsBox();
        if (ratingsState.reporter === '') {
          ratingsStatus(removedRatingsLine(removed, rater));
          ratingsUi.input.focus();
          return null;
        }
        return loadRatings(ratingsState.reporter).then(function (shown) {
          ratingsStatus(removedRatingsLine(removed, rater));
          if (shown) {
            focusRatingsFrom(0);
          } else {
            ratingsUi.input.focus();
          }
        });
      }
      Pinalert.setText(ratingsUi.boxError, ACTION_FAILED_MESSAGE);
      ratingsUi.boxError.hidden = false;
      ratingsUi.boxTitle.focus();
      return null;
    }, function () {
      Pinalert.setText(ratingsUi.boxError, ACTION_OFFLINE_MESSAGE);
      ratingsUi.boxError.hidden = false;
      ratingsUi.boxTitle.focus();
      return null;
    }).then(function () {
      setRatingsBoxBusy(false);
      setRatingsBusy(false);
    });
  }

  // onRatingsBoxCancel is the browser's cancel event (Escape): it is the same as
  // Cancel, except while the removal is being sent.
  function onRatingsBoxCancel(evt) {
    if (ratingsState.busy) {
      evt.preventDefault();
    }
  }

  function onRatingButton(button) {
    if (ratingsState.busy) {
      return;
    }
    var action = button.getAttribute('data-mod-rating-action');
    if (action === 'box-cancel') {
      closeRatingsBox();
      return;
    }
    if (action === 'box-go') {
      sendRemoveAll();
      return;
    }
    var rowEl = button.closest('[data-mod-rating-rater]');
    if (!rowEl) {
      return;
    }
    var rater = rowEl.getAttribute('data-mod-rating-rater');
    if (action === 'remove') {
      removeOneRating(rater, rowEl);
    } else if (action === 'remove-all') {
      openRatingsBox(rater);
    }
  }

  function entryOf(el) {
    var rowEl = el.closest('[data-mod-key]');
    return rowEl ? entries[rowEl.getAttribute('data-mod-key')] : null;
  }

  function onRootClick(evt) {
    var target = evt.target;
    if (!target || typeof target.closest !== 'function') {
      return;
    }
    if (target.closest('#mod-refresh')) {
      loadLists(true);
      return;
    }
    var commentButton = target.closest('button[data-mod-comment-action]');
    if (commentButton) {
      onCommentButton(commentButton);
      return;
    }
    var ratingButton = ratingsUi ? target.closest('button[data-mod-rating-action]') : null;
    if (ratingButton) {
      onRatingButton(ratingButton);
      return;
    }
    var removeBoxPart = removeBox ? target.closest('#mod-remove-confirm') : null;
    if (removeBoxPart) {
      onRemoveBoxClick(target);
      return;
    }
    var button = target.closest('button[data-mod-action]');
    if (!button) {
      return;
    }
    var entry = entryOf(button);
    if (!entry || entry.busy) {
      return;
    }
    var action = button.getAttribute('data-mod-action');
    if (action === 'keep') { sendAction(entry, 'keep'); return; }
    if (action === 'remove') { openRemoveConfirm(entry); return; }
    if (action === 'restore') { sendAction(entry, 'restore'); return; }
    if (action === 'keep-removed') { sendAction(entry, 'keep-removed'); }
  }

  // onRootKeydown gives the Why remove? box its arrow keys (quick
  // 261118-rz6). Escape there is the box's own cancel event.
  function onRootKeydown(evt) {
    if (!removeBox || !evt.target || typeof evt.target.closest !== 'function') {
      return;
    }
    if (evt.target.closest('#mod-remove-confirm')) {
      onRemoveBoxKeydown(evt);
    }
  }

  root.addEventListener('click', onRootClick);
  root.addEventListener('keydown', onRootKeydown);
  findForm.addEventListener('submit', onFindSubmit);
  if (ratingsUi) {
    ratingsUi.form.addEventListener('submit', onRatingsSubmit);
    ratingsUi.box.addEventListener('cancel', onRatingsBoxCancel);
  }
  if (removeBox) {
    removeBox.box.addEventListener('cancel', onRemoveBoxCancel);
  }
  loadLists(false);
}());
