// comments.js is the comments half of the report page (Phase 8 plan 16, PAGE-02,
// D-02, D-12, D-13, D-15, UI-SPEC Surface 7). It is mount agnostic: the page
// builder (report-page.js) gives it an empty mount point and forwards update,
// open and close, and it holds no breakpoint test and no host class. The phone
// and the laptop panel draw the same nodes; placement and the line arrangement
// are CSS (comments.css, phone.css, report-panel.css).
//
// The server decides who sees what: held comments reach only their author,
// names that have not cleared screening arrive as New member, a deleted or
// removed comment arrives as a placeholder. The client never filters and never
// guesses; it shows what it is sent. Every word, name and server sentence
// reaches the page through text nodes (Pinalert.setText, createTextNode), so no
// markup is ever parsed. The one bold part of a comment is the leading
// @username of a reply, made with createElement, and only when it is exactly
// the name the server sent as reply_to_author (review W3). Plan 08-17 adds Like
// (a thumbs up and nothing else, the count and the pressed state written only
// from the server's answer), Delete (the author's, behind the app's confirm
// box) and Flag (everyone else's, through the Flag dialog's comment mode) to
// the meta line after the Reply button. A deleted or removed placeholder has
// none of them. Quick 261030-u78 (WR-E04, D-12) adds Block right after Flag on
// every comment by someone else whose name is shown (never on a New member
// comment, review CR-01): a real button that asks first in its own
// confirm box and only then sends POST /api/comments/{id}/block-author, after
// which the list is read again at once so the blocked person's words go.
//
// Amended 2026-11-23 (quick 261123-p5w, owner: "i think we should show the
// comments section how instagram does"): the controls moved. The line under a
// comment is "2 min ago · Reply" on both sizes, with the username and the words
// on one running line above it. The thumbs up and its count sit at the right
// end of the comment, and Delete, Flag and Block sit in the small menu of one
// More button at the right end of the line under the words (only the items
// that apply; no More when none does). The
// menu follows the profile More menu's pattern, and every box an item opens
// gives focus back to More. The same nodes serve the report page and the report
// window of a profile.
//
// The list is built once and refreshed in place: a node map by comment id
// means a poll, a post or a vote updates or inserts nodes and never rebuilds
// the list or the box, so typed words, focus, the selection and every open
// thread survive (research Pitfall 6). The box counts code points with
// Array.from, as the server counts runes; the textarea carries no length
// attribute because that counts UTF-16 units and would cut Telugu or emoji
// text short (research Pitfall 7, review W2). The box stops every key event at
// the form so Leaflet's keyboard handling and map.js never see typing
// (research Pitfall 9).
//
// Amended 2026-11-27 (owner, quick 261127-03h: "we should have the comment
// section also"): the Demo page builds these comments too, through the Demo's
// two seams. Every call goes to apiBase() + '/reports/{id}/comments' or
// apiBase() + '/comments/{id}/{verb}', which is /api on every real page and the
// visit's sandbox path on the Demo page (window.PinalertApiBase, set by
// api-base.js). A page marked data-demo="1" with no usable base fails closed:
// nothing is sent and the section shows its error line. On the Demo page
// (isDemoPage) Flag and Block are never offered, as the Demo has no route for
// either; the box, Reply, Like and Delete are unchanged. The profile page has
// no base and no data-demo, so it stays on /api.
//
// Amended 2026-11-27 (quick 261127-lp0): Escape closes the innermost open
// thing first. trust.js listens for Escape on the whole page in the capture
// phase, so it runs before any handler here, and it closed the laptop panel
// or the phone report page while a More menu or a reply was open. Now an open
// More menu, and the box while it holds a reply, carry the attribute
// data-escape-first (ESCAPE_FIRST), and trust.js stands aside while focus is
// inside a marked element. The marker is set and removed in the same
// functions that open and close the menu (openMenu, closeMenu) and the reply
// (startReply, clearReplyTarget), and every control it covers has its own
// Escape: the menu's items, the text field, Cancel reply and Post. So the
// first Escape closes the menu or drops the reply, and the next reaches the
// panel.
window.PinalertComments = (function () {
  'use strict';

  // Quick 261130-vb9: how long a comment a moderator's link names keeps its
  // mark, and the plain digits such an id must be (map.js REPORT_ID_TEXT).
  // Amended 2026-12-02 (owner, quick 261202-fmk): the brief mark is left to a
  // removed, deleted or hidden comment; a live one keeps the Flagged mark.
  var LINKED_MARK_MS = 2000;
  var LINK_ID_TEXT = /^[1-9][0-9]{0,17}$/;
  var FLAGGED_TAG = 'Flagged';
  var COMMENTS_POLL_MS = 30000;
  var COMMENTS_TIMEOUT_MS = 10000;
  var COMMENT_MAX = 280;
  var COUNTER_FROM = 40;
  var COUNTER_NEAR = 10;
  var COUNTER_END = 0;
  // The band past the limit, so "N too many" is spoken once on crossing
  // (quick 261127-lp0).
  var COUNTER_OVER = -1;
  var OVER_WORDS = ' too many';
  var SKELETON_COMMENTS = 3;
  var INPUT_MAX_HEIGHT = 120;
  var STATUS_CREATED = 201;
  var STATUS_CONFLICT = 409;
  var STATUS_GONE = 404;

  var HEADING = 'Comments';
  var REPLY_LABEL = 'Reply';
  var REPORTER_TAG = 'Reporter';
  var VIEW_ONE = 'View 1 reply';
  var HIDE_REPLIES = 'Hide replies';
  var SHOW_MORE = 'Show more comments';
  var PLACEHOLDER = 'Add a comment…';
  var ASK_LABEL = 'Add a comment';
  var POST_LABEL = 'Post';
  var POSTING_LABEL = 'Posting…';
  var REPLYING_TO = 'Replying to ';
  var CANCEL_REPLY = 'Cancel reply';
  var POSTED_STATUS = 'Comment posted.';
  var EMPTY_LINE = 'No comments yet.';
  var CLOSED_LINE = 'Comments are closed';
  var HELD_LINE = 'Waiting for a text check. Only you can see it until then.';
  var ERROR_TITLE = "Couldn't load comments";
  var ERROR_LINE = 'Check your connection and try again.';
  var OFFLINE_LINE = "You're offline, so comments can't load. Try again when you have a signal.";
  var RETRY_LABEL = 'Try again';
  var MORE_ERROR = "Couldn't load more comments. Try again.";
  var SHOW_MORE_REPLIES = 'Show more replies';
  var MORE_REPLIES_ERROR = "Couldn't load more replies. Try again.";
  var OFFLINE_POST = "You're offline, so this comment wasn't posted. Your words are still here. Try again when you have a signal.";
  var POST_ERROR = "Couldn't post your comment. Try again.";
  var DELETED_LINE = 'Comment deleted';
  var REMOVED_LINE = 'Comment removed';
  // P9-C31: a comment of someone you blocked that others answered (D-12).
  var HIDDEN_LINE = 'Comment hidden';
  var KIND_USER = 'user';
  var LIKE_LABEL = 'Like';
  var DELETE_LABEL = 'Delete';
  var DELETE_NAME = 'Delete your comment';
  var FLAG_LABEL = 'Flag';
  var FLAG_NAME = 'Flag this comment';
  var FLAGGED_LABEL = 'Flagged';
  var DELETED_STATUS = 'Comment deleted.';
  var OFFLINE_ACTION = "You're offline, so this wasn't saved. Try again when you have a signal.";
  var ACTION_ERROR = "Couldn't save that. Try again.";
  var STATUS_OK = 200;
  // Quick 261124-v8n (owner 2026-11-24): a page drawn for a moderator account
  // carries data-read-only on its root element. The account is view only, so the
  // comments stay readable but there is no box, no Reply, no Like (the count
  // shows as plain text, as on a closed report) and no Delete, Flag or Block
  // menu. The server refuses those writes for it anyway.
  var VIEW_ONLY = !!(document.documentElement && typeof document.documentElement.hasAttribute === 'function' &&
    document.documentElement.hasAttribute('data-read-only'));
  var DELETE_QUESTION = 'Delete this comment?';
  var DELETE_BOX_ID = 'comment-delete-confirm';
  var DELETE_TITLE_ID = 'comment-delete-title';
  var DELETE_CANCEL_ID = 'comment-delete-cancel';
  var DELETE_YES_ID = 'comment-delete-yes';
  // Quick 261030-u78 (WR-E04): Block beside Flag, its box and its words.
  // Block is offered only where the name is shown (review CR-01, 2026-10-30),
  // so there are no words for a person whose name is not shown.
  var BLOCK_LABEL = 'Block';
  // Amended 2026-12-09 (owner: "If we blocked it, just keep it hidden. We don't
  // have to see it."): a block now hides their reports from you too, so the
  // line names both.
  var BLOCK_LINE_SEEN = 'You will not see their reports or comments. They are not told.';
  var BLOCK_LINE_SETTINGS = 'You can unblock them in Settings, Blocked people.';
  var BLOCK_BOX_ID = 'comment-block-confirm';
  var BLOCK_TITLE_ID = 'comment-block-title';
  var BLOCK_TEXT_ID = 'comment-block-text';
  var BLOCK_CANCEL_ID = 'comment-block-cancel';
  var BLOCK_YES_ID = 'comment-block-yes';
  // Quick 261123-p5w: the More button that holds Delete, Flag and Block.
  var MORE_NAME = 'More for this comment';
  var MENU_NAME = 'Comment options';
  var STATUS_NO_CONTENT = 204;
  var TOAST_MS = 4000;
  // Quick 261127-lp0: an open More menu and the box while it holds a reply
  // carry this attribute, and trust.js leaves Escape to them while focus is
  // inside.
  var ESCAPE_FIRST = 'data-escape-first';

  // The base of every comments call: '/api' on every real page, the visit's
  // sandbox path on the Demo page (api-base.js sets window.PinalertApiBase).
  // The same rule as votes.js and report-page.js, fail closed included (Phase 5
  // review fix CR-B02): when api-base.js did not run, the base is read from the
  // page with the same check, and a page marked data-demo="1" with no usable
  // base answers null, so nothing is sent, never to the real /api.
  var SAFE_BASE = /^\/(?!\/)[A-Za-z\d\/_-]*$/;

  function pageCarrier(attr) {
    var shell = typeof document.getElementById === 'function' ? document.getElementById('app-shell') : null;
    if (shell && typeof shell.getAttribute === 'function' && shell.getAttribute(attr) !== null) {
      return shell;
    }
    if (typeof document.querySelector !== 'function') {
      return null;
    }
    try {
      return document.querySelector('main[' + attr + ']');
    } catch (err) {
      return null;
    }
  }

  function apiBase() {
    var base = window.PinalertApiBase;
    if (typeof base === 'string' && base !== '') {
      return base;
    }
    var carrier = pageCarrier('data-api-base');
    var own = carrier ? carrier.getAttribute('data-api-base') : null;
    if (typeof own === 'string' && SAFE_BASE.test(own) && own.replace(/\/+$/, '') !== '') {
      return own.replace(/\/+$/, '');
    }
    var demo = pageCarrier('data-demo');
    return demo && demo.getAttribute('data-demo') === '1' ? null : '/api';
  }

  // isDemoPage is true on the Demo page, even when api-base.js failed to load:
  // the flag it sets, or the page carrier's own data-demo="1".
  function isDemoPage() {
    if (window.PinalertDemoPage === true) {
      return true;
    }
    var demo = pageCarrier('data-demo');
    return !!(demo && demo.getAttribute('data-demo') === '1');
  }

  var seqId = 0;

  // The Delete box is one dialog in the page (index.html.tmpl), shared by every
  // comments section, so its buttons are wired once and the section that asked
  // is the one in pendingDelete (Phase 8 plan 17, D-14). It is the .logout-confirm
  // box and behaves like it: the title takes focus, no button looks chosen, only
  // its buttons close it.
  var pendingDelete = null;
  var boundDeleteBox = null;

  function likeName(count) {
    if (count === 1) {
      return LIKE_LABEL + ', 1 like';
    }
    return count > 1 ? LIKE_LABEL + ', ' + count + ' likes' : LIKE_LABEL;
  }

  function likesName(count) {
    return count === 1 ? '1 like' : count + ' likes';
  }

  function onDeleteBoxClose() {
    var asked = pendingDelete;
    pendingDelete = null;
    if (asked && !asked.answered && asked.opener && typeof asked.opener.focus === 'function') {
      asked.opener.focus();
    }
  }

  // openDeleteBox returns false when the page has no box (the browser's own
  // confirm then asks, with the box's own title).
  function openDeleteBox(asked) {
    var box = document.getElementById(DELETE_BOX_ID);
    var title = document.getElementById(DELETE_TITLE_ID);
    var cancelButton = document.getElementById(DELETE_CANCEL_ID);
    var yesButton = document.getElementById(DELETE_YES_ID);
    if (!box || !title || !cancelButton || !yesButton || typeof box.showModal !== 'function') {
      return false;
    }
    if (boundDeleteBox !== box) {
      boundDeleteBox = box;
      cancelButton.addEventListener('click', function () {
        box.close();
      });
      yesButton.addEventListener('click', function () {
        var chosen = pendingDelete;
        if (chosen) {
          chosen.answered = true;
        }
        box.close();
        if (chosen) {
          chosen.run();
        }
      });
      box.addEventListener('close', onDeleteBoxClose);
    }
    pendingDelete = asked;
    box.showModal();
    // The question takes the first focus and no button looks chosen, as the
    // Log out box does (owner, 2026-10-22).
    if (typeof title.focus === 'function') {
      title.focus();
    }
    return true;
  }

  // The Block box is one dialog in the page (index.html.tmpl) like the Delete
  // box, wired once; the section that asked is the one in pendingBlock (quick
  // 261030-u78, WR-E04). The title and its lines are written for each ask
  // through textContent, one p per line, as person.js does for its own box.
  var pendingBlock = null;
  var boundBlockBox = null;

  // A Cancel puts focus back through asked.restore, which picks the comments
  // heading when the comment left the list or became a placeholder while the
  // box was open (review WR-03).
  function onBlockBoxClose() {
    var asked = pendingBlock;
    pendingBlock = null;
    if (!asked || asked.answered) {
      return;
    }
    if (typeof asked.restore === 'function') {
      asked.restore();
    } else if (asked.opener && typeof asked.opener.focus === 'function') {
      asked.opener.focus();
    }
  }

  // openBlockBox returns false when the page has no box (the browser's own
  // confirm then asks, with the box's own title).
  function openBlockBox(asked, titleWords, lines) {
    var box = document.getElementById(BLOCK_BOX_ID);
    var title = document.getElementById(BLOCK_TITLE_ID);
    var text = document.getElementById(BLOCK_TEXT_ID);
    var cancelButton = document.getElementById(BLOCK_CANCEL_ID);
    var yesButton = document.getElementById(BLOCK_YES_ID);
    if (!box || !title || !text || !cancelButton || !yesButton || typeof box.showModal !== 'function') {
      return false;
    }
    if (boundBlockBox !== box) {
      boundBlockBox = box;
      cancelButton.addEventListener('click', function () {
        box.close();
      });
      yesButton.addEventListener('click', function () {
        var chosen = pendingBlock;
        if (chosen) {
          chosen.answered = true;
        }
        box.close();
        if (chosen) {
          chosen.run();
        }
      });
      box.addEventListener('close', onBlockBoxClose);
    }
    pendingBlock = asked;
    title.textContent = titleWords;
    text.textContent = '';
    for (var i = 0; i < lines.length; i += 1) {
      var line = document.createElement('p');
      line.textContent = lines[i];
      text.appendChild(line);
    }
    box.showModal();
    // The question takes the first focus and no button looks chosen.
    if (typeof title.focus === 'function') {
      title.focus();
    }
    return true;
  }

  function element(tag, className) {
    var el = document.createElement(tag);
    el.className = className;
    return el;
  }

  function writeText(node, words) {
    if (node.textContent !== words) {
      Pinalert.setText(node, words);
    }
  }

  function writeClass(node, className) {
    if (node.className !== className) {
      node.className = className;
    }
  }

  function codePoints(text) {
    return Array.from(text).length;
  }

  function viewReplies(count) {
    return count === 1 ? VIEW_ONE : 'View ' + count + ' replies';
  }

  // Past the limit the counter reads "N too many" (quick 261127-lp0); it read
  // "-1 left" before. Post still sends, and the server refuses with its own
  // sentence.
  function leftWords(remaining) {
    if (remaining < COUNTER_END) {
      return String(-remaining) + OVER_WORDS;
    }
    return remaining + ' left';
  }

  // create builds the comments section into mount. The nodes are made here,
  // once. The returned object is { el, heading, closeButton, update, open,
  // close, refresh }.
  //
  // Amended 2026-11-28 (owner, quick 261128-0cw: "i wish the comments open on
  // the side"): opts is optional. opts.closeLabel puts the heading in a head
  // row with a 44px close button of that name, whose press calls
  // opts.onClose; opts.onCount(total) is called whenever the count the heading
  // shows changes. opts.revealPosted true scrolls a new comment into view
  // above the pinned box after a post (review, see revealPosted). Without opts
  // (the profile's report window) the section is built exactly as before.
  function create(report, mount, opts) {
    var options = opts || {};
    var onCount = typeof options.onCount === 'function' ? options.onCount : null;
    var reportId = String(report.id);
    var current = report;
    var active = false;
    // none, skeleton, error or rows: what the list area shows.
    var mode = 'none';
    var commentsOpen = report.comments_open !== false;
    // readOnly is the list answer's read_only (review fix, quick 261124-f3c):
    // a finished report served past the 7 days only so its profile can show
    // it. The server refuses Flag and Block there, so neither is offered.
    var readOnly = false;
    // demoPage is read once (quick 261127-03h): on the Demo page Flag and
    // Block are never offered, as the Demo has no route for either.
    var demoPage = isDemoPage();
    var total = typeof report.comment_count === 'number' ? report.comment_count : 0;
    var lastFeedCount = total;
    var more = false;
    var nextAfter = 0;
    var loadedMore = false;
    // The after cursor of the last page Show more read, which the poll reads
    // too once Show more has been used (review fix WR-B04).
    var lastPageAfter = 0;
    // Counts the Like answers. A list answer asked for before the latest Like
    // answer of a comment keeps that comment's like state (review fix WR-B05).
    var answerStamp = 0;
    // Open capped threads whose read tail is read again after the answer
    // being written (review fix round 3, SK2-01).
    var pendingTails = [];
    var loadSeq = 0;
    // Counts the times the list was cleared. A Show more, a Show more replies
    // or a tail read that left before a clear is ignored when it lands, so a
    // reset after a Block never gets an older page written back into it
    // (review WR-04). loadSeq is not used for this because every poll bumps it.
    var listGen = 0;
    var inflight = null;
    var pollTimer = null;
    var posting = false;
    var ownName = '';
    var spokenBand = Infinity;
    var replyTarget = null;
    // Comment id (as a string) to its record, for roots and replies alike.
    var nodes = {};
    var rootIds = [];
    var openThreads = {};
    // Quick 261130-vb9 (owner, 2026-11-30: "but these complaints doesnt let me
    // see the main report"): the comment a moderator's link names, shown once
    // the list is drawn (reveal), and the timer of its brief mark.
    var pendingReveal = null;
    var linkedTimer = null;
    var linkedLi = null;
    // Quick 261202-fmk: the live comment the link names, kept marked until
    // close, and the row and tag that carry the mark now.
    var flaggedId = '';
    var flaggedLi = null;
    var flaggedTag = null;
    // Review fix: the open moderator check and its turn (checkFlagged).
    var checkCall = null;
    var checkSeq = 0;

    seqId += 1;
    var uid = 'comments-' + seqId;

    var root = element('section', 'comments');
    var heading = element('h2', 'comments__heading');
    heading.id = uid + '-heading';
    heading.setAttribute('tabindex', '-1');
    var headingWord = element('span', 'comments__title');
    Pinalert.setText(headingWord, HEADING);
    var countNode = element('span', 'comments__count');
    countNode.hidden = true;
    heading.appendChild(headingWord);
    heading.appendChild(countNode);

    var list = element('ul', 'comments__list');
    list.setAttribute('aria-labelledby', heading.id);
    list.setAttribute('aria-busy', 'false');
    list.hidden = true;

    var emptyLine = element('p', 'comments__empty');
    Pinalert.setText(emptyLine, EMPTY_LINE);
    emptyLine.hidden = true;

    var moreButton = element('button', 'comments__more');
    moreButton.setAttribute('type', 'button');
    Pinalert.setText(moreButton, SHOW_MORE);
    moreButton.hidden = true;
    var moreError = element('p', 'inline-error comments__more-error');
    Pinalert.setText(moreError, MORE_ERROR);
    moreError.setAttribute('role', 'alert');
    moreError.hidden = true;

    var errorBlock = element('div', 'comments__error');
    errorBlock.hidden = true;
    var errorTitle = element('p', 'comments__error-title');
    var errorLine = element('p', 'comments__error-line');
    var retry = element('button', 'comments__retry');
    retry.setAttribute('type', 'button');
    Pinalert.setText(retry, RETRY_LABEL);
    errorBlock.appendChild(errorTitle);
    errorBlock.appendChild(errorLine);
    errorBlock.appendChild(retry);

    var closedLine = element('p', 'comments__closed');
    Pinalert.setText(closedLine, CLOSED_LINE);
    closedLine.hidden = true;

    // The one box, for comments and replies.
    var form = element('form', 'composer');
    form.setAttribute('novalidate', 'novalidate');
    form.hidden = true;
    var replying = element('div', 'composer__replying');
    replying.hidden = true;
    var replyingText = element('p', 'composer__replying-text');
    var replyingName = element('strong', 'composer__replying-name');
    replyingText.appendChild(document.createTextNode(REPLYING_TO));
    replyingText.appendChild(replyingName);
    var cancel = element('button', 'composer__cancel');
    cancel.setAttribute('type', 'button');
    cancel.setAttribute('aria-label', CANCEL_REPLY);
    replying.appendChild(replyingText);
    replying.appendChild(cancel);
    var row = element('div', 'composer__row');
    var ownDisc = element('span', 'comment__disc comment__disc--own');
    ownDisc.setAttribute('aria-hidden', 'true');
    var field = element('div', 'composer__field');
    var input = element('textarea', 'composer__input');
    input.setAttribute('rows', '1');
    input.setAttribute('aria-label', ASK_LABEL);
    input.setAttribute('placeholder', PLACEHOLDER);
    input.setAttribute('enterkeyhint', 'send');
    input.setAttribute('autocapitalize', 'sentences');
    input.setAttribute('autocomplete', 'off');
    var post = element('button', 'composer__post');
    post.setAttribute('type', 'button');
    post.setAttribute('aria-disabled', 'true');
    Pinalert.setText(post, POST_LABEL);
    field.appendChild(input);
    field.appendChild(post);
    row.appendChild(ownDisc);
    row.appendChild(field);
    var composerError = element('p', 'inline-error composer__error');
    composerError.setAttribute('role', 'alert');
    composerError.hidden = true;
    var counter = element('p', 'composer__counter');
    counter.hidden = true;
    var status = element('p', 'composer__status visually-hidden');
    status.setAttribute('role', 'status');
    form.appendChild(replying);
    form.appendChild(row);
    form.appendChild(composerError);
    form.appendChild(counter);
    form.appendChild(status);

    // A hidden status line of its own for a delete, because the box's own line
    // is out of the page while comments are closed and Delete still works then.
    var listStatus = element('p', 'comments__status visually-hidden');
    listStatus.setAttribute('role', 'status');

    function speakDeleted() {
      Pinalert.setText(listStatus, '');
      Pinalert.setText(listStatus, DELETED_STATUS);
    }

    // The head row (quick 261128-0cw): only when the host asks for a close
    // button. It is a real button, 44px square, named by the host.
    var closeButton = null;
    if (typeof options.closeLabel === 'string' && options.closeLabel !== '') {
      var head = element('div', 'comments__head');
      closeButton = element('button', 'comments__close-button');
      closeButton.setAttribute('type', 'button');
      closeButton.setAttribute('aria-label', options.closeLabel);
      closeButton.setAttribute('title', options.closeLabel);
      closeButton.addEventListener('click', function (evt) {
        evt.stopPropagation();
        if (typeof options.onClose === 'function') {
          options.onClose();
        }
      });
      head.appendChild(heading);
      head.appendChild(closeButton);
      root.appendChild(head);
    } else {
      root.appendChild(heading);
    }
    root.appendChild(listStatus);
    root.appendChild(list);
    root.appendChild(emptyLine);
    root.appendChild(moreButton);
    root.appendChild(moreError);
    root.appendChild(errorBlock);
    root.appendChild(closedLine);
    root.appendChild(form);
    mount.appendChild(root);

    // ---- one comment ----

    function isUser(data) {
      return data.author_kind === KIND_USER && !data.deleted && !data.removed && !data.hidden;
    }

    function discKey(data) {
      if (data.deleted || data.removed || data.hidden) {
        return 'empty';
      }
      if (data.author_kind !== KIND_USER) {
        return 'glyph';
      }
      // Amended 2026-12-07 (owner: "i think we should make how comments look
      // better"): the reporter gets the same letter disc as everyone; the
      // Reporter words beside the name say who posted the report.
      return 'letter:' + data.author;
    }

    function writeDisc(rec, data) {
      var key = discKey(data) + (rec.isReply ? '|s' : '|l');
      if (rec.discKey === key) {
        return;
      }
      rec.discKey = key;
      var disc = rec.disc;
      while (disc.firstChild) {
        disc.removeChild(disc.firstChild);
      }
      var kind = discKey(data);
      var size = rec.isReply ? ' comment__disc--small' : '';
      if (kind === 'glyph') {
        disc.className = 'comment__disc comment__disc--glyph' + size;
      } else if (kind === 'empty') {
        disc.className = 'comment__disc comment__disc--empty' + size;
      } else {
        disc.className = 'comment__disc' + size;
        var first = Array.from(String(data.author || ''))[0] || '';
        Pinalert.setText(disc, first.toUpperCase());
      }
    }

    function makeRecord(data, isReply, rootId) {
      var li = element('li', isReply ? 'comment comment--reply' : 'comment');
      var rowEl = element('div', 'comment__row');
      var disc = element('span', 'comment__disc');
      disc.setAttribute('aria-hidden', 'true');
      var body = element('div', 'comment__body');
      var head = element('p', 'comment__head');
      var author = element('span', 'comment__author');
      var tag = element('span', 'comment__tag');
      Pinalert.setText(tag, REPORTER_TAG);
      tag.hidden = true;
      head.appendChild(author);
      head.appendChild(tag);
      var words = element('p', 'comment__words');
      var gone = element('p', 'comment__gone');
      gone.hidden = true;
      // The meta line under the words: "2 min ago · Reply" (quick 261123-p5w,
      // owner: "i think we should show the comments section how instagram
      // does"). The dot goes with Reply, so a closed report shows the time
      // alone. Until 2026-11-23 the phone drew the time on the top line beside
      // the username and the meta line also held Like, Delete, Flag and Block.
      var meta = element('div', 'comment__meta');
      var timeMeta = element('time', 'comment__time comment__time--meta');
      var dot = element('span', 'comment__dot');
      dot.setAttribute('aria-hidden', 'true');
      Pinalert.setText(dot, '·');
      var reply = element('button', 'comment__reply');
      reply.setAttribute('type', 'button');
      Pinalert.setText(reply, REPLY_LABEL);
      // The side column at the right end of the comment (quick 261123-p5w): the
      // thumbs up with its count, as Instagram places its like. The More button,
      // whose small menu holds Delete on your own comment and Flag and Block
      // on someone else's, ends the line under the words.
      var side = element('div', 'comment__side');
      // Like (plan 08-17, D-02, D-14): the thumbs up with its count.
      var like = element('button', 'comment__like');
      like.setAttribute('type', 'button');
      like.setAttribute('aria-pressed', 'false');
      var likeIcon = element('span', 'comment__like-icon');
      likeIcon.setAttribute('aria-hidden', 'true');
      var likeCount = element('span', 'comment__like-count');
      likeCount.hidden = true;
      like.appendChild(likeIcon);
      like.appendChild(likeCount);
      // Comments closed: the like turns into plain text, the icon and the number.
      var likes = element('span', 'comment__likes');
      likes.setAttribute('role', 'img');
      likes.hidden = true;
      var likesIcon = element('span', 'comment__like-icon');
      likesIcon.setAttribute('aria-hidden', 'true');
      var likesCount = element('span', 'comment__like-count');
      likes.appendChild(likesIcon);
      likes.appendChild(likesCount);
      // The More button and its menu (quick 261123-p5w). The button is drawn only
      // when one of its items applies; the menu holds only the items that do.
      var more = element('button', 'comment__more');
      more.setAttribute('type', 'button');
      more.setAttribute('aria-label', MORE_NAME);
      more.setAttribute('aria-haspopup', 'menu');
      more.setAttribute('aria-expanded', 'false');
      more.hidden = true;
      var moreIcon = element('span', 'comment__more-icon');
      moreIcon.setAttribute('aria-hidden', 'true');
      more.appendChild(moreIcon);
      var menu = element('div', 'comment__menu');
      menu.id = uid + '-menu-' + String(data.id);
      menu.setAttribute('role', 'menu');
      menu.setAttribute('aria-label', MENU_NAME);
      menu.hidden = true;
      more.setAttribute('aria-controls', menu.id);
      var del = element('button', 'comment__delete comment__item');
      del.setAttribute('type', 'button');
      del.setAttribute('role', 'menuitem');
      del.setAttribute('aria-label', DELETE_NAME);
      Pinalert.setText(del, DELETE_LABEL);
      del.hidden = true;
      var flag = element('button', 'comment__flag comment__item');
      flag.setAttribute('type', 'button');
      flag.setAttribute('role', 'menuitem');
      flag.setAttribute('aria-label', FLAG_NAME);
      Pinalert.setText(flag, FLAG_LABEL);
      flag.hidden = true;
      // Block (quick 261030-u78, WR-E04): right after Flag on everyone else's
      // comment. A real button, never a link.
      var block = element('button', 'comment__block comment__item');
      block.setAttribute('type', 'button');
      block.setAttribute('role', 'menuitem');
      block.setAttribute('aria-label', BLOCK_LABEL);
      Pinalert.setText(block, BLOCK_LABEL);
      block.hidden = true;
      menu.appendChild(del);
      menu.appendChild(flag);
      menu.appendChild(block);
      var held = element('span', 'comment__held');
      Pinalert.setText(held, HELD_LINE);
      held.hidden = true;
      // More ends the line under the words, at its right edge; its menu hangs
      // from it.
      var moreWrap = element('span', 'comment__more-wrap');
      moreWrap.appendChild(more);
      moreWrap.appendChild(menu);
      meta.appendChild(timeMeta);
      meta.appendChild(dot);
      meta.appendChild(reply);
      meta.appendChild(held);
      meta.appendChild(moreWrap);
      side.appendChild(like);
      side.appendChild(likes);
      var actionError = element('div', 'inline-error comment__error');
      actionError.setAttribute('role', 'alert');
      actionError.hidden = true;
      var actionErrorText = element('span', 'comment__error-text');
      actionError.appendChild(actionErrorText);
      body.appendChild(head);
      // A break chance between the username and the words (quick 261127-lp0).
      // The two run on one line and nothing between them could break, so a
      // name and the first word made one run, and overflow-wrap cut the name
      // in the middle. The wbr has no width and is not read aloud.
      body.appendChild(document.createElement('wbr'));
      body.appendChild(words);
      body.appendChild(gone);
      body.appendChild(meta);
      body.appendChild(actionError);
      rowEl.appendChild(disc);
      rowEl.appendChild(body);
      rowEl.appendChild(side);
      li.appendChild(rowEl);
      var rec = {
        id: String(data.id), isReply: isReply, rootId: String(rootId), data: data, li: li, disc: disc, discKey: '',
        head: head, author: author, tag: tag, words: words, gone: gone, meta: meta,
        timeMeta: timeMeta, dot: dot, reply: reply, held: held, wordsKey: null, side: side,
        like: like, likeCount: likeCount, likes: likes, likesCount: likesCount, del: del, flag: flag, block: block,
        more: more, menu: menu,
        error: actionError, errorText: actionErrorText,
        likeBusy: false, deleteBusy: false, flagSent: false, blockBusy: false,
        thread: null, row: rowEl
      };
      reply.addEventListener('click', function (evt) {
        evt.stopPropagation();
        startReply(rec);
      });
      like.addEventListener('click', function (evt) {
        evt.stopPropagation();
        onLike(rec);
      });
      more.addEventListener('click', function (evt) {
        evt.stopPropagation();
        if (menuOpenFor === rec) {
          closeMenu(true);
        } else {
          openMenu(rec);
        }
      });
      more.addEventListener('keydown', function (evt) {
        if (evt.key === 'ArrowDown' || evt.key === 'ArrowUp') {
          evt.preventDefault();
          evt.stopPropagation();
          openMenu(rec, evt.key === 'ArrowUp');
        }
      });
      menu.addEventListener('keydown', function (evt) {
        onMenuKeydown(rec, evt);
      });
      // A menu item closes the menu first, so the box or window it opens takes
      // focus from a page with no open menu; each returns focus to More.
      del.addEventListener('click', function (evt) {
        evt.stopPropagation();
        closeMenu(false);
        onDelete(rec);
      });
      flag.addEventListener('click', function (evt) {
        evt.stopPropagation();
        // Flagged is the answer to an earlier press, not a control: the menu
        // stays open and nothing is sent.
        if (flag.getAttribute('aria-disabled') === 'true') {
          return;
        }
        closeMenu(false);
        onFlag(rec);
      });
      block.addEventListener('click', function (evt) {
        evt.stopPropagation();
        closeMenu(false);
        onBlock(rec);
      });
      if (!isReply) {
        buildThread(rec);
      }
      return rec;
    }

    function buildThread(rec) {
      var wrap = element('div', 'comment__replies');
      wrap.hidden = true;
      var ul = element('ul', 'comment-thread');
      ul.id = uid + '-thread-' + rec.id;
      ul.hidden = true;
      var toggle = element('button', 'comment-thread__toggle');
      toggle.setAttribute('type', 'button');
      toggle.setAttribute('aria-expanded', 'false');
      toggle.setAttribute('aria-controls', ul.id);
      // Show more replies reads the rest of a thread longer than the server's
      // reply cap (review fix round 2, SK-01). It shows only while the thread
      // is open, under its replies, so replies stay folded.
      var more = element('button', 'comment-thread__more');
      more.setAttribute('type', 'button');
      Pinalert.setText(more, SHOW_MORE_REPLIES);
      more.hidden = true;
      var moreErr = element('p', 'inline-error comment-thread__more-error');
      Pinalert.setText(moreErr, MORE_REPLIES_ERROR);
      moreErr.setAttribute('role', 'alert');
      moreErr.hidden = true;
      wrap.appendChild(ul);
      wrap.appendChild(more);
      wrap.appendChild(moreErr);
      wrap.appendChild(toggle);
      rec.li.appendChild(wrap);
      // total is the thread's real reply count (reply_count, plus your own
      // new reply until the next answer); coveredTo is the last reply id the
      // server's answers have covered from the start; serverMore says replies
      // after coveredTo are still to be read.
      rec.thread = {
        wrap: wrap, ul: ul, toggle: toggle, more: more, moreError: moreErr, replyIds: [],
        total: 0, coveredTo: 0, headLast: 0, serverMore: false, busy: false
      };
      toggle.addEventListener('click', function (evt) {
        evt.stopPropagation();
        openThreads[rec.id] = !openThreads[rec.id];
        writeThread(rec);
      });
      more.addEventListener('click', function (evt) {
        evt.stopPropagation();
        loadMoreReplies(rec);
      });
    }

    // writeWords puts the words into the paragraph through text nodes. A reply
    // whose words start with exactly '@' and the name the server sent as
    // reply_to_author, then a space, gets that name in a strong element; any
    // other leading @word stays plain text (review W3).
    function writeWords(rec, data) {
      var words = typeof data.words === 'string' ? data.words : '';
      var name = typeof data.reply_to_author === 'string' ? data.reply_to_author : '';
      var lead = name === '' ? '' : '@' + name + ' ';
      var key = (rec.isReply && lead !== '' && words.indexOf(lead) === 0 ? 'mention:' + name + ':' : 'plain:') + words;
      if (rec.wordsKey === key) {
        return;
      }
      rec.wordsKey = key;
      var p = rec.words;
      if (rec.isReply && lead !== '' && words.indexOf(lead) === 0) {
        Pinalert.setText(p, '');
        var strong = element('strong', 'comment__mention');
        Pinalert.setText(strong, '@' + name);
        p.appendChild(strong);
        p.appendChild(document.createTextNode(words.slice(lead.length - 1)));
      } else {
        Pinalert.setText(p, words);
      }
    }

    function writeComment(rec, data) {
      rec.data = data;
      var placeholder = data.deleted === true || data.removed === true || data.hidden === true;
      if (data.is_own === true && data.author) {
        ownName = String(data.author);
      }
      writeDisc(rec, data);
      rec.head.hidden = placeholder;
      rec.words.hidden = placeholder;
      rec.meta.hidden = placeholder;
      rec.side.hidden = placeholder;
      rec.gone.hidden = !placeholder;
      if (placeholder) {
        writeText(rec.gone, data.removed === true ? REMOVED_LINE
          : data.hidden === true ? HIDDEN_LINE : DELETED_LINE);
        // A placeholder carries no Like, no count, no Delete, no Flag and no
        // Block, and a poll never adds them back (review W4).
        rec.block.hidden = true;
        rec.more.hidden = true;
        dropMenu(rec);
        rec.error.hidden = true;
        return;
      }
      writeText(rec.author, String(data.author || ''));
      rec.tag.hidden = data.is_reporter !== true;
      var when = data.at ? Pinalert.relativeTime(data.at) : '';
      writeText(rec.timeMeta, when);
      var iso = typeof data.at === 'string' ? data.at : '';
      rec.timeMeta.setAttribute('datetime', iso);
      writeWords(rec, data);
      var held = data.held === true;
      rec.held.hidden = !held;
      rec.reply.hidden = held || !commentsOpen || VIEW_ONLY;
      rec.dot.hidden = rec.reply.hidden || when === '';
      writeActions(rec);
    }

    // writeActions shows Like, the closed count, Delete and Flag from what the
    // server last sent, and from nothing the client guessed: the count and the
    // pressed state are the server's own answer (threat T-08-76).
    function writeActions(rec) {
      var data = rec.data;
      var held = data.held === true;
      var count = typeof data.likes === 'number' && data.likes > 0 ? data.likes : 0;
      var liked = data.viewer_liked === true;
      rec.like.hidden = held || !commentsOpen || VIEW_ONLY;
      rec.like.setAttribute('aria-pressed', liked ? 'true' : 'false');
      rec.like.setAttribute('aria-label', likeName(count));
      writeClass(rec.like, liked ? 'comment__like comment__like--on' : 'comment__like');
      if (rec.likeBusy) {
        rec.like.setAttribute('aria-disabled', 'true');
      } else {
        rec.like.removeAttribute('aria-disabled');
      }
      rec.likeCount.hidden = count === 0;
      writeText(rec.likeCount, count > 0 ? String(count) : '');
      rec.likes.hidden = held || (commentsOpen && !VIEW_ONLY) || count === 0;
      rec.likes.setAttribute('aria-label', likesName(count));
      writeText(rec.likesCount, count > 0 ? String(count) : '');
      // Delete is the author's; Flag is everyone else's. A held comment is
      // only ever the author's own, so it keeps Delete and has no Flag.
      var mine = data.can_delete === true;
      rec.del.hidden = !mine || VIEW_ONLY;
      if (rec.deleteBusy) {
        rec.del.setAttribute('aria-disabled', 'true');
      } else {
        rec.del.removeAttribute('aria-disabled');
      }
      rec.flag.hidden = mine || held || data.is_own === true || VIEW_ONLY || readOnly || demoPage;
      var sent = rec.flagSent || data.viewer_flagged === true;
      if (sent) {
        rec.flag.setAttribute('aria-disabled', 'true');
        rec.flag.removeAttribute('aria-label');
        writeText(rec.flag, FLAGGED_LABEL);
        writeClass(rec.flag, 'comment__flag comment__flag--sent comment__item');
      } else {
        rec.flag.removeAttribute('aria-disabled');
        rec.flag.setAttribute('aria-label', FLAG_NAME);
        writeText(rec.flag, FLAG_LABEL);
        writeClass(rec.flag, 'comment__flag comment__item');
      }
      // Block follows Flag's rule, never the commentsOpen one (a safety
      // action), and shows only where the author's name is shown (review
      // CR-01, 2026-10-30): never on a New member or a Deleted account
      // comment, whose blocks the server refuses (quick 261030-u78).
      // A placeholder never gets Block back, even when an answer that was out
      // rewrites the actions (review WR-03). A read only list (readOnly) has
      // neither Flag nor Block, as the server refuses both there.
      var named = blockName(data);
      var placeholder = data.deleted === true || data.removed === true || data.hidden === true;
      rec.block.hidden = placeholder || mine || held || data.is_own === true || named === '' || VIEW_ONLY || readOnly || demoPage;
      rec.block.setAttribute('aria-label', named === '' ? BLOCK_LABEL : BLOCK_LABEL + ' ' + named);
      if (rec.blockBusy) {
        rec.block.setAttribute('aria-disabled', 'true');
      } else {
        rec.block.removeAttribute('aria-disabled');
      }
      // The More button shows only while one of its items applies (quick
      // 261123-p5w); an open menu whose items all went closes, and focus goes
      // back to the heading if it was inside.
      var anyItem = !rec.del.hidden || !rec.flag.hidden || !rec.block.hidden;
      rec.more.hidden = placeholder || !anyItem;
      if (rec.more.hidden) {
        dropMenu(rec);
      }
    }

    // dropMenu closes the open menu of a comment whose More went away, and puts
    // focus on the heading when it was inside the menu.
    function dropMenu(rec) {
      if (menuOpenFor !== rec) {
        return;
      }
      var hadFocus = typeof rec.menu.contains === 'function' && rec.menu.contains(document.activeElement);
      closeMenu(false);
      if (hadFocus) {
        heading.focus({ preventScroll: true });
      }
    }

    // ---- The More menu (quick 261123-p5w) ----
    //
    // One menu is open at a time in a section. It is the profile More menu's
    // pattern (person.js): a real button with aria-haspopup, aria-expanded and
    // aria-controls opens a role menu of real buttons; Enter, Space and the
    // arrow keys open it on its first item (ArrowUp on its last), the arrows,
    // Home and End move, Escape closes it and puts focus back on More, Tab and a
    // press anywhere else close it.
    var menuOpenFor = null;

    function menuItemsOf(rec) {
      var out = [];
      [rec.del, rec.flag, rec.block].forEach(function (item) {
        if (!item.hidden) {
          out.push(item);
        }
      });
      return out;
    }

    function onOutsidePress(evt) {
      var rec = menuOpenFor;
      if (!rec) {
        return;
      }
      var target = evt && evt.target;
      if (target && (rec.more.contains(target) || rec.menu.contains(target))) {
        return;
      }
      closeMenu(false);
    }

    // placeMenu opens the menu below More, or above it when below would pass the
    // bottom of the box that scrolls the comments, the window or the pinned
    // comment box, and above has more room.
    function placeMenu(rec) {
      rec.menu.removeAttribute('data-above');
      if (typeof rec.menu.getBoundingClientRect !== 'function' || typeof window.getComputedStyle !== 'function') {
        return;
      }
      var bottom = window.innerHeight || Infinity;
      var top = 0;
      for (var n = rec.menu.parentNode; n && n.nodeType === 1 && n !== document.body; n = n.parentNode) {
        var style = window.getComputedStyle(n);
        if (style && style.overflowY && style.overflowY !== 'visible') {
          var box = n.getBoundingClientRect();
          bottom = Math.min(bottom, box.bottom);
          top = Math.max(top, box.top);
        }
      }
      if (!form.hidden && typeof form.getBoundingClientRect === 'function') {
        var pinned = form.getBoundingClientRect();
        if (pinned.height > 0 && pinned.top < bottom && pinned.top > rec.more.getBoundingClientRect().bottom) {
          bottom = Math.min(bottom, pinned.top);
        }
      }
      var below = rec.menu.getBoundingClientRect();
      if (below.bottom <= bottom) {
        return;
      }
      var trigger = rec.more.getBoundingClientRect();
      if (trigger.top - top > bottom - trigger.bottom) {
        rec.menu.setAttribute('data-above', '');
      }
    }

    function openMenu(rec, last) {
      if (menuOpenFor && menuOpenFor !== rec) {
        closeMenu(false);
      }
      var items = menuItemsOf(rec);
      if (rec.more.hidden || items.length === 0) {
        return;
      }
      rec.menu.hidden = false;
      rec.menu.setAttribute(ESCAPE_FIRST, '');
      rec.more.setAttribute('aria-expanded', 'true');
      menuOpenFor = rec;
      placeMenu(rec);
      document.addEventListener('pointerdown', onOutsidePress, true);
      items[last ? items.length - 1 : 0].focus();
    }

    function closeMenu(restoreFocus) {
      var rec = menuOpenFor;
      if (!rec) {
        return;
      }
      menuOpenFor = null;
      rec.menu.hidden = true;
      rec.menu.removeAttribute(ESCAPE_FIRST);
      rec.menu.removeAttribute('data-above');
      rec.more.setAttribute('aria-expanded', 'false');
      document.removeEventListener('pointerdown', onOutsidePress, true);
      if (restoreFocus && !rec.more.hidden) {
        rec.more.focus();
      }
    }

    function onMenuKeydown(rec, evt) {
      var items = menuItemsOf(rec);
      var at = items.indexOf(document.activeElement);
      switch (evt.key) {
        case 'ArrowDown':
          evt.preventDefault();
          evt.stopPropagation();
          if (items.length > 0) {
            items[(at + 1) % items.length].focus();
          }
          break;
        case 'ArrowUp':
          evt.preventDefault();
          evt.stopPropagation();
          if (items.length > 0) {
            items[(at <= 0 ? items.length : at) - 1].focus();
          }
          break;
        case 'Home':
          evt.preventDefault();
          evt.stopPropagation();
          if (items.length > 0) {
            items[0].focus();
          }
          break;
        case 'End':
          evt.preventDefault();
          evt.stopPropagation();
          if (items.length > 0) {
            items[items.length - 1].focus();
          }
          break;
        case 'Escape':
          // Escape closes the menu only and puts focus back on More, never the
          // window or the panel around it. The open menu carries ESCAPE_FIRST,
          // so trust.js's page wide Escape stands aside and this case runs;
          // the next Escape, with focus on More, closes the panel (quick
          // 261127-lp0).
          evt.preventDefault();
          evt.stopPropagation();
          closeMenu(true);
          break;
        case 'Tab':
          closeMenu(false);
          break;
        default:
          break;
      }
    }

    // moreOrHeading puts focus on the More button of a comment when it is still
    // in the section and shown, and on the comments heading otherwise, never
    // on a detached or hidden button (review WR-03, carried to More on
    // 2026-11-23).
    function moreUsable(rec) {
      for (var n = rec.more; n; n = n.parentNode) {
        if (n === root) {
          return true;
        }
        if (n.hidden) {
          return false;
        }
      }
      return false;
    }

    function focusMoreOrHeading(rec) {
      if (moreUsable(rec)) {
        rec.more.focus();
      } else {
        heading.focus({ preventScroll: true });
      }
    }

    // blockName is the username the server sent, or '' for a name not shown.
    function blockName(data) {
      return data.author_kind === KIND_USER && data.author ? String(data.author) : '';
    }

    function showActionError(rec, words) {
      writeText(rec.errorText, words);
      rec.error.hidden = false;
    }

    function clearActionError(rec) {
      rec.error.hidden = true;
    }

    // actionFailed words a refused or failed like, unlike or delete: the
    // server's own sentence when it sent one (the rate limit's), the offline
    // sentence when the device has no signal, a short line otherwise.
    function actionFailed(rec, res) {
      var message = res && res.body && res.body.error && typeof res.body.error.message === 'string' ? res.body.error.message : '';
      var field = res && res.body && res.body.error && typeof res.body.error.field === 'string' ? res.body.error.field : '';
      if (res && res.status === STATUS_CONFLICT && field === 'comments') {
        applyOpenState(false);
        return;
      }
      if (res && res.status === STATUS_GONE) {
        load();
        return;
      }
      if (message !== '' && res && (res.status === 429 || res.status === 403)) {
        showActionError(rec, message);
        return;
      }
      showActionError(rec, navigator.onLine === false ? OFFLINE_ACTION : ACTION_ERROR);
    }

    function commentPath(rec, verb) {
      var base = apiBase();
      return base === null ? null : base + '/comments/' + encodeURIComponent(rec.id) + '/' + verb;
    }

    function onLike(rec) {
      if (rec.likeBusy || rec.data.deleted || rec.data.removed || rec.data.hidden) {
        return;
      }
      clearActionError(rec);
      if (navigator.onLine === false) {
        showActionError(rec, OFFLINE_ACTION);
        return;
      }
      var verb = rec.data.viewer_liked === true ? 'unlike' : 'like';
      rec.likeBusy = true;
      writeActions(rec);
      request('POST', commentPath(rec, verb)).promise.then(function (res) {
        rec.likeBusy = false;
        if (res.status === STATUS_OK && res.body && typeof res.body.likes === 'number') {
          rec.data.likes = res.body.likes;
          rec.data.viewer_liked = res.body.viewer_liked === true;
          answerStamp += 1;
          rec.likeStamp = answerStamp;
          writeActions(rec);
          return;
        }
        writeActions(rec);
        actionFailed(rec, res);
      }).catch(function () {
        rec.likeBusy = false;
        writeActions(rec);
        showActionError(rec, navigator.onLine === false ? OFFLINE_ACTION : ACTION_ERROR);
      });
    }

    // onDelete asks first, in the app's confirm box; only its Delete button
    // sends anything.
    function onDelete(rec) {
      if (rec.deleteBusy || rec.data.deleted || rec.data.removed || rec.data.hidden) {
        return;
      }
      clearActionError(rec);
      var asked = { opener: rec.more, answered: false, run: function () {
        sendDelete(rec);
      } };
      if (!openDeleteBox(asked)) {
        if (typeof window.confirm === 'function' && window.confirm(DELETE_QUESTION)) {
          sendDelete(rec);
        }
      }
    }

    function sendDelete(rec) {
      if (navigator.onLine === false) {
        showActionError(rec, OFFLINE_ACTION);
        focusMoreOrHeading(rec);
        return;
      }
      rec.deleteBusy = true;
      writeActions(rec);
      request('POST', commentPath(rec, 'delete')).promise.then(function (res) {
        rec.deleteBusy = false;
        if (res.status === STATUS_OK) {
          afterDelete(rec);
          return;
        }
        writeActions(rec);
        focusMoreOrHeading(rec);
        actionFailed(rec, res);
      }).catch(function () {
        rec.deleteBusy = false;
        writeActions(rec);
        focusMoreOrHeading(rec);
        showActionError(rec, navigator.onLine === false ? OFFLINE_ACTION : ACTION_ERROR);
      });
    }

    // afterDelete: a comment with replies stays as "Comment deleted" so the
    // thread still reads; one without disappears. Focus goes to the heading.
    function afterDelete(rec) {
      var hasReplies = !rec.isReply && rec.thread !== null && rec.thread.replyIds.length > 0;
      if (hasReplies) {
        rec.data.deleted = true;
        rec.data.likes = 0;
        rec.data.viewer_liked = false;
        rec.data.is_reporter = false;
        writeComment(rec, rec.data);
      } else if (rec.isReply) {
        removeReply(rec);
      } else {
        removeRoot(rec.id);
      }
      if (total > 0) {
        total -= 1;
      }
      syncParts();
      speakDeleted();
      heading.focus({ preventScroll: true });
      load();
    }

    function removeReply(rec) {
      var parent = nodes[rec.rootId];
      if (replyTarget && replyTarget.replyToId === rec.id) {
        clearReplyTarget(false);
      }
      if (menuOpenFor === rec) {
        closeMenu(false);
      }
      if (rec.li.parentNode) {
        rec.li.parentNode.removeChild(rec.li);
      }
      delete nodes[rec.id];
      if (parent && parent.thread) {
        var at = parent.thread.replyIds.indexOf(rec.id);
        if (at >= 0) {
          parent.thread.replyIds.splice(at, 1);
        }
        if (parent.thread.total > 0) {
          parent.thread.total -= 1;
        }
        writeThread(parent);
      }
    }

    // onFlag opens the built Flag dialog in comment mode; the dialog sends the
    // flag (plan 08-18), so this control never does. Once sent it reads Flagged.
    function onFlag(rec) {
      if (rec.flag.getAttribute('aria-disabled') === 'true') {
        return;
      }
      if (!window.PinalertFlag || typeof window.PinalertFlag.openForComment !== 'function') {
        return;
      }
      window.PinalertFlag.openForComment({
        commentId: rec.id,
        opener: rec.more,
        onSent: function () {
          rec.flagSent = true;
          writeActions(rec);
        }
      });
    }

    // onBlock asks first, in the app's confirm box; only its Block button sends
    // anything (quick 261030-u78, WR-E04). It runs only for a name that is
    // shown (review CR-01), so every block it makes is listed in Settings,
    // Blocked people and can be taken back there.
    function onBlock(rec) {
      if (rec.blockBusy || rec.block.hidden || rec.data.deleted || rec.data.removed || rec.data.hidden) {
        return;
      }
      var name = blockName(rec.data);
      if (name === '') {
        return;
      }
      clearActionError(rec);
      var title = BLOCK_LABEL + ' ' + name + '?';
      var lines = [BLOCK_LINE_SEEN, BLOCK_LINE_SETTINGS];
      var asked = { opener: rec.more, answered: false, restore: function () {
        focusMoreOrHeading(rec);
      }, run: function () {
        sendBlock(rec, name);
      } };
      if (!openBlockBox(asked, title, lines)) {
        if (typeof window.confirm === 'function' && window.confirm(title)) {
          sendBlock(rec, name);
        }
      }
    }

    // Focus after a Block goes back through focusMoreOrHeading: the More button
    // while it is still in this section and shown, the heading otherwise. A
    // poll can take a comment away or turn it into a placeholder while the box
    // is open or the request is out (review WR-03). Until 2026-11-23 it went
    // back to the Block button, which now sits in the closed menu.

    function sendBlock(rec, name) {
      // Its own busy guard, so a second press that reaches it by any path
      // while a block is out sends nothing (review IN-01).
      if (rec.blockBusy) {
        return;
      }
      if (navigator.onLine === false) {
        showActionError(rec, OFFLINE_ACTION);
        focusMoreOrHeading(rec);
        return;
      }
      rec.blockBusy = true;
      writeActions(rec);
      request('POST', commentPath(rec, 'block-author')).promise.then(function (res) {
        rec.blockBusy = false;
        if (res.status === STATUS_NO_CONTENT) {
          afterBlock(rec, name);
          return;
        }
        writeActions(rec);
        // A 404 means the comment is gone and the list is read again, which
        // may take the button away, so focus goes to the heading (WR-03).
        if (res.status === STATUS_GONE) {
          heading.focus({ preventScroll: true });
        } else {
          focusMoreOrHeading(rec);
        }
        actionFailed(rec, res);
      }).catch(function () {
        rec.blockBusy = false;
        writeActions(rec);
        focusMoreOrHeading(rec);
        showActionError(rec, navigator.onLine === false ? OFFLINE_ACTION : ACTION_ERROR);
      });
    }

    // afterBlock: one calm toast says who is blocked, focus goes to the
    // heading and the list is read again at once from the first page, as the
    // Retry button and a first open do, so the blocked person's words become
    // the existing placeholder or leave the list. Every page and thread read
    // so far is dropped, and a read already out is ignored when it lands
    // (review WR-04), so no loaded page keeps their words; Show more brings the
    // rest back. A failed reload shows the error line with Retry. The server
    // decides what is shown; nothing is removed here by guess.
    function afterBlock(rec, name) {
      writeActions(rec);
      if (window.Pinalert && typeof window.Pinalert.showToast === 'function') {
        window.Pinalert.showToast(name + ' is blocked.', null, TOAST_MS);
      }
      heading.focus({ preventScroll: true });
      // The reset below drops the list at once, so no removeRoot will clear a
      // reply aimed at the blocked person; it goes here, with its mention.
      if (replyTarget && replyTarget.shown === name) {
        clearReplyTarget(false);
      }
      mode = 'none';
      load();
    }

    function writeThread(rec) {
      var t = rec.thread;
      if (!t) {
        return;
      }
      // The toggle counts the thread's real replies, which can be more than
      // the replies read so far (review fix round 2, SK-01).
      var count = Math.max(t.total, t.replyIds.length);
      t.wrap.hidden = count === 0;
      if (count === 0) {
        return;
      }
      var open = openThreads[rec.id] === true;
      t.ul.hidden = !open;
      t.toggle.setAttribute('aria-expanded', open ? 'true' : 'false');
      writeText(t.toggle, open ? HIDE_REPLIES : viewReplies(count));
      var offer = open && t.serverMore;
      t.more.hidden = !offer;
      if (!offer) {
        t.moreError.hidden = true;
      }
    }

    // freshData keeps the like state a Like answer wrote when the list answer
    // carrying data was asked for before that Like answered (review fix
    // WR-B05): an older server answer never overwrites a newer one. sentStamp
    // is answerStamp at the moment the list request left.
    function freshData(rec, data, sentStamp) {
      if (!rec || !(rec.likeStamp > sentStamp)) {
        return data;
      }
      var kept = {};
      Object.keys(data).forEach(function (key) {
        kept[key] = data[key];
      });
      kept.likes = rec.data.likes;
      kept.viewer_liked = rec.data.viewer_liked;
      return kept;
    }

    // placeReplies writes one answer's replies into the thread, in id order
    // (the server's order, oldest first), writing the nodes it already has and
    // adding the rest. A reply the answer should have held but did not is
    // dropped only inside the range the answer covers: after from (0 for the
    // list) up to its last reply, or to the end when toEnd is set because the
    // answer holds the whole rest of the thread (review fix round 2, SK-01).
    // Replies after that range stay, and so does your own reply posted after
    // the request left, so a capped thread never loses the replies it did not
    // cover and a new reply never vanishes at the next poll.
    function placeReplies(rec, replies, sentStamp, from, toEnd) {
      var t = rec.thread;
      var lo = typeof from === 'number' ? from : 0;
      var seen = {};
      var lastId = lo;
      for (var i = 0; i < replies.length; i++) {
        var id = String(replies[i].id);
        var data = freshData(nodes[id], replies[i], sentStamp);
        seen[id] = true;
        lastId = Math.max(lastId, Number(data.id));
        var child = nodes[id];
        if (!child) {
          child = makeRecord(data, true, rec.id);
          nodes[id] = child;
        }
        writeComment(child, data);
      }
      var hi = toEnd ? Infinity : lastId;
      var ids = [];
      for (var j = 0; j < t.replyIds.length; j++) {
        var old = t.replyIds[j];
        if (seen[old]) {
          continue;
        }
        var n = Number(old);
        var postedSince = nodes[old] && nodes[old].postStamp > sentStamp;
        if (n > lo && n <= hi && !postedSince) {
          if (replyTarget && replyTarget.replyToId === old) {
            clearReplyTarget(false);
          }
          if (nodes[old] && nodes[old].li.parentNode) {
            nodes[old].li.parentNode.removeChild(nodes[old].li);
          }
          delete nodes[old];
          continue;
        }
        ids.push(old);
      }
      for (var k = 0; k < replies.length; k++) {
        ids.push(String(replies[k].id));
      }
      ids.sort(function (a, b) { return Number(a) - Number(b); });
      var prev = null;
      for (var m = 0; m < ids.length; m++) {
        var node = nodes[ids[m]];
        var at = prev === null ? t.ul.firstChild : prev.li.nextSibling;
        if (node.li.parentNode !== t.ul || at !== node.li) {
          t.ul.insertBefore(node.li, at);
        }
        prev = node;
      }
      t.replyIds = ids;
      writeThread(rec);
    }

    // coverReplies notes what a list answer said about a thread: its real
    // reply count, and whether replies after the ones it carried are left to
    // read. A thread the answer holds whole has none left. A capped one has
    // some when its count is more than the replies read, or when the answer
    // reached past every page Show more replies read (SK-01).
    function coverReplies(rec, data, replies, capped) {
      var t = rec.thread;
      t.total = typeof data.reply_count === 'number' ? data.reply_count : 0;
      var last = replies.length > 0 ? Number(replies[replies.length - 1].id) : 0;
      if (!capped) {
        t.coveredTo = last;
        t.serverMore = false;
        t.headLast = 0;
      } else {
        // An open thread whose tail was read before has that tail read again
        // after this answer, because counts alone cannot tell a reply that
        // went from a new one (review fix round 3, SK2-01).
        if (last > 0 && t.coveredTo > last && openThreads[rec.id] === true) {
          pendingTails.push(rec);
        }
        t.serverMore = t.total > t.replyIds.length || last >= t.coveredTo;
        t.coveredTo = Math.max(t.coveredTo, last);
        t.headLast = last;
      }
      writeThread(rec);
    }

    // rereadTails reads again the tail of each open capped thread the answer
    // just written (the replies after the first page), through placeReplies
    // over the range the read covers. A reply gone from the tail leaves the
    // screen, a new one lands in id order, and Show more replies stays only
    // when the read itself left replies after it. A failed read leaves the
    // thread as the poll wrote it.
    function rereadTails() {
      var recs = pendingTails;
      pendingTails = [];
      for (var i = 0; i < recs.length; i++) {
        rereadTail(recs[i]);
      }
    }

    function rereadTail(rec) {
      var t = rec.thread;
      if (!t || t.busy || nodes[rec.id] !== rec || !(t.headLast > 0)) {
        return;
      }
      var after = t.headLast;
      var sentStamp = answerStamp;
      var gen = listGen;
      var call = request('GET', threadPath(rec.id, after));
      call.promise.then(function (res) {
        if (gen !== listGen || nodes[rec.id] !== rec || t.headLast !== after || t.busy) {
          return;
        }
        if (!res.ok || !res.body || !Array.isArray(res.body.comments)) {
          return;
        }
        var head = res.body.comments[0];
        if (!head || String(head.id) !== String(rec.id)) {
          return;
        }
        var replies = Array.isArray(head.replies) ? head.replies : [];
        var more = res.body.more === true;
        placeReplies(rec, replies, sentStamp, after, !more);
        if (typeof head.reply_count === 'number') {
          t.total = head.reply_count;
        }
        var next = typeof res.body.next_after === 'number' ? res.body.next_after : 0;
        t.coveredTo = Math.max(after, next);
        t.serverMore = more;
        writeThread(rec);
      }).catch(function () {});
    }

    function removeRoot(id) {
      var rec = nodes[id];
      if (!rec) {
        return;
      }
      if (replyTarget && replyTarget.rootId === id) {
        clearReplyTarget(false);
      }
      if (menuOpenFor && (menuOpenFor === rec || menuOpenFor.rootId === id)) {
        closeMenu(false);
      }
      if (rec.thread) {
        for (var i = 0; i < rec.thread.replyIds.length; i++) {
          delete nodes[rec.thread.replyIds[i]];
        }
      }
      if (rec.li.parentNode) {
        rec.li.parentNode.removeChild(rec.li);
      }
      delete nodes[id];
      rootIds.splice(rootIds.indexOf(id), 1);
    }

    // insertRoot puts a new top level comment into the list by its id. The
    // server sends top level comments oldest first and pages them by id, so id
    // order is the list's order: a later page, or your own post on a report
    // with pages still unread, lands in its place (review fix WR-B04).
    function insertRoot(rec) {
      var n = Number(rec.id);
      var at = rootIds.length;
      for (var i = 0; i < rootIds.length; i++) {
        if (Number(rootIds[i]) > n) {
          at = i;
          break;
        }
      }
      var next = at < rootIds.length && nodes[rootIds[at]] ? nodes[rootIds[at]].li : null;
      rootIds.splice(at, 0, rec.id);
      list.insertBefore(rec.li, next);
    }

    // mergeRoots writes one page into the list: known comments are updated,
    // new ones inserted in id order, and comments that the answer should have
    // held but did not (a held comment that failed its check, a deleted one)
    // are dropped, only inside the range the answer covers: after the page's
    // cursor (after, 0 for the first page) up to its last comment, or to the
    // end when no page follows.
    function mergeRoots(comments, covered, after, sentStamp) {
      var from = typeof after === 'number' ? after : 0;
      var seen = {};
      var lastId = from;
      for (var i = 0; i < comments.length; i++) {
        var id = String(comments[i].id);
        var data = freshData(nodes[id], comments[i], sentStamp);
        seen[id] = true;
        lastId = Math.max(lastId, Number(data.id));
        var rec = nodes[id];
        if (!rec) {
          rec = makeRecord(data, false, id);
          nodes[id] = rec;
          insertRoot(rec);
        }
        writeComment(rec, data);
        var replies = Array.isArray(data.replies) ? data.replies : [];
        // The server lists at most its reply cap of each thread, oldest
        // first; reply_count is the real count (review fix round 2, SK-01).
        var capped = typeof data.reply_count === 'number' && data.reply_count > replies.length;
        placeReplies(rec, replies, sentStamp, 0, !capped);
        coverReplies(rec, data, replies, capped);
      }
      var limit = covered === 'all' ? Infinity : lastId;
      var stale = rootIds.filter(function (id) {
        return !seen[id] && Number(id) > from && Number(id) <= limit;
      });
      for (var j = 0; j < stale.length; j++) {
        removeRoot(stale[j]);
      }
    }

    // ---- the list area ----

    function clearList() {
      closeMenu(false);
      nodes = {};
      rootIds = [];
      // A cleared list starts again from the first page.
      loadedMore = false;
      lastPageAfter = 0;
      // Reads already out belong to the old list and are ignored when they
      // land, so Show more is free to be pressed again at once (review WR-04).
      listGen += 1;
      pendingTails = [];
      moreBusy = false;
      moreButton.removeAttribute('aria-disabled');
      while (list.firstChild) {
        list.removeChild(list.firstChild);
      }
    }

    var toldCount = null;

    function writeCount() {
      countNode.hidden = !(total > 0);
      writeText(countNode, total > 0 ? String(total) : '');
      var shown = total > 0 ? total : 0;
      if (onCount && shown !== toldCount) {
        toldCount = shown;
        onCount(shown);
      }
    }

    // syncParts shows the pieces the mode and the report's state call for.
    function syncParts() {
      var rows = mode === 'rows';
      list.hidden = !(rows && rootIds.length > 0) && mode !== 'skeleton';
      emptyLine.hidden = !(rows && rootIds.length === 0 && commentsOpen);
      closedLine.hidden = !(rows && !commentsOpen);
      form.hidden = !(rows && commentsOpen) || VIEW_ONLY;
      moreButton.hidden = !(rows && more);
      if (!(rows && more)) {
        moreError.hidden = true;
      }
      errorBlock.hidden = mode !== 'error';
      list.setAttribute('aria-busy', mode === 'skeleton' ? 'true' : 'false');
      writeCount();
    }

    function showSkeleton() {
      if (mode === 'skeleton') {
        return;
      }
      mode = 'skeleton';
      clearList();
      for (var i = 0; i < SKELETON_COMMENTS; i++) {
        var li = element('li', 'comment comment--skeleton');
        li.appendChild(element('span', 'comment__disc comment__disc--empty'));
        var body = element('div', 'comment__body');
        body.appendChild(element('span', 'comment__bar comment__bar--head'));
        body.appendChild(element('span', 'comment__bar comment__bar--words'));
        li.appendChild(body);
        list.appendChild(li);
      }
      syncParts();
    }

    function showError(line) {
      mode = 'error';
      clearList();
      writeText(errorTitle, ERROR_TITLE);
      writeText(errorLine, line);
      syncParts();
    }

    function hideSection() {
      root.hidden = true;
    }

    // showGoneAsClosed is what a report the comments read no longer serves
    // shows when the caller asked for it (report.gone_as_closed): the heading
    // and the one quiet "Comments are closed" line, no list, no count and no
    // box. Review fix, quick 261123-p5w: a profile lists finished reports for
    // 30 days (ProfileReportsWindow) while the comments read serves them for 7
    // (HistoryWindow), so the profile's report window would otherwise show an
    // empty column. The report page keeps hiding the section. Amended
    // 2026-11-24 (owner, quick 261124-f3c): the read now serves a finished
    // report for as long as its reporter's profile lists it, so this is only
    // reached by a report that left the profile while the window was open.
    function showGoneAsClosed() {
      clearList();
      mode = 'rows';
      total = 0;
      more = false;
      nextAfter = 0;
      applyOpenState(false);
      root.hidden = false;
      syncParts();
    }

    function applyOpenState(next) {
      if (next === commentsOpen) {
        return;
      }
      commentsOpen = next;
      if (!commentsOpen) {
        clearReplyTarget(false);
      }
      Object.keys(nodes).forEach(function (id) {
        writeComment(nodes[id], nodes[id].data);
      });
      syncParts();
    }

    // applyReadOnly records the list answer's read_only and rewrites the
    // comments already shown when it changed, so Flag and Block follow it.
    function applyReadOnly(next) {
      if (next === readOnly) {
        return;
      }
      readOnly = next;
      Object.keys(nodes).forEach(function (id) {
        writeActions(nodes[id]);
      });
    }

    function render(body, sentStamp) {
      var comments = body && Array.isArray(body.comments) ? body.comments : null;
      if (comments === null) {
        throw new Error('the comments answer has no comments');
      }
      if (mode !== 'rows') {
        clearList();
        mode = 'rows';
      }
      if (typeof body.comment_count === 'number') {
        total = body.comment_count;
      }
      applyReadOnly(body.read_only === true);
      applyOpenState(body.comments_open !== false);
      mergeRoots(comments, body.more === true ? 'range' : 'all', 0, sentStamp);
      rereadTails();
      if (!loadedMore) {
        more = body.more === true;
        nextAfter = typeof body.next_after === 'number' ? body.next_after : 0;
      }
      syncParts();
      writeOwnDisc();
      holdFlagged();
      if (pendingReveal) {
        applyReveal();
      }
    }

    // renderTail writes the last page read so far, from Show more or from the
    // poll once Show more has been used (review fix WR-B04). That page is the
    // list's end, so its answer says whether Show more is needed again.
    function renderTail(body, after, sentStamp) {
      if (typeof body.comment_count === 'number') {
        total = body.comment_count;
      }
      mergeRoots(body.comments, body.more === true ? 'range' : 'all', after, sentStamp);
      rereadTails();
      more = body.more === true;
      nextAfter = typeof body.next_after === 'number' ? body.next_after : 0;
      syncParts();
      writeOwnDisc();
      holdFlagged();
    }

    // ---- requests ----

    // request makes one comments request under the shared time limit of app.js
    // (Pinalert.requestTimeout, review fix WR-B01): the page's own timer is
    // raced against the request and against its body read, so a request whose
    // aborted promise never settles (WebKit) or whose body stalls after the
    // headers still ends at COMMENTS_TIMEOUT_MS, and Post, Like, Delete and
    // Show more come back. The limit is cleared only once the body has come.
    //
    // A null path (a Demo page with no usable base) sends nothing and answers
    // like a failed network call, before any timer is started, so the section
    // shows its error line and the typed words stay (quick 261127-03h).
    function request(method, path, payload) {
      if (path === null) {
        return {
          promise: Promise.reject(new TypeError('comments: no usable API base on this page')),
          abort: function () {}
        };
      }
      var limit = Pinalert.requestTimeout(COMMENTS_TIMEOUT_MS, 'comments');
      var opts = {
        method: method,
        credentials: 'same-origin',
        headers: { Accept: 'application/json' },
        signal: limit.signal
      };
      if (payload) {
        opts.headers['Content-Type'] = 'application/json';
        opts.body = JSON.stringify(payload);
      }
      var promise = Promise.race([fetch(path, opts), limit.expired]).then(function (res) {
        return Promise.race([res.json(), limit.expired]).then(function (body) {
          limit.clear();
          return { status: res.status, ok: res.ok, body: body };
        }, function () {
          limit.clear();
          return { status: res.status, ok: res.ok, body: null };
        });
      }, function (err) {
        limit.clear();
        throw err;
      });
      return { promise: promise, abort: function () {
        limit.clear();
        if (limit.controller) {
          limit.controller.abort();
        }
      } };
    }

    // listPath, threadPath and commentPath build on apiBase(); each is null on
    // a Demo page with no usable base, and request() then sends nothing.
    function listPath(after) {
      var base = apiBase();
      if (base === null) {
        return null;
      }
      var path = base + '/reports/' + encodeURIComponent(reportId) + '/comments';
      return after ? path + '?after=' + encodeURIComponent(String(after)) : path;
    }

    // threadPath reads one thread's replies after the last one read (SK-01).
    function threadPath(rootId, after) {
      var base = apiBase();
      if (base === null) {
        return null;
      }
      var path = base + '/reports/' + encodeURIComponent(reportId) + '/comments?replies_of=' + encodeURIComponent(String(rootId));
      return after ? path + '&reply_after=' + encodeURIComponent(String(after)) : path;
    }

    function stopLoad() {
      loadSeq += 1;
      if (inflight !== null) {
        inflight.abort();
        inflight = null;
      }
    }

    // load asks for the first page. The first answer shows a skeleton; a later
    // one is written over the nodes already on the page, and a failed later one
    // leaves them alone.
    function load() {
      if (!active) {
        return;
      }
      stopLoad();
      var mine = loadSeq;
      if (navigator.onLine === false) {
        if (mode !== 'rows') {
          showError(OFFLINE_LINE);
        }
        return;
      }
      if (mode !== 'rows') {
        showSkeleton();
      }
      var sentStamp = answerStamp;
      inflight = request('GET', listPath(0));
      inflight.promise.then(function (res) {
        if (mine !== loadSeq) {
          return;
        }
        inflight = null;
        if (res.status === STATUS_GONE) {
          if (current && current.gone_as_closed === true) {
            showGoneAsClosed();
          } else {
            hideSection();
          }
          return;
        }
        if (!res.ok) {
          throw new Error('the comments answered with an error');
        }
        root.hidden = false;
        render(res.body, sentStamp);
        loadTail(mine);
      }).catch(function () {
        if (mine !== loadSeq) {
          return;
        }
        inflight = null;
        if (mode !== 'rows') {
          showError(navigator.onLine === false ? OFFLINE_LINE : ERROR_LINE);
        }
      });
    }

    // loadTail is the second read of a poll once Show more has been used: the
    // last page read so far, where every new top level comment lands (review
    // fix WR-B04). It takes the poll's place in inflight, so stopLoad ends it,
    // and a failed read leaves the nodes alone.
    function loadTail(mine) {
      if (!loadedMore || lastPageAfter <= 0 || mine !== loadSeq || !active) {
        return;
      }
      var after = lastPageAfter;
      var sentStamp = answerStamp;
      inflight = request('GET', listPath(after));
      inflight.promise.then(function (res) {
        if (mine !== loadSeq) {
          return;
        }
        inflight = null;
        if (!res.ok || !res.body || !Array.isArray(res.body.comments) || after !== lastPageAfter) {
          return;
        }
        renderTail(res.body, after, sentStamp);
      }).catch(function () {
        if (mine === loadSeq) {
          inflight = null;
        }
      });
    }

    var moreBusy = false;
    function loadMore() {
      if (moreBusy || !more) {
        return;
      }
      moreBusy = true;
      moreError.hidden = true;
      moreButton.setAttribute('aria-disabled', 'true');
      var after = nextAfter;
      var sentStamp = answerStamp;
      var gen = listGen;
      var call = request('GET', listPath(after));
      call.promise.then(function (res) {
        // A page asked for before the list was cleared is ignored; the clear
        // already gave Show more back (review WR-04).
        if (gen !== listGen) {
          return;
        }
        moreBusy = false;
        moreButton.removeAttribute('aria-disabled');
        if (!res.ok || !res.body || !Array.isArray(res.body.comments)) {
          throw new Error('more comments failed');
        }
        loadedMore = true;
        lastPageAfter = after;
        renderTail(res.body, after, sentStamp);
      }).catch(function () {
        if (gen !== listGen) {
          return;
        }
        moreBusy = false;
        moreButton.removeAttribute('aria-disabled');
        moreError.hidden = false;
      });
    }

    // loadMoreReplies reads the next page of one thread's replies, after the
    // last reply the server's answers have covered, and writes it through
    // placeReplies (review fix round 2, SK-01). A thread no longer on the list
    // when the answer comes is left alone; a failed read keeps the button and
    // says so, and a second press asks again.
    function loadMoreReplies(rec) {
      var t = rec.thread;
      if (!t || t.busy || !t.serverMore) {
        return;
      }
      t.busy = true;
      t.moreError.hidden = true;
      t.more.setAttribute('aria-disabled', 'true');
      var after = t.coveredTo;
      var sentStamp = answerStamp;
      var gen = listGen;
      var call = request('GET', threadPath(rec.id, after));
      call.promise.then(function (res) {
        t.busy = false;
        t.more.removeAttribute('aria-disabled');
        // A thread read that left before the list was cleared is ignored
        // (review WR-04); its thread node is no longer on the page.
        if (gen !== listGen || nodes[rec.id] !== rec) {
          return;
        }
        if (!res.ok || !res.body || !Array.isArray(res.body.comments)) {
          throw new Error('more replies failed');
        }
        var head = res.body.comments[0];
        if (!head || String(head.id) !== String(rec.id)) {
          t.serverMore = false;
          writeThread(rec);
          return;
        }
        var replies = Array.isArray(head.replies) ? head.replies : [];
        var more = res.body.more === true;
        placeReplies(rec, replies, sentStamp, after, !more);
        if (typeof head.reply_count === 'number') {
          t.total = head.reply_count;
        }
        var next = typeof res.body.next_after === 'number' ? res.body.next_after : 0;
        t.coveredTo = Math.max(t.coveredTo, next);
        t.serverMore = more;
        writeThread(rec);
      }).catch(function () {
        t.busy = false;
        t.more.removeAttribute('aria-disabled');
        if (gen === listGen && nodes[rec.id] === rec) {
          t.moreError.hidden = false;
        }
      });
    }

    function tick() {
      if (!active || document.visibilityState !== 'visible') {
        return;
      }
      load();
    }

    // onVisible asks for the list again when the tab comes back, so a reader
    // back from another app does not wait for the next tick (review fix
    // IN-B06). It is listened for only while the poll runs.
    function onVisible() {
      tick();
    }

    function startPolling() {
      if (pollTimer === null) {
        pollTimer = window.setInterval(tick, COMMENTS_POLL_MS);
        if (typeof document.addEventListener === 'function') {
          document.addEventListener('visibilitychange', onVisible);
        }
      }
    }

    function stopPolling() {
      if (pollTimer !== null) {
        window.clearInterval(pollTimer);
        pollTimer = null;
        if (typeof document.removeEventListener === 'function') {
          document.removeEventListener('visibilitychange', onVisible);
        }
      }
    }

    // ---- the box ----

    function writeOwnDisc() {
      var first = Array.from(ownName)[0] || '';
      var cls = first === '' ? 'comment__disc comment__disc--own comment__disc--glyph' : 'comment__disc comment__disc--own';
      writeClass(ownDisc, cls);
      writeText(ownDisc, first.toUpperCase());
    }

    function remaining() {
      return COMMENT_MAX - codePoints(input.value);
    }

    function speak(words) {
      Pinalert.setText(status, '');
      Pinalert.setText(status, words);
    }

    // writeCounter says whether the counter has just appeared (quick
    // 261127-lp0), so onInput can reveal the box once the field has its new
    // height.
    function writeCounter() {
      var left = remaining();
      var wasHidden = counter.hidden;
      counter.hidden = left > COUNTER_FROM;
      if (left > COUNTER_FROM) {
        spokenBand = Infinity;
        return false;
      }
      writeText(counter, leftWords(left));
      writeClass(counter, left < COUNTER_END ? 'composer__counter composer__counter--over' : 'composer__counter');
      var band = left <= COUNTER_OVER ? COUNTER_OVER
        : (left <= COUNTER_END ? COUNTER_END : (left <= COUNTER_NEAR ? COUNTER_NEAR : COUNTER_FROM));
      if (band < spokenBand) {
        speak(leftWords(left));
      }
      spokenBand = band;
      return wasHidden;
    }

    function writePostState() {
      var on = input.value.trim() !== '' && !posting;
      post.setAttribute('aria-disabled', on ? 'false' : 'true');
      writeText(post, posting ? POSTING_LABEL : POST_LABEL);
    }

    // autosize says whether the field grew, so onInput can reveal the box.
    // While it measures, the field is one line high for a moment. The box then
    // shrank with it, and WebKit clamped a scroller at its end and never gave
    // the scroll back: at the end of the phone report page every key moved
    // the page back by the field's extra height, and the box and its counter
    // went under the bottom bar (review, quick 261127-lp0). The box keeps its
    // height while the field is measured, so nothing around it moves and a
    // smooth reveal in progress runs on.
    function autosize() {
      if (!input.style) {
        return false;
      }
      var before = parseFloat(input.style.height) || input.offsetHeight || 0;
      var held = form.style ? form.style.minHeight : '';
      if (form.style && form.offsetHeight > 0) {
        form.style.minHeight = form.offsetHeight + 'px';
      }
      input.style.height = 'auto';
      var h = input.scrollHeight || 0;
      if (h > 0) {
        input.style.height = Math.min(h, INPUT_MAX_HEIGHT) + 'px';
      }
      if (form.style) {
        form.style.minHeight = held;
      }
      return (parseFloat(input.style.height) || 0) > before;
    }

    function showComposerError(words) {
      writeText(composerError, words);
      composerError.hidden = false;
      revealComposer();
    }

    // ---- keeping the box in view (quick 261127-lp0) ----
    //
    // A line that appears in the box (the Replying to row, the error line, the
    // counter) pushes the field down, and at the end of the phone report page
    // the field then sat under the bottom bar. revealComposer scrolls the box's
    // own scroller, never the window or the page, just far enough that the
    // whole box, plus its scroll-margin-bottom, is above the scroller's bottom
    // edge and the keyboard (visualViewport). Its top never goes above the
    // view's top, so a tall box keeps the Replying to row and the field in
    // view. A pinned box (the laptop's, position fixed, and the profile report
    // window's, position sticky) is left to the browser, so nothing is
    // scrolled there. The scroll is instant with reduced motion, while the
    // person types and when the keyboard opens. It runs once per change (Reply,
    // the error line, the counter's first show, a new line in the field, the
    // keyboard), never per key, and makes no call when the box is already in
    // view. revealHeld lets startReply make its several changes and reveal
    // once.
    //
    // On a phone the keyboard shrinks only the visual viewport, so at the end
    // of the page the scroller has no more room and the box would stay under
    // the keyboard. While the field has focus and the keyboard covers the
    // scroller's bottom, keyboardRoom, an empty block after the box as tall as
    // the covered part, gives the scroll that room. It goes when the keyboard
    // closes, the field loses focus or the section closes (review, quick
    // 261127-lp0).
    var revealHeld = false;
    var watchedViewport = null;
    var keyboardRoom = null;

    function setKeyboardRoom(px) {
      if (px > 0) {
        if (!keyboardRoom) {
          keyboardRoom = document.createElement('div');
          keyboardRoom.className = 'composer__room';
          keyboardRoom.setAttribute('aria-hidden', 'true');
        }
        if (keyboardRoom.parentNode !== form.parentNode) {
          form.parentNode.insertBefore(keyboardRoom, form.nextSibling);
        }
        keyboardRoom.style.height = px + 'px';
      } else if (keyboardRoom && keyboardRoom.parentNode) {
        keyboardRoom.parentNode.removeChild(keyboardRoom);
      }
    }

    // composerScroller returns the box's own scroller when revealComposer can
    // scroll the box into view, and null when it cannot: a hidden box, a host
    // without the browser parts, a pinned box, or no ancestor that really
    // scrolls (overflow-y auto alone is not enough; the box must overflow).
    // A pinned box is the laptop's (position fixed) or the profile report
    // window's (position sticky). A stuck sticky box never moves when its
    // scroller scrolls, so a scroll would only move the comments under it;
    // both are left to the browser (review, quick 261127-lp0).
    function composerScroller() {
      if (form.hidden || typeof form.getBoundingClientRect !== 'function' ||
          typeof window.getComputedStyle !== 'function') {
        return null;
      }
      var formStyle = window.getComputedStyle(form);
      if (!formStyle || formStyle.position === 'fixed' || formStyle.position === 'sticky') {
        return null;
      }
      for (var n = form.parentNode; n && n !== document.body && n.nodeType !== 9 && n.nodeType !== 11; n = n.parentNode) {
        var style = window.getComputedStyle(n);
        var overflowY = style ? style.overflowY : '';
        if ((overflowY === 'auto' || overflowY === 'scroll') && n.scrollHeight > n.clientHeight &&
            typeof n.scrollTo === 'function' && typeof n.getBoundingClientRect === 'function') {
          return n;
        }
      }
      return null;
    }

    // instant is for a reveal while the person types: the browser's own caret
    // scroll on the next key stopped a smooth one where it was, with the box
    // still under the bottom bar (review, quick 261127-lp0).
    function revealComposer(instant) {
      if (revealHeld) {
        return;
      }
      var scroller = composerScroller();
      if (!scroller) {
        return;
      }
      var formStyle = window.getComputedStyle(form);
      var view = scroller.getBoundingClientRect();
      var top = view.top;
      var bottom = view.bottom;
      var vv = window.visualViewport;
      if (vv && typeof vv.height === 'number') {
        var vvTop = typeof vv.offsetTop === 'number' ? vv.offsetTop : 0;
        top = Math.max(top, vvTop);
        bottom = Math.min(bottom, vvTop + vv.height);
      }
      // The part of the scroller the keyboard covers, while the field has
      // focus: that much room after the box lets the scroll lift it clear.
      setKeyboardRoom(document.activeElement === input ? Math.max(0, Math.ceil(view.bottom - bottom)) : 0);
      var gap = parseFloat(formStyle.scrollMarginBottom) || 0;
      var box = form.getBoundingClientRect();
      var delta = 0;
      if (box.bottom + gap > bottom) {
        delta = Math.min(box.bottom + gap - bottom, box.top - top);
      } else if (box.top < top) {
        delta = box.top - top;
      }
      if (delta === 0) {
        return;
      }
      var calm = instant === true || (typeof window.matchMedia === 'function' &&
        window.matchMedia('(prefers-reduced-motion: reduce)').matches);
      scroller.scrollTo({ top: scroller.scrollTop + delta, behavior: calm ? 'auto' : 'smooth' });
    }

    // The phone keyboard opens after the focus, so while the field has focus a
    // resize of the visual viewport reveals the box once more. The reveal is
    // instant, because the browser may lift the field above the keyboard at
    // the same moment, and that scroll would stop a smooth one.
    function onViewportResize() {
      revealComposer(true);
    }

    function watchViewport(on) {
      if (on && !watchedViewport) {
        var vv = window.visualViewport;
        if (vv && typeof vv.addEventListener === 'function') {
          vv.addEventListener('resize', onViewportResize);
          watchedViewport = vv;
        }
      } else if (!on && watchedViewport) {
        if (typeof watchedViewport.removeEventListener === 'function') {
          watchedViewport.removeEventListener('resize', onViewportResize);
        }
        watchedViewport = null;
      }
      if (!on) {
        setKeyboardRoom(0);
      }
    }

    function clearComposerError() {
      composerError.hidden = true;
    }

    function onInput() {
      var counterShown = writeCounter();
      writePostState();
      var grew = autosize();
      // The counter's line just appeared under the field, or the field grew by
      // a line: reveal the box after autosize, so the field's new height is
      // counted (quick 261127-lp0). Neither happens on every key.
      if (counterShown || grew) {
        revealComposer(true);
      }
    }

    // startReply points the box at a comment. The leading @username goes in
    // only for a person shown by a username who is not you: not for your own
    // comment, New member or Deleted account (review W3).
    function startReply(rec) {
      var data = rec.data;
      if (!commentsOpen || data.deleted || data.removed || data.hidden || data.held) {
        return;
      }
      var mention = isUser(data) && data.is_own !== true ? '@' + data.author + ' ' : '';
      var value = input.value;
      if (replyTarget && replyTarget.mention && value.indexOf(replyTarget.mention) === 0) {
        value = value.slice(replyTarget.mention.length);
      }
      replyTarget = { rootId: rec.rootId, replyToId: rec.id, shown: String(data.author || ''), mention: mention };
      input.value = mention !== '' && value.indexOf(mention) === 0 ? value : mention + value;
      writeText(replyingName, replyTarget.shown);
      replying.hidden = false;
      form.setAttribute(ESCAPE_FIRST, '');
      input.setAttribute('aria-label', 'Reply to ' + replyTarget.shown);
      // A plain focus keeps the browser's own scroll, and on a phone its lift
      // of the field above the keyboard (review, quick 261127-lp0).
      input.focus();
      if (input.setSelectionRange) {
        var at = mention !== '' ? mention.length : input.value.length;
        input.setSelectionRange(at, at);
      }
      // The row now shows above the field: one reveal for all of it, the
      // counter included (quick 261127-lp0).
      revealHeld = true;
      onInput();
      revealHeld = false;
      afterCaretScroll(revealComposer);
    }

    // afterCaretScroll runs fn two frames later. WebKit scrolls the caret into
    // view a frame after the focus, and a smooth reveal started before that
    // stopped short with the box still under the bottom bar (live look and
    // review, quick 261127-lp0). Without frames it runs at once.
    function afterCaretScroll(fn) {
      if (typeof window.requestAnimationFrame !== 'function') {
        fn();
        return;
      }
      window.requestAnimationFrame(function () {
        window.requestAnimationFrame(function () {
          fn();
        });
      });
    }

    // clearReplyTarget drops the target. The mention it inserted goes only
    // when nothing was typed after it.
    function clearReplyTarget(refocus) {
      if (!replyTarget) {
        return;
      }
      var mention = replyTarget.mention;
      if (mention !== '' && input.value.indexOf(mention) === 0 && input.value.slice(mention.length).trim() === '') {
        input.value = input.value.slice(mention.length);
      }
      replyTarget = null;
      replying.hidden = true;
      form.removeAttribute(ESCAPE_FIRST);
      input.setAttribute('aria-label', ASK_LABEL);
      onInput();
      if (refocus) {
        input.focus();
      }
    }

    // addPosted puts the comment the server just accepted into the list in
    // place. A reply goes into its thread and opens it.
    function addPosted(data, target) {
      if (data.held !== true) {
        total += 1;
      }
      if (target) {
        var rootRec = nodes[target.rootId];
        if (rootRec && rootRec.thread) {
          var child = makeRecord(data, true, rootRec.id);
          // The stamp keeps this reply through a list answer that left before
          // it was posted, and total counts it until the next answer does
          // (review fix round 2, SK-01).
          answerStamp += 1;
          child.postStamp = answerStamp;
          rootRec.thread.total = Math.max(rootRec.thread.total, rootRec.thread.replyIds.length) + 1;
          nodes[String(data.id)] = child;
          rootRec.thread.ul.appendChild(child.li);
          rootRec.thread.replyIds.push(String(data.id));
          writeComment(child, data);
          openThreads[rootRec.id] = true;
          writeThread(rootRec);
        }
      } else {
        var id = String(data.id);
        if (!nodes[id]) {
          var rec = makeRecord(data, false, id);
          nodes[id] = rec;
          insertRoot(rec);
          writeComment(rec, data);
        }
      }
      if (mode === 'rows') {
        syncParts();
      }
      writeOwnDisc();
    }

    // clearSent takes the posted words out of the box. Words typed while the
    // post was in flight stay (review fix WR-B03): only the sent words at the
    // start go, and a box that no longer starts with them is left alone. The
    // reply target goes only when it is still the one the post was sent to.
    function clearSent(sent, target) {
      if (input.value === sent) {
        input.value = '';
      } else if (sent !== '' && input.value.indexOf(sent) === 0) {
        input.value = input.value.slice(sent.length).replace(/^\s+/, '');
      }
      if (replyTarget === target) {
        clearReplyTarget(false);
      }
    }

    // revealPosted (review, quick 261128-0cw): in the laptop column and the
    // phone sheet the box is pinned at the foot of the section's own scroll,
    // so a new comment landed below it, out of sight, and a reader who sees
    // nothing land may post twice. After a post that is not a reply, the
    // scroller holding the new comment moves just far enough that the comment
    // sits above the pinned box; its top never goes under the scroller's top.
    // Smooth, or instant with reduced motion, as revealComposer. A reply keeps
    // its place: its thread is in view when Reply is pressed. Only a host that
    // asks (opts.revealPosted, report-page.js) gets it. It runs two frames
    // after the post, as the Reply reveal: WebKit stopped a smooth scroll
    // started in the same frame as the focus back to the field, at its start.
    function revealPosted(li) {
      if (!li || typeof li.getBoundingClientRect !== 'function' ||
          typeof form.getBoundingClientRect !== 'function' ||
          typeof window.getComputedStyle !== 'function') {
        return;
      }
      var scroller = null;
      for (var n = li.parentNode; n && n !== document.body && n.nodeType !== 9 && n.nodeType !== 11; n = n.parentNode) {
        var style = window.getComputedStyle(n);
        var overflowY = style ? style.overflowY : '';
        if ((overflowY === 'auto' || overflowY === 'scroll') && n.scrollHeight > n.clientHeight &&
            typeof n.scrollTo === 'function' && typeof n.getBoundingClientRect === 'function') {
          scroller = n;
          break;
        }
      }
      if (!scroller) {
        return;
      }
      var view = scroller.getBoundingClientRect();
      var top = view.top;
      var bottom = view.bottom;
      // The pinned head row covers the scroller's top, the pinned box its foot.
      var headRow = closeButton ? closeButton.parentNode : null;
      if (headRow && typeof headRow.getBoundingClientRect === 'function') {
        var headBox = headRow.getBoundingClientRect();
        if (headBox.bottom > top && headBox.bottom < bottom) {
          top = headBox.bottom;
        }
      }
      if (!form.hidden) {
        var formBox = form.getBoundingClientRect();
        if (formBox.top > top && formBox.top < bottom) {
          bottom = formBox.top;
        }
      }
      var box = li.getBoundingClientRect();
      if (box.bottom <= bottom) {
        return;
      }
      var delta = Math.min(box.bottom - bottom, box.top - top);
      if (delta <= 0) {
        return;
      }
      var calm = typeof window.matchMedia === 'function' &&
        window.matchMedia('(prefers-reduced-motion: reduce)').matches;
      scroller.scrollTo({ top: scroller.scrollTop + delta, behavior: calm ? 'auto' : 'smooth' });
    }

    function onPostAnswer(res, target, sent) {
      var message = res.body && res.body.error && typeof res.body.error.message === 'string' ? res.body.error.message : '';
      var field = res.body && res.body.error && typeof res.body.error.field === 'string' ? res.body.error.field : '';
      if (res.status === STATUS_CREATED && res.body && typeof res.body === 'object') {
        clearSent(sent, target);
        clearComposerError();
        addPosted(res.body, target);
        onInput();
        speak(POSTED_STATUS);
        input.focus();
        if (!target && options.revealPosted === true) {
          var postedRec = nodes[String(res.body.id)];
          var postedLi = postedRec ? postedRec.li : null;
          afterCaretScroll(function () {
            revealPosted(postedLi);
          });
        }
        load();
        return;
      }
      if (res.status === STATUS_CONFLICT && field === 'comments') {
        commentsOpen = true;
        applyOpenState(false);
        input.value = '';
        clearReplyTarget(false);
        onInput();
        return;
      }
      if (message !== '' && (res.status === 400 || res.status === 422 || res.status === 429 || res.status === STATUS_CONFLICT || res.status === STATUS_GONE)) {
        showComposerError(message);
        if (res.status === STATUS_GONE && field === 'comment') {
          load();
        }
        return;
      }
      showComposerError(POST_ERROR);
      // The outcome is unknown (an unreadable answer, a 201 whose body never
      // came): the list is asked for again, so a comment the server did store
      // shows before a second press posts it twice (review fix IN-B02).
      load();
    }

    function submit() {
      if (posting || input.value.trim() === '') {
        return;
      }
      clearComposerError();
      if (navigator.onLine === false) {
        showComposerError(OFFLINE_POST);
        return;
      }
      posting = true;
      writePostState();
      var sent = input.value;
      var payload = { words: sent };
      var target = replyTarget;
      if (target) {
        payload.reply_to = Number(target.replyToId);
      }
      request('POST', listPath(0), payload).promise.then(function (res) {
        posting = false;
        writePostState();
        onPostAnswer(res, target, sent);
      }).catch(function () {
        posting = false;
        writePostState();
        showComposerError(navigator.onLine === false ? OFFLINE_POST : POST_ERROR);
        load();
      });
    }

    // ---- listeners ----

    // Every key event in the box stops at the form: the map's own handlers and
    // Leaflet's keyboard handling never see typing.
    ['keydown', 'keypress', 'keyup'].forEach(function (type) {
      form.addEventListener(type, function (evt) {
        evt.stopPropagation();
      });
    });
    // While the box holds a reply it carries ESCAPE_FIRST, so trust.js leaves
    // Escape to it. The text field drops the reply on its own (below, and it
    // stops the key before the form); an Escape on Cancel reply or on Post
    // drops it here, so the key is never dead (quick 261127-lp0). Cancel hides
    // with its row, so focus goes to the field from there.
    form.addEventListener('keydown', function (evt) {
      if (evt.key !== 'Escape' || !replyTarget || (evt.target !== cancel && evt.target !== post)) {
        return;
      }
      evt.preventDefault();
      clearReplyTarget(evt.target === cancel);
    });
    input.addEventListener('keydown', function (evt) {
      evt.stopPropagation();
      // Safari sends the Enter that ends a composition with isComposing false
      // and keyCode 229 for some input methods; that Enter never posts (review
      // fix IN-B07).
      if (evt.key === 'Enter' && evt.shiftKey !== true && evt.isComposing !== true && evt.keyCode !== 229) {
        evt.preventDefault();
        submit();
        return;
      }
      if (evt.key === 'Escape') {
        if (replyTarget) {
          evt.preventDefault();
          clearReplyTarget(false);
        }
      }
    });
    input.addEventListener('input', onInput);
    input.addEventListener('focus', function () {
      watchViewport(true);
    });
    input.addEventListener('blur', function () {
      watchViewport(false);
    });
    post.addEventListener('click', function (evt) {
      evt.stopPropagation();
      if (post.getAttribute('aria-disabled') === 'true') {
        return;
      }
      submit();
    });
    form.addEventListener('submit', function (evt) {
      evt.preventDefault();
      submit();
    });
    cancel.addEventListener('click', function (evt) {
      evt.stopPropagation();
      clearReplyTarget(true);
    });
    moreButton.addEventListener('click', function (evt) {
      evt.stopPropagation();
      if (moreButton.getAttribute('aria-disabled') === 'true') {
        return;
      }
      loadMore();
    });
    retry.addEventListener('click', function (evt) {
      evt.stopPropagation();
      if (!active) {
        return;
      }
      // The button is about to leave the page, so focus goes to the heading;
      // this is a reader's own press, not a refresh.
      heading.focus({ preventScroll: true });
      mode = 'none';
      load();
    });
    // Enter and Space on a control act on the control, never on the map.
    root.addEventListener('keydown', function (evt) {
      if (evt.key === 'Enter' || evt.key === ' ' || evt.key === 'Spacebar') {
        evt.stopPropagation();
      }
    });

    writeOwnDisc();
    writePostState();
    syncParts();

    // ---- the page object ----

    // update records what the card now shows. Nothing is rebuilt: a change of
    // the open flag rewrites the nodes it touches, and a changed count asks
    // for the list again when the section is showing.
    function update(next) {
      current = next;
      if (typeof next.comments_open === 'boolean' && mode === 'rows') {
        applyOpenState(next.comments_open);
      }
      if (typeof next.comment_count === 'number' && next.comment_count !== lastFeedCount) {
        lastFeedCount = next.comment_count;
        if (active) {
          load();
        }
      }
    }

    function open() {
      active = true;
      startPolling();
      load();
    }

    function close() {
      active = false;
      stopPolling();
      stopLoad();
      closeMenu(false);
      watchViewport(false);
      pendingReveal = null;
      stopCheck();
      clearLinked();
    }

    // ---- the linked comment (quick 261130-vb9) ----

    // linkId takes a comment id from a moderator's link: plain digits only,
    // so '__proto__' or any other word is never a key.
    function linkId(value) {
      var s = typeof value === 'number' ? String(value) : value;
      return typeof s === 'string' && LINK_ID_TEXT.test(s) ? s : '';
    }

    function ownNode(id) {
      return id !== '' && Object.prototype.hasOwnProperty.call(nodes, id) ? nodes[id] : null;
    }

    // reveal shows the comment a moderator's link names (owner, 2026-11-30:
    // "but these complaints doesnt let me see the main report"): once the list
    // is drawn, a loaded reply opens its thread, and the comment is scrolled
    // into view and marked. A comment the list does not hold opens the thread
    // the link names, with no mark; otherwise nothing more happens.
    //
    // Amended 2026-12-02 (owner, quick 261202-fmk: "i think you know it should
    // be more signficant of what comment is flagged"): a live comment keeps
    // its mark, a caution tint, a bar and a small Flagged tag beside the
    // author name, until the comments close (the report closes or another
    // opens), and it is centred in view. A removed, deleted or hidden comment
    // keeps the brief soft fill.
    //
    // Review fix (quick 261202-fmk): a link alone proves nothing, as anyone
    // can write one. A live comment gets the brief fill at once; the lasting
    // mark and the word Flagged come only on a moderator's page (VIEW_ONLY)
    // and only when the moderator only list still holds this comment of this
    // report (checkFlagged). A reader asks nothing and sees the fill only.
    function reveal(commentId, threadId) {
      stopCheck();
      var comment = linkId(commentId);
      if (comment === '') {
        pendingReveal = null;
        return;
      }
      pendingReveal = { comment: comment, thread: linkId(threadId) };
      if (mode === 'rows') {
        applyReveal();
      }
    }

    function applyReveal() {
      var want = pendingReveal;
      pendingReveal = null;
      if (!want) {
        return;
      }
      var rec = ownNode(want.comment);
      if (rec) {
        var rootRec = rec.isReply ? ownNode(rec.rootId) : null;
        if (rootRec) {
          openThreads[rootRec.id] = true;
          writeThread(rootRec);
        }
        var data = rec.data || {};
        markLinked(rec.li);
        if (data.deleted !== true && data.removed !== true && data.hidden !== true) {
          checkFlagged(rec.id);
        }
        revealLinked(rec);
        return;
      }
      var thread = ownNode(want.thread);
      if (thread && !thread.isReply) {
        openThreads[thread.id] = true;
        writeThread(thread);
        revealLinked(thread);
      }
    }

    // revealLinked scrolls the comment's own scroller so its row sits in the
    // middle of the band between the pinned head row and the pinned box, found
    // as revealPosted finds them; a row taller than the band starts under the
    // head row. Smooth, or at once with reduced motion. Without a scroller
    // nothing moves: the comments scroll only their own scroller, never the
    // page (the 0cw pin).
    function revealLinked(rec) {
      var li = rec ? rec.li : null;
      if (!li) {
        return;
      }
      var calm = typeof window.matchMedia === 'function' && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
      var behavior = calm ? 'auto' : 'smooth';
      var scroller = null;
      if (typeof li.getBoundingClientRect === 'function' && typeof window.getComputedStyle === 'function') {
        for (var n = li.parentNode; n && n !== document.body && n.nodeType !== 9 && n.nodeType !== 11; n = n.parentNode) {
          var style = window.getComputedStyle(n);
          var overflowY = style ? style.overflowY : '';
          if ((overflowY === 'auto' || overflowY === 'scroll') && n.scrollHeight > n.clientHeight &&
              typeof n.scrollTo === 'function' && typeof n.getBoundingClientRect === 'function') {
            scroller = n;
            break;
          }
        }
      }
      if (!scroller) {
        return;
      }
      var view = scroller.getBoundingClientRect();
      var top = view.top;
      var bottom = view.bottom;
      var headRow = closeButton ? closeButton.parentNode : null;
      if (headRow && typeof headRow.getBoundingClientRect === 'function') {
        var headBox = headRow.getBoundingClientRect();
        if (headBox.bottom > top && headBox.bottom < bottom) {
          top = headBox.bottom;
        }
      }
      if (!form.hidden && typeof form.getBoundingClientRect === 'function') {
        var formBox = form.getBoundingClientRect();
        if (formBox.top > top && formBox.top < bottom) {
          bottom = formBox.top;
        }
      }
      // A root's li also holds its replies, so the row is what is centred.
      var shown = rec.row && typeof rec.row.getBoundingClientRect === 'function' ? rec.row : li;
      var box = shown.getBoundingClientRect();
      var height = typeof box.height === 'number' ? box.height : box.bottom - box.top;
      var band = bottom - top;
      var target = scroller.scrollTop + (box.top - top) - (height < band ? (band - height) / 2 : 0);
      var end = scroller.scrollHeight - scroller.clientHeight;
      scroller.scrollTo({ top: Math.round(Math.max(0, Math.min(target, end))), behavior: behavior });
    }

    // setMarkClass adds or takes off one mark class on an li, keeping its
    // other classes.
    function setMarkClass(li, name, on) {
      var parts = String(li.className || '').split(' ').filter(function (p) {
        return p !== '' && p !== name;
      });
      if (on) {
        parts.push(name);
      }
      li.className = parts.join(' ');
    }

    // markLinked gives a removed, deleted or hidden comment the soft fill for
    // LINKED_MARK_MS; the stylesheet fades it, or drops it at once with
    // reduced motion.
    function markLinked(li) {
      clearLinked();
      linkedLi = li;
      setMarkClass(li, 'comment--linked', true);
      linkedTimer = window.setTimeout(clearBrief, LINKED_MARK_MS);
    }

    // checkFlagged asks the moderator only comments list (requireModerator
    // answers anyone else 404) whether comment id of this report is still
    // waiting for a decision, once per link; polls never ask again. A yes
    // swaps the brief fill for the lasting mark. A no, a refusal, a failure
    // or an answer that arrives after close or another link changes nothing.
    function checkFlagged(id) {
      var base = apiBase();
      if (!VIEW_ONLY || base === null) {
        return;
      }
      var mine = ++checkSeq;
      checkCall = request('GET', base + '/moderation/comments');
      checkCall.promise.then(function (res) {
        if (mine !== checkSeq || !active) {
          return;
        }
        checkCall = null;
        var items = res && res.ok && res.body && Array.isArray(res.body.comments) ? res.body.comments : [];
        var open = items.some(function (it) {
          return it && String(it.id) === id && String(it.report_id) === String(reportId);
        });
        var rec = open ? ownNode(id) : null;
        if (rec) {
          markFlagged(rec);
        }
      }).catch(function () {
        if (mine === checkSeq) {
          checkCall = null;
        }
      });
    }

    // stopCheck drops an open check, so its answer is ignored.
    function stopCheck() {
      checkSeq += 1;
      if (checkCall !== null) {
        checkCall.abort();
        checkCall = null;
      }
    }

    // markFlagged keeps the live comment marked (quick 261202-fmk), only after
    // checkFlagged's yes.
    function markFlagged(rec) {
      clearLinked();
      flaggedId = rec.id;
      holdFlagged();
    }

    // holdFlagged puts the mark on the record that now holds flaggedId: a poll
    // keeps the same row, but a list drawn again (after a Block) builds new
    // ones. The tag is a plain text span in the comment head, after the author
    // name and the Reporter tag, so a screen reader reads it with the name.
    function holdFlagged() {
      var rec = ownNode(flaggedId);
      if (!rec || (flaggedLi === rec.li && flaggedTag && flaggedTag.parentNode === rec.head)) {
        return;
      }
      dropFlagged();
      flaggedLi = rec.li;
      setMarkClass(rec.li, 'comment--flagged', true);
      flaggedTag = element('span', 'comment__flagged');
      Pinalert.setText(flaggedTag, FLAGGED_TAG);
      rec.head.appendChild(flaggedTag);
    }

    function dropFlagged() {
      if (flaggedLi) {
        setMarkClass(flaggedLi, 'comment--flagged', false);
        flaggedLi = null;
      }
      if (flaggedTag) {
        if (flaggedTag.parentNode) {
          flaggedTag.parentNode.removeChild(flaggedTag);
        }
        flaggedTag = null;
      }
    }

    function clearBrief() {
      if (linkedTimer !== null) {
        window.clearTimeout(linkedTimer);
        linkedTimer = null;
      }
      if (linkedLi) {
        setMarkClass(linkedLi, 'comment--linked', false);
        linkedLi = null;
      }
    }

    // clearLinked takes off both marks and forgets the link.
    function clearLinked() {
      clearBrief();
      dropFlagged();
      flaggedId = '';
    }

    function refresh() {
      if (active) {
        load();
      }
    }

    return { el: root, heading: heading, closeButton: closeButton, update: update, open: open, close: close, refresh: refresh,
      reveal: reveal };
  }

  return { create: create };
})();
