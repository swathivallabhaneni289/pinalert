// map-tools.js: window.PinalertMapTools, the tools of the Nearby page. A place
// search (HIST-05) and five category chips (HIST-06), plus the two context
// lines of the list pane that say why the list is not the default one.
//
// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-11): the
// place search is the field in the Nearby top bar, on both sizes, always
// drawn (place_search.html.tmpl). There is no open or close button and no
// collapsed state any more; Escape closes the results and nothing else. The
// chips stay over the top left of the map.
//
// This module owns the place search request, the only network call added by
// 03.1. It is a module of its own because app.js keeps exactly two network
// calls (the list and the submit) and feed.js and activity.js keep none. The
// list itself is still read by app.js alone: a picked place or a tapped chip
// is written to the store and the one list request is run again, so the list
// and the map pins always come from one answer (D-15, D-17).
//
// Rules this file keeps:
//   - The box is read on submit, and after the reader stops typing for
//     TYPING_PAUSE_MS (quick 261016-sfu, which replaced the submit only rule
//     of D-14 and T-31-51). Never per keystroke, never under 3 letters. A newer
//     search ends the older one, and Enter for the text already out takes that
//     search over instead of asking again.
//   - A search started by typing is quiet: no Searching line, no too short
//     line and no failure line, since the reader did not ask for it and their
//     own typing must never read as Search unavailable. Enter and the button
//     show every line. A typed search's results and count are shown and read
//     out the same way as after Enter.
//   - A typed search refused (429) or answered busy (503) is tried again
//     quietly (quick 261016-sne): the list on screen stays, and the latest
//     text is asked again after the answer's Retry-After or RETRY_WAIT_MS, at
//     most QUIET_RETRIES times, so suggestions catch up instead of stopping.
//     Only when the last try fails too does the failure line show, since by
//     then the search has really been unavailable for a few seconds. Newer
//     typing, Enter, Escape, a press outside and a pick all cancel a
//     pending try, because it waits on the typing timer. A network error from
//     typing stays quiet and is not tried again.
//   - A search with no answer in SEARCH_TIMEOUT_MS fails like a network
//     error: the failure line after Enter, nothing from typing.
//   - Dragging or zooming the map never reads the list. Only a pick, a chip,
//     Back to my location and Clear do (D-14).
//   - A failed or refused search shows one plain line and blocks nothing. The
//     report form's own search is another route and another script (D-16).
//   - Names from the geocoder reach the page through Pinalert.setText only
//     (T-31-49). The place and the chip live in the store and nowhere else:
//     nothing is saved and nothing is written to the address (D-18, T-31-52).
//
// Amended 2026-11-30 (owner, quick 261130-w8x: "i think we should let people
// also use that search bar on the mainpage to find users also"): the box also
// finds people (every profile is public since 2026-12-01, quick 261201-jle). The same typing pause asks the people
// route beside the place route, one list shows People (at most 5) above
// Places, a text that starts with @ asks people only, and choosing a person
// opens their profile. The box is a combobox: focus stays in the field, the
// arrow keys move the active row across both groups, Enter chooses it and
// Escape closes. People need 2 letters, places still 3. A people refusal or
// failure beside a place search is quiet. With no person row the list looks
// and reads exactly as before. Names reach the page through Pinalert.setText
// only.
window.PinalertMapTools = (function () {
  'use strict';

  var MIN_QUERY_RUNES = 3;
  // How long the reader must stop typing before the search runs by itself,
  // the same pause as the report form's search (SEARCH_DEBOUNCE_MS).
  var TYPING_PAUSE_MS = 300;
  // The quiet retry of a typed search (see the rules at the top), the same
  // numbers as the report form's. A Retry-After longer than RETRY_WAIT_MAX_MS
  // is cut to it.
  var QUIET_RETRIES = 3;
  var RETRY_WAIT_MS = 1000;
  var RETRY_WAIT_MAX_MS = 10000;
  // A search with no answer in 8 seconds fails like a network error, the
  // same limit as the report form's search (SEARCH_TIMEOUT_MS there). The
  // limit is the page's own timer (Pinalert.requestTimeout), so it holds even
  // when WebKit leaves the aborted request's promise unsettled.
  var SEARCH_TIMEOUT_MS = 8000;
  var MAX_RESULTS = 5;
  var RESULT_NAME_MAX = 32;
  // The zoom a picked place opens at: street level (plan 04-32). It was 13,
  // the zoom a GPS start uses, which on a laptop read as the map zooming out
  // and pointing at no place.
  var RESULT_ZOOM = 15;
  // The search sends the map centre, and the server then answers only places
  // near it, only when the map shows a local area: at least this zoom, about a
  // 250 km wide view on a phone. A map zoomed out further is centred on no place
  // anyone is in, so the search stays India wide (plan 04-32).
  var NEAR_MIN_ZOOM = 8;
  // The session flag welcome.js sets when the first-time flow ends (D-27).
  var FOCUS_SEARCH_KEY = 'pinalert.focusSearch';

  // The status words (C27 to C32) and the location line (C35).
  var MESSAGE_SEARCHING = 'Searching\u2026';
  var MESSAGE_TOO_SHORT = 'Type at least 3 letters.';
  var MESSAGE_NO_MATCH = 'No matches found. Try a nearby town or landmark.';
  // The line when nothing near the map centre matches (plan 04-32). There is no
  // pin to place on this map, so it ends at the name.
  var MESSAGE_NO_MATCH_NEAR = 'No place by that name near you. Try another name.';
  var MESSAGE_UNAVAILABLE = 'Search unavailable. Try again in a moment.';
  var MESSAGE_RATE_LIMITED = 'Too many searches. Wait a few seconds and try again.';
  var MESSAGE_LOCATION_LOST = "Your location isn't available. Showing the default area.";
  // The line above the results when a shorter text found them (quick task
  // 261016-adr). The matched text is what the reader typed, cut down by the
  // server, so it reaches the page through Pinalert.setText only.
  var MESSAGE_PARTIAL_PREFIX = 'No exact match for the full address. Showing places for: ';

  // People in the box (quick 261130-w8x). The username shape is the server's
  // (lowercase letters, digits, full stop and underscore, 3 to 20).
  var PEOPLE_MIN_RUNES = 2;
  var PEOPLE_MAX_RUNES = 40;
  var MAX_PEOPLE = 5;
  var LABEL_PEOPLE = 'People';
  var LABEL_PLACES = 'Places';
  var MESSAGE_NO_PEOPLE = 'No one found.';
  var MESSAGE_TOO_SHORT_PEOPLE = 'Type at least 2 letters.';
  var TAG_RELIABLE = 'Reliable reporter';
  var USERNAME_SHAPE = /^[a-z0-9._]{3,20}$/;

  var formEl = document.getElementById('map-search');
  var inputEl = document.getElementById('map-search-input');
  var statusEl = document.getElementById('map-search-status');
  var resultsEl = document.getElementById('map-search-results');
  var chipsEl = document.querySelector('.map-chips');
  var placeLineEl = document.getElementById('place-line');
  var filterLineEl = document.getElementById('filter-line');

  // The results on screen, in the server's order.
  var lastResults = [];
  // searchSeq numbers every search and every dismissal, so an answer for an
  // older search, or for one the reader closed, is dropped (T-31-53).
  var searchSeq = 0;
  var inFlight = false;
  var controller = null;
  // The text of the search in flight, and whether it is quiet (started by
  // typing, not by Enter or the button).
  var searchText = '';
  var searchQuiet = false;
  // The text whose answer is on screen, so a pause on the same text asks
  // nothing again.
  var shownText = '';
  // The pending typing pause or quiet retry, or null.
  var typingTimer = null;
  // How many quiet retries the text typed last has used.
  var quietFailures = 0;
  // True while Back to my location waits for the browser's position.
  var backPending = false;
  // True after Back to my location found no position, until the next pick.
  var locationLost = false;
  // True while the status shows a nothing found line, which typing replaces.
  var noMatchShown = false;
  // The place line and the filter line are rebuilt only when their content
  // changes, so a store notification never drops focus from their button.
  var placeLineKey = null;
  var filterLineKey = null;

  // The people half of the box (quick 261130-w8x): the people on screen and
  // their rows, the place rows and lines drawn beside them, the options in
  // list order and the active one, and the people request's own state.
  var lastPeople = [];
  var personButtons = [];
  var placeButtons = [];
  var placePartial = '';
  var placeNote = null;
  var placeLine = '';
  var placeLineNoMatch = false;
  var options = [];
  var activeIndex = -1;
  var peopleSeq = 0;
  var peopleInFlight = false;
  var peopleController = null;
  var peopleTerm = '';
  var peopleQuiet = false;
  var peopleOnly = false;
  var peopleShownTerm = '';
  var peopleNone = false;

  // cutName shortens a place name to RESULT_NAME_MAX characters, the last one
  // an ellipsis, the same cut the store applies to the place line.
  function cutName(name) {
    var runes = Array.from(name);
    if (runes.length <= RESULT_NAME_MAX) {
      return name;
    }
    return runes.slice(0, RESULT_NAME_MAX - 1).join('') + '\u2026';
  }

  // showStatus writes one status line. A quiet line is announced to a screen
  // reader but not drawn (the result count is redundant next to the list).
  function showStatus(message, quiet) {
    noMatchShown = false;
    Pinalert.setText(statusEl, message);
    statusEl.hidden = false;
    statusEl.classList.toggle('visually-hidden', quiet === true);
  }

  function clearStatus() {
    noMatchShown = false;
    Pinalert.setText(statusEl, '');
    statusEl.hidden = true;
    statusEl.classList.remove('visually-hidden');
  }

  // closeResults hides the list of results and the status line and forgets the
  // results. It is the one dismissal.
  function closeResults() {
    resultsEl.hidden = true;
    resultsEl.textContent = '';
    lastResults = [];
    shownText = '';
    lastPeople = [];
    personButtons = [];
    placeNote = null;
    placeButtons = [];
    placePartial = '';
    placeLine = '';
    placeLineNoMatch = false;
    peopleShownTerm = '';
    peopleNone = false;
    options = [];
    activeIndex = -1;
    inputEl.removeAttribute('aria-activedescendant');
    setExpanded(false);
    clearStatus();
  }

  // focusSearch returns focus to the search box. The box is always drawn in
  // the top bar, on a phone and on a laptop.
  function focusSearch() {
    inputEl.focus();
  }

  // cancelTyping drops a pending typing pause, if any.
  function cancelTyping() {
    if (typingTimer !== null) {
      window.clearTimeout(typingTimer);
      typingTimer = null;
    }
  }

  // abortSearch drops a pending typing pause and the request in flight, if
  // any, and invalidates its answer.
  function abortSearch() {
    cancelTyping();
    searchSeq += 1;
    inFlight = false;
    if (controller) {
      controller.abort();
      controller = null;
    }
    abortPeople();
  }

  // validResult is true for a result with a text name and coordinates inside
  // the range the store and the server accept.
  function validResult(r) {
    return !!r && typeof r === 'object' &&
      (typeof r.name === 'string' || typeof r.display_name === 'string') &&
      (r.name || r.display_name) &&
      typeof r.lat === 'number' && isFinite(r.lat) && r.lat >= -90 && r.lat <= 90 &&
      typeof r.lon === 'number' && isFinite(r.lon) && r.lon >= -180 && r.lon <= 180;
  }

  // renderResults draws at most MAX_RESULTS buttons, in the order received.
  // When matched is set, a shorter text than the one typed found them, and one
  // plain line saying so sits above the buttons. It is not a button, so the
  // click handler's closest('.map-search__result') never picks it. near is true
  // when the search sent the map centre, so an empty list means nothing near
  // matched (plan 04-32).
  function renderResults(list, matched, near) {
    resultsEl.textContent = '';
    lastResults = [];
    placeButtons = [];
    placeLine = '';
    placeLineNoMatch = false;
    placeNote = null;
    var partial = '';
    if (typeof matched === 'string' && matched !== '') {
      partial = MESSAGE_PARTIAL_PREFIX + matched + '.';
      var note = document.createElement('p');
      note.className = 'map-search__note';
      // Its words ride the quiet status line (quick 261130-w8x).
      note.setAttribute('aria-hidden', 'true');
      Pinalert.setText(note, partial);
      resultsEl.appendChild(note);
      placeNote = note;
    }
    placePartial = partial;
    for (var i = 0; i < list.length && lastResults.length < MAX_RESULTS; i++) {
      if (!validResult(list[i])) {
        continue;
      }
      var result = list[i];
      var index = lastResults.length;
      lastResults.push(result);

      var button = document.createElement('button');
      button.type = 'button';
      button.className = 'map-search__result';
      button.setAttribute('data-result-index', String(index));

      var primaryText = result.name || result.display_name;
      var name = document.createElement('span');
      name.className = 'map-search__result-name';
      Pinalert.setText(name, cutName(primaryText));
      button.appendChild(name);

      if (typeof result.display_name === 'string' && result.display_name !== '' &&
          result.display_name !== primaryText) {
        var full = document.createElement('span');
        full.className = 'map-search__result-full';
        Pinalert.setText(full, result.display_name);
        button.appendChild(full);
      }
      placeButtons.push(button);
    }
    if (lastResults.length === 0) {
      showPlaceLine(near === true ? MESSAGE_NO_MATCH_NEAR : MESSAGE_NO_MATCH, true);
      return;
    }
    draw();
  }

  // setExpanded tells the combobox whether its list shows.
  function setExpanded(on) {
    inputEl.setAttribute('aria-expanded', on ? 'true' : 'false');
  }

  // setActive makes the i'th option the active one (aria-activedescendant,
  // focus stays in the field), or clears it for -1.
  function setActive(i) {
    activeIndex = i >= 0 && i < options.length ? i : -1;
    for (var j = 0; j < options.length; j++) {
      options[j].setAttribute('aria-selected', j === activeIndex ? 'true' : 'false');
    }
    if (activeIndex < 0) {
      inputEl.removeAttribute('aria-activedescendant');
      return;
    }
    var el = options[activeIndex];
    inputEl.setAttribute('aria-activedescendant', el.id);
    if (typeof el.scrollIntoView === 'function') {
      el.scrollIntoView({ block: 'nearest' });
    }
  }

  // initialOf is the letter of a person's disc: the first a to z letter of
  // the username in upper case, the rule of service.initialOf.
  function initialOf(username) {
    for (var i = 0; i < username.length; i++) {
      var c = username.charAt(i);
      if (c >= 'a' && c <= 'z') {
        return c.toUpperCase();
      }
    }
    return username.charAt(0).toUpperCase();
  }

  // validPerson is true for an entry with a username of the username shape and
  // a text name.
  function validPerson(p) {
    return !!p && typeof p === 'object' &&
      typeof p.username === 'string' && USERNAME_SHAPE.test(p.username) &&
      typeof p.name === 'string';
  }

  // textSpan builds one span whose words go through the text sink.
  function textSpan(cls, text) {
    var span = document.createElement('span');
    span.className = cls;
    Pinalert.setText(span, text);
    return span;
  }

  // renderPeople builds at most MAX_PEOPLE person rows, in the server's order:
  // the letter disc, the name in semibold, @username quieter and the Reliable
  // reporter chip when reliable is true. The words reach the page through
  // Pinalert.setText only. noneLine is true when an @ search found no one.
  function renderPeople(list) {
    lastPeople = [];
    personButtons = [];
    for (var i = 0; i < list.length && lastPeople.length < MAX_PEOPLE; i++) {
      if (!validPerson(list[i])) {
        continue;
      }
      var person = list[i];
      var index = lastPeople.length;
      lastPeople.push(person);

      var button = document.createElement('button');
      button.type = 'button';
      button.className = 'map-search__person';
      button.setAttribute('data-person-index', String(index));
      var disc = textSpan('map-search__disc', initialOf(person.username));
      disc.setAttribute('aria-hidden', 'true');
      button.appendChild(disc);
      var words = document.createElement('span');
      words.className = 'map-search__person-text';
      words.appendChild(textSpan('map-search__person-name', person.name !== '' ? person.name : person.username));
      words.appendChild(textSpan('map-search__person-handle', '@' + person.username));
      button.appendChild(words);
      if (person.reliable === true) {
        button.appendChild(textSpan('map-search__tag', TAG_RELIABLE));
      }
      personButtons.push(button);
    }
  }

  // noteEl builds a plain line inside the list. Its words also ride the quiet
  // status line, so it is hidden from a screen reader.
  function noteEl(text) {
    var note = document.createElement('p');
    note.className = 'map-search__note';
    note.setAttribute('aria-hidden', 'true');
    Pinalert.setText(note, text);
    return note;
  }

  // appendGroup draws one labelled group of the list.
  function appendGroup(name, label, items) {
    var group = document.createElement('div');
    group.className = 'map-search__group';
    group.setAttribute('role', 'group');
    var heading = document.createElement('div');
    heading.className = 'map-search__group-label';
    heading.id = 'map-search-group-' + name;
    heading.setAttribute('role', 'presentation');
    Pinalert.setText(heading, label);
    group.setAttribute('aria-labelledby', heading.id);
    group.appendChild(heading);
    for (var i = 0; i < items.length; i++) {
      group.appendChild(items[i]);
    }
    resultsEl.appendChild(group);
  }

  // draw lays out the list from what the two searches answered. With person
  // rows: a People group above a Places group. Without: the place rows exactly
  // as before, no labels. A nothing found line waits until the people answer
  // for the same text is in, so it never flashes before a person row. The
  // active row stays active across a redraw, by the row itself: the people
  // answer is quick and the place answer slow, so a keyboard user is often
  // on a row when the other half lands (review fix, quick 261130-w8x).
  function draw() {
    var prev = activeIndex >= 0 ? options[activeIndex] : null;
    resultsEl.textContent = '';
    options = [];
    activeIndex = -1;
    inputEl.removeAttribute('aria-activedescendant');
    var hasPeople = personButtons.length > 0;
    if (!hasPeople && placeButtons.length === 0) {
      resultsEl.hidden = true;
      setExpanded(false);
      if (peopleInFlight) {
        return;
      }
      if (placeLine !== '') {
        showStatus(placeLine, false);
        noMatchShown = placeLineNoMatch;
        return;
      }
      if (peopleNone) {
        showStatus(MESSAGE_NO_PEOPLE, false);
        noMatchShown = true;
        return;
      }
      if (statusEl.classList.contains('visually-hidden')) {
        clearStatus();
      }
      return;
    }
    var spoken = [];
    if (hasPeople) {
      appendGroup('people', LABEL_PEOPLE, personButtons);
      var placeItems = [];
      if (placeNote) {
        placeItems.push(placeNote);
        spoken.push(placePartial);
      }
      placeItems = placeItems.concat(placeButtons);
      if (placeButtons.length === 0 && placeLine !== '') {
        placeItems.push(noteEl(placeLine));
        spoken.push(placeLine);
      }
      if (placeItems.length > 0) {
        appendGroup('places', LABEL_PLACES, placeItems);
      }
    } else {
      if (placeNote) {
        resultsEl.appendChild(placeNote);
        spoken.push(placePartial);
      }
      for (var i = 0; i < placeButtons.length; i++) {
        resultsEl.appendChild(placeButtons[i]);
      }
    }
    options = personButtons.concat(placeButtons);
    for (var j = 0; j < options.length; j++) {
      options[j].id = 'map-search-option-' + j;
      options[j].setAttribute('role', 'option');
      options[j].setAttribute('tabindex', '-1');
      options[j].setAttribute('aria-selected', 'false');
    }
    resultsEl.hidden = false;
    setExpanded(true);
    if (prev && options.indexOf(prev) >= 0) {
      setActive(options.indexOf(prev));
    }
    var count = options.length;
    spoken.push(count === 1 ? '1 result.' : String(count) + ' results.');
    // The quiet line is read out, not drawn, so it carries the partial match
    // line and a place line too.
    showStatus(spoken.join(' '), true);
  }

  // showPlaceLine records a place line (a nothing found line or a failure
  // line) and draws it: a status line as before, or a note in Places when
  // person rows show.
  function showPlaceLine(message, noMatch) {
    placeButtons = [];
    lastResults = [];
    placeNote = null;
    placePartial = '';
    placeLine = message;
    placeLineNoMatch = noMatch === true;
    draw();
  }

  // abortPeople ends the people request in flight, if any, and invalidates
  // its answer.
  function abortPeople() {
    peopleSeq += 1;
    peopleInFlight = false;
    if (peopleController) {
      peopleController.abort();
      peopleController = null;
    }
  }

  // dropPlaces ends the place request in flight and forgets the place rows,
  // for an @ search, which asks people only.
  function dropPlaces() {
    searchSeq += 1;
    inFlight = false;
    if (controller) {
      controller.abort();
      controller = null;
    }
    var shown = placeButtons.length > 0 || placeLine !== '';
    placeNote = null;
    lastResults = [];
    placeButtons = [];
    placePartial = '';
    placeLine = '';
    shownText = '';
    if (shown && !resultsEl.hidden) {
      draw();
    }
  }

  // searchPeople asks for the people whose username or name starts with term.
  // only is true for an @ search. It has its own number, so a late answer for
  // older text is dropped, and no quiet retry: a refusal or a failure beside a
  // place search is quiet, and only an @ search from Enter shows its line.
  function searchPeople(term, quiet, only) {
    if (peopleInFlight && term === peopleTerm) {
      peopleQuiet = peopleQuiet && quiet;
      return;
    }
    if (quiet && !peopleInFlight && term === peopleShownTerm) {
      return;
    }
    abortPeople();
    peopleSeq += 1;
    var mySeq = peopleSeq;
    peopleInFlight = true;
    peopleTerm = term;
    peopleQuiet = quiet;
    peopleOnly = only === true;
    var limit = Pinalert.requestTimeout(SEARCH_TIMEOUT_MS, 'people search');
    peopleController = limit.controller;
    var settled = function (ok, status, body) {
      limit.clear();
      if (mySeq !== peopleSeq) {
        return;
      }
      peopleInFlight = false;
      peopleController = null;
      if (!ok) {
        lastPeople = [];
        personButtons = [];
        peopleNone = false;
        peopleShownTerm = '';
        if (peopleOnly && !peopleQuiet) {
          closeResults();
          showStatus(status === 0 ? MESSAGE_UNAVAILABLE : messageFor(status, body), false);
          return;
        }
        draw();
        return;
      }
      renderPeople(body && Array.isArray(body.people) ? body.people : []);
      peopleNone = peopleOnly && lastPeople.length === 0;
      peopleShownTerm = term;
      draw();
    };
    Promise.race([fetch('/api/people?q=' + encodeURIComponent(term), { signal: limit.signal }), limit.expired])
      .then(function (res) {
        return Promise.race([res.json(), limit.expired]).catch(function () {
          return {};
        }).then(function (body) {
          settled(res.ok, res.status, body);
        });
      })
      .catch(function (err) {
        if (err && err.name === 'AbortError') {
          limit.clear();
          return;
        }
        settled(false, 0, null);
      });
  }

  // searchPeopleOnly runs an @ search: people only, 2 to 40 letters after the
  // @. Under 2 letters it is quiet while typing and says so on Enter.
  function searchPeopleOnly(term, quiet) {
    var runes = Array.from(term).length;
    if (runes < PEOPLE_MIN_RUNES || runes > PEOPLE_MAX_RUNES) {
      if (!quiet) {
        abortSearch();
        closeResults();
        showStatus(runes < PEOPLE_MIN_RUNES ? MESSAGE_TOO_SHORT_PEOPLE : MESSAGE_NO_PEOPLE, false);
      }
      return;
    }
    dropPlaces();
    if (!quiet) {
      if (peopleInFlight && term === peopleTerm) {
        // Enter for the text already out takes that search over.
        peopleQuiet = false;
        closeResults();
        showStatus(MESSAGE_SEARCHING, false);
        return;
      }
      abortPeople();
      closeResults();
      showStatus(MESSAGE_SEARCHING, false);
    }
    searchPeople(term, quiet, true);
  }

  // pickPerson opens the profile of the i'th person.
  function pickPerson(i) {
    var person = lastPeople[i];
    if (!person) {
      return;
    }
    abortSearch();
    closeResults();
    window.location.assign('/u/' + encodeURIComponent(person.username));
  }

  // chooseOption acts on one option: a person opens their profile, a place
  // is picked.
  function chooseOption(el) {
    if (el.classList.contains('map-search__person')) {
      pickPerson(parseInt(el.getAttribute('data-person-index'), 10));
      return;
    }
    pickResult(parseInt(el.getAttribute('data-result-index'), 10));
  }

  // retryWait reads how long to wait before a quiet retry: the answer's
  // Retry-After in whole seconds when it sent a usable one, else
  // RETRY_WAIT_MS, never more than RETRY_WAIT_MAX_MS.
  function retryWait(res) {
    var header = res && res.headers && typeof res.headers.get === 'function'
      ? res.headers.get('Retry-After') : null;
    var seconds = header === null ? NaN : Number(header);
    if (!isFinite(seconds) || seconds <= 0) {
      return RETRY_WAIT_MS;
    }
    return Math.min(Math.max(seconds * 1000, RETRY_WAIT_MS), RETRY_WAIT_MAX_MS);
  }

  // retryLater asks for q again, quietly, after wait milliseconds. It waits on
  // the typing timer, so anything that ends a typing pause also ends it.
  function retryLater(q, wait) {
    cancelTyping();
    typingTimer = window.setTimeout(function () {
      typingTimer = null;
      search(q, true);
    }, wait);
  }

  // messageFor picks the line for a refused or failed answer: the server's own
  // sentence when it sent one, else the fixed words for the status.
  function messageFor(status, body) {
    var sent = body && body.error && body.error.message;
    if (typeof sent === 'string' && sent !== '' && sent.length <= 200) {
      return sent;
    }
    return status === 429 ? MESSAGE_RATE_LIMITED : MESSAGE_UNAVAILABLE;
  }

  // search runs one place search. typed is true when the typing pause started
  // it, which makes it quiet (see the rules at the top). It sends nothing for
  // fewer than 3 letters, ends an older search still in flight, and drops an
  // answer that is no longer the newest. A search from Enter or the button
  // that goes out while Back to my location is still waiting cancels it: the
  // latest action wins (IN-07). Typing alone is not an action that moves the
  // map, so it leaves Back alone.
  function search(query, typed) {
    var quiet = typed === true;
    var q = String(query === undefined ? inputEl.value : query).trim();
    cancelTyping();
    if (q.charAt(0) === '@') {
      searchPeopleOnly(q.slice(1).trim(), quiet);
      return;
    }
    if (Array.from(q).length < MIN_QUERY_RUNES) {
      // Enter says 3 letters at once, unless the People group for this same
      // text is on screen.
      var peopleShown = personButtons.length > 0 && peopleShownTerm === q;
      if (!quiet && !peopleShown) {
        abortSearch();
        closeResults();
        showStatus(MESSAGE_TOO_SHORT, false);
      }
      if (Array.from(q).length >= PEOPLE_MIN_RUNES) {
        searchPeople(q, true, false);
      }
      return;
    }
    if (inFlight && q === searchText) {
      // Enter for the text already out takes that search over, so the
      // reader sees Searching and any failure line, without a second request.
      if (!quiet && searchQuiet) {
        searchQuiet = false;
        cancelBack();
        // Person rows for this text already drawn stay (quick 261130-w8x).
        if (personButtons.length === 0 || peopleShownTerm !== q) {
          closeResults();
          showStatus(MESSAGE_SEARCHING, false);
        }
      }
      return;
    }
    if (quiet && !inFlight && q === shownText) {
      return;
    }
    abortSearch();
    if (!quiet) {
      cancelBack();
      closeResults();
      showStatus(MESSAGE_SEARCHING, false);
    }
    searchSeq += 1;
    var mySeq = searchSeq;
    inFlight = true;
    searchText = q;
    searchQuiet = quiet;

    var url = '/api/geocode/place?q=' + encodeURIComponent(q);
    var centre = PinalertMap.getCenter();
    var zoom = PinalertMap.getZoom();
    var near = !!centre && isFinite(centre.lat) && isFinite(centre.lon) &&
      typeof zoom === 'number' && zoom >= NEAR_MIN_ZOOM;
    if (near) {
      url += '&lat=' + encodeURIComponent(centre.lat.toFixed(5));
      url += '&lon=' + encodeURIComponent(centre.lon.toFixed(5));
    }

    // The limit's controller is the one a newer search, a pick or a close
    // ends early (abortSearch). The request and its body read race the limit.
    var limit = Pinalert.requestTimeout(SEARCH_TIMEOUT_MS, 'place search');
    controller = limit.controller;
    Promise.race([fetch(url, { signal: limit.signal }), limit.expired])
      .then(function (res) {
        return Promise.race([res.json(), limit.expired]).catch(function () {
          return {};
        }).then(function (body) {
          limit.clear();
          if (mySeq !== searchSeq) {
            return;
          }
          inFlight = false;
          if (!res.ok) {
            // A quiet search's refusal or failure leaves the screen as it
            // was: the list for the text before stays until Enter asks. A
            // 429 or a 503 is tried again quietly, and the failure after the
            // last try shows its line in place of that list, as after Enter.
            var busy = res.status === 429 || res.status === 503;
            // A refusal for text no longer in the box, or one that lands
            // while the newer text's pause is running, is dropped quietly:
            // retrying it would cancel that pause and bring back an older
            // list.
            if (searchQuiet && busy && (typingTimer !== null || q !== inputEl.value.trim())) {
              return;
            }
            if (searchQuiet && busy && quietFailures < QUIET_RETRIES) {
              quietFailures += 1;
              retryLater(q, retryWait(res));
              return;
            }
            var lastTry = searchQuiet && busy;
            // Person rows stay; the line becomes a note in Places (quick
            // 261130-w8x).
            if (lastTry && personButtons.length === 0) {
              closeResults();
            }
            if (!searchQuiet || lastTry) {
              showPlaceLine(messageFor(res.status, body), false);
            }
            return;
          }
          renderResults(body && Array.isArray(body.results) ? body.results : [],
            body && body.matched_query, near);
          shownText = q;
        });
      })
      .catch(function (err) {
        limit.clear();
        // A search ended early by a newer one, a pick or a close. A search
        // that hit its limit fails with a TimeoutError instead, and goes on
        // to the failure handling below like a network error.
        if (err && err.name === 'AbortError') {
          return;
        }
        if (mySeq !== searchSeq) {
          return;
        }
        inFlight = false;
        if (!searchQuiet) {
          showPlaceLine(MESSAGE_UNAVAILABLE, false);
        }
      });
    // The people half goes out on the same pause (quick 261130-w8x).
    if (Array.from(q).length <= PEOPLE_MAX_RUNES) {
      searchPeople(q, quiet, false);
    }
  }

  // onInput is the typing path: every keystroke restarts the pause, and the
  // search runs once the reader stops for TYPING_PAUSE_MS with at least 3
  // letters in the box. Under 3 letters drops any search quietly.
  function onInput() {
    // Typing clears the active row (quick 261130-w8x).
    setActive(-1);
    // Also cancels a pending quiet retry: newer text wins, and gets its own
    // retries.
    cancelTyping();
    quietFailures = 0;
    // Typing again replaces the nothing found line (plan 04-32): it described
    // the text before. The text it answered is forgotten too, so typing back to
    // that text asks again and the line returns.
    if (noMatchShown) {
      clearStatus();
      shownText = '';
      peopleShownTerm = '';
    }
    var q = inputEl.value.trim();
    if (q.charAt(0) === '@') {
      // An @ search asks people only: the place half ends now, and under 2
      // letters after the @ nothing is asked.
      dropPlaces();
      if (Array.from(q.slice(1).trim()).length < PEOPLE_MIN_RUNES) {
        abortSearch();
        closeResults();
        return;
      }
    } else if (Array.from(q).length < MIN_QUERY_RUNES) {
      abortSearch();
      closeResults();
      // 2 letters still ask people, quietly, after the pause.
      if (Array.from(q).length < PEOPLE_MIN_RUNES) {
        return;
      }
    }
    typingTimer = window.setTimeout(function () {
      typingTimer = null;
      search(q, true);
    }, TYPING_PAUSE_MS);
  }

  // pickResult moves the map and the list to the i'th result. The centre is
  // marked as not the reader's own, so distances read "from {Place}" and the
  // list is read once around the place. The map is moved here and never
  // refetched by a move (D-14).
  function pickResult(i) {
    var pick = lastResults[i];
    if (!pick) {
      return;
    }
    var name = pick.name || pick.display_name;
    // A pick ends a typing pause or a typed search still out, so its late
    // answer never reopens the list.
    abortSearch();
    // A pick wins over a Back to my location still waiting (IN-07).
    cancelBack();
    // A place change ends a report link (CR-01).
    Pinalert.dropFocus();
    Pinalert.setCenter(pick.lat, pick.lon, false);
    Pinalert.setPlace({ name: name, lat: pick.lat, lon: pick.lon });
    locationLost = false;
    PinalertMap.moveTo(pick.lat, pick.lon, RESULT_ZOOM);
    // The map points at the place it moved to (plan 04-32).
    PinalertMap.setPlaceMark(pick.lat, pick.lon);
    Pinalert.fetchReports();
    closeResults();
    renderPlaceLine(Pinalert.state);
    focusSearch();
  }

  // renderChips marks the chip of the store's category as pressed and no other.
  function renderChips(state) {
    if (!chipsEl) {
      return;
    }
    var chips = chipsEl.querySelectorAll('.map-chip');
    for (var i = 0; i < chips.length; i++) {
      var slug = chips[i].getAttribute('data-category') || '';
      chips[i].setAttribute('aria-pressed', slug === state.category ? 'true' : 'false');
    }
  }

  // onChipPress turns one category on, or back to All on a second press. A
  // word outside the store's chip table is ignored.
  function onChipPress(evt) {
    var chip = evt.target && evt.target.closest ? evt.target.closest('.map-chip') : null;
    if (!chip) {
      return;
    }
    var slug = chip.getAttribute('data-category') || '';
    if (slug !== '' && !Object.prototype.hasOwnProperty.call(Pinalert.CHIP_LABELS, slug)) {
      return;
    }
    var next = slug === Pinalert.state.category ? '' : slug;
    if (next === Pinalert.state.category) {
      return;
    }
    // A chip change ends a report link (CR-01).
    Pinalert.dropFocus();
    Pinalert.setCategory(next);
    renderChips(Pinalert.state);
    renderFilterLine(Pinalert.state);
    Pinalert.fetchReports();
  }

  // lineButton builds the inline text button of a context line.
  function lineButton(text, name, onPress) {
    var button = document.createElement('button');
    button.type = 'button';
    button.className = 'inline-text-button';
    Pinalert.setText(button, text);
    if (name) {
      button.setAttribute('aria-label', name);
    }
    button.addEventListener('click', onPress);
    return button;
  }

  // renderPlaceLine shows "Showing reports near {Place}. Back to my location."
  // while a searched place is active, the location line after a Back that
  // found no position, and nothing otherwise.
  function renderPlaceLine(state) {
    if (!placeLineEl) {
      return;
    }
    var key = state.place ? 'place:' + state.place.name : (locationLost ? 'lost' : '');
    if (key === placeLineKey) {
      return;
    }
    placeLineKey = key;
    placeLineEl.textContent = '';
    if (key === '') {
      placeLineEl.hidden = true;
      return;
    }
    var text = document.createElement('span');
    if (state.place) {
      Pinalert.setText(text, 'Showing reports near ' + state.place.name + '.');
      placeLineEl.appendChild(text);
      placeLineEl.appendChild(lineButton('Back to my location', 'Back to my location', onBackPress));
    } else {
      Pinalert.setText(text, MESSAGE_LOCATION_LOST);
      placeLineEl.appendChild(text);
    }
    placeLineEl.hidden = false;
  }

  // renderFilterLine shows "Filtered by {Flood}. Clear" while a chip is on, so
  // a short list always says why.
  function renderFilterLine(state) {
    if (!filterLineEl) {
      return;
    }
    var word = state.category !== '' && Object.prototype.hasOwnProperty.call(Pinalert.CHIP_LABELS, state.category)
      ? Pinalert.CHIP_LABELS[state.category] : '';
    var key = word;
    if (key === filterLineKey) {
      return;
    }
    filterLineKey = key;
    filterLineEl.textContent = '';
    if (key === '') {
      filterLineEl.hidden = true;
      return;
    }
    var text = document.createElement('span');
    Pinalert.setText(text, 'Filtered by ' + word + '.');
    filterLineEl.appendChild(text);
    filterLineEl.appendChild(lineButton('Clear', 'Clear filter', onClearFilter));
    filterLineEl.hidden = false;
  }

  // onClearFilter turns the chip back to All and reads the list again. Focus
  // goes to the All chip, because the button that was pressed goes away.
  function onClearFilter() {
    Pinalert.dropFocus();
    Pinalert.setCategory('');
    renderChips(Pinalert.state);
    renderFilterLine(Pinalert.state);
    Pinalert.fetchReports();
    var all = chipsEl ? chipsEl.querySelector('.map-chip') : null;
    if (all) {
      all.focus();
    }
  }

  // onBackPress is Back to my location: the map goes back to the reader's
  // position, the place is dropped when that position (or the default area)
  // arrives, not before, and the list is read once (IN-07). When no position
  // can be had the line says so and shows the default area.
  function onBackPress() {
    if (backPending) {
      return;
    }
    backPending = true;
    // Leaving the searched place ends a report link (CR-01).
    Pinalert.dropFocus();
    locationLost = false;
    PinalertMap.recenterOnReader().then(function (result) {
      // A search or a pick made during the wait has already taken over.
      if (result && result.cancelled === true) {
        return;
      }
      backPending = false;
      locationLost = !(result && result.own === true);
      renderPlaceLine(Pinalert.state);
      focusSearch();
    });
  }

  // cancelBack drops a Back to my location that is still waiting, so its late
  // position is ignored and the press can be made again.
  function cancelBack() {
    if (!backPending) {
      return;
    }
    backPending = false;
    PinalertMap.cancelRecenter();
  }

  function onKeydown(evt) {
    if ((evt.key === 'ArrowDown' || evt.key === 'ArrowUp') && !resultsEl.hidden && options.length > 0) {
      evt.preventDefault();
      var last = options.length - 1;
      if (evt.key === 'ArrowDown') {
        setActive(activeIndex >= last ? 0 : activeIndex + 1);
      } else {
        setActive(activeIndex <= 0 ? last : activeIndex - 1);
      }
      return;
    }
    if (evt.key === 'Enter' && activeIndex >= 0 && !resultsEl.hidden) {
      // Enter chooses the active row; with none it submits as before.
      evt.preventDefault();
      chooseOption(options[activeIndex]);
      return;
    }
    if (evt.key !== 'Escape') {
      return;
    }
    // Escape also stops a typing pause or a search still out, even with
    // nothing on screen yet.
    if (typingTimer !== null || inFlight || peopleInFlight) {
      abortSearch();
    }
    if (!resultsEl.hidden || !statusEl.hidden) {
      abortSearch();
      closeResults();
    }
  }

  // wired is true once the listeners are attached, so a second init is a no-op.
  var wired = false;

  function init() {
    if (wired || !formEl || !inputEl || !resultsEl || !statusEl ||
        typeof Pinalert === 'undefined') {
      return;
    }
    wired = true;

    formEl.addEventListener('submit', function (evt) {
      evt.preventDefault();
      search();
    });

    resultsEl.addEventListener('click', function (evt) {
      var person = evt.target && evt.target.closest ? evt.target.closest('.map-search__person') : null;
      if (person) {
        pickPerson(parseInt(person.getAttribute('data-person-index'), 10));
        return;
      }
      var button = evt.target && evt.target.closest ? evt.target.closest('.map-search__result') : null;
      if (!button) {
        return;
      }
      pickResult(parseInt(button.getAttribute('data-result-index'), 10));
    });

    formEl.addEventListener('keydown', onKeydown);

    inputEl.addEventListener('input', onInput);

    // A press outside the search closes the results and the status line, and
    // stops a typing pause or a search still out.
    document.addEventListener('pointerdown', function (evt) {
      if ((!resultsEl.hidden || !statusEl.hidden || typingTimer !== null || inFlight || peopleInFlight) && !formEl.contains(evt.target)) {
        abortSearch();
        closeResults();
      }
    });

    if (chipsEl) {
      chipsEl.addEventListener('click', onChipPress);
    }

    // The filter empty block's Clear filter is wired by feed.js, which runs
    // first; this listener only redraws the chips and the line afterwards.
    var emptyClear = document.getElementById('filter-empty-clear');
    if (emptyClear) {
      emptyClear.addEventListener('click', function () {
        renderChips(Pinalert.state);
        renderFilterLine(Pinalert.state);
      });
    }

    Pinalert.subscribe(function (state) {
      renderChips(state);
      renderPlaceLine(state);
      renderFilterLine(state);
    });
    renderChips(Pinalert.state);
    renderPlaceLine(Pinalert.state);
    renderFilterLine(Pinalert.state);

    focusAfterFirstTimeFlow();
  }

  // The first-time flow (D-27) ends on Nearby with focus on the place search.
  // welcome.js leaves one session flag behind; this takes it once, so a reload
  // or a later visit never moves focus. The flag holds no place and no
  // position, only that the flow just ended. The search is always drawn in the
  // top bar, so focusSearch puts focus on the box on both sizes.
  function focusAfterFirstTimeFlow() {
    var flagged = false;
    try {
      if (window.sessionStorage.getItem(FOCUS_SEARCH_KEY) !== null) {
        flagged = true;
        window.sessionStorage.removeItem(FOCUS_SEARCH_KEY);
      }
    } catch (err) {
      // Private browsing can throw. Nothing to focus then.
      return;
    }
    if (flagged) {
      focusSearch();
    }
  }

  init();

  return {
    init: init,
    search: search,
    pickResult: pickResult,
    closeResults: closeResults,
    renderChips: renderChips,
    renderPlaceLine: renderPlaceLine,
    renderFilterLine: renderFilterLine
  };
}());
