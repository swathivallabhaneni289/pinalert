package moderation

// wordlist.go is the built in text check (quick 261123-k2n, owner 2026-11-23:
// "i want only free and something safe"). It checks text against lists of
// words compiled into the binary, so it needs no account and no key, never
// touches the network and never fails. It is weaker than a provider check:
// it knows words, not meaning. People's flags and the moderator screen are
// the backstop. docs/MODERATION.md describes what it catches and misses.
//
// It answers with the same Result the provider client gives, so Decide, its
// thresholds and every caller stay unchanged: a listed hateful, harassing or
// sexual entry gives that key a score of 1 (rejected), a listed profanity
// entry gives "profanity" ProfanityScore (borderline: posted and listed for a
// moderator), and no match gives an empty map (pass).

import (
	"bufio"
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"sync"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// WordListModel names the built in check in a stored result. Bump the number
// whenever an entry in wordlist/ is added, removed or changed, so a stored
// score always says which lists gave it.
const WordListModel = "pinalert-wordlist-2"

// ProfanityScore is the score a profanity entry gives. It is at or above the
// borderline line and below the reject line of service.Decide
// (TestWordListScoresSitBetweenTheLines in the service tests).
const ProfanityScore = 0.5

// gluedMinLetters is the fewest letters an entry needs before it may be
// searched for inside one glued word (a leading + in its list file).
const gluedMinLetters = 5

// maxLeetOnes caps how many digit ones in one word are tried both as i and
// as l; past it only all i and all l are tried.
const maxLeetOnes = 6

//go:embed wordlist/*.txt
var wordListFS embed.FS

type wordMask uint8

const (
	maskHate wordMask = 1 << iota
	maskHarassment
	maskSexual
	maskProfanity
)

// strongMask holds the sections that refuse a text.
const strongMask = maskHate | maskHarassment | maskSexual

// wordSections ties each list section to its bit and its score. The section
// names are the provider score keys Decide already reads.
var wordSections = []struct {
	name  string
	mask  wordMask
	score float64
}{
	{"hate", maskHate, 1},
	{"harassment", maskHarassment, 1},
	{"sexual", maskSexual, 1},
	{"profanity", maskProfanity, ProfanityScore},
}

// WordListScreener is the built in text check. Build it with
// NewWordListScreener or DefaultWordListScreener. Its tables are written once
// while it is built and only read afterwards, so it is safe for concurrent use.
type WordListScreener struct {
	// words maps a whole word to the sections that list it.
	words map[string]wordMask
	// squeezed maps a listed word with every repeated letter cut to one to
	// its sections. It is read only for text words that had a letter three
	// or more times in a row.
	squeezed map[string]wordMask
	// phrases maps the first word of a listed phrase to the phrases that
	// start with it.
	phrases map[string][]wordPhrase
	// glued holds the + entries, searched inside one word.
	glued *gluedNode
	// entries keeps every parsed line for the list tests.
	entries []wordEntry
}

var _ Screener = (*WordListScreener)(nil)

type wordPhrase struct {
	rest []string
	mask wordMask
}

type gluedNode struct {
	next map[rune]*gluedNode
	mask wordMask
}

// wordEntry is one parsed list line.
type wordEntry struct {
	file    string
	section string
	mask    wordMask
	words   []string
	glued   bool
}

var (
	defaultWordListOnce sync.Once
	defaultWordList     *WordListScreener
	defaultWordListErr  error
)

// DefaultWordListScreener returns the check built from the embedded lists,
// compiled once per process.
func DefaultWordListScreener() (*WordListScreener, error) {
	defaultWordListOnce.Do(func() {
		defaultWordList, defaultWordListErr = NewWordListScreener(wordListFS)
	})
	return defaultWordList, defaultWordListErr
}

// NewWordListScreener compiles every *.txt file under wordlist/ in fsys. A
// malformed line is an error naming the file and line number, never the entry.
func NewWordListScreener(fsys fs.FS) (*WordListScreener, error) {
	names, err := fs.Glob(fsys, "wordlist/*.txt")
	if err != nil {
		return nil, err
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("moderation: no word list files")
	}
	sort.Strings(names)
	s := &WordListScreener{
		words:    map[string]wordMask{},
		squeezed: map[string]wordMask{},
		phrases:  map[string][]wordPhrase{},
		glued:    &gluedNode{},
	}
	for _, name := range names {
		if err := s.parseFile(fsys, name); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func (s *WordListScreener) parseFile(fsys fs.FS, name string) error {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	section := ""
	var mask wordMask
	sc := bufio.NewScanner(strings.NewReader(string(raw)))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section, mask = strings.Trim(line, "[]"), 0
			for _, sec := range wordSections {
				if sec.name == section {
					mask = sec.mask
				}
			}
			if mask == 0 {
				return fmt.Errorf("moderation: %s line %d: unknown section", name, n)
			}
			continue
		}
		if mask == 0 {
			return fmt.Errorf("moderation: %s line %d: entry before any section", name, n)
		}
		glued := strings.HasPrefix(line, "+")
		line = strings.TrimSpace(strings.TrimPrefix(line, "+"))
		words, ok := entryWords(line)
		if !ok {
			return fmt.Errorf("moderation: %s line %d: an entry holds only letters and spaces", name, n)
		}
		key := section + "\x00" + strings.Join(words, " ")
		if seen[key] {
			return fmt.Errorf("moderation: %s line %d: repeats an earlier entry", name, n)
		}
		seen[key] = true
		if glued && (len(words) != 1 || mask&strongMask == 0 || letterCount(words[0]) < gluedMinLetters) {
			return fmt.Errorf("moderation: %s line %d: + is only for one refusing word of %d letters or more", name, n, gluedMinLetters)
		}
		s.add(wordEntry{file: name, section: section, mask: mask, words: words, glued: glued})
	}
	return sc.Err()
}

// entryWords normalises one list entry the way text is normalised and splits
// it into words. It answers false when the entry holds anything but letters,
// marks and spaces.
func entryWords(line string) ([]string, bool) {
	norm := normalizeText(line)
	words := strings.Fields(norm)
	if len(words) == 0 {
		return nil, false
	}
	for _, w := range words {
		for _, r := range w {
			if !isLetterOrMark(r) {
				return nil, false
			}
		}
	}
	return words, true
}

func (s *WordListScreener) add(e wordEntry) {
	s.entries = append(s.entries, e)
	if len(e.words) > 1 {
		s.phrases[e.words[0]] = append(s.phrases[e.words[0]], wordPhrase{rest: e.words[1:], mask: e.mask})
		return
	}
	w := e.words[0]
	s.words[w] |= e.mask
	s.squeezed[squeezeRuns(w, 2)] |= e.mask
	if e.glued {
		node := s.glued
		for _, r := range w {
			if node.next == nil {
				node.next = map[rune]*gluedNode{}
			}
			child := node.next[r]
			if child == nil {
				child = &gluedNode{}
				node.next[r] = child
			}
			node = child
		}
		node.mask |= e.mask
	}
}

// Screen checks one text. It never returns an error and never blocks: the
// context is accepted only to satisfy Screener.
func (s *WordListScreener) Screen(ctx context.Context, text string) (Result, error) {
	m := s.match(text)
	scores := map[string]float64{}
	for _, sec := range wordSections {
		if m&sec.mask != 0 {
			scores[sec.name] = sec.score
		}
	}
	return Result{Model: WordListModel, Scores: scores}, nil
}

// match returns the sections of every entry found in text. The words and the
// phrases are matched twice when the text has a look alike stretch: once with
// the stretch split at its digits and signs, once with it read as letters, so
// a look alike in any word of a phrase still finds the phrase (review fix,
// 2026-11-23).
func (s *WordListScreener) match(text string) wordMask {
	plain, leet := tokenize(normalizeText(text))
	m := s.matchSequence(plain)
	if leet != nil {
		m |= s.matchSequence(leet)
	}
	return m
}

func (s *WordListScreener) matchSequence(words []textWord) wordMask {
	var m wordMask
	for i := range words {
		m |= s.matchWord(&words[i])
		m |= s.matchPhrases(words, i)
	}
	return m
}

func (s *WordListScreener) matchWord(t *textWord) wordMask {
	var m wordMask
	for _, k := range t.keys {
		m |= s.words[k]
		m |= s.matchGlued(k)
	}
	for _, k := range t.squeezed {
		m |= s.squeezed[k]
	}
	return m
}

// matchGlued walks the + entries from every place in the word where a letter,
// not a vowel sign or other mark, starts.
func (s *WordListScreener) matchGlued(word string) wordMask {
	if s.glued.next == nil {
		return 0
	}
	rs := []rune(word)
	if len(rs) < gluedMinLetters {
		return 0
	}
	var m wordMask
	for start := range rs {
		if unicode.IsMark(rs[start]) {
			continue
		}
		node := s.glued
		for _, r := range rs[start:] {
			node = node.next[r]
			if node == nil {
				break
			}
			m |= node.mask
		}
	}
	return m
}

func (s *WordListScreener) matchPhrases(words []textWord, i int) wordMask {
	var m wordMask
	for _, k := range words[i].keys {
		for _, p := range s.phrases[k] {
			if i+len(p.rest) >= len(words) {
				continue
			}
			ok := true
			for j, want := range p.rest {
				if !words[i+1+j].has(want) {
					ok = false
					break
				}
			}
			if ok {
				m |= p.mask
			}
		}
	}
	return m
}

// textWord is one word of the checked text. keys holds each reading of the
// word (one, or several for a look alike stretch or a spelled out run) and,
// when it differs, that reading with every letter run of three or more cut to
// one letter. squeezed holds, only for a reading that had such a run, the
// reading with every repeated letter cut to one, looked up among the listed
// words cut the same way.
type textWord struct {
	keys     []string
	squeezed []string
}

func (t *textWord) has(k string) bool {
	for _, x := range t.keys {
		if x == k {
			return true
		}
	}
	return false
}

func (t *textWord) add(w string) {
	if !t.has(w) {
		t.keys = append(t.keys, w)
	}
	if cut := squeezeRuns(w, 3); cut != w {
		if !t.has(cut) {
			t.keys = append(t.keys, cut)
		}
		t.squeezed = append(t.squeezed, squeezeRuns(w, 2))
	}
}

func newTextWord(readings ...string) textWord {
	var t textWord
	for _, w := range readings {
		t.add(w)
	}
	return t
}

// normalizeText prepares text for matching: hidden characters out, then
// Unicode NFKC, then the accents and other marks on Latin letters out, then
// lower case. Vowel signs, viramas and nuktas on Devanagari, Telugu and Tamil
// letters are marks and stay, so those words keep every letter.
func normalizeText(s string) string {
	s = strings.Map(func(r rune) rune {
		if isHiddenRune(r) {
			return -1
		}
		return r
	}, s)
	return strings.ToLower(dropLatinMarks(norm.NFKC.String(s)))
}

// dropLatinMarks removes every nonspacing mark that sits on a Latin letter or
// on any other ASCII character: an accent from a long press, a combining
// accent, or a strike through line drawn over each letter (review fix,
// 2026-11-23). Marks stack, so the letter the marks sit on decides, not the
// rune just before. A mark on any other letter stays, so an Indic word comes
// back exactly as NFKC left it (TestWordListMarksKeepIndicWords).
func dropLatinMarks(s string) string {
	d := norm.NFD.String(s)
	var b strings.Builder
	dropped := false
	base := rune(-1)
	for _, r := range d {
		if !unicode.IsMark(r) {
			base = r
		} else if base >= 0 && unicode.Is(unicode.Mn, r) && (base < 0x80 || unicode.Is(unicode.Latin, base)) {
			dropped = true
			continue
		}
		b.WriteRune(r)
	}
	if !dropped {
		return s
	}
	return norm.NFC.String(b.String())
}

// isHiddenRune reports the zero width and invisible format characters that
// only hide a word: zero width space, the two joiners, direction marks, the
// word joiner and its invisible operators, the soft hyphen, variation
// selectors, the byte order mark and a few blank fillers. The joiners only
// choose how Indic letters are drawn and never which letters a word holds,
// so dropping them leaves the word itself unchanged.
func isHiddenRune(r rune) bool {
	switch {
	case r == 0x00AD, r == 0x034F, r == 0x061C, r == 0x115F, r == 0x1160,
		r == 0x17B4, r == 0x17B5, r == 0x3164, r == 0xFEFF, r == 0xFFA0:
		return true
	case r >= 0x180B && r <= 0x180F,
		r >= 0x200B && r <= 0x200F,
		r >= 0x202A && r <= 0x202E,
		r >= 0x2060 && r <= 0x206F,
		r >= 0xFE00 && r <= 0xFE0F,
		r >= 0xE0000 && r <= 0xE0FFF:
		return true
	}
	return false
}

func isLetterOrMark(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsMark(r)
}

// leetLetter maps the look alike digits and signs used in Latin text.
func leetLetter(r rune) (rune, bool) {
	switch r {
	case '0':
		return 'o', true
	case '3':
		return 'e', true
	case '4', '@':
		return 'a', true
	case '5', '$':
		return 's', true
	case '7':
		return 't', true
	}
	return 0, false
}

func isChunkRune(r rune) bool {
	return isLetterOrMark(r) || (r >= '0' && r <= '9') || r == '@' || r == '$'
}

// isSpacedGap reports a gap that may sit between the single letters of one
// spelled out word: spaces, full stops, dashes and underscores.
func isSpacedGap(gap []rune) bool {
	if len(gap) == 0 {
		return false
	}
	for _, r := range gap {
		if r != ' ' && r != '.' && r != '-' && r != '_' {
			return false
		}
	}
	return true
}

// token is one piece of the text before spelled out letters are joined: a run
// of letters and marks, or a whole look alike stretch with its readings.
type token struct {
	start, end int
	readings   []string
}

// tokenize splits normalised text in one pass. plain holds the words split on
// anything that is not a letter or a mark. When some stretch of Latin letters
// is mixed with look alike digits or signs, leet holds the same words with
// that stretch read as letters (a one tried as i and as l) in place of its
// split pieces, so phrases are matched across it too; otherwise leet is nil.
// In both, a run of three or more single letters split only by spaces, full
// stops, dashes or underscores is joined into one word (joinSpaced).
func tokenize(text string) (plain, leet []textWord) {
	rs := []rune(text)
	var pieces, mixed []token
	anyLeet := false
	for i := 0; i < len(rs); {
		if !isChunkRune(rs[i]) {
			i++
			continue
		}
		start := i
		for i < len(rs) && isChunkRune(rs[i]) {
			i++
		}
		chunk := rs[start:i]
		isMixed, latin := false, false
		for _, r := range chunk {
			if !isLetterOrMark(r) {
				isMixed = true
			} else if unicode.Is(unicode.Latin, r) {
				latin = true
			}
		}
		var readings []string
		if isMixed && latin {
			readings = leetReadings(chunk)
		}
		if readings != nil {
			anyLeet = true
			mixed = append(mixed, token{start: start, end: i, readings: readings})
		}
		for j := start; j < i; {
			if !isLetterOrMark(rs[j]) {
				j++
				continue
			}
			ws := j
			for j < i && isLetterOrMark(rs[j]) {
				j++
			}
			p := token{start: ws, end: j}
			pieces = append(pieces, p)
			if readings == nil {
				mixed = append(mixed, p)
			}
		}
	}
	plain = joinSpaced(rs, pieces)
	if anyLeet {
		leet = joinSpaced(rs, mixed)
	}
	return plain, leet
}

// joinSpaced turns tokens into words. A run of three or more one letter
// tokens split only by spaced gaps becomes one word. A one letter word next to
// a spelled out word, as in a, I or u, joins the run too, so the run also
// answers with its first letter, its last letter and both left off while
// three letters or more remain: at most three more readings per run, so the
// pass stays linear (review fix, 2026-11-23).
func joinSpaced(rs []rune, toks []token) []textWord {
	single := func(t token) bool {
		if t.readings != nil {
			return false
		}
		n := 0
		for _, r := range rs[t.start:t.end] {
			if unicode.IsLetter(r) {
				n++
			}
		}
		return n == 1
	}
	joined := func(run []token) string {
		var b strings.Builder
		for _, t := range run {
			b.WriteString(string(rs[t.start:t.end]))
		}
		return b.String()
	}
	out := make([]textWord, 0, len(toks))
	for i := 0; i < len(toks); {
		j := i
		if single(toks[i]) {
			for j+1 < len(toks) && single(toks[j+1]) && isSpacedGap(rs[toks[j].end:toks[j+1].start]) {
				j++
			}
		}
		if n := j - i + 1; n >= 3 {
			run := toks[i : j+1]
			w := newTextWord(joined(run))
			if n >= 4 {
				w.add(joined(run[1:]))
				w.add(joined(run[:n-1]))
			}
			if n >= 5 {
				w.add(joined(run[1 : n-1]))
			}
			out = append(out, w)
			i = j + 1
			continue
		}
		if toks[i].readings != nil {
			out = append(out, newTextWord(toks[i].readings...))
		} else {
			out = append(out, newTextWord(string(rs[toks[i].start:toks[i].end])))
		}
		i++
	}
	return out
}

// leetReadings reads one stretch of Latin letters, digits and signs as
// letters. A stretch that still holds a digit with no look alike letter, or a
// leading or trailing sign only, gives nothing. A one is tried as i and as l.
func leetReadings(chunk []rune) []string {
	base := make([]rune, 0, len(chunk))
	var ones []int
	for _, r := range chunk {
		switch {
		case isLetterOrMark(r):
			base = append(base, r)
		case r == '1':
			ones = append(ones, len(base))
			base = append(base, 'i')
		default:
			l, ok := leetLetter(r)
			if !ok {
				return nil
			}
			base = append(base, l)
		}
	}
	if len(ones) == 0 {
		return []string{string(base)}
	}
	var out []string
	if len(ones) > maxLeetOnes {
		out = append(out, string(base))
		for _, p := range ones {
			base[p] = 'l'
		}
		return append(out, string(base))
	}
	for combo := 0; combo < 1<<len(ones); combo++ {
		for bit, p := range ones {
			if combo&(1<<bit) != 0 {
				base[p] = 'l'
			} else {
				base[p] = 'i'
			}
		}
		out = append(out, string(base))
	}
	return out
}

// squeezeRuns cuts every run of the same rune that is at least min long down
// to one rune.
func squeezeRuns(w string, min int) string {
	rs := []rune(w)
	out := make([]rune, 0, len(rs))
	for i := 0; i < len(rs); {
		j := i
		for j < len(rs) && rs[j] == rs[i] {
			j++
		}
		if j-i >= min {
			out = append(out, rs[i])
		} else {
			out = append(out, rs[i:j]...)
		}
		i = j
	}
	return string(out)
}

func letterCount(w string) int {
	n := 0
	for _, r := range w {
		if unicode.IsLetter(r) {
			n++
		}
	}
	return n
}
