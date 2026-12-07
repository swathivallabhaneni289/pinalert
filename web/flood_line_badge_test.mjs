// flood_line_badge_test.mjs - quick 261201-bfl (owner, 2026-12-01): the big
// round category badge starts the meta line ("Flood · 5 hours ago") in place of
// the small glyph, and the state pill sits in the pills row right after the
// severity pill.
//
// map.js keeps its builders private, so this test cuts buildPopupCard and
// updatePopupCard out of the real file text and runs them with fake nodes and
// stub modules. A rename in map.js fails here loudly.
//
// Run it with: node --test web/flood_line_badge_test.mjs

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import vm from 'node:vm';

const here = path.dirname(url.fileURLToPath(import.meta.url));
const mapSource = fs.readFileSync(path.join(here, 'static', 'js', 'map.js'), 'utf8');

function between(source, from, to) {
  const start = source.indexOf(from);
  const end = source.indexOf(to, start);
  assert.ok(start >= 0 && end > start, 'map.js no longer has the text between "' + from + '" and "' + to + '"');
  return source.slice(start, end);
}

const section = between(mapSource, '  function buildPopupCard(report) {', '  // observePopupCard repositions');

class FakeNode {
  constructor(tag, text) {
    this.tagName = tag;
    this.className = '';
    this.children = [];
    this.attrs = {};
    this.hidden = false;
    this.textContent = text || '';
    this.parentNode = null;
    this.id = '';
  }
  setAttribute(name, value) { this.attrs[name] = String(value); }
  getAttribute(name) { return Object.prototype.hasOwnProperty.call(this.attrs, name) ? this.attrs[name] : null; }
  removeAttribute(name) { delete this.attrs[name]; }
  hasAttribute(name) { return Object.prototype.hasOwnProperty.call(this.attrs, name); }
  appendChild(node) { node.parentNode = this; this.children.push(node); return node; }
  get classList() {
    const self = this;
    return {
      toggle(name, on) {
        const list = self.className.split(' ').filter((c) => c && c !== name);
        if (on) list.push(name);
        self.className = list.join(' ');
      }
    };
  }
}

function load(demo) {
  const tagNode = () => { const n = new FakeNode('span'); n.className = 'visibility-tag'; return n; };
  const ctx = {
    document: {
      createElement(tag) { return new FakeNode(tag); },
      createTextNode(text) { return new FakeNode('#text', text); }
    },
    window: { PinalertDemoPage: demo === true },
    popupTitleSeq: 0,
    FINISHED_RESCUE_TITLE: 'Rescue needed',
    APPROX_LABEL: 'Approximate location',
    PRIVACY_LINE: 'privacy',
    columnStartsOpen: true,
    onCommentsChange() {},
    closedLineText() { return ''; },
    buildOpenReportRow() { return null; },
    // Amended 2026-12-07 (owner, quick 261207-ne9: "but showing the comments option like a symbol on this will look better"): the count moved to the Comments symbol, written by writeCommentsButton.
    // Amended 2026-12-07 (owner: "they're both opening the same thing"): the Comments button is gone; the count is written by writeOpenReportCount.
    // Amended 2026-12-07 (owner: "we move the comments next to the 1.8 km away"): the count is on the time line, built by buildMetaCount and written by writeCommentCount.
    buildMetaCount() { return null; },
    writeCommentCount() {},
    // Amended 2026-12-07 (owner, quick 261207-t68: "keep no bell and flag there for these cards"): buildPopupCard builds the bubble's More menu, and updatePopupCard syncs its button.
    buildMoreMenu() { return null; },
    syncMoreButton() {},
    Pinalert: {
      setText(el, value) { el.textContent = String(value); },
      iconClass(category) { return 'icon-glyph icon-glyph--' + category; },
      categoryLabel(category) { return category === 'flood' ? 'Flood' : 'Power outage'; },
      distanceText() { return ''; },
      relativeTime() { return '5 hours ago'; },
      writtenLine() { return ''; },
      formatFade() { return ''; },
      formatShelterLine() { return ''; }
    },
    PinalertTrust: {
      createSeverityLabel() { const n = new FakeNode('span'); n.className = 'severity-label'; return n; },
      updateSeverityLabel(label, report) { label.className = 'severity-label severity-label--' + report.severity; },
      createCheckMark() { const n = new FakeNode('span'); n.className = 'check-mark'; return { el: n }; },
      updateCheckMark() {},
      createTrustCard() { return { el: new FakeNode('div') }; },
      createStateLine(className, tag) { const line = new FakeNode('div'); line.className = className; line.appendChild(tag); return line; },
      updateTrustCard() {},
      setReporterHead() {}
    },
    // The stub shows the state pill unless the report says live, as
    // visibility.js hides the tag of a live report with the hidden attribute.
    PinalertVisibility: {
      createVisibilityTag: tagNode,
      updateVisibilityTag(tag, report) { if (report.live) { tag.setAttribute('hidden', ''); } else { tag.removeAttribute('hidden'); } }
    },
    PinalertVotes: {
      createVoteBlock() { return { controls: new FakeNode('div'), note: new FakeNode('p'), error: new FakeNode('p') }; },
      updateVoteBlock() {}
    }
  };
  vm.createContext(ctx);
  vm.runInContext(section + '\nthis.buildPopupCard = buildPopupCard; this.updatePopupCard = updatePopupCard;', ctx);
  return ctx;
}

const report = { id: 7, category: 'flood', severity: 'medium', description: 'Water is rising', created_at: '2026-12-01T00:00:00Z' };

function classOf(node) { return node.className.split(' ')[0]; }

test('the badge is the first child of the meta line, aria-hidden, and the small glyph is gone', () => {
  const ctx = load(false);
  const card = ctx.buildPopupCard(report);
  const meta = card.body.children.find((n) => n.className === 'popup-card__meta');
  assert.ok(meta, 'the card has its meta line');
  const badge = meta.children[0];
  assert.equal(badge.className, 'icon-badge icon-badge--sm');
  assert.equal(badge.getAttribute('aria-hidden'), 'true');
  assert.equal(badge.children.length, 1);
  assert.equal(badge.children[0], card.glyph);
  assert.equal(card.glyph.className, 'icon-glyph icon-glyph--flood');
  assert.equal(meta.children.length, 2, 'the badge and the lines, no small glyph');
  assert.equal(meta.children[1].className, 'popup-card__meta-lines');
  assert.equal(card.metaGlyph, undefined);
  assert.equal(card.metaLine.textContent, 'Flood · 5 hours ago');
  const header = card.header;
  const badgesInHeader = [];
  (function walk(n) { n.children.forEach((c) => { if (/icon-badge/.test(c.className)) badgesInHeader.push(c); walk(c); }); })(header);
  assert.equal(badgesInHeader.length, 0, 'no badge left in the header');
});

test('the state pill sits right after the severity pill in the pills row, then the check mark', () => {
  const ctx = load(false);
  const card = ctx.buildPopupCard(report);
  assert.deepEqual(card.header.children.map(classOf), ['popup-card__pills'], 'the header holds the pills row only');
  const kinds = card.pills.children.map((n) => n.tagName === '#text' ? 'space' : classOf(n));
  assert.deepEqual(kinds, ['severity-label', 'space', 'visibility-tag', 'check-mark']);
  assert.equal(card.pills.children[2], card.tag);
});

test('the Demo tag keeps its place after the check mark', () => {
  const ctx = load(true);
  const card = ctx.buildPopupCard(report);
  const kinds = card.pills.children.map((n) => n.tagName === '#text' ? 'space' : classOf(n));
  assert.deepEqual(kinds, ['severity-label', 'space', 'visibility-tag', 'check-mark', 'demo-tag']);
});

test('a refresh rewrites the badge glyph on the same node', () => {
  const ctx = load(false);
  const card = ctx.buildPopupCard(report);
  const glyph = card.glyph;
  ctx.updatePopupCard(card, Object.assign({}, report, { category: 'power_outage', severity: 'critical' }));
  assert.equal(card.glyph, glyph);
  assert.equal(glyph.className, 'icon-glyph icon-glyph--power_outage');
  assert.equal(card.severity.className, 'severity-label severity-label--critical');
  assert.equal(card.metaLine.textContent, 'Power outage · 5 hours ago');
});

// Review fix: in the full report the reporter keeps its whole width when the
// state pill shows, so the pills wrap under it rather than clip its @username.
// The header says so with a class every refresh writes.
test('the header carries the state class while the state pill shows, and a refresh takes it away', () => {
  const ctx = load(false);
  const card = ctx.buildPopupCard(report);
  assert.equal(card.tag.hasAttribute('hidden'), false);
  assert.match(card.header.className, /(^| )popup-card__header--state( |$)/);
  ctx.updatePopupCard(card, Object.assign({}, report, { live: true }));
  assert.equal(card.tag.hasAttribute('hidden'), true);
  assert.equal(card.header.className, 'popup-card__header');
  ctx.updatePopupCard(card, report);
  assert.equal(card.header.className, 'popup-card__header popup-card__header--state');
});
