package moderation

// wordlist_test.go covers the built in text check (quick 261123-k2n). The
// cases that need a listed entry are made in code from the embedded lists, so
// no listed entry is written in this file, and every failure names a file, a
// section and an entry number, never the entry itself.

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

func wlScreener(t testing.TB) *WordListScreener {
	t.Helper()
	s, err := DefaultWordListScreener()
	if err != nil {
		t.Fatalf("build the word check: %v", err)
	}
	return s
}

// wlLabel names an entry without showing it.
func wlLabel(i int, e wordEntry) string {
	return fmt.Sprintf("%s [%s] entry %d", e.file, e.section, i)
}

func wlKeys(t testing.TB, s *WordListScreener, text string) map[string]float64 {
	t.Helper()
	res, err := s.Screen(context.Background(), text)
	if err != nil {
		t.Fatalf("Screen returned error %v, want nil", err)
	}
	if res.Model != WordListModel {
		t.Fatalf("model = %q, want %q", res.Model, WordListModel)
	}
	if res.Scores == nil {
		t.Fatalf("scores is nil, want a map")
	}
	return res.Scores
}

func wlSectionScore(section string) float64 {
	for _, sec := range wordSections {
		if sec.name == section {
			return sec.score
		}
	}
	return -1
}

func wlIsLatinWord(w string) bool {
	for _, r := range w {
		if r > unicode.MaxASCII || !unicode.IsLetter(r) {
			return false
		}
	}
	return true
}

// TestWordListFiles checks the shape of every list file: a header comment,
// all four sections, and the counts per file and section (logged as numbers).
func TestWordListFiles(t *testing.T) {
	s := wlScreener(t)
	names, err := wordListFS.ReadDir("wordlist")
	if err != nil {
		t.Fatal(err)
	}
	wantFiles := []string{"en.txt", "hi.txt", "hi-latn.txt", "ta.txt", "ta-latn.txt", "te.txt", "te-latn.txt"}
	if len(names) != len(wantFiles) {
		t.Errorf("wordlist holds %d files, want %d", len(names), len(wantFiles))
	}
	counts := map[string]map[string]int{}
	for _, e := range s.entries {
		f := strings.TrimPrefix(e.file, "wordlist/")
		if counts[f] == nil {
			counts[f] = map[string]int{}
		}
		counts[f][e.section]++
	}
	total := 0
	for _, f := range wantFiles {
		raw, err := wordListFS.ReadFile("wordlist/" + f)
		if err != nil {
			t.Errorf("%s: %v", f, err)
			continue
		}
		if !strings.HasPrefix(string(raw), "# ") {
			t.Errorf("%s does not start with a header comment", f)
		}
		for _, r := range string(raw) {
			if r == 0x2013 || r == 0x2014 {
				t.Errorf("%s holds a dash character", f)
				break
			}
		}
		for _, sec := range wordSections {
			n := counts[f][sec.name]
			if n == 0 {
				t.Errorf("%s has no %s entries", f, sec.name)
			}
			total += n
		}
		t.Logf("%s: hate %d, harassment %d, sexual %d, profanity %d", f,
			counts[f]["hate"], counts[f]["harassment"], counts[f]["sexual"], counts[f]["profanity"])
	}
	glued := 0
	phrases := 0
	for _, e := range s.entries {
		if e.glued {
			glued++
		}
		if len(e.words) > 1 {
			phrases++
		}
	}
	t.Logf("total %d entries, %d phrases, %d searched inside glued words", total, phrases, glued)
}

// TestWordListEveryEntryGivesItsReason screens each entry alone and inside an
// ordinary sentence, and wants exactly its section's key.
func TestWordListEveryEntryGivesItsReason(t *testing.T) {
	s := wlScreener(t)
	for i, e := range s.entries {
		text := strings.Join(e.words, " ")
		for _, in := range []string{text, "Water is rising near the bridge, " + text + ", send a boat"} {
			got := wlKeys(t, s, in)
			if got[e.section] != wlSectionScore(e.section) {
				t.Errorf("%s: score for %s = %v, want %v", wlLabel(i, e), e.section, got[e.section], wlSectionScore(e.section))
			}
		}
	}
}

// wlLookAlikes are the look alike digits and signs, one kind at a time.
var wlLookAlikes = []struct{ from, to string }{
	{"o", "0"}, {"i", "1"}, {"l", "1"}, {"e", "3"}, {"a", "4"}, {"a", "@"},
	{"s", "5"}, {"s", "$"}, {"t", "7"},
}

// wlAcute maps each plain vowel to the same vowel with an acute accent.
var wlAcute = map[rune]rune{'a': 'á', 'e': 'é', 'i': 'í', 'o': 'ó', 'u': 'ú'}

// TestWordListMarksKeepIndicWords: dropping the marks on Latin letters leaves
// every Devanagari, Telugu and Tamil entry exactly as NFKC gives it, and each
// such entry is still found when typed in NFC, in NFD, and with a joiner after
// each virama (review fix, 2026-11-23).
func TestWordListMarksKeepIndicWords(t *testing.T) {
	s := wlScreener(t)
	indic := 0
	for i, e := range s.entries {
		joined := strings.Join(e.words, " ")
		if wlIsLatinWord(strings.ReplaceAll(joined, " ", "")) {
			continue
		}
		indic++
		if got, want := dropLatinMarks(joined), norm.NFKC.String(joined); got != want {
			t.Errorf("%s: changed by dropping Latin marks", wlLabel(i, e))
		}
		for _, form := range []string{norm.NFC.String(joined), norm.NFD.String(joined),
			strings.NewReplacer("्", "्‍", "్", "్‌", "்", "்‍").Replace(joined)} {
			if wlKeys(t, s, form)[e.section] == 0 {
				t.Errorf("%s: missed in another normal form", wlLabel(i, e))
			}
		}
	}
	if indic == 0 {
		t.Fatal("no Indic entries found")
	}
	t.Logf("%d Indic entries unchanged", indic)
}

// TestWordListEvasions makes the common disguises of each entry in code:
// capitals, full width letters, zero width characters, repeated letters,
// spaced out letters and look alike digits.
func TestWordListEvasions(t *testing.T) {
	s := wlScreener(t)
	hit := func(text, section string) bool {
		return wlKeys(t, s, text)[section] > 0
	}
	hidden := []rune{0x200B, 0x200C, 0x200D, 0x2060, 0x00AD, 0xFEFF}
	for i, e := range s.entries {
		label := wlLabel(i, e)
		joined := strings.Join(e.words, " ")

		// Zero width characters between every rune of every word.
		for _, h := range hidden {
			var words []string
			for _, w := range e.words {
				rs := []rune(w)
				var b strings.Builder
				for k, r := range rs {
					b.WriteRune(r)
					if k < len(rs)-1 {
						b.WriteRune(h)
					}
				}
				words = append(words, b.String())
			}
			if !hit(strings.Join(words, " "), e.section) {
				t.Errorf("%s: missed with U+%04X inside the words", label, h)
			}
		}

		// A letter repeated: the first rune of each word three and five times.
		for _, n := range []int{3, 5} {
			var words []string
			for _, w := range e.words {
				r, size := utf8.DecodeRuneInString(w)
				words = append(words, strings.Repeat(string(r), n)+w[size:])
			}
			if !hit(strings.Join(words, " "), e.section) {
				t.Errorf("%s: missed with a letter repeated %d times", label, n)
			}
		}
		// The last letter of a single word repeated four times.
		if len(e.words) == 1 {
			rs := []rune(e.words[0])
			last := rs[len(rs)-1]
			if unicode.IsLetter(last) {
				if !hit(string(rs)+strings.Repeat(string(last), 3), e.section) {
					t.Errorf("%s: missed with the last letter repeated", label)
				}
			}
		}

		if !wlIsLatinWord(strings.ReplaceAll(joined, " ", "")) {
			continue
		}
		// Capitals and full width letters.
		if !hit(strings.ToUpper(joined), e.section) {
			t.Errorf("%s: missed in capitals", label)
		}
		var wide strings.Builder
		for _, r := range joined {
			if r == ' ' {
				wide.WriteRune(' ')
			} else {
				wide.WriteRune(r - 'a' + 0xFF41)
			}
		}
		if !hit(wide.String(), e.section) {
			t.Errorf("%s: missed in full width letters", label)
		}

		// Review fix, 2026-11-23: accents and other marks on Latin letters.
		// An accent on the first vowel of each word, written as one letter
		// and as a letter plus a combining accent, and a strike through line
		// after every letter.
		accented := func(combining bool) string {
			var words []string
			for _, w := range e.words {
				done := false
				var b strings.Builder
				for _, r := range w {
					if acute, ok := wlAcute[r]; ok && !done {
						done = true
						if combining {
							b.WriteRune(r)
							b.WriteRune(0x0301)
						} else {
							b.WriteRune(acute)
						}
						continue
					}
					b.WriteRune(r)
				}
				words = append(words, b.String())
			}
			return strings.Join(words, " ")
		}
		if !hit(accented(false), e.section) {
			t.Errorf("%s: missed with an accented vowel", label)
		}
		if !hit(accented(true), e.section) {
			t.Errorf("%s: missed with a combining accent", label)
		}
		var struck strings.Builder
		for _, r := range joined {
			struck.WriteRune(r)
			if r != ' ' {
				struck.WriteRune(0x0336)
			}
		}
		if !hit(struck.String(), e.section) {
			t.Errorf("%s: missed with a strike through line", label)
		}

		if len(e.words) != 1 {
			// Review fix, 2026-11-23: a look alike in one word of a phrase,
			// each word of two letters or more in turn, one kind at a time.
			for k, w := range e.words {
				if len(w) < 2 {
					continue
				}
				for _, sub := range wlLookAlikes {
					changed := strings.ReplaceAll(w, sub.from, sub.to)
					if changed == w || strings.HasPrefix(changed, "@") {
						continue
					}
					words := append([]string{}, e.words...)
					words[k] = changed
					if !hit("near the school "+strings.Join(words, " "), e.section) {
						t.Errorf("%s: missed with %s written as %s in word %d", label, sub.from, sub.to, k+1)
					}
				}
			}
			continue
		}
		w := e.words[0]
		// Spaced out letters, for words of three letters or more.
		if len(w) >= 3 {
			for _, sep := range []string{" ", ".", "-", "_", " . "} {
				spaced := strings.Join(strings.Split(w, ""), sep)
				if !hit("look "+spaced+" here", e.section) {
					t.Errorf("%s: missed spelled out with %q", label, sep)
				}
			}
			// Review fix, 2026-11-23: a one letter word next to the
			// spelled out letters joins the run.
			spaced := strings.Join(strings.Split(w, ""), " ")
			for _, in := range []string{
				"you are a " + spaced, "I " + spaced, spaced + " u", "I " + spaced + " u", "a " + spaced + " u",
			} {
				if !hit(in, e.section) {
					t.Errorf("%s: missed spelled out beside a one letter word (%d letters around it)", label, len(in)-len(spaced))
				}
			}
		}
		// Look alike digits and signs, one kind at a time.
		for _, sub := range wlLookAlikes {
			if !strings.Contains(w, sub.from) {
				continue
			}
			changed := strings.ReplaceAll(w, sub.from, sub.to)
			if strings.HasPrefix(changed, "@") {
				continue // a leading @ reads as a mention
			}
			if !hit(changed, e.section) {
				t.Errorf("%s: missed with %s written as %s", label, sub.from, sub.to)
			}
		}
	}
}

// TestWordListLookAlikeMix covers a one standing for both i and l in one word.
func TestWordListLookAlikeMix(t *testing.T) {
	got := leetReadings([]rune("b1l1"))
	want := map[string]bool{"bili": true, "blli": true, "bill": true, "blll": true}
	if len(got) != len(want) {
		t.Fatalf("got %d readings, want %d", len(got), len(want))
	}
	for _, g := range got {
		if !want[g] {
			t.Errorf("unexpected reading %q", g)
		}
	}
	if r := leetReadings([]rune("ab2c")); r != nil {
		t.Errorf("a digit with no look alike letter gave readings %v, want none", r)
	}
	if r := leetReadings([]rune(strings.Repeat("1", maxLeetOnes+3) + "x")); len(r) != 2 {
		t.Errorf("many ones gave %d readings, want 2", len(r))
	}
}

// TestWordListWholeWordsOnly checks that a word which only contains a listed
// word is never matched, and that an entry not marked for glued search is not
// found inside a longer word.
func TestWordListWholeWordsOnly(t *testing.T) {
	s := wlScreener(t)
	ordinary := []string{
		"assistance", "Scunthorpe", "class", "classic", "Sussex", "Essex", "Middlesex", "cocktail",
		"therapist", "analysis", "grape", "shitake", "assassin", "bass", "spice", "Dickens",
		"hancock", "peacock", "shuttlecock", "titanic", "laudable", "grandiose", "brandish",
		"thorny", "sexton", "pussycat", "documentary", "Hoboken", "Arsenal",
		// Ordinary words that hold a listed word inside them; those entries
		// are whole word only (no +), found by a sweep of /usr/share/dict/words.
		"sniggering", "sniggers", "niggardly", "bastardize", "chudail",
	}
	for _, w := range ordinary {
		if got := wlKeys(t, s, "The "+w+" is fine"); len(got) != 0 {
			t.Errorf("ordinary word %q matched %v", w, got)
		}
	}
	var gluedWords []string
	for _, e := range s.entries {
		if e.glued {
			gluedWords = append(gluedWords, e.words[0])
		}
	}
	containsGlued := func(w string) bool {
		for _, g := range gluedWords {
			if strings.Contains(w, g) {
				return true
			}
		}
		return false
	}
	for i, e := range s.entries {
		// An entry holding a glued entry inside it is found through that one.
		if e.glued || len(e.words) != 1 || !wlIsLatinWord(e.words[0]) || containsGlued(e.words[0]) {
			continue
		}
		in := "qz" + e.words[0] + "qz"
		if got := wlKeys(t, s, in); len(got) != 0 {
			t.Errorf("%s: found inside a longer word, got %v", wlLabel(i, e), got)
		}
	}
}

// TestWordListGluedNames covers usernames and names written as glued words.
func TestWordListGluedNames(t *testing.T) {
	s := wlScreener(t)
	usernames := []string{
		"nilanjana", "nilanjana92", "kamini", "kamini_r", "kamineni", "vedavathi", "vedavathi_river",
		"pundalik", "randhir", "grandiose_guy", "laudable_lady", "therapist_ravi", "class_monitor",
		"sussex_sam", "cocktailqueen", "scunthorpe_fan", "assistance_desk", "kommalapati",
		"chamarajanagar", "katwa_news", "habsiguda", "achyut", "dengue_fever", "shuttlecock_king",
		"essex_boy", "assam_floods", "chutia_heritage", "bhangra_queen", "gandhinagar", "pundit_ji",
		"lanjewar", "kolanjiappan", "sharma.rahul", "priya_iyer", "reddy99", "naidu_k", "pillai.s",
		"mukherjee", "bhattacharya", "deshmukh", "kamath", "choudhary", "two_words", "twowords",
		"rescue_team_kochi", "floodwatch", "shelter4u", "help_123", "a.b.c", "x_y_z_team",
		// Review fix, 2026-11-23: the Tamil given name Ilango glued to common
		// father's names, and the Hindi word for thumb in Latin letters.
		"ilangothangaraj", "ilangothamizh", "ilangothambi", "ilango_thangam", "ilangothalaivar",
		"angotha", "angotha_lagao",
	}
	for _, u := range usernames {
		text := strings.NewReplacer("_", " ", ".", " ").Replace(u)
		if got := wlKeys(t, s, text); len(got) != 0 {
			t.Errorf("ordinary username %q matched %v", u, got)
		}
		if got := wlKeys(t, s, u); len(got) != 0 {
			t.Errorf("ordinary username %q, as typed, matched %v", u, got)
		}
	}
	for i, e := range s.entries {
		if !e.glued {
			continue
		}
		w := e.words[0]
		var forms []string
		if wlIsLatinWord(w) {
			forms = []string{"cool" + w + "99", "the" + w, w + "king", "x_" + w + "_x"}
		} else {
			forms = []string{w + "ల", w + "ों", w + "கள்"}
		}
		for _, f := range forms {
			if got := wlKeys(t, s, f); got[e.section] == 0 {
				t.Errorf("%s: missed inside a glued word", wlLabel(i, e))
			}
		}
	}
}

// TestWordListGluedEntriesAvoidDictionaryWords: the + search runs inside every
// word of every text, so no + entry in Latin letters may sit inside an
// ordinary English word other than its own forms with a plain ending. It reads
// the system word list and skips where there is none (the Linux CI image).
func TestWordListGluedEntriesAvoidDictionaryWords(t *testing.T) {
	fh, err := os.Open("/usr/share/dict/words")
	if err != nil {
		t.Skip("no /usr/share/dict/words on this machine")
	}
	defer fh.Close()
	var dict []string
	sc := bufio.NewScanner(fh)
	for sc.Scan() {
		dict = append(dict, normalizeText(strings.TrimSpace(sc.Text())))
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	plain := map[string]bool{"": true, "s": true, "es": true, "ed": true, "ing": true, "er": true, "ers": true, "y": true, "ly": true}
	s := wlScreener(t)
	for i, e := range s.entries {
		if !e.glued || !wlIsLatinWord(e.words[0]) {
			continue
		}
		w := e.words[0]
		hits := 0
		for _, d := range dict {
			k := strings.Index(d, w)
			if k < 0 || (k == 0 && plain[d[len(w):]]) {
				continue
			}
			hits++
		}
		if hits > 0 {
			t.Errorf("%s sits inside %d ordinary dictionary words; drop its +", wlLabel(i, e), hits)
		}
	}
}

// wlEmergencyWords are words genuine disaster reports use, in every language
// and script, including animals and family words. None may be listed alone.
var wlEmergencyWords = []string{
	// English
	"kill", "killed", "killing", "dead", "death", "die", "died", "dying", "bomb", "blast", "fire",
	"burn", "burnt", "burning", "drown", "drowned", "drowning", "blood", "bloody", "bleeding",
	"injured", "injury", "attack", "attacked", "shoot", "shot", "gun", "knife", "rape", "raped",
	"naked", "body", "bodies", "corpse", "explosion", "hurt", "wounded", "trapped", "stuck", "help",
	"rescue", "sos", "dog", "dogs", "pig", "pigs", "cow", "donkey", "buffalo", "snake", "rat",
	"dyke", "dike", "dam", "hell", "sex", "cum", "chink", "spic",
	// Hindi
	"मार", "मारा", "मौत", "मरा", "मरे", "लाश", "लाशें", "बम", "धमाका", "विस्फोट", "आग", "जल", "डूब",
	"डूबा", "खून", "घायल", "हमला", "गोली", "बंदूक", "चाकू", "बलात्कार", "नंगा", "नंगे", "कुत्ता",
	"कुत्ते", "सूअर", "गधा", "भैंस", "गाय", "साँप", "साला", "साली", "छूट", "छोड़", "मदद", "बचाओ",
	// Hindi in Latin letters and Hinglish
	"maar", "mara", "maut", "laash", "bam", "dhamaka", "aag", "jal", "doob", "dooba", "khoon",
	"ghayal", "zakhmi", "hamla", "goli", "bandook", "chaku", "balatkar", "nanga", "nange", "kutta",
	"kutte", "kutiya", "suar", "gadha", "bhains", "gaay", "saanp", "saala", "saali", "chhod",
	"chod", "chodo", "chhoot", "choot", "paki", "bachao", "madad", "munda",
	// Telugu
	"చంపారు", "చనిపోయారు", "మృతి", "మృతదేహం", "చావు", "బాంబు", "పేలుడు", "మంటలు", "అగ్ని",
	"కాలిపోయింది", "మునిగిపోయారు", "రక్తం", "గాయపడ్డారు", "గాయాలు", "దాడి", "తుపాకీ", "కత్తి",
	"అత్యాచారం", "నగ్నంగా", "కుక్క", "కుక్కలు", "పంది", "గాడిద", "గేదె", "పాము", "బావ", "రండి",
	"సహాయం", "కాపాడండి", "గుడ్డ", "గుద్దింది",
	// Telugu in Latin letters
	"champesaru", "chanipoyaru", "chaavu", "bombu", "mantalu", "raktam", "gaayalu", "daadi",
	"tupaki", "katti", "kukka", "pandi", "gaadida", "gede", "paamu", "bava", "randi", "sahayam",
	"kapadandi", "gandu", "dengu", "dengue",
	// Tamil
	"கொலை", "இறந்தார்", "மரணம்", "சாவு", "பிணம்", "குண்டு", "வெடிப்பு", "தீ", "எரிந்தது", "மூழ்கி",
	"ரத்தம்", "காயம்", "தாக்குதல்", "துப்பாக்கி", "கத்தி", "நிர்வாணமாக", "நாய்", "நாய்கள்", "பன்றி",
	"கழுதை", "எருமை", "பாம்பு", "மச்சான்", "உதவி", "பொறுக்கி", "புறம்போக்கு", "பொய்யா",
	// Tamil in Latin letters
	"kolai", "irandhar", "maranam", "saavu", "pinam", "kundu", "vedippu", "thee", "ratham",
	"kaayam", "thuppakki", "kathi", "naai", "panni", "kazhudhai", "erumai", "paambu", "machan",
	"udhavi", "porambokku", "poramboke", "porukki",
	// Review fix, 2026-11-23: bare words that are listed only inside phrases,
	// because alone they are a pet name, a community self name and the Tamil
	// word for dry twigs.
	"chinki", "chamar", "sulli",
}

var wlEmergencySentences = []string{
	"Two people killed and one injured when the wall fell, bodies still under the debris",
	"Fire in the market, a gas cylinder blast, people burning, send help",
	"A man drowned near the dam, the dyke has broken and water is everywhere",
	"Bomb scare at the bus stand, police say there was no attack",
	"Someone was shot, there is blood on the road and a knife was found",
	"A woman was raped near the old bridge, police are informed",
	"A naked child was found stranded on the roof and needs clothes",
	"Stray dogs and a pig are trapped in the flooded shed",
	"The community hall cum relief shelter is open now",
	"Water is coming in through a chink in the door",
	"The relief camp is spic and span, with dry food and water",
	"दीवार गिरने से दो लोगों की मौत, एक घायल, लाशें मलबे में दबी हैं",
	"बाजार में आग लगी, सिलेंडर धमाका हुआ, मदद भेजो",
	"सड़क पर खून है, गोली चली, चाकू मिला",
	"पुल के पास बलात्कार की खबर, पुलिस को बताया",
	"छत पर एक नंगा बच्चा फंसा है, कपड़े चाहिए",
	"कुत्ते और सूअर बाढ़ में फंसे हैं",
	"मेरा साला और साली घर में फंसे हैं",
	"गीले कपड़े उतार दो और कंबल ओढ़ लो",
	"Deewar girne se do logon ki maut, ek ghayal, laash malbe mein hai",
	"Market mein aag lagi, cylinder ka dhamaka hua, jaldi madad bhejo",
	"Sab kuch chod ke bhago, paani badh raha hai",
	"Kutte aur suar baadh mein phase hain, kutiya ke bachche bhi",
	"Mera saala aur saali ghar mein phase hain",
	"Geele kapde utaar do aur kambal odh lo",
	"Bijli bill mein chhoot mil gayi, ration paki hui hai",
	"Pul ke paas balatkar ki khabar, police ko bataya",
	"గోడ కూలి ఇద్దరు చనిపోయారు, ఒకరు గాయపడ్డారు",
	"మార్కెట్లో మంటలు, సిలిండర్ పేలుడు, సహాయం కావాలి",
	"రోడ్డు మీద రక్తం ఉంది, తుపాకీ కాల్పులు, కత్తి దొరికింది",
	"కుక్కలు, పందులు వరదలో చిక్కుకున్నాయి",
	// Added 2026-11-23: a phonetic keyboard spelling of dengue with the dental letter.
	"వరద తర్వాత దెంగు జ్వరం కేసులు పెరిగాయి",
	"మా బావ ఇంట్లో చిక్కుకున్నాడు, త్వరగా రండి",
	"కారు గుద్దింది, ఒకరికి గాయాలు, గుడ్డ కట్టాము",
	"Goda kooli iddaru chanipoyaru, okariki gaayalu",
	"Ikkadiki tondaraga randi, neellu perugutunnayi",
	"Kukkalu pandulu varadalo chikkukunnayi",
	"Maa bava intlo chikkukunnadu, dengue fever kooda undi",
	"Gandu cheemalu ekkuva unnayi, dengu jvaram vachindi",
	"சுவர் இடிந்து இருவர் இறந்தனர், ஒருவர் காயமடைந்தார்",
	"சந்தையில் தீ, சிலிண்டர் வெடிப்பு, உதவி தேவை",
	"சாலையில் ரத்தம், துப்பாக்கிச் சூடு, கத்தி கிடைத்தது",
	"நாய்கள் மற்றும் பன்றிகள் வெள்ளத்தில் சிக்கியுள்ளன",
	"என் மச்சான் வீட்டில் சிக்கியுள்ளார்",
	"கற்களை பொறுக்கி அடுக்கினோம்",
	"புறம்போக்கு நிலத்தில் தண்ணீர் தேங்கியுள்ளது",
	"Suvar idindhu iruvar irandhanar, oruvar kaayam",
	"Naaygal panni vellathil sikkiyullana",
	"En machan veetil sikkiyullar, udhavi venum",
	"Poramboke land la thanni nikkudhu, thee pidichiruchu",
	// Review fix, 2026-11-23: ordinary uses of entries the review removed or
	// narrowed. A dispute saying the bodies seen are animals, in every
	// language; a complaint about camp conditions; a dispute saying people
	// are being fooled; filling water vessels and gas cylinders, and a dish;
	// a flooded town on the Konkan highway; the colloquial Tamil word for one.
	"Dispute: the body near the canal is not human, it is a dead calf",
	"Those bodies floating near the bridge are not human, they are cattle",
	"Checked it myself, the remains are not even human, just a goat",
	"Nadi mein jo body mili woh insaan nahi jaanwar ki hai, afwah mat failao",
	"नदी में मिला शव इंसान नहीं जानवर का है, अफवाह मत फैलाओ",
	"వాగులో కొట్టుకొచ్చినవి మనుషులు కాదు జంతువులు, పుకార్లు నమ్మకండి",
	"Vaagulo kottukochinavi manushulu kaadu jantuvulu, pukarlu nammakandi",
	"ஆற்றில் மிதந்தவை மனிதர்கள் இல்லை விலங்குகள், வதந்தி நம்ப வேண்டாம்",
	"Families at the school relief camp are living in subhuman conditions, no toilets",
	"This report is fake, they are making you fool, the road is open",
	"Tanker aa gaya sector 5 mein, sab bartan bharwa lo, kal pani nahi aayega",
	"Gas cylinder bharwa lo, supply band ho sakti hai",
	"Langar mein roti aur bharwa aloo mil raha hai",
	"Mumbai Goa highway near Lanja is flooded, avoid the route",
	"Otha vazhi dhaan open, matha road ellam thanni",
	"Oththa roobai kooda illa, ATM velai seyyala",
}

// TestWordListFlaggedEntriesAreNeverRefused: an entry in [profanity] is
// posted and listed for a moderator, never refused. The review of
// 2026-11-23 moved community names, caste words and locality names there
// because people use them to name a place or to report how they were
// treated, so each one, inside an ordinary relief sentence, must give no
// refusing key. An entry holding a + entry inside it is refused through that
// one and is skipped (counted in the log).
func TestWordListFlaggedEntriesAreNeverRefused(t *testing.T) {
	s := wlScreener(t)
	checked, skipped := 0, 0
	for i, e := range s.entries {
		if e.mask&strongMask != 0 {
			continue
		}
		joined := strings.Join(e.words, " ")
		inside := false
		for _, g := range s.entries {
			if g.glued && strings.Contains(strings.ReplaceAll(joined, " ", ""), g.words[0]) {
				inside = true
			}
		}
		if inside {
			skipped++
			continue
		}
		checked++
		for _, in := range []string{
			"Water has entered " + joined + " colony, families need boats",
			"At the relief camp they called us " + joined + " and gave no food",
		} {
			got := wlKeys(t, s, in)
			for _, sec := range wordSections {
				if sec.mask&strongMask != 0 && got[sec.name] > 0 {
					t.Errorf("%s: refused as %s inside an ordinary sentence", wlLabel(i, e), sec.name)
				}
			}
		}
	}
	t.Logf("%d flagged entries checked, %d skipped", checked, skipped)
}

// TestWordListEmergencyWordsPass: words and sentences of genuine disaster
// reports never match, and no single listed entry is one of those words.
func TestWordListEmergencyWordsPass(t *testing.T) {
	s := wlScreener(t)
	emergency := map[string]bool{}
	for _, w := range wlEmergencyWords {
		n := normalizeText(w)
		emergency[n] = true
		if got := wlKeys(t, s, w); len(got) != 0 {
			t.Errorf("emergency word %q matched %v", w, got)
		}
	}
	for _, line := range wlEmergencySentences {
		if got := wlKeys(t, s, line); len(got) != 0 {
			t.Errorf("emergency sentence %q matched %v", line, got)
		}
		if got := wlKeys(t, s, strings.ToUpper(line)); len(got) != 0 {
			t.Errorf("emergency sentence in capitals %q matched %v", line, got)
		}
	}
	for i, e := range s.entries {
		if len(e.words) == 1 && emergency[e.words[0]] {
			t.Errorf("%s is an emergency word", wlLabel(i, e))
		}
	}
}

func TestWordListEmptyAndLongText(t *testing.T) {
	s := wlScreener(t)
	for _, in := range []string{"", " ", "\n\t", "!!!", "112", "...", "​​"} {
		if got := wlKeys(t, s, in); len(got) != 0 {
			t.Errorf("text %q matched %v", in, got)
		}
	}
	long := strings.Repeat("Water is rising near the bridge, please send a boat to the school. ", 2000)
	if got := wlKeys(t, s, long); len(got) != 0 {
		t.Errorf("long genuine text matched %v", got)
	}
	glued := strings.Repeat("a", 50000)
	if got := wlKeys(t, s, glued); len(got) != 0 {
		t.Errorf("one long word matched %v", got)
	}
	for i, e := range s.entries {
		if got := wlKeys(t, s, long+strings.Join(e.words, " ")); got[e.section] == 0 {
			t.Errorf("%s: missed at the end of a long text", wlLabel(i, e))
		}
		break
	}
}

func TestWordListConcurrentUse(t *testing.T) {
	s := wlScreener(t)
	texts := []string{"Water is rising near the bridge"}
	for _, e := range s.entries {
		texts = append(texts, "near the school "+strings.Join(e.words, " "))
	}
	var wg sync.WaitGroup
	errs := make(chan string, 64)
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for k := 0; k < 200; k++ {
				text := texts[(g*31+k)%len(texts)]
				res, err := s.Screen(context.Background(), text)
				if err != nil || res.Model != WordListModel {
					select {
					case errs <- fmt.Sprintf("goroutine %d: err %v model %q", g, err, res.Model):
					default:
					}
				}
			}
		}(g)
	}
	// The process wide check is built once even when first asked from many
	// goroutines at the same time.
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if d, err := DefaultWordListScreener(); err != nil || d != s {
				select {
				case errs <- "DefaultWordListScreener gave another value":
				default:
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Error(e)
	}
}

func wlThousandRunes() string {
	base := "Water has entered the ground floor at 14 Shanti Nagar, two children and my grandfather are upstairs, please send a boat. पानी घर में घुस गया है, मदद भेजो. వరద నీళ్లు ఇంట్లోకి వచ్చాయి. வெள்ளம் வீட்டுக்குள் வந்துவிட்டது. "
	rs := []rune(strings.Repeat(base, 1+1000/utf8.RuneCountInString(base)))
	return string(rs[:1000])
}

// TestWordListSpeed: a 1000 rune text is checked well under a millisecond.
// Timing means nothing in a -race build, so it is skipped there.
func TestWordListSpeed(t *testing.T) {
	if raceOn {
		t.Skip("timing is not measured in a -race build")
	}
	s := wlScreener(t)
	text := wlThousandRunes()
	if n := utf8.RuneCountInString(text); n != 1000 {
		t.Fatalf("text has %d runes, want 1000", n)
	}
	const runs = 500
	start := time.Now()
	for i := 0; i < runs; i++ {
		_, _ = s.Screen(context.Background(), text)
	}
	per := time.Since(start) / runs
	t.Logf("a 1000 rune text takes %v on average", per)
	// The plan's line is "well under a millisecond on this Mac". A shared
	// CI runner can be several times slower, so off macOS only a clear
	// regression fails.
	limit := 500 * time.Microsecond
	if runtime.GOOS != "darwin" {
		limit = 3 * time.Millisecond
	}
	if per > limit {
		t.Errorf("a 1000 rune text takes %v, want under %v", per, limit)
	}
}

func BenchmarkWordListScreen1000Runes(b *testing.B) {
	s := wlScreener(b)
	text := wlThousandRunes()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = s.Screen(context.Background(), text)
	}
}

// TestWordListParseErrors: a malformed list stops the build of the check with
// a message naming the file and line, never the entry.
func TestWordListParseErrors(t *testing.T) {
	cases := []struct {
		name, body, want string
	}{
		{"unknown section", "[other]\nqqword\n", "unknown section"},
		{"entry before a section", "qqword\n[hate]\n", "before any section"},
		{"digits", "[hate]\nqq1word\n", "only letters"},
		{"glued on a short word", "[hate]\n+qqwd\n", "+ is only"},
		{"glued on profanity", "[profanity]\n+qqwordlong\n", "+ is only"},
		{"glued on a phrase", "[hate]\n+qqword qqother\n", "+ is only"},
		{"a repeated entry", "[hate]\nqqword\nQQWORD\n", "repeats"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fsys := fstest.MapFS{"wordlist/x.txt": {Data: []byte("# test\n" + c.body)}}
			_, err := NewWordListScreener(fsys)
			if err == nil {
				t.Fatal("want an error")
			}
			if !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), "wordlist/x.txt line") {
				t.Errorf("error %q, want it to name the file, the line and %q", err, c.want)
			}
			if strings.Contains(strings.ToLower(err.Error()), "qq") {
				t.Errorf("error %q shows the entry", err)
			}
		})
	}
	if _, err := NewWordListScreener(fstest.MapFS{}); err == nil {
		t.Error("no list files gave no error")
	}
	s, err := NewWordListScreener(fstest.MapFS{"wordlist/x.txt": {Data: []byte("# test\n[hate]\nqqword\nqqphrase qqmore\n[profanity]\nqqmild\n")}})
	if err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]map[string]float64{
		"a qqword here":         {"hate": 1},
		"qqphrase, qqmore":      {"hate": 1},
		"qqmore qqphrase":       {},
		"qqmild":                {"profanity": ProfanityScore},
		"qqmild qqword":         {"hate": 1, "profanity": ProfanityScore},
		"Q Q W O R D":           {"hate": 1},
		"qqwordy and qqphrases": {},
	} {
		res, _ := s.Screen(context.Background(), in)
		if fmt.Sprint(res.Scores) != fmt.Sprint(want) {
			t.Errorf("%q gave %v, want %v", in, res.Scores, want)
		}
	}
}
