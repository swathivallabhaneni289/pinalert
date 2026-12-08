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
// Amended 2026-11-25 (owner, quick 261125-mds: "we should only have like the
// reports on the page, and then we have to have like one menu kind of a
// section where we'll be able to select all these things"): the screen has
// three views. The menu picks one part; a part shows only its list, one card
// per item with no buttons; a card opens one item, which holds every why
// block and the actions. After a decision the next item of the same list
// opens in place (replaceState), so Back from it lands on the list. The view
// lives in the address (?part=<word>&item=<id>): only the closed part words
// and a whole number are read from it, and nothing from it is written to the
// page except through those two checks.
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
  // Amended 2026-11-27 (owner, quick 261127-kcd): the built in word check
  // scores profanity too, so it is the last key, with its own plain word.
  var SCORE_ORDER = [
    'hate', 'hate/threatening', 'harassment', 'harassment/threatening',
    'illicit', 'illicit/violent', 'self-harm', 'self-harm/intent',
    'self-harm/instructions', 'sexual', 'sexual/minors', 'violence',
    'violence/graphic', 'profanity'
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
    'violence/graphic': 'Graphic violence',
    'profanity': 'Swearing'
  };
  // Quick 261127-kcd: the built in word check names its model with this
  // prefix and a number that goes up on every list edit. Its scores are 1 or
  // 0.5, so its labels carry the word only, never a number.
  var WORD_CHECK_PREFIX = 'pinalert-wordlist-';

  // The lists: the key the server uses, the slug the page ids use and the
  // part word of the address. Quick 261118-rz6 added asks first (the open
  // asks for review, with Restore and Keep removed) and removed last (reports
  // removed in the last 30 days, with Restore); find never lists them.
  //
  // Amended 2026-11-25 (owner, quick 261125-mds, "I don't want to see like a
  // lot of text"): each list names its part word in the address. The Nothing
  // needs a decision line left: a part with nothing in it shows its own empty
  // line.
  //
  // Amended 2026-11-27 (owner, quick 261127-kcd: "i think we can display it
  // better without using too much text"): the sentence each list carried about
  // what its buttons do left; the button labels already say it.
  var LISTS = [
    {
      key: 'asks',
      slug: 'asks',
      part: 'asks',
      answers: true
    },
    {
      key: 'review',
      slug: 'auto',
      part: 'check'
    },
    {
      key: 'flagged',
      slug: 'people',
      part: 'people'
    },
    {
      key: 'pending',
      slug: 'pending',
      part: 'pending'
    },
    {
      key: 'removed',
      slug: 'removed',
      part: 'removed',
      answers: true
    }
  ];

  // Quick 261125-mds: the parts of the menu in its order, the only words the
  // address may name. The six lists come first, then Find a report and Ratings.
  // Amended 2026-11-27 (owner, quick 261127-kn7): History comes after Removed.
  // It is not a list part, so a bare address never opens it.
  var PARTS = ['people', 'check', 'comments', 'asks', 'pending', 'removed', 'history', 'find', 'ratings'];
  var LIST_PARTS = ['people', 'check', 'comments', 'asks', 'pending', 'removed'];
  // An item in the address: a whole number above 0 of at most 15 digits.
  var ITEM_PATTERN = /^[1-9][0-9]{0,14}$/;
  // The server sends at most this many rows of each report list, and of the
  // comments (CommentModerationQueueLimit).
  var REPORT_LIST_CAP = 100;
  var COMMENT_LIST_CAP = 200;
  var LAPTOP_QUERY = '(min-width: 900px)';

  // Quick 261118-rz6: the words of the five reasons a moderator picks, and of
  // the late text check's own reason, keyed by the closed slugs the server
  // stores. A slug not listed here shows no reason label.
  var REASON_WORDS = {
    'spam': 'Spam',
    'abusive': 'Abusive',
    'false': 'False',
    'dangerous': 'Dangerous',
    'other': 'Other',
    'text_check': 'Text check'
  };
  // The words of a past decision before the moderator's name (quick
  // 261124-v8n), keyed by the action the server stores.
  var DECIDED_WORDS = {
    'keep': 'Kept by ',
    'remove': 'Removed by ',
    'restore': 'Restored by ',
    'keep_removed': 'Kept removed by '
  };
  // Quick 261126-w3y (owner 2026-11-26, "yeah do both"): the two lines of the
  // one item view that name who posted and who flagged. Up to FLAGGERS_SHOWN
  // names, then "and N more".
  var POSTED_BY_PREFIX = 'Posted by ';
  var FLAGGED_BY_PREFIX = 'Flagged by ';
  // A no-break space keeps the number and "more" on one line on a phone
  // (quick 261126-w3y review).
  var FLAGGERS_MORE_SUFFIX = '\u00a0more';
  var FLAGGERS_SHOWN = 3;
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
  var KEEP_LABEL = 'Keep report';
  var REMOVE_LABEL = 'Remove report';
  var SENDING_LABEL = 'Sending';
  var SHOW_ALL_SCORES = 'Show all scores';
  // Amended 2026-11-30 (owner, quick 261130-klk): the owner's words.
  var MAIN_PAGE_LINK_TEXT = 'View on the map';
  // Quick 261130-vb9 (owner, 2026-11-30: the button says "View on the map"
  // but opens My activity, Ended): an ended report's button names where it
  // goes, with the history icon of the Ended part.
  var ENDED_LINK_TEXT = 'See the ended report';
  // Quick 261130-vb9 (owner, 2026-11-30: "but these complaints doesnt let me
  // see the main report"): the report block of a comment item.
  var ON_REPORT_WORD = 'On the report:';
  var REPORT_REMOVED_LINE = 'The report was removed';
  var REPORT_HIDDEN_LINE = 'The report is hidden';
  // Amended 2026-11-27 (owner, quick 261127-kcd): the chip of a report held
  // while the check waits names the state as "hidden until checked", apart
  // from the one flags hid. The removed chip is the Ratings word, declared
  // below.
  var HELD_WORD = 'Hidden until checked';
  // Quick 261117-vvb: a report that flags from three places hid until a
  // moderator acts. It comes first in the flagged list.
  var HIDDEN_BY_FLAGS_WORD = 'Hidden by flags';
  // Quick 261118-saj: a Critical report flags marked Being checked instead of
  // hiding it. It comes first in the flagged list with the hidden ones.
  var STILL_SHOWING_WORD = 'Still showing';
  // Quick 261127-kcd (owner 2026-11-27: "display it better without using too
  // much text"): the one sentence left on an item, on a report flags hid, and
  // the words of the labels. Each list of labels has a name a screen reader
  // hears; none of the names is shown.
  var KEEP_NOTE = "Once kept, flags can't hide it again.";
  var NEAR_LINE_WORD = 'Near the line';
  var CHECK_WAITING_WORD = 'Check not finished';
  var ASK_NOTE_CAPTION = "Author's note";
  var FLAG_REASONS_NAME = 'Flag reasons';
  var NOTES_NAME = 'What people wrote';
  var REMOVED_WHY_NAME = 'Why it was removed';
  // Quick 261202-mci (owner 2026-12-02: "i really cant tell what the
  // complaint is and why is it reported and what was that comment"): the
  // small labels of an item's parts (the Comment label is COMMENT_WORD, the
  // word of the comment cards), and the plain words of why it is here,
  // one line per reason, in place of the bare Near the line tag.
  var PART_WHY_WORD = "Why it's here";
  var PART_REPORT_WORD = 'On the report';
  var BY_PREFIX = 'by ';
  var WORD_CHECK_LINE = 'Word check: ';
  var TEXT_CHECK_LINE = 'Text check: ';
  var MAY_BE_RUDE_WORD = 'may be rude';
  var CHECK_NOT_DONE_LINE = 'Word check did not finish';
  // The Comments section (Phase 8 plan 18, D-14). Flagged, near the line and
  // unchecked comments, each with Keep and Remove. The words are client copy,
  // like every other word on this screen.
  var COMMENT_KEEP_LABEL = 'Keep comment';
  var COMMENT_REMOVE_LABEL = 'Remove comment';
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
  // Quick 261127-kcd: the chip of a removed report says the same one word.
  var REMOVED_WORD = RATING_REMOVED_WORD;
  var RATING_CLEARED_WORD = 'Cleared by the rater';
  var RATING_REMOVE_LABEL = 'Remove';
  var RATING_BOX_GO_LABEL = 'Remove all';
  var RATING_BOX_GO_BUSY = 'Removing';
  // Quick 261125-mds: the words of the cards and the one item view.
  var CARD_JOINER = ' · ';
  var HIDDEN_MARK = 'Hidden';
  var ASKED_LINE = 'Asked for review';
  var REMOVED_LINE = 'No reason given';
  var MOSTLY_PREFIX = 'mostly ';
  var WAITING_PREFIX = 'Waiting ';
  var WAITING_SHORT = 'Waiting under a minute';
  var COMMENT_WORD = 'Comment';
  var GONE_LINE = 'That item is no longer in this list.';
  // Quick 261127-kn7 (owner 2026-11-27: "yes do both", and a message on every
  // decision): the optional message field on every item with a button and in
  // the Why remove? box. Amended 2026-11-30 (owner, quick 261130-vb9: "we
  // don't have to see it like particularly open all the time"): it sits only
  // in the two boxes now, Why remove? and the decision box. It counts code points as the comment box does and
  // shows how many are left only in the last 40, with the 40, 10 and 0 bands
  // each spoken once. The server is the authority on the rules.
  var MESSAGE_LABEL = 'Message to the author (optional)';
  var MESSAGE_MAX = 280;
  // Quick 261130-vb9 (owner, 2026-11-30: "yes it should have a written"): with
  // the reason Other the Why remove? box's message is required: its label
  // asks for it, and Remove with no visible character says so under the field.
  // MESSAGE_WORDS is flag.js NOTE_WORDS (quick 261130-kns), the server's
  // ModMessageHasWords rule.
  var MESSAGE_NEEDED_LABEL = 'Tell the author why';
  var MESSAGE_NEEDED_MESSAGE = 'Write why you removed it.';
  var MESSAGE_WORDS = /[\p{L}\p{N}\p{P}\p{S}]/u;
  // Quick 261130-vb9 (owner, 2026-11-30: "If you're like removing it, it's
  // gonna pop up anyway, and if you're like even accepting it, you'll see that
  // pop up"): the title of the decision box for each decision but Remove.
  var DECIDE_TITLES = {
    keep: 'Keep this report?',
    restore: 'Restore this report?',
    'keep-removed': 'Keep it removed?',
    'comment-keep': 'Keep this comment?',
    // Owner 2026-12-08 ("yes" to a Restore of a removed comment).
    'comment-restore': 'Restore this comment?'
  };
  var MESSAGE_COUNTER_FROM = 40;
  var MESSAGE_COUNTER_NEAR = 10;
  var MESSAGE_COUNTER_END = 0;
  // Past 280 letters the counter reads "N too many", as the comment box since
  // quick 261127-lp0 (quick 261201-0nu), spoken once on crossing.
  var MESSAGE_COUNTER_OVER = -1;
  var MESSAGE_OVER_WORDS = ' too many';
  // The box's Remove reads this word again after Sending; it is the same word
  // as the rating Remove.
  var REMOVE_BOX_GO_LABEL = RATING_REMOVE_LABEL;
  // Quick 261127-kn7: History, one day of decisions at a time. A day is
  // YYYY-MM-DD and a real calendar day; the server says which days exist.
  var HISTORY_URL = '/api/moderation/history';
  var DAY_PATTERN = /^[0-9]{4}-[0-9]{2}-[0-9]{2}$/;
  var HISTORY_FAILED_MESSAGE = "Couldn't load this day. Try again.";
  // The decision words with no name (a deleted moderator account).
  var DECIDED_BARE_WORDS = {
    'keep': 'Kept',
    'remove': REMOVED_WORD,
    'restore': 'Restored',
    'keep_removed': 'Kept removed'
  };
  var HISTORY_MESSAGE_PREFIX = 'Message: ';
  var HISTORY_DELETED_LINE = 'Comment deleted';
  // The mark of a message the word check called near the line, or did not
  // finish, the same words the lists use.
  var HISTORY_SCREEN_MARKS = { 'borderline': NEAR_LINE_WORD, 'unfinished': CHECK_WAITING_WORD };

  // Quick 261201-mmp (owner 2026-12-01: "i think we should add like map option
  // on the moderator page. if you click the symbol all the flagged reports
  // will be shown there"): the words of the map button of each list part, and
  // of a pin's one line label. The address carries the map as show=map.
  var SHOW_MAP_LABEL = 'Show on the map';
  var SHOW_LIST_LABEL = 'Show the list';
  var SHOW_MAP_PARAM = 'map';
  var PIN_JOINER = ', ';
  var APPROXIMATE_WORD = 'Approximate place';
  var NO_PLACES_LINE = 'No places to show.';

  // Owner 2026-12-08 ("i think we should have like a filter for flagged
  // reports or comments in the moderator page", then "yeah which filters
  // stuff and helps us finds reports easily"): the reasons the filter row of
  // Flagged reports and Flagged comments can offer, in the flag box's order
  // (FlagReasons in internal/service/flag.go), by the slug the server sends.
  // A button's words are the label the items carry, as every flag label on
  // this screen comes from the JSON. A slug not listed here is never offered.
  // All comes first and shows every item.
  var FILTER_REASONS = ['spam', 'abusive', 'false', 'dangerous', 'other'];
  var FILTER_ALL_WORD = 'All';
  var FILTER_PARTS = ['people', 'comments'];

  // Owner 2026-12-08 ("i think removed comments should also be placed in the
  // removed section in the moderator and it should have a dropdown for
  // comments and reports"): the two values of the Show select of Removed,
  // Reports first and the default. The words are the template's options.
  var REMOVED_OF = ['reports', 'comments'];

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

  // Owner 2026-12-08: the reason filter row of Flagged reports and of Flagged
  // comments, each wired only when the row and its line are on the page (and
  // for comments the Comments section), like the Comments section.
  // reasonFilter is the reason picked in each part, '' for All. It lives only
  // in the page, so a reload starts on All, and a load of the lists keeps it
  // while an item still carries it. sig is the reasons and counts the row was
  // built from, so a press or a load that changes neither keeps the buttons.
  var filterUi = {};
  var reasonFilter = { people: '', comments: '' };
  FILTER_PARTS.forEach(function (part) {
    var row = document.getElementById('mod-filter-' + part);
    var none = document.getElementById('mod-filter-none-' + part);
    if (row && none && (part !== 'comments' || commentsUi)) {
      filterUi[part] = { row: row, none: none, sig: null };
    }
  });

  // Owner 2026-12-08: the Show select of Removed, wired only when it, the
  // empty line of the comments, the Removed part and the Comments section are
  // all on the page, like the filter rows. removedOf is the list Removed
  // shows, 'reports' or 'comments'. Like the reason filter it lives only in
  // the page, so a reload starts on Reports and a load of the lists keeps it.
  // removedComments holds the removed comments in the server's order and
  // removedCommentTotal the server's count of them.
  var removedUi = null;
  var removedOf = REMOVED_OF[0];
  var removedComments = [];
  var removedCommentTotal = 0;
  (function () {
    var select = document.getElementById('mod-removed-of');
    var none = document.getElementById('mod-empty-removed-comments');
    if (select && none && sections.removed && commentsUi) {
      removedUi = { select: select, none: none };
      // A browser may put back the value it showed before a reload.
      select.value = removedOf;
    }
  }());

  // Quick 261127-kn7 (owner 2026-11-27: "in the history we should be able to
  // change the date, day or year", "i dont want them to be clumped up
  // together"): the History part is wired only when all its parts are on the
  // page, like the Comments section, so a page without it is unchanged.
  var historyUi = null;
  (function () {
    var parts = {
      heading: document.getElementById('mod-h-history'),
      count: document.getElementById('mod-count-history'),
      list: document.getElementById('mod-list-history'),
      empty: document.getElementById('mod-empty-history'),
      error: document.getElementById('mod-history-error'),
      input: document.getElementById('mod-history-day'),
      prev: document.getElementById('mod-history-prev'),
      next: document.getElementById('mod-history-next')
    };
    var whole = true;
    Object.keys(parts).forEach(function (key) {
      if (!parts[key]) {
        whole = false;
      }
    });
    if (whole) {
      historyUi = parts;
    }
  }());
  // historyData holds the decisions of the day shown, in the server's order,
  // each with id set to its key; historyDay, historyToday and historyFirstDay
  // are the server's words. historyStale turns true after any decision, so the
  // next look at History reads it again. historyFound is the Find answer of
  // the report a History item shows ({ key, report, lists }, report null for a
  // 404), and historyReading holds off a second read of it.
  var historyData = [];
  var historyCount = 0;
  var historyDay = '';
  var historyToday = '';
  var historyFirstDay = '';
  var historyLoaded = false;
  // Amended 2026-11-27 (quick 261127-kn7 review): historyLoading is the
  // promise of the read on its way (null when none is), so a route that finds
  // one running routes again once it settles. historyAsked is the day that
  // read asked for ('' for today) and historyAskSeq its number: only the
  // answer of the last read counts, and Previous day and Next day step from
  // the day asked for while it runs.
  var historyLoading = null;
  var historyAsked = '';
  var historyAskSeq = 0;
  var historyStale = false;
  var historyFound = null;
  var historyReading = false;
  var historyRerouting = false;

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
        goWords: REMOVE_BOX_GO_LABEL,
        entry: null,
        reason: '',
        // Quick 261127-kn7: the box's own message field and error line, both
        // optional, and the entry whose Remove is on its way (the box stays
        // open until the answer).
        field: null,
        error: document.getElementById('mod-remove-error'),
        sending: null,
        // Quick 261130-vb9: the same keys as decideBox.
        action: 'remove'
      };
      var input = document.getElementById('mod-remove-message');
      var counter = document.getElementById('mod-remove-message-counter');
      var status = document.getElementById('mod-remove-message-status');
      if (input && counter && status) {
        removeBox.field = { el: input.parentNode, input: input, counter: counter, status: status, band: Infinity };
      }
    }
  }());

  // The decision box (quick 261130-vb9, owner 2026-11-30: "If you're like
  // removing it, it's gonna pop up anyway, and if you're like even accepting
  // it, you'll see that pop up"). Keep report, Keep comment, Restore and Keep
  // removed open this one box; its button sends. It has removeBox's keys, with
  // no reasons. Without every part on the page those buttons do nothing.
  var decideBox = null;
  (function () {
    var box = document.getElementById('mod-decide-confirm');
    var title = document.getElementById('mod-decide-title');
    var cancel = document.getElementById('mod-decide-cancel');
    var go = document.getElementById('mod-decide-go');
    var error = document.getElementById('mod-decide-error');
    var input = document.getElementById('mod-decide-message');
    var counter = document.getElementById('mod-decide-message-counter');
    var status = document.getElementById('mod-decide-message-status');
    if (box && title && cancel && go && error && input && counter && status) {
      decideBox = {
        box: box,
        title: title,
        reasons: [],
        reason: '',
        cancel: cancel,
        go: go,
        goWords: '',
        entry: null,
        action: '',
        field: { el: input.parentNode, input: input, counter: counter, status: status, band: Infinity },
        error: error,
        sending: null
      };
    }
  }());

  // Quick 261201-mmp: the map of a list part, wired only when its four parts
  // and mod-map.js are on the page, like the Comments section. toggles maps a
  // list part to the map button in its head. mapPart is the part whose map is
  // asked for ('' for none); the address is its only source (route) besides
  // the button.
  var mapUi = null;
  (function () {
    var parts = {
      holder: document.getElementById('mod-map'),
      canvas: document.getElementById('mod-map-canvas'),
      none: document.getElementById('mod-map-none'),
      error: document.getElementById('mod-map-error')
    };
    if (!parts.holder || !parts.canvas || !parts.none || !parts.error) {
      return;
    }
    parts.toggles = {};
    Array.prototype.forEach.call(root.querySelectorAll('button[data-mod-map-toggle]'), function (button) {
      parts.toggles[button.getAttribute('data-mod-map-toggle')] = button;
    });
    mapUi = parts;
  }());
  var mapPart = '';

  // messageFields maps a message textarea's id to its field, so the one input
  // listener of the page finds the counter of the textarea typed in. Amended
  // 2026-11-30 (quick 261130-vb9): only the two boxes have one.
  var messageFields = {};
  if (removeBox && removeBox.field) {
    messageFields[removeBox.field.input.id] = removeBox.field;
  }
  if (decideBox) {
    messageFields[decideBox.field.input.id] = decideBox.field;
  }

  // The state. counts holds the server's numbers and only dropReport lowers
  // them. membership maps a report id to the list keys it was in at the last
  // load. entries maps a row key to its entry object.
  var counts = { asks: 0, review: 0, flagged: 0, pending: 0, removed: 0 };
  var membership = {};
  var entries = {};
  var findState = null;
  var refreshing = false;
  var finding = false;

  // Quick 261125-mds: the views. views maps a part word to its wrapper,
  // menuRows a part word to its menu link, and menuCounts a list part to the
  // count beside its label. The one item view holds a top row (Back and the
  // place in the list) and the item itself.
  var views = {};
  var menuRows = {};
  var menuCounts = {};
  Array.prototype.forEach.call(root.querySelectorAll('[data-mod-view-part]'), function (el) {
    views[el.getAttribute('data-mod-view-part')] = el;
  });
  Array.prototype.forEach.call(root.querySelectorAll('[data-mod-part]'), function (el) {
    var part = el.getAttribute('data-mod-part');
    menuRows[part] = el;
    var count = document.getElementById('mod-menu-count-' + part);
    if (count) {
      menuCounts[part] = count;
    }
  });
  var itemView = document.getElementById('mod-item-view');
  var itemBox = document.getElementById('mod-item');
  var itemPlace = document.getElementById('mod-item-place');
  // Quick 261127-kcd: the item's name sits in the top row beside Back, in its
  // own slot, so the item itself starts with its words.
  var itemName = document.getElementById('mod-item-name');
  var pageHeading = root.querySelector('h1');
  if (!itemView || !itemBox || !itemPlace || !itemName || !pageHeading) {
    return;
  }

  // listData holds the reports of each list in the server's order, and
  // commentData the comments; the cards and the item view are drawn from
  // them. current is the view on screen: a part word ('' for the menu) and an
  // item id (null for the list). listsLoaded turns true after the first load,
  // and pendingMove holds where to go once a reload after Already handled
  // ends. lastCard remembers the card each part was left from, so Back puts
  // focus on it again.
  var listData = { asks: [], review: [], flagged: [], pending: [], removed: [] };
  var commentData = [];
  var current = { part: '', item: null };
  var listsLoaded = false;
  var pendingMove = null;
  var lastCard = {};
  var laptopQuery = typeof window.matchMedia === 'function' ? window.matchMedia(LAPTOP_QUERY) : null;
  if (window.history && 'scrollRestoration' in window.history) {
    window.history.scrollRestoration = 'manual';
  }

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
      // Quick 261127-kn7: a 400 or 422 carries the server's line (a refused
      // message, say), read inside the same time limit; a body that does not
      // parse gives null. Every other failure keeps body null.
      if (!res.ok && (res.status === 400 || res.status === 422) && typeof res.json === 'function') {
        return withinLimit(res.json()).then(function (body) {
          clearLimit();
          return { status: res.status, ok: false, body: body };
        }, function () {
          clearLimit();
          return { status: res.status, ok: false, body: null };
        });
      }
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

  // isWordCheck is true for a score of the built in word check, whatever
  // number its lists are at (quick 261127-kcd). Its model is matched by the
  // prefix, because the number goes up on every list edit.
  function isWordCheck(report) {
    return typeof report.model === 'string' && report.model.indexOf(WORD_CHECK_PREFIX) === 0;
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

  // stateWord is the one chip of a report's item (quick 261127-kcd), the
  // first that applies: removed, hidden by flags, hidden until checked, still
  // showing while it is being checked (quick 261118-saj), then the showing
  // word the server sends. A withheld report sends no word and gets no chip.
  function stateWord(report) {
    var moderation = moderationWord(report);
    if (moderation !== '') {
      return moderation;
    }
    if (report.being_checked === true && (report.view === 'active' || report.view === 'disputed')) {
      return STILL_SHOWING_WORD;
    }
    var visibility = report.visibility_word;
    return typeof visibility === 'string' ? visibility : '';
  }

  // mainPageHref is the only place a link is built: a closed set of view words
  // and a numeric id, and none at all for a report no view shows.
  //
  // Amended 2026-11-26 (owner, quick 261126-vx7): the link carries the list it
  // was opened from as list=<part>, a word of the closed PARTS list, so the
  // page it opens can draw Back to list for a moderator. Any other part gives
  // the link as it was.
  //
  // Amended 2026-11-27 (owner, quick 261127-kcd): the test reads the
  // moderation state itself, not the words of the chip, so the links are the
  // ones it gave before: none for a removed report, one flags hid or one held
  // while the check waits.
  function mainPageHref(report, part) {
    if (!isReportId(report.id) || report.moderation === 'removed' || hiddenFromPublic(report)) {
      return '';
    }
    var list = PARTS.indexOf(part) !== -1 ? '&list=' + part : '';
    if (NEARBY_VIEWS.indexOf(report.view) !== -1) {
      return '/?report=' + report.id + list;
    }
    if (ENDED_VIEWS.indexOf(report.view) !== -1) {
      return '/profile?part=ended&report=' + report.id + list;
    }
    return '';
  }

  // buildMapButton draws the button under an item's facts line (quick
  // 261130-klk), shared by report and comment items since quick 261130-vb9
  // (owner, 2026-11-30: the button says "View on the map" but opens My
  // activity, Ended). An ended report reads See the ended report with the
  // history icon; any other reads View on the map with the pin. The icon and
  // the words are two spans: setting text on the link itself would erase the
  // icon. Amended 2026-12-01 (quick 261201-mbu): it is put in by
  // appendMapButton, under the item's words.
  function buildMapButton(href, report) {
    var ended = ENDED_VIEWS.indexOf(report.view) !== -1;
    var link = makeEl('a', 'mod-row__link');
    link.setAttribute('href', href);
    var icon = makeEl('span', ended ? 'auth-icon auth-icon--history' : 'auth-icon auth-icon--map-pin');
    icon.setAttribute('aria-hidden', 'true');
    link.appendChild(icon);
    var words = makeEl('span', '');
    Pinalert.setText(words, ended ? ENDED_LINK_TEXT : MAIN_PAGE_LINK_TEXT);
    link.appendChild(words);
    return link;
  }

  // commentHref is the link of a comment item's report (quick 261130-vb9):
  // mainPageHref, and for a report on the map the comment, and the thread of
  // a reply, so the main page opens the report with the comment shown. An
  // ended report's link is mainPageHref alone. Ids that are not plain digits
  // are left out.
  function commentHref(report, part, commentId, threadId) {
    var href = mainPageHref(report, part);
    if (href === '' || href.indexOf('/?report=') !== 0) {
      return href;
    }
    if (isReportId(commentId)) {
      href += '&comment=' + commentId;
      if (isReportId(threadId)) {
        href += '&thread=' + threadId;
      }
    }
    return href;
  }

  // appendMapButton puts the map button in an item's lead group, right under
  // its words and before who (quick 261201-mbu, owner 2026-12-01: "can we
  // move that view on the map to somewhere up?"). No address, no button.
  function appendMapButton(lead, href, report) {
    if (href !== '') {
      lead.appendChild(buildMapButton(href, report));
    }
  }

  // appendCommentReport draws, under a comment item's facts line, the report
  // the comment is on (quick 261130-vb9, owner 2026-11-30: "but these
  // complaints doesnt let me see the main report"): On the report:, its words
  // (cut to two lines by the stylesheet), its type and severity, and for a
  // removed or hidden report its line. Every word goes in as text. Amended
  // 2026-12-01 (quick 261201-mbu): its button moved up, under the comment.
  function appendCommentReport(row, report) {
    if (!report || typeof report !== 'object') {
      return;
    }
    var block = makeEl('div', 'mod-row__on-report');
    var label = makeEl('p', 'mod-row__meta mod-row__on-report-label');
    Pinalert.setText(label, ON_REPORT_WORD);
    block.appendChild(label);
    var text = makeEl('p', 'mod-row__on-report-text');
    Pinalert.setText(text, typeof report.description === 'string' ? report.description : '');
    block.appendChild(text);
    var meta = [Pinalert.categoryLabel(report.category)];
    var severity = severityWord(report.severity);
    if (severity !== '') {
      meta.push(severity);
    }
    var metaLine = makeEl('p', 'mod-row__meta');
    Pinalert.setText(metaLine, meta.join(CARD_JOINER));
    block.appendChild(metaLine);
    var state = report.moderation === 'removed' ? REPORT_REMOVED_LINE : (hiddenFromPublic(report) ? REPORT_HIDDEN_LINE : '');
    if (state !== '') {
      var stateLine = makeEl('p', 'mod-row__meta mod-row__on-report-state');
      Pinalert.setText(stateLine, state);
      block.appendChild(stateLine);
    }
    row.appendChild(block);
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

  // buildName is the item's name, the heading of the one item view, which
  // takes focus when the view opens. Amended 2026-11-27 (owner, quick
  // 261127-kcd): drawItem puts it in the top row beside Back, so the item
  // itself starts with its words.
  function buildName(id, words) {
    var name = makeEl('h2', 'mod-row__id');
    name.setAttribute('tabindex', '-1');
    name.id = id;
    Pinalert.setText(name, words);
    return name;
  }

  // buildTags is one list of labels (quick 261127-kcd), named for a screen
  // reader by name. Each tag is { words, count }: the words, then, when there
  // is a count, a hidden comma and the count. A tag with no words is left
  // out, and a list with no label answers null. Amended 2026-11-27 (owner,
  // quick 261127-kcd review): the stylesheet drops the bullets, and Safari
  // then drops the list role, so the list states it again and VoiceOver
  // reads its name.
  function buildTags(name, tags) {
    var list = makeEl('ul', 'mod-tags');
    list.setAttribute('role', 'list');
    list.setAttribute('aria-label', name);
    tags.forEach(function (tag) {
      if (!tag || typeof tag.words !== 'string' || tag.words === '') {
        return;
      }
      var li = makeEl('li', 'mod-tag');
      var words = makeEl('span', 'mod-tag__words');
      Pinalert.setText(words, tag.words);
      li.appendChild(words);
      if (typeof tag.count === 'string' && tag.count !== '') {
        var gap = makeEl('span', 'visually-hidden');
        Pinalert.setText(gap, ', ');
        li.appendChild(gap);
        var count = makeEl('span', 'mod-tag__count');
        Pinalert.setText(count, tag.count);
        li.appendChild(count);
      }
      list.appendChild(li);
    });
    return list.firstChild ? list : null;
  }

  // buildFacts is the quiet line under the evidence (quick 261127-kcd): the
  // type, the severity and the age in one line with at most one chip, then
  // the keep note on a report flags hid.
  function buildFacts(words, state, keepNote) {
    var facts = makeEl('div', 'mod-row__facts');
    var meta = makeEl('p', 'mod-row__meta');
    var line = makeEl('span', 'mod-row__facts-line');
    Pinalert.setText(line, words);
    meta.appendChild(line);
    if (state !== '') {
      var gap = makeEl('span', 'visually-hidden');
      Pinalert.setText(gap, ', ');
      meta.appendChild(gap);
      var chip = makeEl('span', 'mod-row__state');
      Pinalert.setText(chip, state);
      meta.appendChild(chip);
    }
    facts.appendChild(meta);
    if (keepNote) {
      var note = makeEl('p', 'mod-row__keep-note');
      Pinalert.setText(note, KEEP_NOTE);
      facts.appendChild(note);
    }
    return facts;
  }

  // reportFacts is "Flood · Critical · 41 min ago", with the Written line
  // last when the server sends one.
  function reportFacts(report) {
    var words = [Pinalert.categoryLabel(report.category)];
    var severity = severityWord(report.severity);
    if (severity !== '') {
      words.push(severity);
    }
    words.push(Pinalert.relativeTime(report.created_at));
    var written = Pinalert.writtenLine(report);
    if (written !== '') {
      words.push(written);
    }
    return words.join(CARD_JOINER);
  }

  // buildPartLabel is the small label over one part of an item (quick
  // 261202-mci), an h3 under the item's h2 name, with an id of its own.
  function buildPartLabel(id, words) {
    var label = makeEl('h3', 'mod-part__label');
    label.id = id;
    Pinalert.setText(label, words);
    return label;
  }

  // buildWhyPart is the Why it's here part of an item (quick 261202-mci):
  // its label, then one block per reason. It keeps the evidence class, so
  // the order of an item's groups is the one it was.
  function buildWhyPart(id, blocks) {
    var part = makeEl('div', 'mod-row__evidence mod-part');
    part.appendChild(buildPartLabel(id, PART_WHY_WORD));
    blocks.forEach(function (block) {
      part.appendChild(block);
    });
    return part;
  }

  // appendWhyLine adds one plain line to a reason's block (quick 261202-mci):
  // mod-why__line for the reason itself, mod-why__sub for a quiet fact.
  function appendWhyLine(block, className, words) {
    var line = makeEl('p', className);
    Pinalert.setText(line, words);
    block.appendChild(line);
  }

  // buildReasonCounts is each reason people gave on its own line with its
  // count (quick 261202-mci, in place of the reason chips): the words, a
  // hidden comma, then the count. A reason with no count shows its words
  // alone. A list with no reason answers null.
  function buildReasonCounts(name, reasons) {
    var list = makeEl('ul', 'mod-why__counts');
    list.setAttribute('role', 'list');
    list.setAttribute('aria-label', name);
    reasons.forEach(function (reason) {
      var li = makeEl('li', 'mod-why__count');
      var words = makeEl('span', '');
      Pinalert.setText(words, reason.words);
      li.appendChild(words);
      if (reason.count !== '') {
        var gap = makeEl('span', 'visually-hidden');
        Pinalert.setText(gap, ', ');
        li.appendChild(gap);
        var count = makeEl('span', 'mod-why__n');
        Pinalert.setText(count, reason.count);
        li.appendChild(count);
      }
      list.appendChild(li);
    });
    return list.firstChild ? list : null;
  }

  // buildScores is the check's evidence. Amended 2026-12-02 (owner, quick
  // 261202-mci: "i really cant tell ... why is it reported"): one plain line
  // in place of the bare Near the line tag. The built in word check says
  // "Word check: " and each word it found, with no number and no Show all
  // scores, or "may be rude" when the answer names none; any other model
  // says "Text check: " and its top scores with their numbers, then every
  // score under Show all scores.
  function buildScores(report) {
    var items = sortedScores(report.scores);
    var wordCheck = isWordCheck(report);
    var block = makeEl('div', 'mod-why');
    var found = [];
    items.forEach(function (item, at) {
      if (wordCheck && item.value > 0) {
        found.push(scoreWord(item.key));
      } else if (!wordCheck && at < TOP_SCORES) {
        found.push(scoreLine(item));
      }
    });
    appendWhyLine(block, 'mod-why__line', (wordCheck || items.length === 0 ? WORD_CHECK_LINE : TEXT_CHECK_LINE) +
      (found.length ? found.join(', ') : MAY_BE_RUDE_WORD));
    if (wordCheck || items.length === 0) {
      return block;
    }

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

  // buildFlags reads each reason's label and count, and nothing else: no
  // name, email or account of anyone who flagged (open item 12). Amended
  // 2026-11-26 (owner, quick 261126-w3y): the names of who flagged are drawn
  // apart, by appendPeopleLines in the who group, never next to a reason or a
  // note; this block still names nobody. Amended 2026-11-27 (owner, quick
  // 261127-kcd): each reason is a label with its count, and the total lives in
  // the Flagged by line. Amended 2026-12-02 (owner, quick 261202-mci): the
  // block says "Flagged by N people", then each reason on its own line with
  // its count, then the notes; still no name. A reason sent with no count
  // (an older comment answer) shows its words alone. Amended 2026-12-02
  // (owner, quick 261202-mci review): the reasons are drawn highest count
  // first, ties in the order sent (the box's order), so the main complaint
  // leads; a reason with no count counts as 0 and keeps its place.
  function buildFlags(report) {
    var flags = report.flags || {};
    var block = makeEl('div', 'mod-why');
    var total = toCount(flags.total);
    if (total > 0) {
      appendWhyLine(block, 'mod-why__line', FLAGGED_BY_PREFIX + plural(total, ' person', ' people'));
    }
    var tags = [];
    var reasons = Array.isArray(flags.reasons) ? flags.reasons : [];
    reasons.forEach(function (reason) {
      var label = reason && typeof reason.label === 'string' ? reason.label : '';
      if (label !== '' && reason.count === undefined) {
        tags.push({ words: label, count: '' });
        return;
      }
      var n = reason ? toCount(reason.count) : 0;
      if (label === '' || n < 1) {
        return;
      }
      tags.push({ words: label, count: String(n) });
    });
    tags = tags.map(function (tag, at) {
      return { tag: tag, at: at, n: tag.count === '' ? 0 : Number(tag.count) };
    }).sort(function (a, b) {
      return b.n - a.n || a.at - b.at;
    }).map(function (entry) {
      return entry.tag;
    });
    var list = buildReasonCounts(FLAG_REASONS_NAME, tags);
    if (list) {
      block.appendChild(list);
    }
    var notes = buildFlagNotes(flags.notes);
    if (notes) {
      block.appendChild(notes);
    }
    return block.firstChild ? block : null;
  }

  // buildFlagNotes lists the notes people wrote when they flagged (plan
  // 04-31), newest first, each with the reasons the same flag gave. The note
  // is the flagger's own text and reaches the page only through setText, so
  // it is never read as markup. Nothing names who wrote it. Amended
  // 2026-11-27 (owner, quick 261127-kcd): the list is named for a screen
  // reader and has no line above it, and it states its list role, which
  // Safari drops from a list with no bullets. Amended 2026-12-02 (owner,
  // quick 261202-mci review): each note is the quoted note alone; the
  // caption of its reasons (quick 261130-lqw) is dropped, since the reasons
  // are counted just above it in Why it's here.
  function buildFlagNotes(notes) {
    if (!Array.isArray(notes)) {
      return null;
    }
    var list = makeEl('ul', 'mod-flag-notes');
    list.setAttribute('role', 'list');
    list.setAttribute('aria-label', NOTES_NAME);
    notes.forEach(function (n) {
      if (!n || typeof n.note !== 'string' || n.note === '') {
        return;
      }
      var li = makeEl('li', 'mod-flag-note');
      var text = makeEl('p', 'mod-flag-note__text');
      Pinalert.setText(text, n.note);
      li.appendChild(text);
      list.appendChild(li);
    });
    if (!list.firstChild) {
      return null;
    }
    return list;
  }

  // buildUnfinished is the evidence of a report whose check has not finished:
  // two labels, Check not finished and how long it has waited. The chip says
  // whether it is hidden or showing meanwhile.
  // Amended 2026-12-02 (owner, quick 261202-mci): two plain lines, Word
  // check did not finish, then how long it has waited, quieter.
  function buildUnfinished(report) {
    var block = makeEl('div', 'mod-why');
    appendWhyLine(block, 'mod-why__line', CHECK_NOT_DONE_LINE);
    appendWhyLine(block, 'mod-why__sub', waitingLine(report.created_at));
    return block;
  }

  // buildWhy returns the evidence blocks of a row: its own list's block, or
  // for a found report one block per list it is in, in the order of LISTS.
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

  // reasonWord is the word of a known removal reason slug, for example
  // "False", and empty otherwise (quick 261118-rz6).
  function reasonWord(report) {
    var slug = typeof report.removed_reason === 'string' ? report.removed_reason : '';
    if (!Object.prototype.hasOwnProperty.call(REASON_WORDS, slug)) {
      return '';
    }
    return REASON_WORDS[slug];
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

  // postedByLine is "Posted by <name>" for the name the server sends, and
  // empty when it sends none (a report with no account behind it). Quick
  // 261126-w3y, moderators only.
  function postedByLine(name) {
    var shown = typeof name === 'string' ? name.trim() : '';
    return shown === '' ? '' : POSTED_BY_PREFIX + shown;
  }

  // flaggedByLine is "Flagged by a", "a and b", "a, b and c" or "a, b, c and
  // N more" from the names the server sends (newest flag first) and the open
  // flag total; empty when no name is shown. A total smaller than the names
  // is read as the number of names. Repeated placeholders stay, one each.
  function flaggedByLine(names, total) {
    var given = [];
    (Array.isArray(names) ? names : []).forEach(function (name) {
      if (typeof name === 'string' && name.trim() !== '') {
        given.push(name.trim());
      }
    });
    var shown = given.slice(0, FLAGGERS_SHOWN);
    if (shown.length === 0) {
      return '';
    }
    var more = Math.max(toCount(total), given.length) - shown.length;
    if (more > 0) {
      return FLAGGED_BY_PREFIX + shown.join(', ') + ' and ' + more + FLAGGERS_MORE_SUFFIX;
    }
    if (shown.length === 1) {
      return FLAGGED_BY_PREFIX + shown[0];
    }
    return FLAGGED_BY_PREFIX + shown.slice(0, -1).join(', ') + ' and ' + shown[shown.length - 1];
  }

  // appendPeopleLines adds the Posted by and Flagged by lines to the who group
  // of the one item view, as plain text. The cards never call it. Amended
  // 2026-11-27 (owner, quick 261127-kcd): the lines sit in the who group under
  // the item's words, and the names appear nowhere else on the item.
  function appendPeopleLines(holder, postedBy, flaggedBy, total) {
    [postedByLine(postedBy), flaggedByLine(flaggedBy, total)].forEach(function (words) {
      if (words === '') {
        return;
      }
      var line = makeEl('p', 'mod-row__people');
      Pinalert.setText(line, words);
      holder.appendChild(line);
    });
  }

  // buildReasonTag is the reason a report was removed as one label, or No
  // reason given when the server sends no known reason, the same words as
  // its card. Amended 2026-11-27 (owner, quick 261127-kcd review): the card
  // and the item now agree, and a found removed report shows it too.
  function buildReasonTag(report) {
    var word = reasonWord(report);
    return buildTags(REMOVED_WHY_NAME, [{ words: word === '' ? REMOVED_LINE : word }]);
  }

  // buildAnswerEvidence is the evidence of the asks and removed lists: the
  // reason as a label, and on an ask the author's note under its caption
  // (their own words, through setText only, naming nobody).
  function buildAnswerEvidence(report, list) {
    var blocks = [buildReasonTag(report)];
    if (list.key === 'asks' && typeof report.ask_note === 'string' && report.ask_note !== '') {
      var note = makeEl('div', 'mod-flag-note mod-row__ask-note');
      var caption = makeEl('p', 'mod-flag-note__reasons');
      Pinalert.setText(caption, ASK_NOTE_CAPTION);
      note.appendChild(caption);
      var words = makeEl('p', 'mod-flag-note__text');
      Pinalert.setText(words, report.ask_note);
      note.appendChild(words);
      blocks.push(note);
    }
    return blocks;
  }

  // ---- The message field (quick 261127-kn7) --------------------------------

  // messageLeft is how many code points are left of MESSAGE_MAX; it may go
  // below 0, as in the comment box.
  function messageLeft(words) {
    return MESSAGE_MAX - Array.from(String(words || '')).length;
  }

  // writeMessageCounter shows "N left" in the last MESSAGE_COUNTER_FROM and
  // hides it before; each of the three bands is spoken once through the
  // field's status line, again only after the words went back above it.
  // Amended 2026-12-01 (quick 261201-0nu): past the limit it reads "N too
  // many" in the warning look (the class mod-message__counter--over), a
  // fourth band spoken once on crossing, as comments.js writeCounter.
  function writeMessageCounter(field) {
    if (!field) {
      return;
    }
    var left = messageLeft(field.input.value);
    field.counter.hidden = left > MESSAGE_COUNTER_FROM;
    field.counter.className = left < MESSAGE_COUNTER_END ? 'mod-message__counter mod-message__counter--over' : 'mod-message__counter';
    if (left > MESSAGE_COUNTER_FROM) {
      Pinalert.setText(field.counter, '');
      field.band = Infinity;
      return;
    }
    var words = left < MESSAGE_COUNTER_END ? String(-left) + MESSAGE_OVER_WORDS : left + ' left';
    Pinalert.setText(field.counter, words);
    var band = left <= MESSAGE_COUNTER_OVER ? MESSAGE_COUNTER_OVER
      : (left <= MESSAGE_COUNTER_END ? MESSAGE_COUNTER_END : (left <= MESSAGE_COUNTER_NEAR ? MESSAGE_COUNTER_NEAR : MESSAGE_COUNTER_FROM));
    // Amended 2026-12-01 (quick 261201-0nu review fix): the status line is
    // emptied first, as comments.js speak(), so the same words crossed again
    // are spoken again.
    if (band < field.band) {
      Pinalert.setText(field.status, '');
      Pinalert.setText(field.status, words);
    }
    field.band = band;
  }

  // messageOf is the words of a field, '' without one.
  function messageOf(field) {
    return field && typeof field.input.value === 'string' ? field.input.value : '';
  }

  // setFieldBusy makes a field read only while its decision is on its way.
  function setFieldBusy(field, busy) {
    if (!field) {
      return;
    }
    field.input.readOnly = busy;
    if (busy) {
      field.input.setAttribute('readonly', '');
    } else {
      field.input.removeAttribute('readonly');
    }
  }

  // messageErrorOf is the server's line of a 400 or 422 on field message, ''
  // for any other answer.
  function messageErrorOf(res) {
    if (!res || (res.status !== 400 && res.status !== 422)) {
      return '';
    }
    var error = res.body && res.body.error;
    if (!error || error.field !== 'message' || typeof error.message !== 'string') {
      return '';
    }
    return error.message;
  }

  // withMessage adds the entry's message to a decision body only when it has
  // words after trimming, so an empty field sends exactly the old body.
  function withMessage(payload, entry) {
    var words = typeof entry.message === 'string' ? entry.message : '';
    if (words.trim() === '') {
      return payload;
    }
    payload = payload || {};
    payload.message = words;
    return payload;
  }

  // onRootInput updates the counter of the message field typed in.
  function onRootInput(evt) {
    var target = evt && evt.target;
    if (!target || typeof target.getAttribute !== 'function' || target.getAttribute('data-mod-message') === null) {
      return;
    }
    writeMessageCounter(messageFields[target.id]);
  }

  // buildAnswerParts adds the buttons of the asks and removed lists: Restore,
  // and Keep removed on an ask. Amended 2026-11-30 (owner, quick
  // 261130-vb9): no message field on the item; each button opens the
  // decision box.
  function buildAnswerParts(entry, report, list) {
    var actions = makeEl('div', 'mod-row__actions');
    entry.restoreBtn = makeButton('btn', 'restore', RESTORE_LABEL, 'Restore report ' + report.id);
    entry.restoreBtn.setAttribute('aria-haspopup', 'dialog');
    actions.appendChild(entry.restoreBtn);
    if (list.key === 'asks') {
      entry.keepRemovedBtn = makeButton('btn', 'keep-removed', KEEP_REMOVED_LABEL, 'Keep report ' + report.id + ' removed');
      entry.keepRemovedBtn.setAttribute('aria-haspopup', 'dialog');
      actions.appendChild(entry.keepRemovedBtn);
    }
    entry.actions = actions;
    entry.row.appendChild(actions);
  }

  // Amended 2026-11-27 (owner, quick 261127-kcd: "can you make the complain in
  // bold and that should be the first thing to be seen clearly and then who
  // reported it and who flagged"): the row is drawn in this order, which is
  // its order in the source too: the words in bold and the who group; the
  // evidence as labels and notes; one quiet line with at most one chip; the
  // buttons; the main page link. Its name is kept on the entry, and drawItem
  // puts it in the top row.
  // Amended 2026-11-30 (owner, quick 261130-klk: "can you make the view the
  // map option more significant like a real option so i can look at it
  // easily"): the facts line, then the map button for a report the public can
  // see, then the message field and the buttons. Amended 2026-12-01 (owner,
  // quick 261201-mbu): the map button moved up, under the words.
  // Amended 2026-11-27 (owner, quick 261127-kn7): with opts.history (a
  // History decision) the row is drawn as a found report under the slug
  // history, with the decision after the facts and one button that follows the
  // report's state now: Restore when it is removed, else Remove report.
  function buildRow(report, listKey, lists, opts) {
    var history = opts && opts.history ? opts.history : null;
    var list = history ? null : listByKey(listKey);
    var slug = history ? 'history' : (list ? list.slug : 'find');
    var isFind = slug === 'find' || history !== null;
    var answers = !!(list && list.answers);
    var key = slug + ':' + report.id;

    // Amended 2026-11-25 (quick 261125-mds): a row is drawn only in the one
    // item view now, never in a list, so it is always a group.
    var row = document.createElement('div');
    row.className = 'mod-row';
    row.setAttribute('role', 'group');
    row.setAttribute('data-mod-key', key);
    row.setAttribute('aria-labelledby', 'mod-' + slug + '-' + report.id + '-name');

    var entry = {
      id: report.id,
      slug: slug,
      listKey: listKey,
      lists: lists || [],
      row: row,
      name: buildName('mod-' + slug + '-' + report.id + '-name', 'Report ' + report.id),
      actions: null,
      keepBtn: null,
      removeBtn: null,
      restoreBtn: null,
      keepRemovedBtn: null,
      // Quick 261127-kn7: the words sent with the decision on its way, typed
      // in a box since quick 261130-vb9.
      message: '',
      error: null,
      busy: false,
      // Quick 261124-v8n: the newest decision id the server sent, sent back
      // with the next decision; null from an older answer without it.
      lastAction: typeof report.last_action_id === 'number' ? report.last_action_id : null
    };
    entries[key] = entry;
    var decides = !answers && report.moderation !== 'removed';
    var hasKeep = decides && history === null && (!isFind || entry.lists.length > 0);
    entry.history = history;

    // Quick 261126-vx7: the open part, so the check list sends check, not its
    // slug auto, and a Find result sends find. Amended 2026-12-01 (owner,
    // quick 261201-mbu: "can we move that view on the map to somewhere up?"):
    // the map button sits right under the words, before who.
    var href = mainPageHref(report, history ? 'history' : (list ? list.part : 'find'));
    var lead = makeEl('div', 'mod-row__lead');
    var text = makeEl('p', 'mod-row__text');
    Pinalert.setText(text, report.description);
    lead.appendChild(text);
    appendMapButton(lead, href, report);
    var who = makeEl('div', 'mod-row__who');
    appendPeopleLines(who, report.posted_by, report.flagged_by, (report.flags || {}).total);
    // Quick 261124-v8n (owner 2026-11-24, more than one moderator): a past
    // decision says who made it, on the Review asks and Removed lists and the
    // Find a report result. Only this screen shows it.
    var decided = decidedLine(report);
    if (decided !== '' && (isFind || answers)) {
      var decidedEl = makeEl('p', 'mod-row__by');
      Pinalert.setText(decidedEl, decided);
      who.appendChild(decidedEl);
    }
    if (who.firstChild) {
      lead.appendChild(who);
    }
    row.appendChild(lead);

    // Amended 2026-12-02 (owner, quick 261202-mci): the reasons of a list
    // that decides go in the labelled Why it's here part; Asked to look
    // again, Removed and History keep their own facts with no label.
    var why = answers ? [] : buildWhy(listKey, report, entry.lists);
    var evidence = why.length ? buildWhyPart('mod-' + slug + '-' + report.id + '-why', why) : makeEl('div', 'mod-row__evidence');
    var blocks = answers ? buildAnswerEvidence(report, list) : [];
    // Amended 2026-11-27 (owner, quick 261127-kcd review): a found removed
    // report shows why it was removed, as the Removed list's item does.
    if (isFind && report.moderation === 'removed') {
      blocks.push(buildReasonTag(report));
    }
    blocks.forEach(function (block) {
      evidence.appendChild(block);
    });
    if (evidence.firstChild) {
      row.appendChild(evidence);
    }

    row.appendChild(buildFacts(reportFacts(report), stateWord(report), hasKeep && report.moderation === 'review'));

    if (history) {
      row.appendChild(buildHistoryDecision(history));
    }

    // Amended 2026-11-30 (owner, quick 261130-vb9): no message field on the
    // item; every button opens a box (the decision box, or Why remove?).
    if (history && report.moderation === 'removed') {
      var restoreActions = makeEl('div', 'mod-row__actions');
      entry.restoreBtn = makeButton('btn', 'restore', RESTORE_LABEL, 'Restore report ' + report.id);
      entry.restoreBtn.setAttribute('aria-haspopup', 'dialog');
      restoreActions.appendChild(entry.restoreBtn);
      entry.actions = restoreActions;
      row.appendChild(restoreActions);
    } else     if (answers) {
      buildAnswerParts(entry, report, list);
    } else if (decides) {
      var actions = makeEl('div', 'mod-row__actions');
      if (hasKeep) {
        entry.keepBtn = makeButton('btn', 'keep', KEEP_LABEL, 'Keep report ' + report.id);
        entry.keepBtn.setAttribute('aria-haspopup', 'dialog');
        actions.appendChild(entry.keepBtn);
      }
      entry.removeBtn = makeButton('btn', 'remove', REMOVE_LABEL, 'Remove report ' + report.id);
      entry.removeBtn.setAttribute('aria-haspopup', 'dialog');
      actions.appendChild(entry.removeBtn);
      entry.actions = actions;
      row.appendChild(actions);
    }

    return entry;
  }

  // ---- The cards of a list (quick 261125-mds) ------------------------------

  // viewHref is the one place an address of this screen is built: a word of
  // the closed PARTS list and, for one item, a whole number. It is relative
  // (?part=...), so it keeps the page's own path, and anything else gives the
  // bare page.
  //
  // Quick 261201-mmp: map true on a list part adds show=map, so a reload, and
  // Back from an item opened on the map, keep the map. A card's own link
  // never carries it.
  function viewHref(part, item, map) {
    if (PARTS.indexOf(part) === -1) {
      return window.location.pathname;
    }
    // Quick 261127-kn7: History carries the day shown, when it is a whole day.
    if (part === 'history') {
      return '?part=history' + (isDay(historyDay) ? '&day=' + historyDay : '') + (isReportId(item) ? '&item=' + item : '');
    }
    var show = map === true && LIST_PARTS.indexOf(part) !== -1 ? '&show=' + SHOW_MAP_PARAM : '';
    return '?part=' + part + show + (isReportId(item) ? '&item=' + item : '');
  }

  function severityWord(severity) {
    if (Object.prototype.hasOwnProperty.call(Pinalert.SEVERITY_WORDS, severity)) {
      return Pinalert.SEVERITY_WORDS[severity];
    }
    return '';
  }

  function plural(n, one, many) {
    return n + (n === 1 ? one : many);
  }

  // topReason is the label of the reason flagged most often, the first one on
  // a tie, or empty.
  function topReason(reasons) {
    var best = '';
    var most = 0;
    (Array.isArray(reasons) ? reasons : []).forEach(function (reason) {
      var label = reason && typeof reason.label === 'string' ? reason.label : '';
      var n = reason ? toCount(reason.count) : 0;
      if (label !== '' && n > most) {
        best = label;
        most = n;
      }
    });
    return best;
  }

  // waitingLine is how long a report has waited for the text check, from the
  // shared relative time words without their ago.
  function waitingLine(iso) {
    var ago = Pinalert.relativeTime(iso);
    var at = ago.lastIndexOf(' ago');
    if (at <= 0) {
      return WAITING_SHORT;
    }
    return WAITING_PREFIX + ago.slice(0, at);
  }

  // signalLine is the one fact that put a report in this list, the third line
  // of its card. Amended 2026-11-27 (owner, quick 261127-kcd): the built in
  // word check's card names the word it found, for example "Swearing", with
  // no number. Amended 2026-11-27 (owner, quick 261127-kcd review: cards hold
  // no names): a removed card shows only the reason; the moderator's name
  // (quick 261124-v8n) is in the item's "Removed by" line.
  function signalLine(list, report) {
    if (list.key === 'flagged') {
      var flags = report.flags || {};
      var line = plural(toCount(flags.total), ' flag', ' flags');
      var top = topReason(flags.reasons);
      return top === '' ? line : line + CARD_JOINER + MOSTLY_PREFIX + top;
    }
    if (list.key === 'review') {
      var scores = sortedScores(report.scores);
      if (scores.length === 0) {
        return '';
      }
      return isWordCheck(report) ? scoreWord(scores[0].key) : scoreLine(scores[0]);
    }
    if (list.key === 'pending') {
      return waitingLine(report.created_at);
    }
    if (list.key === 'asks') {
      return ASKED_LINE;
    }
    var slug = typeof report.removed_reason === 'string' ? report.removed_reason : '';
    return Object.prototype.hasOwnProperty.call(REASON_WORDS, slug) ? REASON_WORDS[slug] : REMOVED_LINE;
  }

  // hiddenFromPublic is true for a report flags hid until a moderator acts and
  // for one held while the check waits.
  function hiddenFromPublic(report) {
    return report.moderation === 'review' || (report.moderation === 'pending' && report.serious !== true);
  }

  // buildCard draws one card: a link to the item with three lines (the type
  // with its icon, the severity and the age; the text, cut to two lines by the
  // stylesheet; the signal) and a chevron. A card holds no button. It answers
  // the list item and the text line, which the caller fills. Amended
  // 2026-11-25 (review of quick 261125-mds): the age is its own span that
  // never breaks inside, so line 1 wraps only between its parts, and the
  // Hidden mark sits on line 3 beside the signal, where the plan places it,
  // so it no longer squeezes line 1 on a phone.
  function buildCard(part, id, category, metaWords, age, hidden, signal) {
    var li = makeEl('li', 'mod-cards__item');
    var link = makeEl('a', 'mod-card');
    link.setAttribute('href', viewHref(part, id));
    link.setAttribute('data-mod-item', String(id));
    var body = makeEl('span', 'mod-card__body');
    var top = makeEl('span', 'mod-card__top');
    var icon = makeEl('span', Pinalert.iconClass(category) + ' mod-card__icon');
    icon.setAttribute('aria-hidden', 'true');
    top.appendChild(icon);
    var meta = makeEl('span', 'mod-card__meta');
    Pinalert.setText(meta, metaWords.join(CARD_JOINER) + (age !== '' ? CARD_JOINER : ''));
    if (age !== '') {
      var ageEl = makeEl('span', 'mod-card__age');
      Pinalert.setText(ageEl, age);
      meta.appendChild(ageEl);
    }
    top.appendChild(meta);
    body.appendChild(top);
    var words = makeEl('span', 'mod-card__text');
    body.appendChild(words);
    if (signal !== '' || hidden) {
      var foot = makeEl('span', 'mod-card__foot');
      if (signal !== '') {
        var signalEl = makeEl('span', 'mod-card__signal');
        Pinalert.setText(signalEl, signal);
        foot.appendChild(signalEl);
      }
      if (hidden) {
        var mark = makeEl('span', 'mod-row__state mod-card__mark');
        Pinalert.setText(mark, HIDDEN_MARK);
        foot.appendChild(mark);
      }
      body.appendChild(foot);
    }
    link.appendChild(body);
    var chevron = makeEl('span', 'mod-chevron');
    chevron.setAttribute('aria-hidden', 'true');
    link.appendChild(chevron);
    li.appendChild(link);
    // Quick 261127-kn7: the link too, so a History card can be extended.
    return { item: li, text: words, link: link };
  }

  function buildReportCard(list, report) {
    var meta = [Pinalert.categoryLabel(report.category)];
    var severity = severityWord(report.severity);
    if (severity !== '') {
      meta.push(severity);
    }
    var age = Pinalert.relativeTime(report.created_at);
    var card = buildCard(list.part, report.id, report.category, meta, age, hiddenFromPublic(report), signalLine(list, report));
    Pinalert.setText(card.text, report.description);
    return card.item;
  }

  // Amended 2026-12-08 (owner: "yeah which filters stuff and helps us finds
  // reports easily"): the cards are the items the part's reason filter shows
  // (itemsOf), after the filter row is set from the list.
  // Amended 2026-12-08 (owner: "it should have a dropdown for comments and
  // reports"): Removed draws the cards of the list its Show select picks.
  function renderList(list) {
    renderFilter(list.part);
    var listEl = sections[list.key].list;
    clearChildren(listEl);
    var ofComments = list.key === 'removed' && showsRemovedComments();
    itemsOf(list.part).forEach(function (item) {
      listEl.appendChild(ofComments ? buildRemovedCommentCard(item) : buildReportCard(list, item));
    });
  }

  // showsRemovedComments is true while Removed shows its comments (owner
  // 2026-12-08).
  function showsRemovedComments() {
    return removedUi !== null && removedOf === 'comments';
  }

  // setRemovedOf picks the list Removed shows and draws the part again: the
  // select, the cards, the heading count and the empty lines (owner
  // 2026-12-08). The caller draws the view.
  function setRemovedOf(value) {
    removedOf = value;
    removedUi.select.value = value;
    var list = listByKey('removed');
    if (list) {
      renderList(list);
    }
    renderCounts();
    renderEmpties();
  }

  // onRemovedOf answers the Show select of Removed (owner 2026-12-08). Only
  // its two values count; anything else puts the select back. The part on
  // screen is drawn again with focus kept on the select, and so is its map
  // when shown.
  function onRemovedOf() {
    var value = removedUi.select.value;
    if (REMOVED_OF.indexOf(value) === -1) {
      removedUi.select.value = removedOf;
      return;
    }
    if (value === removedOf) {
      return;
    }
    setRemovedOf(value);
    if (current.part === 'removed' && current.item === null) {
      render('removed', null, { focus: 'keep' });
    }
  }

  // filterOf is the filter row of a part, or null for a part without one.
  function filterOf(part) {
    return Object.prototype.hasOwnProperty.call(filterUi, part) ? filterUi[part] : null;
  }

  // chosenReason is the reason picked in a part's filter row, '' for All and
  // for a part without one (owner 2026-12-08).
  function chosenReason(part) {
    return filterOf(part) ? reasonFilter[part] : '';
  }

  // reasonsOf is the reasons of an item's open flags that the filter offers,
  // each once with its label: a report's flags.reasons and a comment's
  // flag_counts, [{reason, label, count}] in both, counting only a reason
  // with a label and a count of 1 or more, as buildFlags draws them. The
  // server sends open flags only, so a dismissed flag never counts (owner
  // 2026-12-08).
  function reasonsOf(part, item) {
    var reasons = part === 'comments' ? item.flag_counts : (item.flags || {}).reasons;
    var found = [];
    (Array.isArray(reasons) ? reasons : []).forEach(function (reason) {
      var key = reason && typeof reason.reason === 'string' ? reason.reason : '';
      var words = reason && typeof reason.label === 'string' ? reason.label : '';
      var seen = found.some(function (r) {
        return r.key === key;
      });
      if (FILTER_REASONS.indexOf(key) !== -1 && words !== '' && toCount(reason.count) > 0 && !seen) {
        found.push({ key: key, words: words });
      }
    });
    return found;
  }

  // carries is true when an item's open flags give the reason key.
  function carries(part, item, key) {
    return reasonsOf(part, item).some(function (r) {
      return r.key === key;
    });
  }

  // buildFilterButton is one button of the filter row: a real toggle button
  // whose words are the reason, then, for a reason, a comma for a screen
  // reader and the number of items that carry it in its own span, as the
  // menu counts are drawn. key is '' for All.
  function buildFilterButton(key, words, n) {
    var button = makeEl('button', 'btn mod-filter__btn');
    button.setAttribute('type', 'button');
    button.setAttribute('data-mod-filter', key);
    var label = makeEl('span', 'mod-filter__words');
    Pinalert.setText(label, words);
    button.appendChild(label);
    if (key !== '') {
      var comma = makeEl('span', 'visually-hidden');
      Pinalert.setText(comma, ', ');
      button.appendChild(comma);
      var count = makeEl('span', 'mod-filter__count');
      Pinalert.setText(count, String(n));
      button.appendChild(count);
    }
    return button;
  }

  // renderFilter sets a part's filter row from its loaded items (owner
  // 2026-12-08): All, then each reason at least one item carries, with how
  // many carry it, and no row when none does. A picked reason no item
  // carries any more falls back to All. The buttons are built again only
  // when the reasons or their counts changed, so a press keeps its button;
  // when they are built again while one had focus, the button of the same
  // reason, else All, takes it. The line under the list shows only when the
  // picked reason leaves nothing.
  function renderFilter(part) {
    var ui = filterOf(part);
    if (!ui) {
      return;
    }
    // counts and words are kept by slug; each slug is one of FILTER_REASONS.
    var counts = {};
    var words = {};
    allItemsOf(part).forEach(function (item) {
      reasonsOf(part, item).forEach(function (r) {
        counts[r.key] = (counts[r.key] || 0) + 1;
        if (!words[r.key]) {
          words[r.key] = r.words;
        }
      });
    });
    if (reasonFilter[part] !== '' && !counts[reasonFilter[part]]) {
      reasonFilter[part] = '';
    }
    var offered = FILTER_REASONS.filter(function (key) {
      return counts[key] > 0;
    }).map(function (key) {
      return { key: key, words: words[key] };
    });
    var sig = offered.map(function (r) {
      return r.key + ':' + counts[r.key] + ':' + r.words;
    }).join(',');
    if (sig !== ui.sig) {
      var active = document.activeElement;
      var had = active && active.parentNode === ui.row ? active.getAttribute('data-mod-filter') : null;
      clearChildren(ui.row);
      if (offered.length > 0) {
        ui.row.appendChild(buildFilterButton('', FILTER_ALL_WORD, 0));
        offered.forEach(function (r) {
          ui.row.appendChild(buildFilterButton(r.key, r.words, counts[r.key]));
        });
      }
      ui.sig = sig;
      if (had !== null && ui.row.firstChild) {
        var again = ui.row.firstChild;
        Array.prototype.forEach.call(ui.row.children, function (button) {
          if (button.getAttribute('data-mod-filter') === had) {
            again = button;
          }
        });
        again.focus();
      }
    }
    ui.row.hidden = offered.length === 0;
    Array.prototype.forEach.call(ui.row.children, function (button) {
      button.setAttribute('aria-pressed', button.getAttribute('data-mod-filter') === reasonFilter[part] ? 'true' : 'false');
    });
    ui.none.hidden = reasonFilter[part] === '' || itemsOf(part).length > 0;
  }

  // redrawPart draws a filtered part's cards again, with its filter row.
  function redrawPart(part) {
    if (part === 'comments') {
      renderCommentCards();
      return;
    }
    var list = partList(part);
    if (list) {
      renderList(list);
    }
  }

  // onFilterButton picks a reason, or All, in the part on screen (owner
  // 2026-12-08). Pressing the picked reason again shows every item, as All
  // does. The list is drawn again and so is the part's map when it is shown;
  // its pins are the items the filter shows.
  function onFilterButton(button) {
    var view = button.closest('[data-mod-view-part]');
    var part = view ? view.getAttribute('data-mod-view-part') : '';
    var key = button.getAttribute('data-mod-filter');
    var known = key === '' || FILTER_REASONS.indexOf(key) !== -1;
    if (!filterOf(part) || !known || current.part !== part || current.item !== null) {
      return;
    }
    reasonFilter[part] = key === reasonFilter[part] ? '' : key;
    redrawPart(part);
    if (mapPart === part) {
      renderMap('part', part);
    }
  }

  // filterRanOut is true when the reason picked before a decision was its
  // last item, so the filter fell back to All (owner 2026-12-08): the view
  // goes back to the list rather than open an item of another reason.
  function filterRanOut(part, reason) {
    return typeof reason === 'string' && reason !== '' && chosenReason(part) !== reason;
  }

  // setMenuCount writes a count beside a menu label, shown only above 0. A
  // comma for a screen reader sits before the number, so the row reads as
  // "Flagged by people, 5".
  function setMenuCount(part, n) {
    var el = menuCounts[part];
    if (!el) {
      return;
    }
    if (!el.firstChild) {
      var comma = makeEl('span', 'visually-hidden');
      Pinalert.setText(comma, ', ');
      el.appendChild(comma);
      el.appendChild(makeEl('span', 'mod-menu__number'));
    }
    Pinalert.setText(el.children[1], n > 0 ? String(n) : '');
    el.hidden = n < 1;
  }

  // Amended 2026-12-08 (owner): the heading of Removed counts the list its
  // select picks, and its menu row counts reports and comments together.
  function renderCounts() {
    LISTS.forEach(function (list) {
      var heading = counts[list.key];
      var menu = counts[list.key];
      if (list.key === 'removed' && removedUi) {
        heading = showsRemovedComments() ? removedCommentTotal : counts.removed;
        menu = counts.removed + removedCommentTotal;
      }
      Pinalert.setText(sections[list.key].count, '(' + heading + ')');
      setMenuCount(list.part, menu);
    });
  }

  // capNote says when a list shows fewer items than there are: the server
  // sends at most its cap. shown 0 hides the note. Amended 2026-11-25 (review
  // of quick 261125-mds): a list whose loaded items were all decided while
  // the server still counts more says how many are left to load (more above
  // 0), in place of its empty line.
  function capNote(holder, after, shown, more) {
    if (!holder.cap) {
      holder.cap = makeEl('p', 'mod-cap');
      after.parentNode.insertBefore(holder.cap, after.nextSibling);
    }
    var text = '';
    if (shown > 0) {
      text = 'Showing the first ' + shown + '.';
    } else if (more > 0) {
      text = more + ' more. Refresh lists to see them.';
    }
    Pinalert.setText(holder.cap, text);
    holder.cap.hidden = text === '';
  }

  // moreOnServer is true when the server counts more items in a list part
  // than are loaded. The comments queue sends no count of its own, so it
  // answers false there.
  function moreOnServer(part) {
    var list = partList(part);
    if (!list) {
      return false;
    }
    if (list.key === 'removed' && showsRemovedComments()) {
      return removedCommentTotal > removedComments.length;
    }
    var loaded = listData[list.key].length;
    return counts[list.key] > loaded;
  }

  // Amended 2026-12-08 (owner): while Removed shows its comments, their own
  // empty line and cap note stand in for the reports' ones.
  function renderEmpties() {
    LISTS.forEach(function (list) {
      var section = sections[list.key];
      var shown = listData[list.key].length;
      var total = counts[list.key];
      if (list.key === 'removed' && removedUi) {
        var ofComments = showsRemovedComments();
        var loaded = removedComments.length;
        removedUi.none.hidden = !ofComments || section.list.firstChild !== null || removedCommentTotal > 0;
        capNote(removedUi, removedUi.none,
          ofComments && (loaded < removedCommentTotal || loaded >= REPORT_LIST_CAP) ? loaded : 0,
          ofComments && loaded === 0 ? removedCommentTotal : 0);
        if (ofComments) {
          section.empty.hidden = true;
          capNote(section, section.empty, 0, 0);
          return;
        }
      }
      section.empty.hidden = section.list.firstChild !== null || total > 0;
      capNote(section, section.empty, shown < total || shown >= REPORT_LIST_CAP ? shown : 0, shown === 0 ? total : 0);
    });
  }

  function applyQueue(data) {
    LISTS.forEach(function (list) {
      counts[list.key] = toCount(data.counts && data.counts[list.key]);
    });
    membership = {};
    LISTS.forEach(function (list) {
      var reports = Array.isArray(data[list.key]) ? data[list.key] : [];
      listData[list.key] = reports.filter(function (report) {
        return !!report && isReportId(report.id);
      });
      renderList(list);
      listData[list.key].forEach(function (report) {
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
    // both loads together. Amended 2026-11-25 (quick 261125-mds): when both
    // are in, the view on screen is drawn again from the new lists.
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
      listsLoaded = true;
      settleView();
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

  // renderFindResult keeps the found report for the one item view and leaves
  // "Found report N." in the Find view. It answers whether there was a report.
  function renderFindResult(report, lists) {
    if (!report || !isReportId(report.id)) {
      showFindMessage(FIND_FAILED_MESSAGE, 'error');
      return false;
    }
    var kept = [];
    (Array.isArray(lists) ? lists : []).forEach(function (key) {
      if (listByKey(key) && kept.indexOf(key) === -1) {
        kept.push(key);
      }
    });
    findState = { id: report.id, lists: kept, report: report };
    clearChildren(findResult);
    var status = makeEl('p', 'mod-find__status');
    Pinalert.setText(status, foundMessage(report.id));
    findResult.appendChild(status);
    return true;
  }

  function finishFind() {
    finding = false;
    var submit = findForm.querySelector('button[type="submit"]');
    if (submit) {
      submit.removeAttribute('aria-disabled');
    }
  }

  // findReport looks one report up and opens it in the one item view: pushed
  // from the form, replaced after Already handled, and drawn in place on a
  // reload. A failure stays on the Find view with its line.
  function findReport(id, how) {
    finding = true;
    var submit = findForm.querySelector('button[type="submit"]');
    if (submit) {
      submit.setAttribute('aria-disabled', 'true');
    }
    var leaveItem = function () {
      if (readAddress().item !== null) {
        go('find', null, 'replace', 'keep');
      }
    };
    return apiRequest('GET', '/api/moderation/reports/' + id, REQUEST_TIMEOUT_MS).then(function (res) {
      if (res.ok && res.body && res.body.report) {
        if (renderFindResult(res.body.report, res.body.lists)) {
          go('find', findState.id, how, 'heading');
        } else {
          leaveItem();
        }
      } else if (res.status === 404) {
        showFindMessage(notFoundMessage(id), 'note');
        leaveItem();
      } else {
        showFindMessage(FIND_FAILED_MESSAGE, 'error');
        leaveItem();
      }
    }, function () {
      showFindMessage(FIND_OFFLINE_MESSAGE, 'error');
      leaveItem();
    }).then(finishFind);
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
    findReport(id, 'push');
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
    // Quick 261130-vb9 (owner, 2026-11-30: "yes it should have a written"):
    // Other makes the message required; any other pick, or none, makes it
    // optional again, and a pick hides the box's line.
    if (removeBox.field) {
      var other = removeBox.reason === 'other';
      var label = removeBox.field.el.querySelector('label');
      if (label) {
        Pinalert.setText(label, other ? MESSAGE_NEEDED_LABEL : MESSAGE_LABEL);
      }
      if (other) {
        removeBox.field.input.setAttribute('aria-required', 'true');
      } else {
        removeBox.field.input.removeAttribute('aria-required');
      }
    }
    if (removeBox.error) {
      removeBox.error.hidden = true;
    }
  }

  // showBox opens a box with an empty field and no error line; the title
  // takes the first focus, so no button looks chosen. Amended 2026-11-30
  // (owner, quick 261130-vb9): no item has a field, so nothing is copied in.
  function showBox(box) {
    if (box.field) {
      box.field.input.value = '';
      box.field.band = Infinity;
      writeMessageCounter(box.field);
    }
    if (box.error) {
      box.error.hidden = true;
    }
    if (typeof box.box.showModal === 'function') {
      box.box.showModal();
    } else {
      box.box.setAttribute('open', '');
    }
    box.title.focus();
  }

  // openRemoveConfirm opens the box for the row whose Remove report was
  // pressed, with no reason picked.
  function openRemoveConfirm(entry) {
    if (!removeBox || removeBox.sending) {
      return;
    }
    removeBox.entry = entry;
    setRemoveReason('');
    showBox(removeBox);
  }

  // openDecideConfirm opens the decision box for Keep report, Restore, Keep
  // removed or Keep comment (quick 261130-vb9): its title names the decision
  // and its button carries the decision's words. Nothing is sent yet.
  function openDecideConfirm(entry, action) {
    if (!decideBox || decideBox.sending) {
      return;
    }
    var key = entry.comment ? 'comment-' + action : action;
    if (!Object.prototype.hasOwnProperty.call(DECIDE_TITLES, key)) {
      return;
    }
    decideBox.entry = entry;
    decideBox.action = action;
    // Owner 2026-12-08: a removed comment's Restore reads Restore, as a
    // removed report's does.
    decideBox.goWords = action === 'restore' ? RESTORE_LABEL : (entry.comment ? COMMENT_KEEP_LABEL :
      (action === 'keep-removed' ? KEEP_REMOVED_LABEL : KEEP_LABEL));
    Pinalert.setText(decideBox.title, DECIDE_TITLES[key]);
    Pinalert.setText(decideBox.go, decideBox.goWords);
    showBox(decideBox);
  }

  // closeBox closes a box. With returnFocus, focus goes back to the button
  // that opened it.
  function closeBox(box, returnFocus) {
    var entry = box.entry;
    box.entry = null;
    if (typeof box.box.close === 'function') {
      if (box.box.open) {
        box.box.close();
      }
    } else {
      box.box.removeAttribute('open');
    }
    var starter = null;
    if (entry) {
      // Owner 2026-12-08: starterOf also gives a comment's Keep comment or,
      // on a removed comment, its Restore.
      starter = box === removeBox ? entry.removeBtn : starterOf(entry, box.action);
    }
    if (returnFocus && starter && starter.parentNode) {
      starter.focus();
    }
  }

  // cancelBox is Cancel and Escape: the box closes with focus back on the
  // button that opened it, and its words are dropped (quick 261130-vb9).
  function cancelBox(box) {
    closeBox(box, true);
  }

  // setBoxBusy holds a box while its decision is on its way (quick
  // 261127-kn7): its button reads Sending, the box's buttons are off and its
  // field is read only. aria-disabled does not stop a click, so the box's
  // click and cancel handlers check box.sending too.
  function setBoxBusy(box, entry) {
    box.sending = entry;
    var busy = entry !== null;
    box.reasons.concat([box.cancel]).forEach(function (button) {
      if (busy) {
        button.setAttribute('aria-disabled', 'true');
      } else {
        button.removeAttribute('aria-disabled');
      }
    });
    if (busy) {
      box.go.setAttribute('aria-disabled', 'true');
      Pinalert.setText(box.go, SENDING_LABEL);
    } else {
      Pinalert.setText(box.go, box.goWords);
      setButtonOff(box.go, box === removeBox && box.reason === '');
    }
    setFieldBusy(box.field, busy);
  }

  // showBoxError shows a line in a box and puts focus on target.
  function showBoxError(box, words, target) {
    Pinalert.setText(box.error, words);
    box.error.hidden = false;
    if (target) {
      target.focus();
    }
  }

  // boxOf is the box a decision of entry was sent from, or null.
  function boxOf(entry) {
    if (removeBox && removeBox.sending === entry) {
      return removeBox;
    }
    if (decideBox && decideBox.sending === entry) {
      return decideBox;
    }
    return null;
  }

  // confirmDecide sends the decision of the decision box with its message;
  // the box stays open, busy, until the answer (quick 261130-vb9).
  function confirmDecide() {
    var entry = decideBox.entry;
    if (!entry || entry.busy || decideBox.sending) {
      return;
    }
    entry.message = messageOf(decideBox.field);
    setBoxBusy(decideBox, entry);
    if (entry.comment) {
      // Keep comment, or Restore on a removed comment (owner 2026-12-08).
      sendCommentAction(entry, decideBox.action);
      return;
    }
    sendAction(entry, decideBox.action);
  }

  // onDecideBoxClick answers the decision box's Cancel and its button; any
  // other press, and every press while its decision is on its way, does
  // nothing.
  function onDecideBoxClick(target) {
    if (decideBox.sending) {
      return;
    }
    var boxButton = target.closest('[data-mod-decide-box]');
    if (!boxButton) {
      return;
    }
    if (boxButton.getAttribute('data-mod-decide-box') === 'cancel') {
      cancelBox(decideBox);
    } else {
      confirmDecide();
    }
  }

  // onDecideBoxCancel is the browser's cancel event (Escape) on the decision
  // box: the same as Cancel; nothing while its decision is on its way.
  function onDecideBoxCancel(evt) {
    evt.preventDefault();
    if (decideBox.sending) {
      return;
    }
    cancelBox(decideBox);
  }

  // confirmRemove sends the Remove of the row that opened the box with the
  // picked reason. Without a reason it does nothing: Remove is off. Amended
  // 2026-11-27 (owner, quick 261127-kn7): it sends the box's message and the
  // box stays open, busy, until the answer (sendAction closes it).
  // Amended 2026-11-27 (owner, quick 261127-qub: "multiple choice of why i
  // removed that"): a comment's Remove comment opens this box too, and its
  // Remove sends the comment remove with the reason (sendCommentAction).
  function confirmRemove() {
    var entry = removeBox.entry;
    var reason = removeBox.reason;
    if (!entry || reason === '' || entry.busy || removeBox.sending) {
      return;
    }
    entry.message = messageOf(removeBox.field);
    // Quick 261130-vb9: Other with no visible character sends nothing and says
    // so under the field, with focus there (the server answers the same).
    if (reason === 'other' && !MESSAGE_WORDS.test(entry.message)) {
      if (removeBox.error && removeBox.field) {
        showBoxError(removeBox, MESSAGE_NEEDED_MESSAGE, removeBox.field.input);
      }
      return;
    }
    setBoxBusy(removeBox, entry);
    if (entry.comment) {
      sendCommentAction(entry, 'remove', reason);
      return;
    }
    sendAction(entry, 'remove', reason);
  }

  // onRemoveBoxClick answers the box's own buttons: a reason, Cancel and
  // Remove. A press anywhere else in the box does nothing, and so does every
  // press while its Remove is on its way (quick 261127-kn7).
  function onRemoveBoxClick(target) {
    if (removeBox.sending) {
      return;
    }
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
      cancelBox(removeBox);
    } else {
      confirmRemove();
    }
  }

  // onRemoveBoxKeydown moves the pick with the arrow keys, as in any radio
  // group, and wraps at the ends.
  function onRemoveBoxKeydown(evt) {
    if (removeBox.sending) {
      return;
    }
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
  // Cancel, so focus goes back to the row's Remove report. While the box's
  // Remove is on its way it does nothing (quick 261127-kn7).
  function onRemoveBoxCancel(evt) {
    evt.preventDefault();
    if (removeBox.sending) {
      return;
    }
    cancelBox(removeBox);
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

  // Amended 2026-11-27 (quick 261127-kn7 review): the line goes after the
  // buttons each time it is shown, and messageRefused then moves it under the
  // message field (placeRowError), so a refused message is said next to the
  // field that gets focus.
  function showRowError(entry, message) {
    if (!entry.error) {
      entry.error = document.createElement('p');
      entry.error.className = 'inline-error mod-row__error';
      entry.error.setAttribute('role', 'alert');
    }
    var after = entry.actions;
    placeRowError(entry, after && after.parentNode === entry.row ? after : null);
    Pinalert.setText(entry.error, message);
    entry.error.hidden = false;
  }

  // placeRowError puts an item's line right after one of its parts, or last
  // in the item without one.
  function placeRowError(entry, after) {
    if (after && after.parentNode) {
      after.parentNode.insertBefore(entry.error, after.nextSibling);
    } else {
      entry.row.appendChild(entry.error);
    }
  }

  // dropReport lowers the count of each list that held the report, once per
  // list, with a floor of 0, and takes the report off those lists and its row
  // off the page. With onlyKeys (quick 261118-rz6, Keep removed) only those
  // lists lose it; the report stays on the others. Amended 2026-11-25 (quick
  // 261125-mds): the lists are cards drawn from listData, so the report leaves
  // listData and its list is drawn again.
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
      var before = listData[list.key];
      var kept = before.filter(function (report) {
        return String(report.id) !== String(id);
      });
      if (kept.length !== before.length) {
        listData[list.key] = kept;
        renderList(list);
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

  // actionDone answers a decision the server made. Amended 2026-11-25 (owner,
  // quick 261125-mds: "What if you have like 50 reports that are flagged"):
  // the item leaves its list, every count is lowered, and the next item of the
  // same list opens in its place (moveOn), so a moderator works through a list
  // without going back. A found report has no list to move through, so it is
  // drawn again from the answer, as the Find result was.
  function actionDone(entry, action, body) {
    var report = body && body.report;
    var shownInFind = !!findState && String(findState.id) === String(entry.id);
    // Quick v8n (owner, 2026-11-24): this decision is now the newest one on the
    // report, so every row of it that stays sends the new id next, not a stale
    // one.
    if (report && typeof report.last_action_id === 'number') {
      Object.keys(entries).forEach(function (key) {
        var other = entries[key];
        if (other && String(other.id) === String(entry.id)) {
          other.lastAction = report.last_action_id;
        }
      });
      // Quick 261125-mds: the other lists are drawn from listData when their
      // item opens, so the report stays there with the new decision id (the
      // Removed list after Keep removed on an ask, say) and its decided line.
      LISTS.forEach(function (list) {
        listData[list.key].forEach(function (stored) {
          if (String(stored.id) === String(entry.id)) {
            stored.last_action_id = report.last_action_id;
            stored.decided_action = report.decided_action;
            stored.decided_by = report.decided_by;
          }
        });
      });
    }
    Pinalert.showToast(actionToast(action, entry.id), null, TOAST_MS);
    // Quick 261127-kn7: every decision makes History stale. A decision from a
    // History item leaves every other loaded list, draws the item again from
    // the answer and reads History again; it never moves on.
    // Amended 2026-11-27 (quick 261127-kn7 review): any other decision drops
    // the Find answer a History item was drawn from, so its card reads Find
    // again; a decision from the History item keeps the answer it got. When
    // History is read again, the item's place in the day is put right.
    historyStale = true;
    historyFound = null;
    if (entry.slug === 'history' && entry.history) {
      var key = entry.history.key;
      dropReport(entry.id, entry.lists);
      historyFound = report && isReportId(report.id) ? { key: key, report: report, lists: [] } : null;
      if (isShowing('history', key)) {
        render('history', key, { focus: 'heading' });
      }
      loadHistory(historyDay).then(function () {
        refreshHistoryPlace(key);
      });
      return;
    }
    // The view moves only while the decided item is still the one on screen:
    // a moderator who went Back or opened another item before the answer came
    // stays where they are, and the redrawn lists stand.
    if (entry.slug === 'find') {
      var stillFound = isShowing('find', entry.id);
      dropReport(entry.id, entry.lists);
      if (report && isReportId(report.id) && renderFindResult(report, [])) {
        if (stillFound) {
          go('find', report.id, 'none', 'heading');
        }
      } else {
        clearChildren(findResult);
        findState = null;
        if (stillFound) {
          go('find', null, 'replace', 'heading');
        }
      }
      return;
    }
    var part = partOfList(entry.listKey);
    var index = itemIndex(part, entry.id);
    var still = isShowing(part, entry.id);
    var reason = chosenReason(part);
    if (action === 'keep-removed') {
      // The report stays removed, so it stays on the Removed list.
      dropReport(entry.id, [], ['asks']);
    } else {
      dropReport(entry.id, shownInFind ? findState.lists : []);
    }
    if (shownInFind && report && isReportId(report.id)) {
      renderFindResult(report, []);
    }
    // Amended 2026-12-08 (owner): the next item is the next one the reason
    // filter shows; after the last item of the picked reason the list opens.
    if (still && filterRanOut(part, reason)) {
      moveOn(part, Infinity, true);
    } else if (still) {
      moveOn(part, index < 0 ? 0 : index);
    }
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
  // says Already handled (quick 261124-v8n): the toast says it too, and the
  // lists are read again. Amended 2026-11-25 (quick 261125-mds): when they are
  // in, the view moves on from the item as a decision does (settleView), to
  // the next item of the list or back to the list; a found report is looked up
  // again.
  function refreshAfterHandled() {
    Pinalert.showToast(ACTION_HANDLED_MESSAGE, null, TOAST_MS);
    loadLists(false);
  }

  // noteHandled keeps the item another moderator handled first, so the view
  // can move on from it once the lists are in, if it is still on screen.
  // Amended 2026-12-08 (owner): with the reason picked, so settleView opens
  // the list when the reload leaves that reason no item.
  function noteHandled(part, id) {
    pendingMove = { part: part, id: id, index: Math.max(0, itemIndex(part, id)), reason: chosenReason(part) };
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
    // Quick 261127-kn7: the moderator's message, only when it has words.
    payload = withMessage(payload, entry);
    // box is the box the decision was sent from, which stays open until this
    // answer (amended 2026-11-30, quick 261130-vb9: Why remove? or the
    // decision box).
    var box = boxOf(entry);
    var leaveBox = function (close) {
      if (!box) {
        return;
      }
      setBoxBusy(box, null);
      if (close) {
        closeBox(box, false);
      }
    };
    apiRequest('POST', '/api/moderation/reports/' + entry.id + ACTION_SUFFIX[action], 0, payload).then(function (res) {
      var refused = messageErrorOf(res);
      if (res.ok) {
        leaveBox(true);
        actionDone(entry, action, res.body);
      } else if (res.status === 404 || res.status === 409) {
        leaveBox(true);
        actionFailed(entry, action, ACTION_HANDLED_MESSAGE);
        if (entry.slug === 'history' && entry.history) {
          noteHandled('history', entry.history.key);
        } else {
          noteHandled(entry.slug === 'find' ? 'find' : partOfList(entry.listKey), entry.id);
        }
        refreshAfterHandled();
      } else if (refused !== '') {
        messageRefused(entry, action, refused, box);
      } else {
        sendFailed(entry, action, ACTION_FAILED_MESSAGE, box);
      }
    }, function () {
      sendFailed(entry, action, ACTION_OFFLINE_MESSAGE, box);
    });
  }

  // messageRefused answers a 400 or 422 on the message (quick 261127-kn7):
  // the server's line, the words kept and focus on the box's field. Amended
  // 2026-11-30 (quick 261130-vb9): a message is only ever typed in a box, so
  // without one the line goes on the item.
  function messageRefused(entry, action, words, box) {
    setBusy(entry, false, action);
    if (box && box.error) {
      setBoxBusy(box, null);
      showBoxError(box, words, box.field ? box.field.input : box.go);
      return;
    }
    if (box) {
      setBoxBusy(box, null);
      closeBox(box, false);
    }
    showRowError(entry, words);
  }

  // sendFailed answers any other failure: in the box with focus on its button
  // when the decision came from one, else as actionFailed does.
  function sendFailed(entry, action, words, box) {
    if (box && box.error) {
      setBusy(entry, false, action);
      setBoxBusy(box, null);
      showBoxError(box, words, box.go);
      return;
    }
    if (box) {
      setBoxBusy(box, null);
      closeBox(box, false);
    }
    actionFailed(entry, action, words);
  }

  // The Comments section (Phase 8 plan 18, D-14). A row shows the reason words
  // the server sends, the comment words, the report it belongs to and the time,
  // with Keep and Remove. Every server string goes through Pinalert.setText. The
  // list carries no author, flagger, email or account, so the row names none.
  // Amended 2026-11-26 (owner, quick 261126-w3y): the list now carries the
  // shown names of who wrote it and who flagged it, and the row draws them
  // through appendPeopleLines; still no email or account.

  function makeCommentButton(action, label, ariaLabel) {
    var button = makeEl('button', 'btn');
    button.setAttribute('type', 'button');
    button.setAttribute('data-mod-comment-action', action);
    button.setAttribute('aria-label', ariaLabel);
    Pinalert.setText(button, label);
    return button;
  }

  // commentReportWords names the report a comment belongs to, for example
  // "Flood report 3", on the comment's card. Amended 2026-12-02 (owner,
  // quick 261202-mci): the item view says by and the age instead, and its
  // report part names the report.
  function commentReportWords(item) {
    var category = String(item.category || '');
    if (Object.prototype.hasOwnProperty.call(Pinalert.CATEGORY_LABELS, category)) {
      category = Pinalert.CATEGORY_LABELS[category];
    }
    return category + ' report ' + item.report_id;
  }

  // buildCommentFlags is a comment's evidence (quick 261127-kcd). Amended
  // 2026-12-02 (owner, quick 261202-mci: "i really cant tell ... why is it
  // reported"): the blocks of its Why it's here part, one per reason, in the
  // order of a report's lists: what the check found (buildScores, from the
  // scores and model the list now sends), who flagged it with each reason's
  // count and the notes (buildFlags, from flag_counts, or the reason words
  // alone from an older answer), then Word check did not finish while its
  // check waits. A held comment has no settled check result, so it gets no
  // check line (the server sends none for it either) and, for few words, no
  // Waiting line.
  function buildCommentFlags(item) {
    var blocks = [];
    if (item.needs_review === true && item.held !== true) {
      blocks.push(buildScores(item));
    }
    var reasons = [];
    if (Array.isArray(item.flag_counts)) {
      reasons = item.flag_counts;
    } else if (Array.isArray(item.flag_reasons)) {
      item.flag_reasons.forEach(function (label) {
        if (typeof label === 'string' && label !== '') {
          reasons.push({ label: label });
        }
      });
    }
    var people = buildFlags({ flags: { total: item.flags, reasons: reasons, notes: item.flag_notes } });
    if (people) {
      blocks.push(people);
    }
    if (item.held === true) {
      var waiting = makeEl('div', 'mod-why');
      appendWhyLine(waiting, 'mod-why__line', CHECK_NOT_DONE_LINE);
      blocks.push(waiting);
    }
    return blocks;
  }

  // buildByline is the one small line under a comment's words (quick
  // 261202-mci): "by" and the shown name, then the age, or the age alone
  // when the list sends no name, then the Hidden until checked chip on a held
  // comment. Every word goes in as text.
  function buildByline(name, at, state) {
    var line = makeEl('p', 'mod-row__byline');
    var shown = typeof name === 'string' ? name.trim() : '';
    var words = makeEl('span', '');
    Pinalert.setText(words, (shown === '' ? '' : BY_PREFIX + shown + REASON_JOINER) + Pinalert.relativeTime(at));
    line.appendChild(words);
    if (state !== '') {
      var gap = makeEl('span', 'visually-hidden');
      Pinalert.setText(gap, ', ');
      line.appendChild(gap);
      var chip = makeEl('span', 'mod-row__state');
      Pinalert.setText(chip, state);
      line.appendChild(chip);
    }
    return line;
  }

  // buildOnReportPart is the On the report part of a comment item (quick
  // 261202-mci): its label, the report's words in a quieter style, its type
  // and severity, the line of a removed or hidden report, then the map
  // button right under them. The History comment item keeps its own block
  // (appendCommentReport).
  function buildOnReportPart(report, href, id) {
    var part = makeEl('div', 'mod-row__on-report mod-part');
    part.appendChild(buildPartLabel(id, PART_REPORT_WORD));
    var text = makeEl('p', 'mod-row__on-report-text');
    Pinalert.setText(text, typeof report.description === 'string' ? report.description : '');
    part.appendChild(text);
    var meta = [Pinalert.categoryLabel(report.category)];
    var severity = severityWord(report.severity);
    if (severity !== '') {
      meta.push(severity);
    }
    var metaLine = makeEl('p', 'mod-row__meta');
    Pinalert.setText(metaLine, meta.join(CARD_JOINER));
    part.appendChild(metaLine);
    var state = report.moderation === 'removed' ? REPORT_REMOVED_LINE : (hiddenFromPublic(report) ? REPORT_HIDDEN_LINE : '');
    if (state !== '') {
      var stateLine = makeEl('p', 'mod-row__meta mod-row__on-report-state');
      Pinalert.setText(stateLine, state);
      part.appendChild(stateLine);
    }
    appendMapButton(part, href, report);
    return part;
  }

  // Amended 2026-11-25 (quick 261125-mds): the row is drawn only in the one
  // item view, as a group whose name is the view's heading. Amended
  // 2026-12-02 (owner, quick 261202-mci: "i really cant tell what the
  // complaint is and why is it reported and what was that comment"): it is
  // drawn in three parts, each under its small label: Comment (the words as
  // a quote, then the by line and the Flagged by names in the who group),
  // Why it's here (buildCommentFlags), On the report (buildOnReportPart, with
  // the map button), then Keep and Remove, unchanged.
  function buildCommentRow(item) {
    var id = item.id;
    var row = document.createElement('div');
    row.className = 'mod-row';
    row.setAttribute('role', 'group');
    row.setAttribute('data-mod-comment-key', String(id));
    row.setAttribute('aria-labelledby', 'mod-comment-' + id + '-name');

    // Quick 261127-qub: comment marks the entry for the Why remove? box.
    var entry = { id: id, row: row, keepBtn: null, removeBtn: null, actions: null, error: null, busy: false, message: '',
      comment: true, name: buildName('mod-comment-' + id + '-name', 'Comment ' + id),
      lastAction: typeof item.last_action_id === 'number' ? item.last_action_id : null };
    commentEntries[String(id)] = entry;

    var hasReport = !!item.report && typeof item.report === 'object';
    var href = hasReport ? commentHref(item.report, 'comments', id, item.thread_id) : '';
    var part = 'mod-comment-' + id + '-part-';
    var lead = makeEl('div', 'mod-row__lead mod-part');
    lead.appendChild(buildPartLabel(part + 'said', COMMENT_WORD));
    var text = makeEl('blockquote', 'mod-row__text mod-row__text--comment');
    Pinalert.setText(text, typeof item.words === 'string' ? item.words : '');
    lead.appendChild(text);
    var who = makeEl('div', 'mod-row__who');
    who.appendChild(buildByline(item.posted_by, item.at, item.held === true ? HELD_WORD : ''));
    appendPeopleLines(who, '', item.flagged_by, item.flags);
    lead.appendChild(who);
    row.appendChild(lead);

    var why = buildCommentFlags(item);
    if (why.length) {
      row.appendChild(buildWhyPart(part + 'why', why));
    }
    // With no report object (it could not be read), the part names the
    // report, for example Flood report 3, as the card does.
    if (hasReport) {
      row.appendChild(buildOnReportPart(item.report, href, part + 'on'));
    } else {
      var named = makeEl('div', 'mod-row__on-report mod-part');
      named.appendChild(buildPartLabel(part + 'on', PART_REPORT_WORD));
      var nameLine = makeEl('p', 'mod-row__meta');
      Pinalert.setText(nameLine, commentReportWords(item));
      named.appendChild(nameLine);
      row.appendChild(named);
    }

    // Amended 2026-11-30 (owner, quick 261130-vb9): no message field on the
    // item; Keep comment opens the decision box, Remove comment Why remove?.
    var actions = makeEl('div', 'mod-row__actions');
    entry.keepBtn = makeCommentButton('keep', COMMENT_KEEP_LABEL, 'Keep comment ' + id);
    entry.keepBtn.setAttribute('aria-haspopup', 'dialog');
    entry.removeBtn = makeCommentButton('remove', COMMENT_REMOVE_LABEL, 'Remove comment ' + id);
    actions.appendChild(entry.keepBtn);
    actions.appendChild(entry.removeBtn);
    entry.actions = actions;
    row.appendChild(actions);
    return entry;
  }

  // buildCommentReportPart is the On the report part of a removed comment's
  // item (owner 2026-12-08), as buildCommentRow draws it: buildOnReportPart
  // with the map button, or, with no report object (it could not be read),
  // the part naming the report, for example Flood report 3, as the card does.
  function buildCommentReportPart(item, href, id) {
    if (item.report && typeof item.report === 'object') {
      return buildOnReportPart(item.report, href, id);
    }
    var named = makeEl('div', 'mod-row__on-report mod-part');
    named.appendChild(buildPartLabel(id, PART_REPORT_WORD));
    var nameLine = makeEl('p', 'mod-row__meta');
    Pinalert.setText(nameLine, commentReportWords(item));
    named.appendChild(nameLine);
    return named;
  }

  // removalLine is "Removed by Asha · 2 hours ago" for a removed comment
  // (owner 2026-12-08): the words of a removed report item's decided line,
  // then when the Remove was made, as a History item's decision line says
  // it; the bare word Removed when the server sends no name (a deleted
  // moderator account).
  function removalLine(item) {
    var name = typeof item.decided_by === 'string' ? item.decided_by.trim() : '';
    var words = name !== '' ? DECIDED_WORDS.remove + name : DECIDED_BARE_WORDS.remove;
    if (typeof item.removed_at !== 'string' || item.removed_at === '') {
      return words;
    }
    return words + CARD_JOINER + Pinalert.relativeTime(item.removed_at);
  }

  // buildRemovedCommentRow draws one comment of Removed in the one item view
  // (owner 2026-12-08: "i think removed comments should also be placed in the
  // removed section"), in the parts of a Flagged comments item: Comment (the
  // words as a quote; the by line with the Removed chip, the Flagged by names
  // and the removal line in the who group), then the evidence of a removed
  // report (why it was removed as a label, then the flags the Remove closed,
  // each reason with its count, and the notes), then On the report with its
  // map button. The link names no comment, since a removed one is not shown
  // there. Comments have no Restore, so the item has no button. Amended
  // 2026-12-08 (owner, asked whether a mistaken comment Remove should be
  // undone: "yes"): Restore last, as on a removed report, which opens the
  // decision box; the entry sits in commentEntries, so the comment button
  // path answers it, and removed marks it as a Removed item.
  function buildRemovedCommentRow(item) {
    var id = item.id;
    var nameId = 'mod-removed-comment-' + id + '-name';
    var part = 'mod-removed-comment-' + id + '-part-';
    var row = document.createElement('div');
    row.className = 'mod-row';
    row.setAttribute('role', 'group');
    row.setAttribute('data-mod-comment-key', String(id));
    row.setAttribute('aria-labelledby', nameId);
    var entry = { id: id, row: row, keepBtn: null, removeBtn: null, restoreBtn: null, actions: null, error: null,
      busy: false, message: '', comment: true, removed: true, name: buildName(nameId, COMMENT_WORD + ' ' + id),
      lastAction: typeof item.last_action_id === 'number' ? item.last_action_id : null };
    commentEntries[String(id)] = entry;

    var lead = makeEl('div', 'mod-row__lead mod-part');
    lead.appendChild(buildPartLabel(part + 'said', COMMENT_WORD));
    var text = makeEl('blockquote', 'mod-row__text mod-row__text--comment');
    Pinalert.setText(text, typeof item.words === 'string' ? item.words : '');
    lead.appendChild(text);
    var who = makeEl('div', 'mod-row__who');
    who.appendChild(buildByline(item.posted_by, item.at, REMOVED_WORD));
    appendPeopleLines(who, '', item.flagged_by, item.flags);
    var by = makeEl('p', 'mod-row__by');
    Pinalert.setText(by, removalLine(item));
    who.appendChild(by);
    lead.appendChild(who);
    row.appendChild(lead);

    var evidence = makeEl('div', 'mod-row__evidence');
    evidence.appendChild(buildReasonTag(item));
    var flags = buildFlags({ flags: { total: item.flags, reasons: item.flag_counts, notes: item.flag_notes } });
    if (flags) {
      evidence.appendChild(flags);
    }
    row.appendChild(evidence);

    var href = item.report && typeof item.report === 'object' ? mainPageHref(item.report, 'removed') : '';
    row.appendChild(buildCommentReportPart(item, href, part + 'on'));
    var actions = makeEl('div', 'mod-row__actions');
    entry.restoreBtn = makeCommentButton('restore', RESTORE_LABEL, 'Restore comment ' + id);
    entry.restoreBtn.setAttribute('aria-haspopup', 'dialog');
    actions.appendChild(entry.restoreBtn);
    entry.actions = actions;
    row.appendChild(actions);
    return entry;
  }

  // buildRemovedCommentCard draws a removed comment's card (owner
  // 2026-12-08): the first two lines of a Flagged comments card, and the
  // reason it was removed as the third, in the words of a removed report's
  // card.
  function buildRemovedCommentCard(item) {
    var why = reasonWord(item);
    var card = buildCard('removed', item.id, item.category, [COMMENT_WORD, commentReportWords(item)],
      Pinalert.relativeTime(item.at), false, why === '' ? REMOVED_LINE : why);
    Pinalert.setText(card.text, typeof item.words === 'string' ? item.words : '');
    return card.item;
  }

  // buildCommentCard draws a comment's card (quick 261125-mds): the type of
  // its report with its icon, the report and the age; the comment; its flag
  // count, or the reason words when nobody flagged it.
  function buildCommentCard(item) {
    var words = [];
    (Array.isArray(item.reasons) ? item.reasons : []).forEach(function (reason) {
      if (typeof reason === 'string' && reason !== '') {
        words.push(reason);
      }
    });
    var flags = toCount(item.flags);
    var signal = flags > 0 ? plural(flags, ' flag', ' flags') : words.join(REASON_JOINER);
    var card = buildCard('comments', item.id, item.category, [COMMENT_WORD, commentReportWords(item)], Pinalert.relativeTime(item.at), item.held === true, signal);
    Pinalert.setText(card.text, typeof item.words === 'string' ? item.words : '');
    return card.item;
  }

  // Amended 2026-12-08 (owner): the cards are the comments the reason filter
  // shows, after the filter row is set from the list, as renderList does.
  function renderCommentCards() {
    renderFilter('comments');
    clearChildren(commentsUi.list);
    itemsOf('comments').forEach(function (item) {
      commentsUi.list.appendChild(buildCommentCard(item));
    });
  }

  function renderCommentCount() {
    Pinalert.setText(commentsUi.total, '(' + commentTotal + ')');
    setMenuCount('comments', commentTotal);
    commentsUi.empty.hidden = commentTotal > 0;
    capNote(commentsUi, commentsUi.empty, commentTotal >= COMMENT_LIST_CAP ? commentTotal : 0);
  }

  function applyComments(items) {
    commentEntries = {};
    commentData = items.filter(function (item) {
      return !!item && isReportId(item.id);
    });
    commentTotal = commentData.length;
    renderCommentCards();
    renderCommentCount();
  }

  // applyRemovedComments keeps the removed comments of the answer (owner
  // 2026-12-08) and draws Removed again: its cards when it shows comments,
  // and its heading and menu counts either way. An answer without them reads
  // as none, and a count below the list as the list's length.
  function applyRemovedComments(items, total) {
    if (!removedUi) {
      return;
    }
    removedComments = (Array.isArray(items) ? items : []).filter(function (item) {
      return !!item && isReportId(item.id);
    });
    removedCommentTotal = Math.max(toCount(total), removedComments.length);
    var list = listByKey('removed');
    if (list) {
      renderList(list);
    }
    renderCounts();
    renderEmpties();
  }

  // loadComments fetches the comment queue and answers true when it was shown.
  // A page without the section answers true and does nothing. Amended
  // 2026-12-08 (owner): the same answer carries the removed comments of
  // Removed, so a comment Remove shows there at the next read of the lists.
  function loadComments() {
    if (!commentsUi) {
      return Promise.resolve(true);
    }
    commentsUi.section.setAttribute('aria-busy', 'true');
    return apiRequest('GET', '/api/moderation/comments', REQUEST_TIMEOUT_MS).then(function (res) {
      if (res.ok && res.body && Array.isArray(res.body.comments)) {
        applyComments(res.body.comments);
        applyRemovedComments(res.body.removed, res.body.removed_count);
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
    // Owner 2026-12-08: a removed comment's item has Restore only.
    [entry.keepBtn, entry.removeBtn, entry.restoreBtn].forEach(function (button) {
      // Quick 261127-kn7: a History comment item has Remove comment only.
      if (!button) {
        return;
      }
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
    }
    // Quick 261127-kn7 review: after the buttons each time, as showRowError.
    placeRowError(entry, entry.actions);
    Pinalert.setText(entry.error, message);
    entry.error.hidden = false;
  }

  // commentActionDone takes the comment off its list and moves on to the next
  // comment, as a report decision does (quick 261125-mds).
  function commentActionDone(entry, action) {
    historyStale = true;
    if (action === 'restore') {
      restoredCommentDone(entry);
      return;
    }
    // Quick 261127-kn7: a decision from a History item takes the comment off
    // the Flagged comments list, draws the item again with its state now and
    // reads History again; it never moves on.
    if (entry.history) {
      historyData.forEach(function (d) {
        if (d.item === 'comment' && String(d.item_id) === String(entry.id) && action === 'remove') {
          d.state = 'removed';
        }
      });
      var before = commentData.length;
      commentData = commentData.filter(function (item) {
        return String(item.id) !== String(entry.id);
      });
      if (commentData.length < before) {
        commentTotal = Math.max(0, commentTotal - 1);
        renderCommentCards();
        renderCommentCount();
      }
      Pinalert.showToast('Comment ' + entry.id + (action === 'remove' ? ' removed.' : ' kept.'), null, TOAST_MS);
      var historyKey = entry.history.key;
      if (isShowing('history', historyKey)) {
        render('history', historyKey, { focus: 'heading' });
      }
      // Quick 261127-kn7 review: the item's place in the day is put right
      // when History is read again.
      loadHistory(historyDay).then(function () {
        refreshHistoryPlace(historyKey);
      });
      return;
    }
    var index = itemIndex('comments', entry.id);
    var still = isShowing('comments', entry.id);
    var reason = chosenReason('comments');
    if (entry.row.parentNode) {
      entry.row.parentNode.removeChild(entry.row);
    }
    delete commentEntries[String(entry.id)];
    commentData = commentData.filter(function (item) {
      return String(item.id) !== String(entry.id);
    });
    commentTotal = Math.max(0, commentTotal - 1);
    renderCommentCards();
    renderCommentCount();
    Pinalert.showToast('Comment ' + entry.id + (action === 'remove' ? ' removed.' : ' kept.'), null, TOAST_MS);
    // Amended 2026-12-08 (owner): as a report decision, the next comment the
    // reason filter shows, or the list after the picked reason's last one.
    if (still && filterRanOut('comments', reason)) {
      moveOn('comments', Infinity, true);
    } else if (still) {
      moveOn('comments', index < 0 ? 0 : index);
    }
  }

  // restoredCommentDone answers a comment Restore (owner 2026-12-08, asked
  // whether a mistaken comment Remove should be undone: "yes"), as a report
  // Restore is answered: the comment leaves Removed, its counts go down, and
  // the next removed comment opens in its place, or the list after the last.
  function restoredCommentDone(entry) {
    var index = itemIndex('removed', entry.id);
    var still = showsRemovedComments() && isShowing('removed', entry.id);
    if (entry.row.parentNode) {
      entry.row.parentNode.removeChild(entry.row);
    }
    delete commentEntries[String(entry.id)];
    var before = removedComments.length;
    removedComments = removedComments.filter(function (item) {
      return String(item.id) !== String(entry.id);
    });
    if (removedComments.length < before) {
      removedCommentTotal = Math.max(0, removedCommentTotal - 1);
    }
    var list = listByKey('removed');
    if (list) {
      renderList(list);
    }
    renderCounts();
    renderEmpties();
    Pinalert.showToast('Comment ' + entry.id + ' restored.', null, TOAST_MS);
    if (still) {
      moveOn('removed', index < 0 ? 0 : index);
    }
  }

  function commentActionFailed(entry, message) {
    setCommentBusy(entry, false);
    showCommentError(entry, message);
  }

  // sendCommentAction posts Keep or Remove. Like the report action it carries
  // no client timer, and a repeat is answered as already handled.
  // Amended 2026-11-27 (owner, quick 261127-qub): a Remove comes from the Why
  // remove? box with the picked reason, and the box stays open, busy, until
  // the answer, as a report Remove does: 200, 404 and 409 close it, a refused
  // message or any other failure says so in the box.
  function sendCommentAction(entry, action, reason) {
    if (entry.busy) {
      return;
    }
    setCommentBusy(entry, true);
    // The caller passes only keep or remove, the two comment routes.
    // Amended 2026-12-08 (owner: "yes" to a Restore of a removed comment):
    // or restore, the third, which carries no reason.
    // Quick 261124-v8n: the decision id the row was drawn with, as for reports.
    var payload = typeof entry.lastAction === 'number' ? { seen_action: entry.lastAction } : undefined;
    // Quick 261127-qub: a Remove carries the picked reason; a Keep never
    // does, its route refuses the key.
    if (action === 'remove') {
      payload = payload || {};
      payload.reason = reason;
    }
    // Quick 261127-kn7: the moderator's message, only when it has words.
    payload = withMessage(payload, entry);
    // box is the box the decision was sent from (quick 261127-qub; amended
    // 2026-11-30, quick 261130-vb9: Why remove? or the decision box).
    var box = boxOf(entry);
    var leaveBox = function () {
      if (box) {
        setBoxBusy(box, null);
        closeBox(box, false);
      }
    };
    var failInBox = function (words, target) {
      setCommentBusy(entry, false);
      setBoxBusy(box, null);
      showBoxError(box, words, target);
    };
    apiRequest('POST', '/api/moderation/comments/' + entry.id + '/' + action, 0, payload).then(function (res) {
      var refused = messageErrorOf(res);
      if (res.ok) {
        leaveBox();
        commentActionDone(entry, action);
      } else if (res.status === 404 || res.status === 409) {
        leaveBox();
        commentActionFailed(entry, COMMENT_HANDLED_MESSAGE);
        if (entry.history) {
          noteHandled('history', entry.history.key);
        } else {
          noteHandled(entry.removed ? 'removed' : 'comments', entry.id);
        }
        refreshAfterHandled();
      } else if (box && box.error) {
        // Quick 261127-qub: in the box, as a report Remove: a refused message
        // keeps the words with focus on the box's field, any other failure
        // puts focus on the box's button.
        failInBox(refused !== '' ? refused : ACTION_FAILED_MESSAGE,
          refused !== '' && box.field ? box.field.input : box.go);
      } else if (refused !== '') {
        leaveBox();
        commentActionFailed(entry, refused);
      } else {
        leaveBox();
        commentActionFailed(entry, ACTION_FAILED_MESSAGE);
      }
    }, function () {
      if (box && box.error) {
        failInBox(ACTION_OFFLINE_MESSAGE, box.go);
        return;
      }
      leaveBox();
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
    // Amended 2026-11-27 (owner, quick 261127-qub): Remove comment opens the
    // Why remove? box and sends nothing yet; its Remove sends
    // (confirmRemove). Amended 2026-11-30 (owner, quick 261130-vb9): Keep
    // comment opens the decision box the same way.
    if (action === 'remove') {
      openRemoveConfirm(entry);
    } else if (action === 'keep') {
      openDecideConfirm(entry, 'keep');
    } else if (action === 'restore' && entry.removed) {
      // Owner 2026-12-08 ("yes" to a Restore of a removed comment): the
      // decision box of a removed report's Restore.
      openDecideConfirm(entry, 'restore');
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

  // ---- The views and the address (quick 261125-mds) ------------------------

  // ---- History (quick 261127-kn7) ------------------------------------------

  // isDay is true for YYYY-MM-DD that is a real calendar day (a Date.UTC
  // round trip, so 2026-02-30 is not one). No browser time zone is read.
  function isDay(s) {
    if (typeof s !== 'string' || !DAY_PATTERN.test(s)) {
      return false;
    }
    var y = Number(s.slice(0, 4));
    var m = Number(s.slice(5, 7));
    var d = Number(s.slice(8, 10));
    var at = new Date(Date.UTC(y, m - 1, d));
    return !isNaN(at.getTime()) && at.toISOString().slice(0, 10) === s;
  }

  // shiftDay is the day step days after day (before, for a negative step),
  // pure date arithmetic on the words; '' for a day that is not one.
  function shiftDay(day, step) {
    if (!isDay(day)) {
      return '';
    }
    var at = new Date(Date.UTC(Number(day.slice(0, 4)), Number(day.slice(5, 7)) - 1, Number(day.slice(8, 10)) + step));
    return at.toISOString().slice(0, 10);
  }

  // decidedWords is "Removed by Asha", or the bare word when the moderator
  // has no name; '' for an action the page does not know.
  function decidedWords(d) {
    var action = typeof d.action === 'string' ? d.action : '';
    if (!Object.prototype.hasOwnProperty.call(DECIDED_WORDS, action)) {
      return '';
    }
    var name = typeof d.decided_by === 'string' ? d.decided_by.trim() : '';
    return name !== '' ? DECIDED_WORDS[action] + name : DECIDED_BARE_WORDS[action];
  }

  function decisionReasonWord(d) {
    var reason = typeof d.reason === 'string' ? d.reason : '';
    return Object.prototype.hasOwnProperty.call(REASON_WORDS, reason) ? REASON_WORDS[reason] : '';
  }

  // historyDecisionLine is a card's third line: the decision and who, then
  // the reason when it is known.
  function historyDecisionLine(d) {
    var words = decidedWords(d);
    var reason = decisionReasonWord(d);
    return reason !== '' && words !== '' ? words + CARD_JOINER + reason : words;
  }

  function historyMark(d) {
    var screen = typeof d.message_screen === 'string' ? d.message_screen : '';
    return Object.prototype.hasOwnProperty.call(HISTORY_SCREEN_MARKS, screen) ? HISTORY_SCREEN_MARKS[screen] : '';
  }

  function historyMessage(d) {
    return typeof d.message === 'string' ? d.message : '';
  }

  function historyWords(d) {
    if (d.item === 'comment' && d.state === 'deleted') {
      return HISTORY_DELETED_LINE;
    }
    return typeof d.words === 'string' ? d.words : '';
  }

  // buildHistoryCard draws one decision as a card: the type and the time of
  // the decision, the words, the decision line, then the message cut to one
  // line and its mark. One card per decision, never grouped.
  function buildHistoryCard(d) {
    var meta = [];
    if (d.item === 'comment') {
      meta = [COMMENT_WORD, commentReportWords(d)];
    } else {
      meta = [Pinalert.categoryLabel(d.category)];
      var severity = severityWord(d.severity);
      if (severity !== '') {
        meta.push(severity);
      }
    }
    var card = buildCard('history', d.key, d.category, meta, Pinalert.relativeTime(d.at), false, historyDecisionLine(d));
    Pinalert.setText(card.text, historyWords(d));
    var body = card.link.querySelector('.mod-card__body');
    var message = historyMessage(d);
    if (body && message !== '') {
      var line = makeEl('span', 'mod-card__message');
      Pinalert.setText(line, HISTORY_MESSAGE_PREFIX + message);
      body.appendChild(line);
      var mark = historyMark(d);
      var foot = body.querySelector('.mod-card__foot');
      if (mark !== '' && foot) {
        var chip = makeEl('span', 'mod-row__state mod-card__mark');
        Pinalert.setText(chip, mark);
        foot.appendChild(chip);
      }
    }
    return card.item;
  }

  // buildHistoryDecision is the decision block of a History item: the
  // decision and when, the reason as a label when it is known, and the whole
  // message with its mark.
  function buildHistoryDecision(d) {
    var block = makeEl('div', 'mod-history__decision');
    var line = makeEl('p', 'mod-history__line');
    var words = decidedWords(d);
    Pinalert.setText(line, (words !== '' ? words + CARD_JOINER : '') + Pinalert.relativeTime(d.at));
    block.appendChild(line);
    var reason = decisionReasonWord(d);
    if (reason !== '') {
      var tags = buildTags(REMOVED_WHY_NAME, [{ words: reason }]);
      if (tags) {
        block.appendChild(tags);
      }
    }
    var message = historyMessage(d);
    if (message !== '') {
      var p = makeEl('p', 'mod-history__message');
      Pinalert.setText(p, HISTORY_MESSAGE_PREFIX + message);
      block.appendChild(p);
      var mark = historyMark(d);
      if (mark !== '') {
        var chip = makeEl('span', 'mod-row__state');
        Pinalert.setText(chip, mark);
        block.appendChild(chip);
      }
    }
    return block;
  }

  // historyRowShell is the group and name every History item starts with,
  // and its lead group (quick 261201-mbu: a comment's map button goes in it).
  function historyRowShell(d, names) {
    var row = document.createElement('div');
    row.className = 'mod-row';
    row.setAttribute('role', 'group');
    var nameId = 'mod-history-' + d.key + '-name';
    row.setAttribute('aria-labelledby', nameId);
    var lead = makeEl('div', 'mod-row__lead');
    var text = makeEl('p', d.item === 'comment' ? 'mod-row__text mod-row__text--comment' : 'mod-row__text');
    Pinalert.setText(text, historyWords(d));
    lead.appendChild(text);
    row.appendChild(lead);
    return { row: row, lead: lead, name: buildName(nameId, names) };
  }

  // buildHistoryRow is a report History item whose report Find no longer
  // answers: its name, words, facts and decision, with no button.
  function buildHistoryRow(d) {
    var shell = historyRowShell(d, 'Report ' + d.item_id);
    var meta = [Pinalert.categoryLabel(d.category)];
    var severity = severityWord(d.severity);
    if (severity !== '') {
      meta.push(severity);
    }
    meta.push(Pinalert.relativeTime(d.item_at));
    shell.row.appendChild(buildFacts(meta.join(CARD_JOINER), '', false));
    shell.row.appendChild(buildHistoryDecision(d));
    return shell;
  }

  // buildHistoryCommentRow is a comment History item. A comment that is
  // neither removed nor deleted offers Remove comment (no field on the item since quick 261130-vb9);
  // its entry sits in commentEntries, so the comment button path answers it.
  // Amended 2026-11-30 (owner, quick 261130-vb9): report is the Find answer of
  // the comment's report, drawn as on a Flagged comments item (no thread: the
  // decision history has no parent id); null draws no report block.
  function buildHistoryCommentRow(d, report) {
    var id = d.item_id;
    var shell = historyRowShell(d, COMMENT_WORD + ' ' + id);
    var row = shell.row;
    row.setAttribute('data-mod-comment-key', String(id));
    // Quick 261127-qub: comment marks the entry for the Why remove? box.
    var entry = { id: id, row: row, keepBtn: null, removeBtn: null, actions: null, error: null, busy: false,
      message: '', comment: true, name: shell.name, history: d,
      lastAction: typeof d.item_last_action_id === 'number' ? d.item_last_action_id : null };
    commentEntries[String(id)] = entry;
    var chip = d.state === 'removed' ? REMOVED_WORD : '';
    row.appendChild(buildFacts(commentReportWords(d) + REASON_JOINER + Pinalert.relativeTime(d.item_at), chip, false));
    if (report && typeof report === 'object') {
      appendMapButton(shell.lead, commentHref(report, 'history', id, null), report);
      appendCommentReport(row, report);
    }
    row.appendChild(buildHistoryDecision(d));
    if (d.state !== 'removed' && d.state !== 'deleted') {
      var actions = makeEl('div', 'mod-row__actions');
      entry.removeBtn = makeCommentButton('remove', COMMENT_REMOVE_LABEL, 'Remove comment ' + id);
      actions.appendChild(entry.removeBtn);
      entry.actions = actions;
      row.appendChild(actions);
    }
    return entry;
  }

  // setHistoryDayControls puts the shown day in the date box, its limits from
  // the server (the first day with a decision, or today when there is none,
  // and today), and turns Previous day off on the first day and Next day off
  // on today.
  // Amended 2026-11-27 (quick 261127-kn7 review): the day is the one asked
  // for while a read runs, and the box is left alone while it has focus, so a
  // moderator typing a date part by part keeps what they type (the box is put
  // right when it loses focus).
  function setHistoryDayControls() {
    if (!historyUi) {
      return;
    }
    var min = isDay(historyFirstDay) ? historyFirstDay : historyToday;
    var day = historyTargetDay();
    if (document.activeElement !== historyUi.input) {
      historyUi.input.value = day;
    }
    historyUi.input.setAttribute('min', min);
    historyUi.input.setAttribute('max', historyToday);
    setButtonOff(historyUi.prev, !isDay(day) || day <= min);
    setButtonOff(historyUi.next, !isDay(day) || day >= historyToday);
  }

  // historyTargetDay is the day asked for while a read runs, else the day
  // shown.
  function historyTargetDay() {
    return historyLoading && isDay(historyAsked) ? historyAsked : historyDay;
  }

  // renderHistoryCards draws the cards of the day, the count, the cap line
  // and the empty line. A History card that had focus gives it to the new
  // card with the same key.
  function renderHistoryCards() {
    var active = document.activeElement;
    var focusKey = null;
    if (active && typeof active.closest === 'function' && historyUi.list.contains && historyUi.list.contains(active)) {
      var had = active.closest('a[data-mod-item]');
      focusKey = had ? had.getAttribute('data-mod-item') : null;
    }
    clearChildren(historyUi.list);
    historyData.forEach(function (d) {
      historyUi.list.appendChild(buildHistoryCard(d));
    });
    Pinalert.setText(historyUi.count, '(' + historyCount + ')');
    historyUi.empty.hidden = historyData.length > 0;
    var capped = historyCount > historyData.length || historyData.length >= 100;
    capNote(historyUi, historyUi.list, capped ? historyData.length : 0, 0);
    if (focusKey !== null) {
      focusOn(cardFor('history', focusKey), true);
    }
  }

  // applyHistory takes one answer of the History read: the rows with a whole
  // number key (row.id is the key), the day, today and the first day.
  function applyHistory(body) {
    historyData = body.decisions.filter(function (d) {
      return d && isReportId(Number(d.key));
    }).map(function (d) {
      d.id = Number(d.key);
      d.key = Number(d.key);
      return d;
    });
    historyCount = toCount(body.count);
    historyToday = isDay(body.today) ? body.today : '';
    historyDay = isDay(body.day) ? body.day : historyToday;
    historyFirstDay = isDay(body.first_day) ? body.first_day : '';
    historyLoaded = true;
    historyStale = false;
    historyUi.error.hidden = true;
    renderHistoryCards();
    setHistoryDayControls();
    // Amended 2026-11-27 (quick 261127-kn7 review): while the list waits for
    // this read before it routes again, the item the address names stays in
    // it, so Forward to an item keeps the item.
    var addr = readAddress();
    if (current.part === 'history' && addr.day !== historyDay) {
      writeAddress('history', current.item !== null ? current.item : addr.item, 'replace');
    }
  }

  // historyFailed keeps the shown day's cards and controls, shows the line
  // and puts the address back to the shown day.
  function historyFailed(words) {
    Pinalert.setText(historyUi.error, words);
    historyUi.error.hidden = false;
    setHistoryDayControls();
    if (current.part === 'history') {
      writeAddress('history', current.item, 'replace');
    }
  }

  // loadHistory reads one day (today without a whole day). A 400 on a day
  // (a future day) reads today instead, once.
  // Amended 2026-11-27 (quick 261127-kn7 review): only the answer of the last
  // read counts. An earlier read's answer is dropped and its promise settles
  // with the last read's, so whoever waits on it sees the day asked last.
  function loadHistory(day, retried) {
    if (!historyUi) {
      return Promise.resolve(false);
    }
    historyAskSeq += 1;
    var seq = historyAskSeq;
    historyAsked = isDay(day) ? day : '';
    var url = HISTORY_URL + (isDay(day) ? '?day=' + day : '');
    var superseded = function () {
      return historyLoading || Promise.resolve(historyLoaded);
    };
    var read = apiRequest('GET', url, REQUEST_TIMEOUT_MS).then(function (res) {
      if (seq !== historyAskSeq) {
        return superseded();
      }
      if (res.ok && res.body && Array.isArray(res.body.decisions)) {
        historyLoading = null;
        applyHistory(res.body);
        return true;
      }
      if (res.status === 400 && isDay(day) && retried !== true) {
        return loadHistory('', true);
      }
      historyLoading = null;
      historyFailed(HISTORY_FAILED_MESSAGE);
      return false;
    }, function () {
      if (seq !== historyAskSeq) {
        return superseded();
      }
      historyLoading = null;
      historyFailed(FIND_OFFLINE_MESSAGE);
      return false;
    });
    historyLoading = read;
    setHistoryDayControls();
    return read;
  }

  // goDay opens another day from the date box or the two buttons. A day that
  // is not a whole day between the limits puts the box back to the shown day.
  // The address is replaced, so Back leaves History as it leaves any part.
  // Amended 2026-11-27 (quick 261127-kn7 review): a browser fires change on
  // every date part typed, so while the box has focus a value that is not a
  // day in range (a year half typed, a part cleared) is left alone, and the
  // box is put right when it loses focus. A day equal to the one asked for
  // reads nothing.
  function dayInRange(day) {
    var min = isDay(historyFirstDay) ? historyFirstDay : historyToday;
    return isDay(day) && day >= min && day <= historyToday;
  }

  function goDay(day) {
    if (!dayInRange(day)) {
      if (document.activeElement !== historyUi.input) {
        setHistoryDayControls();
      }
      return;
    }
    if (day === historyTargetDay()) {
      return;
    }
    historyFound = null;
    loadHistory(day);
  }

  function onHistoryDayChange() {
    goDay(historyUi.input.value);
  }

  // onHistoryDayBlur opens a whole day in range the box holds when it loses
  // focus (whichever of change and blur comes first), and puts any other
  // value back to the day asked for or shown.
  function onHistoryDayBlur() {
    var value = historyUi.input.value;
    var target = historyTargetDay();
    if (value === target) {
      return;
    }
    if (dayInRange(value)) {
      goDay(value);
      return;
    }
    historyUi.input.value = target;
    setHistoryDayControls();
  }

  function onHistoryStep(step) {
    var button = step < 0 ? historyUi.prev : historyUi.next;
    if (button.getAttribute('aria-disabled') === 'true') {
      return;
    }
    goDay(shiftDay(historyTargetDay(), step));
  }

  // openHistoryItem opens a History item. A report reads its Find answer
  // first (a second tap while it runs does nothing); a 404 opens the item with
  // no button; any other failure stays on the list with the Find line as a
  // toast. A comment opens at once.
  function openHistoryItem(key, how) {
    var at = itemIndex('history', key);
    if (at === -1) {
      return;
    }
    var d = historyData[at];
    // Amended 2026-11-30 (owner, quick 261130-vb9): a comment reads its
    // report through Find too, and opens whatever the answer.
    var comment = d.item === 'comment';
    if ((d.item !== 'report' && !(comment && isReportId(d.report_id))) || (historyFound && historyFound.key === d.key)) {
      go('history', d.key, how, 'heading');
      return;
    }
    if (historyReading) {
      return;
    }
    historyReading = true;
    apiRequest('GET', '/api/moderation/reports/' + (comment ? d.report_id : d.item_id), REQUEST_TIMEOUT_MS).then(function (res) {
      historyReading = false;
      if (comment) {
        historyFound = { key: d.key, report: res.ok && res.body && res.body.report && isReportId(res.body.report.id) ? res.body.report : null, lists: [] };
        go('history', d.key, how, 'heading');
        return;
      }
      if (res.ok && res.body && res.body.report && isReportId(res.body.report.id)) {
        var lists = (Array.isArray(res.body.lists) ? res.body.lists : []).filter(function (k) {
          return !!listByKey(k);
        });
        historyFound = { key: d.key, report: res.body.report, lists: lists };
      } else if (res.status === 404) {
        historyFound = { key: d.key, report: null, lists: [] };
      } else {
        Pinalert.showToast(FIND_FAILED_MESSAGE, null, TOAST_MS);
        if (how === 'none') {
          go('history', null, 'replace', 'keep');
        }
        return;
      }
      go('history', d.key, how, 'heading');
    }, function () {
      historyReading = false;
      if (comment) {
        historyFound = { key: d.key, report: null, lists: [] };
        go('history', d.key, how, 'heading');
        return;
      }
      Pinalert.showToast(FIND_OFFLINE_MESSAGE, null, TOAST_MS);
      if (how === 'none') {
        go('history', null, 'replace', 'keep');
      }
    });
  }

  // drawHistoryItem is drawItem's History part: a report with a Find answer
  // as a found report with the decision, a report with none as words only,
  // and a comment as its own item.
  function drawHistoryItem(id) {
    var at = itemIndex('history', id);
    if (at === -1) {
      return null;
    }
    var d = historyData[at];
    var entry = null;
    if (d.item === 'comment') {
      entry = buildHistoryCommentRow(d, historyFound && historyFound.key === d.key ? historyFound.report : null);
    } else if (historyFound && historyFound.key === d.key && historyFound.report) {
      entry = buildRow(historyFound.report, 'history', historyFound.lists, { history: d });
    } else {
      entry = buildHistoryRow(d);
    }
    return { entry: entry, place: placeLine(at, historyData.length) };
  }

  // refreshHistoryPlace writes the "N of M" of a History item still on
  // screen from the day read last (quick 261127-kn7 review), and touches
  // nothing else, so focus and typed words stay.
  function refreshHistoryPlace(key) {
    if (!isShowing('history', key)) {
      return;
    }
    var at = itemIndex('history', key);
    if (at !== -1) {
      Pinalert.setText(itemPlace, placeLine(at, historyData.length));
    }
  }

  // reloadHistoryItem reads History and the item again after Already
  // handled, and draws them with the state now.
  function reloadHistoryItem(key) {
    historyFound = null;
    loadHistory(historyDay).then(function () {
      if (current.part !== 'history') {
        return;
      }
      if (itemIndex('history', key) === -1) {
        go('history', null, 'replace', 'heading');
        return;
      }
      openHistoryItem(key, 'none');
    });
  }

  function isLaptop() {
    return !!(laptopQuery && laptopQuery.matches);
  }

  // partList is the report list of a part word, or null for comments, Find a
  // report and Ratings.
  function partList(part) {
    for (var i = 0; i < LISTS.length; i += 1) {
      if (LISTS[i].part === part) {
        return LISTS[i];
      }
    }
    return null;
  }

  function partOfList(listKey) {
    var list = listByKey(listKey);
    return list ? list.part : '';
  }

  // allItemsOf is the loaded items of a list part, in the server's order.
  function allItemsOf(part) {
    if (part === 'comments') {
      return commentData;
    }
    if (part === 'history') {
      return historyData;
    }
    // Owner 2026-12-08: Removed holds the list its Show select picks.
    if (part === 'removed' && showsRemovedComments()) {
      return removedComments;
    }
    var list = partList(part);
    return list ? listData[list.key] : [];
  }

  // itemsOf is the items of a list part its reason filter shows, in the
  // server's order: every loaded item on All. Amended 2026-12-08 (owner:
  // "yeah which filters stuff and helps us finds reports easily"): the cards,
  // the map, an item's place in its list and the item opened after a
  // decision all read this one set, so they agree.
  function itemsOf(part) {
    var items = allItemsOf(part);
    var reason = chosenReason(part);
    if (reason === '') {
      return items;
    }
    return items.filter(function (item) {
      return carries(part, item, reason);
    });
  }

  // isShowing is true while the one item view shows this item of this part.
  function isShowing(part, id) {
    return current.part === part && current.item !== null && String(current.item) === String(id);
  }

  function itemIndex(part, id) {
    var items = itemsOf(part);
    for (var i = 0; i < items.length; i += 1) {
      if (String(items[i].id) === String(id)) {
        return i;
      }
    }
    return -1;
  }

  function listElOf(part) {
    if (part === 'comments') {
      return commentsUi ? commentsUi.list : null;
    }
    if (part === 'history') {
      return historyUi ? historyUi.list : null;
    }
    var list = partList(part);
    return list ? sections[list.key].list : null;
  }

  // readAddress reads the view from the address. Only a word of PARTS counts
  // as a part, and only a whole number above 0 as an item; anything else is
  // dropped. bad marks an address that named an unknown part or an item that
  // is no number, so the address is put right.
  function readAddress() {
    var params = null;
    try {
      params = new URLSearchParams(window.location.search);
    } catch (err) {
      params = null;
    }
    var part = params ? params.get('part') : null;
    var item = params ? params.get('item') : null;
    var good = item !== null && ITEM_PATTERN.test(item);
    var known = PARTS.indexOf(part) !== -1;
    // Quick 261127-kn7: a day counts only on History and only as a whole
    // calendar day; a bad day, or a day on another part, is dropped.
    var day = params ? params.get('day') : null;
    var goodDay = day !== null && part === 'history' && isDay(day);
    // Quick 261201-mmp: show counts only as map and only on a list part.
    var show = params ? params.get('show') : null;
    var goodShow = show === SHOW_MAP_PARAM && LIST_PARTS.indexOf(part) !== -1;
    return {
      part: known ? part : '',
      item: good ? Number(item) : null,
      day: goodDay ? day : '',
      map: goodShow,
      bad: (item !== null && !good) || (part !== null && !known) || (day !== null && !goodDay) || (show !== null && !goodShow)
    };
  }

  // defaultPart is the part the laptop opens on a bare address: the first
  // list in menu order that has items, else Flagged by people.
  function defaultPart() {
    for (var i = 0; i < LIST_PARTS.length; i += 1) {
      if (itemsOf(LIST_PARTS[i]).length > 0) {
        return LIST_PARTS[i];
      }
    }
    return 'people';
  }

  // writeAddress puts a view in the address. A push from a card marks the new
  // entry as one Back can return from to the list, and a push from the menu as
  // one Back can return from to the menu; a replace keeps that mark while the
  // view stays an item (the next item after a decision) or a part.
  function writeAddress(part, item, how) {
    var url = part === '' ? window.location.pathname : viewHref(part, item, mapPart !== '' && mapPart === part);
    var old = window.history.state;
    var state = { mod: true };
    // Owner 2026-12-08: a report and a comment may share an id, so an item
    // of Removed keeps in its history entry which list it was opened from,
    // and route opens it from that list again.
    if (part === 'removed' && item !== null && removedUi) {
      state.removedOf = removedOf;
    }
    if (how === 'push') {
      state.back = item !== null ? 'list' : 'menu';
      window.history.pushState(state, '', url);
    } else if (how === 'replace') {
      if (old && old.mod === true && old.back === (item !== null ? 'list' : 'menu')) {
        state.back = old.back;
      }
      window.history.replaceState(state, '', url);
    }
  }

  // rememberList keeps the scroll position and the card a list is left from
  // in its own history entry, so Back returns to the same place.
  function rememberList(id) {
    var old = window.history.state;
    var state = { mod: true, scroll: window.scrollY || 0, card: id };
    if (old && old.mod === true && old.back) {
      state.back = old.back;
    }
    window.history.replaceState(state, '', viewHref(current.part, null, mapPart !== '' && mapPart === current.part));
    lastCard[current.part] = id;
  }

  function focusOn(el, still) {
    if (!el) {
      return;
    }
    if (el.getAttribute('tabindex') === null && /^H[12]$/.test(el.tagName)) {
      el.setAttribute('tabindex', '-1');
    }
    if (still) {
      el.focus({ preventScroll: true });
    } else {
      el.focus();
    }
  }

  function cardFor(part, id) {
    var listEl = listElOf(part);
    if (!listEl || !isReportId(Number(id))) {
      return null;
    }
    return listEl.querySelector('a[data-mod-item="' + Number(id) + '"]');
  }

  // showGone shows "That item is no longer in this list." at the top of a
  // part, or hides it.
  function showGone(part, on) {
    Object.keys(views).forEach(function (key) {
      var view = views[key];
      if (view.gone) {
        view.gone.hidden = !(on && key === part);
      }
    });
    var listEl = on ? listElOf(part) : null;
    if (!listEl || !views[part] || views[part].gone) {
      return;
    }
    var gone = makeEl('p', 'inline-note mod-gone');
    Pinalert.setText(gone, GONE_LINE);
    listEl.parentNode.insertBefore(gone, listEl);
    views[part].gone = gone;
  }

  function placeLine(at, total) {
    return (at + 1) + ' of ' + total;
  }

  // placeOf is a report's place from the server (quick 261201-mmp), or null
  // when it sent none or one off the map.
  function placeOf(report) {
    if (!report || typeof report.lat !== 'number' || typeof report.lon !== 'number' ||
        !isFinite(report.lat) || !isFinite(report.lon) || Math.abs(report.lat) > 90 || Math.abs(report.lon) > 180) {
      return null;
    }
    return { lat: report.lat, lon: report.lon };
  }

  // pinLabel is a pin's one line label and name: the type, the severity, the
  // count when the list has one, and Approximate place for a cell centre.
  function pinLabel(report, count, part) {
    var words = [Pinalert.categoryLabel(report.category)];
    var severity = severityWord(report.severity);
    if (severity !== '') {
      words.push(severity);
    }
    // Amended 2026-12-08 (owner): only the comments of Removed give it a
    // count, which says how many of them are on the report.
    if (count > 0 && part === 'removed') {
      words.push(plural(count, ' removed comment', ' removed comments'));
    } else if (count > 0) {
      words.push(part === 'comments' ? plural(count, ' flagged comment', ' flagged comments') : plural(count, ' flag', ' flags'));
    }
    if (report.approximate === true) {
      words.push(APPROXIMATE_WORD);
    }
    return words.join(PIN_JOINER);
  }

  function makePin(id, place, report, count, part) {
    return { id: id, lat: place.lat, lon: place.lon, category: report.category, severity: report.severity, count: count,
      approximate: report.approximate === true, label: pinLabel(report, count, part) };
  }

  // mapPins are the pins of a list part in list order: one per report with a
  // place. Flagged by people counts each report's flags. Flagged comments has
  // one pin per report, counting its comments on the list, and the pin opens
  // the first of them. missing counts the reports left off for want of a
  // place (on Comments, each report once, and each comment with no report).
  // Amended 2026-12-08 (owner): both read itemsOf, so the map shows the items
  // the reason filter shows. Amended 2026-12-08 (owner: "it should have a
  // dropdown for comments and reports"): Removed showing its comments has
  // one pin per report the same way, counting its removed comments.
  function mapPins(part) {
    var pins = [];
    var missing = 0;
    if (part === 'comments' || (part === 'removed' && showsRemovedComments())) {
      var byReport = {};
      var order = [];
      var unplaced = {};
      itemsOf(part).forEach(function (comment) {
        var report = comment.report;
        var place = placeOf(report);
        if (!place || !isReportId(report.id)) {
          var rid = report && isReportId(report.id) ? report.id : comment.report_id;
          var gone = isReportId(rid) ? String(rid) : 'c' + comment.id;
          if (!unplaced[gone]) {
            unplaced[gone] = true;
            missing += 1;
          }
          return;
        }
        var key = String(report.id);
        if (byReport[key]) {
          byReport[key].count += 1;
          return;
        }
        byReport[key] = { id: comment.id, place: place, report: report, count: 1 };
        order.push(byReport[key]);
      });
      return {
        pins: order.map(function (p) {
          return makePin(p.id, p.place, p.report, p.count, part);
        }),
        missing: missing
      };
    }
    itemsOf(part).forEach(function (report) {
      var place = placeOf(report);
      if (place) {
        pins.push(makePin(report.id, place, report, part === 'people' ? toCount(report.flags && report.flags.total) : 0, part));
      } else {
        missing += 1;
      }
    });
    return { pins: pins, missing: missing };
  }

  // noPlaceLine is the one line under a map: nothing to place, or how many
  // reports have no place, or '' when every report is on the map.
  function noPlaceLine(pins, missing) {
    if (pins === 0) {
      return NO_PLACES_LINE;
    }
    if (missing > 0) {
      return plural(missing, ' report has no place.', ' reports have no place.');
    }
    return '';
  }

  // setMapToggle shows a list part's map button only while the list has
  // items, and turns it into the list button while its map is shown.
  function setMapToggle(button, mapOn, empty) {
    var words = mapOn ? SHOW_LIST_LABEL : SHOW_MAP_LABEL;
    button.hidden = empty;
    button.setAttribute('aria-label', words);
    button.setAttribute('title', words);
    var icon = button.querySelector('.mod-map-toggle__icon');
    if (icon) {
      icon.className = 'auth-icon mod-map-toggle__icon ' + (mapOn ? 'mod-map-toggle__icon--list' : 'mod-map-toggle__icon--map');
    }
  }

  // onMapState follows the map as it loads: busy while the scripts come, the
  // error line when Leaflet did not load, with the empty map box hidden
  // (renderMap shows it again on the next show).
  function onMapState(state) {
    if (state === 'loading') {
      mapUi.canvas.setAttribute('aria-busy', 'true');
      return;
    }
    mapUi.canvas.removeAttribute('aria-busy');
    mapUi.error.hidden = state !== 'failed';
    if (state === 'failed') {
      mapUi.canvas.hidden = true;
    }
  }

  // openFromMap opens the item of a pin, as its card would, while that part's
  // map is on screen.
  function openFromMap(part, id) {
    if (current.part !== part || current.item !== null || mapPart !== part || itemIndex(part, id) === -1) {
      return;
    }
    go(part, Number(id), 'push', 'heading');
  }

  // renderMap shows the map of the open list part in place of its list, when
  // the address asks for it and the list has items, and sets every map
  // button. It answers whether the map is on screen. A list with nothing to
  // place shows its one line instead, and never loads the map.
  function renderMap(mode, part) {
    if (!mapUi) {
      return false;
    }
    var on = mode === 'part' && mapPart !== '' && mapPart === part && itemsOf(part).length > 0;
    LIST_PARTS.forEach(function (key) {
      var listEl = listElOf(key);
      if (listEl) {
        listEl.hidden = on && key === part;
      }
      if (mapUi.toggles[key]) {
        setMapToggle(mapUi.toggles[key], on && key === part, itemsOf(key).length === 0);
      }
    });
    mapUi.holder.hidden = !on;
    if (!on) {
      if (window.PinalertModMap) {
        window.PinalertModMap.hide();
      }
      return false;
    }
    var placed = mapPins(part);
    var pins = placed.pins;
    var ready = pins.length > 0 && !!window.PinalertModMap;
    var line = noPlaceLine(pins.length, placed.missing);
    Pinalert.setText(mapUi.none, line);
    mapUi.none.hidden = line === '';
    mapUi.canvas.hidden = !ready;
    mapUi.error.hidden = pins.length === 0 || ready;
    if (ready) {
      var ids = pins.map(function (p) { return p.id; }).join(',');
      // Owner 2026-12-08: a report and a comment may share an id, so the key
      // of Removed names the list it shows, and a switch draws the map again.
      var keyPart = part === 'removed' && showsRemovedComments() ? 'removed-comments' : part;
      window.PinalertModMap.show(mapUi.canvas, pins, keyPart + ':' + ids, function (id) {
        openFromMap(part, id);
      }, onMapState);
    }
    return true;
  }

  // onMapToggle switches the open list part between its list and its map. The
  // address is replaced, so Back still leaves the part, and focus stays on
  // the button, whose name now says what it will show.
  function onMapToggle(button) {
    var part = button.getAttribute('data-mod-map-toggle');
    if (LIST_PARTS.indexOf(part) === -1 || current.part !== part || current.item !== null) {
      return;
    }
    mapPart = mapPart === part ? '' : part;
    writeAddress(part, null, 'replace');
    render(part, null, { focus: 'keep' });
  }

  // drawItem draws one item, with its place in its list, and answers its
  // heading. Only one item is on the page at a time. Amended 2026-11-27
  // (owner, quick 261127-kcd): the name of the item goes in the top row's
  // slot, which is emptied first on every draw, so a name never stays from
  // the item before.
  function drawItem(part, id) {
    clearChildren(itemName);
    clearChildren(itemBox);
    entries = {};
    commentEntries = {};
    var entry = null;
    var place = '';
    if (part === 'find') {
      if (!findState || String(findState.id) !== String(id)) {
        return null;
      }
      entry = buildRow(findState.report, 'find', findState.lists);
      place = foundMessage(findState.id);
    } else if (part === 'history') {
      // Quick 261127-kn7: a History decision.
      var drawn = drawHistoryItem(id);
      if (!drawn) {
        return null;
      }
      entry = drawn.entry;
      place = drawn.place;
    } else {
      var items = itemsOf(part);
      var at = itemIndex(part, id);
      if (at === -1) {
        return null;
      }
      if (part === 'comments') {
        entry = buildCommentRow(items[at]);
      } else if (part === 'removed' && showsRemovedComments()) {
        entry = buildRemovedCommentRow(items[at]);
      } else {
        entry = buildRow(items[at], partList(part).key, null);
      }
      place = placeLine(at, items.length);
    }
    Pinalert.setText(itemPlace, place);
    itemName.appendChild(entry.name);
    itemBox.appendChild(entry.row);
    return document.getElementById(entry.row.getAttribute('aria-labelledby'));
  }

  // render shows one view. part is a word of PARTS, or '' for the menu, and
  // item an id or null. opts.focus is 'heading' (a new view: the top of the
  // page and its heading), 'back' (the card or menu row the moderator came
  // from, at the scroll position kept in opts.scroll) or 'keep' (focus and
  // scroll stay, as on a refresh). opts.gone shows the no longer line.
  function render(part, item, opts) {
    var before = current;
    var mode = part === '' ? 'menu' : (item !== null ? 'item' : 'part');
    current = { part: part, item: item };
    root.setAttribute('data-mod-view', mode);
    Object.keys(views).forEach(function (key) {
      views[key].hidden = !(mode === 'part' && key === part);
    });
    itemView.hidden = mode !== 'item';
    if (mode !== 'item') {
      // Quick 261127-kcd: no name stays in the hidden top row.
      clearChildren(itemName);
    }
    Object.keys(menuRows).forEach(function (key) {
      if (key === part) {
        menuRows[key].setAttribute('aria-current', 'page');
      } else {
        menuRows[key].removeAttribute('aria-current');
      }
    });
    showGone(part, mode === 'part' && opts.gone === true);
    var onMap = renderMap(mode, part);
    var heading = pageHeading;
    if (mode === 'item') {
      heading = drawItem(part, item) || pageHeading;
    } else if (mode === 'part' && views[part]) {
      heading = views[part].querySelector('h2') || pageHeading;
    }
    if (opts.focus === 'heading') {
      window.scrollTo(0, 0);
      focusOn(heading, true);
    } else if (opts.focus === 'back' && onMap) {
      // Quick 261201-mmp: Back to a map puts focus on the pin the item was
      // opened from, else on the list button, never on a hidden card.
      var pin = before.part === part && before.item !== null ? before.item : (opts.card !== undefined ? opts.card : lastCard[part]);
      if (pin === undefined || pin === null || !window.PinalertModMap || !window.PinalertModMap.focusPin(pin)) {
        focusOn(mapUi.toggles[part] || heading, false);
      }
    } else if (opts.focus === 'back') {
      var target = null;
      if (mode === 'menu') {
        target = menuRows[before.part] || null;
      } else if (mode === 'part' && before.part === part) {
        target = cardFor(part, before.item !== null ? before.item : lastCard[part]);
      }
      // A list reached by Forward from the menu, or Back after its last card
      // was decided, takes the card its history entry kept, if it is still
      // there. With no card, the list opens at its top on its heading, so focus
      // never lands on a heading scrolled out of view.
      if (!target && mode === 'part' && opts.card !== undefined) {
        target = cardFor(part, opts.card);
      }
      if (typeof opts.scroll === 'number' && target) {
        window.scrollTo(0, opts.scroll);
        focusOn(target, true);
      } else if (target) {
        focusOn(target, false);
      } else {
        window.scrollTo(0, 0);
        focusOn(heading, true);
      }
    }
  }

  // go opens a view from inside the page: it writes the address (push or
  // replace; 'none' leaves it) and draws the view.
  function go(part, item, how, focus) {
    // Quick 261201-mmp: the map stays only on the part it was asked for.
    if (part !== mapPart) {
      mapPart = '';
    }
    if (how === 'push' && item !== null && current.item === null && current.part === part) {
      rememberList(item);
    }
    writeAddress(part, item, how);
    render(part, item, { focus: focus });
  }

  // moveOn opens the item now at index in a list, after the one there was
  // decided or handled elsewhere, and replaces the address, so Back still
  // lands on the list. With no item left there, it goes back to the list: by
  // the browser's own Back when the list is the entry before, so no extra
  // entry is left behind. Amended 2026-11-25 (review of quick 261125-mds):
  // when every loaded item of a list over the server's cap is used up and the
  // server still counts more, the lists are read once again first and the
  // first new item opens in place (settleView calls moveOn again with
  // reloaded true, so a count that disagrees with its list never reloads in a
  // loop).
  function moveOn(part, index, reloaded) {
    var items = itemsOf(part);
    if (index < items.length) {
      go(part, items[index].id, 'replace', 'heading');
      return;
    }
    if (reloaded !== true && current.item !== null && moreOnServer(part)) {
      pendingMove = { part: part, id: current.item, index: 0 };
      loadLists(false);
      return;
    }
    var state = window.history.state;
    if (state && state.mod === true && state.back === 'list') {
      window.history.back();
      return;
    }
    go(part, null, 'replace', 'heading');
  }

  // goBack is the Back button of a part (to the menu, phone only) and of an
  // item (to its list, or to Find a report).
  function goBack() {
    var state = window.history.state;
    if (current.item !== null) {
      if (state && state.mod === true && state.back === 'list') {
        window.history.back();
        return;
      }
      go(current.part, null, 'replace', 'back');
      return;
    }
    if (current.part !== '') {
      if (state && state.mod === true && state.back === 'menu') {
        window.history.back();
        return;
      }
      go('', null, 'replace', 'back');
    }
  }

  // route draws the view the address names. mode is 'load' (the first draw,
  // before the lists are in), 'settle' (the lists are in) or 'pop' (the
  // browser's Back or Forward). An address that names no known view, or an
  // item not in its list, is replaced by the view shown.
  function route(mode) {
    var addr = readAddress();
    var part = addr.part;
    var item = addr.item;
    var fix = addr.bad;
    var gone = false;
    var state = window.history.state;
    // Quick 261201-mmp: the map of a list part is asked for by the address.
    mapPart = addr.map ? part : '';
    // Owner 2026-12-08: an item of Removed opens from the list its history
    // entry names (writeAddress), so Back, Forward and a reload of an item
    // open the same comment or report; the select follows. A list entry
    // names none, so the choice stays, and a reload of the list starts on
    // Reports.
    if (part === 'removed' && item !== null && removedUi && state && state.mod === true &&
        REMOVED_OF.indexOf(state.removedOf) !== -1 && state.removedOf !== removedOf) {
      setRemovedOf(state.removedOf);
    }
    if (part === '' && isLaptop() && listsLoaded) {
      part = defaultPart();
      fix = true;
    }
    // Quick 261127-kn7: History reads its day first, then routes again once.
    // An item must be a key of the day loaded; a report item reads its Find
    // answer first.
    if (part === 'history' && historyUi) {
      var needRead = !historyLoaded || (addr.day !== '' && addr.day !== historyDay) || historyStale;
      // Amended 2026-11-27 (quick 261127-kn7 review): a read already on its
      // way for this day is waited for, and the address is routed again when
      // it settles (Forward to an item while a decision's read runs opens the
      // item).
      if (needRead && !historyRerouting) {
        render('history', null, { focus: 'keep' });
        var reading = historyLoading && (addr.day === '' || addr.day === historyAsked) ? historyLoading : loadHistory(addr.day);
        reading.then(function () {
          historyRerouting = true;
          route(mode);
          historyRerouting = false;
        });
        return;
      }
      if (item !== null) {
        var at = itemIndex('history', item);
        if (at === -1) {
          item = null;
          gone = true;
          fix = true;
        } else if ((historyData[at].item === 'report' || (historyData[at].item === 'comment' && isReportId(historyData[at].report_id))) &&
            !(historyFound && historyFound.key === item)) {
          // Amended 2026-11-30 (owner, quick 261130-vb9): a comment reads its
          // report first too.
          render('history', null, { focus: 'keep' });
          openHistoryItem(item, 'none');
          return;
        }
      }
    }
    if (item !== null && LIST_PARTS.indexOf(part) === -1 && part !== 'find' && part !== 'history') {
      item = null;
      fix = true;
    }
    if (item !== null && LIST_PARTS.indexOf(part) !== -1) {
      if (!listsLoaded) {
        render(part, null, { focus: 'keep' });
        return;
      }
      // Owner 2026-12-08: an item the reason filter hides (Forward after
      // another reason was picked) opens with the filter back on All.
      if (itemIndex(part, item) === -1 && chosenReason(part) !== '' && allItemsOf(part).some(function (it) {
        return String(it.id) === String(item);
      })) {
        reasonFilter[part] = '';
        redrawPart(part);
      }
      if (itemIndex(part, item) === -1) {
        item = null;
        gone = true;
        fix = true;
      }
    }
    if (part === 'find' && item !== null && !(findState && String(findState.id) === String(item))) {
      render('find', null, { focus: 'keep' });
      if (!finding) {
        findInput.value = String(item);
        findReport(String(item), 'none');
      }
      return;
    }
    if (fix) {
      writeAddress(part, item, 'replace');
    }
    var opts = { focus: mode === 'pop' ? 'back' : 'keep', gone: gone };
    if (mode === 'pop' && state && typeof state.scroll === 'number' && item === null) {
      opts.scroll = state.scroll;
      if (isReportId(Number(state.card))) {
        opts.card = Number(state.card);
      }
    }
    render(part, item, opts);
  }

  // settleView runs after every load of the lists: it moves on from an item
  // another moderator handled first, or draws the view on screen again from
  // the new lists.
  function settleView() {
    var move = pendingMove;
    pendingMove = null;
    // Quick 261127-kn7: a History item handled elsewhere is read again, with
    // History, and drawn with the state now.
    if (move && move.part === 'history') {
      if (isShowing('history', move.id)) {
        reloadHistoryItem(move.id);
        return;
      }
      move = null;
    }
    if (move && isShowing(move.part, move.id)) {
      if (move.part === 'find') {
        findReport(String(move.id), 'replace');
        return;
      }
      var at = itemIndex(move.part, move.id);
      moveOn(move.part, filterRanOut(move.part, move.reason) ? Infinity : (at === -1 ? move.index : at + 1), true);
      return;
    }
    route('settle');
  }

  function onPopState() {
    route('pop');
  }

  function onWidthChange() {
    if (current.part === '' && isLaptop() && listsLoaded) {
      go(defaultPart(), null, 'replace', 'keep');
    }
  }

  // plainClick is a click with no key held and the main button, the only one
  // the page takes over; any other keeps the link's own meaning (a new tab).
  function plainClick(evt) {
    return !(evt.defaultPrevented || evt.button > 0 || evt.metaKey || evt.ctrlKey || evt.shiftKey || evt.altKey);
  }

  // onCard opens the item of a card in the part the card belongs to.
  function onCard(card, evt) {
    var id = Number(card.getAttribute('data-mod-item'));
    var view = card.closest('[data-mod-view-part]');
    var part = view ? view.getAttribute('data-mod-view-part') : current.part;
    if (part === 'history') {
      // Quick 261127-kn7: a History card reads its report first.
      if (plainClick(evt) && isReportId(id) && itemIndex('history', id) !== -1) {
        evt.preventDefault();
        openHistoryItem(id, 'push');
      }
      return;
    }
    if (!plainClick(evt) || !isReportId(id) || itemIndex(part, id) === -1) {
      return;
    }
    evt.preventDefault();
    go(part, id, 'push', 'heading');
  }

  function onMenuRow(row, evt) {
    var part = row.getAttribute('data-mod-part');
    if (!plainClick(evt) || PARTS.indexOf(part) === -1) {
      return;
    }
    evt.preventDefault();
    if (part === current.part && current.item === null) {
      render(part, null, { focus: 'heading' });
      return;
    }
    go(part, null, 'push', 'heading');
    // Quick 261127-kn7: History opened from the menu reads its day again (the
    // day last shown, else today).
    if (part === 'history') {
      loadHistory(historyDay);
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
      // Quick 261127-kn7: Refresh lists reads History again while it is open.
      if (current.part === 'history') {
        historyStale = true;
      }
      loadLists(true);
      return;
    }
    // Quick 261201-mmp: the map button of a list part.
    var mapToggle = mapUi ? target.closest('button[data-mod-map-toggle]') : null;
    if (mapToggle) {
      onMapToggle(mapToggle);
      return;
    }
    // Owner 2026-12-08: a button of a reason filter row.
    var filterButton = target.closest('button[data-mod-filter]');
    if (filterButton) {
      onFilterButton(filterButton);
      return;
    }
    // Quick 261125-mds: a card opens its item, a menu row its part, and Back
    // goes up one view.
    var card = target.closest('a[data-mod-item]');
    if (card) {
      onCard(card, evt);
      return;
    }
    var menuRow = target.closest('a[data-mod-part]');
    if (menuRow) {
      onMenuRow(menuRow, evt);
      return;
    }
    if (target.closest('button[data-mod-back]')) {
      goBack();
      return;
    }
    // Quick 261127-kn7: Previous day and Next day.
    if (historyUi && target.closest('#mod-history-prev')) {
      onHistoryStep(-1);
      return;
    }
    if (historyUi && target.closest('#mod-history-next')) {
      onHistoryStep(1);
      return;
    }
    // Quick 261130-vb9: the decision box's own buttons, before the comment
    // buttons, as its attribute is its own.
    var decideBoxPart = decideBox ? target.closest('#mod-decide-confirm') : null;
    if (decideBoxPart) {
      onDecideBoxClick(target);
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
    // Amended 2026-11-30 (owner, quick 261130-vb9: "If you're like removing
    // it, it's gonna pop up anyway, and if you're like even accepting it,
    // you'll see that pop up"): every decision opens a box and sends nothing
    // yet; the box's button sends with the box's words.
    if (action === 'remove') { openRemoveConfirm(entry); return; }
    if (action === 'keep' || action === 'restore' || action === 'keep-removed') { openDecideConfirm(entry, action); }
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
  // Quick 261127-kn7: one delegated listener writes the counter of the
  // message field typed in.
  root.addEventListener('input', onRootInput);
  // Quick 261127-kn7: a change in the History date box opens that day.
  if (historyUi) {
    historyUi.input.addEventListener('change', onHistoryDayChange);
    // Amended 2026-11-27 (quick 261127-kn7 review): and leaving it puts a
    // half typed value right.
    historyUi.input.addEventListener('blur', onHistoryDayBlur);
  }
  // Owner 2026-12-08: a change of the Show select of Removed.
  if (removedUi) {
    removedUi.select.addEventListener('change', onRemovedOf);
  }
  findForm.addEventListener('submit', onFindSubmit);
  if (ratingsUi) {
    ratingsUi.form.addEventListener('submit', onRatingsSubmit);
    ratingsUi.box.addEventListener('cancel', onRatingsBoxCancel);
  }
  if (removeBox) {
    removeBox.box.addEventListener('cancel', onRemoveBoxCancel);
  }
  if (decideBox) {
    decideBox.box.addEventListener('cancel', onDecideBoxCancel);
  }
  // Quick 261125-mds: the browser's Back and Forward redraw the view the
  // address names, and a window that grows to laptop width while the phone
  // menu is shown opens the first part beside it.
  window.addEventListener('popstate', onPopState);
  if (laptopQuery && typeof laptopQuery.addEventListener === 'function') {
    laptopQuery.addEventListener('change', onWidthChange);
  }
  route('load');
  loadLists(false);
}());
