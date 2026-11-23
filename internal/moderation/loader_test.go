package moderation

import (
	"bytes"
	"context"
	"log"
	"strings"
	"testing"
)

// TestLoadScreener covers the key set and key unset branches. t.Setenv keeps
// the real OPENAI_API_KEY out of every case, and no case calls Screen on a
// *Client, so nothing here touches the network.
//
// Amended 2026-11-23 (quick 261123-k2n, owner at Phase 4 check 12: "nope i
// want only free and something safe"): with no key the built in word check is
// chosen in every ENV, development included, and startup is never refused for
// a missing key. LoadScreener no longer takes the ENV, so the old development
// pass case and the two refusal cases are replaced by the cases below.
func TestLoadScreener(t *testing.T) {
	t.Run("key set returns the real client", func(t *testing.T) {
		t.Setenv("OPENAI_API_KEY", "test-key")
		t.Setenv("MODERATION_MODEL", "")

		s, err := LoadScreener()
		if err != nil {
			t.Fatalf("LoadScreener returned error %v, want nil", err)
		}
		c, ok := s.(*Client)
		if !ok {
			t.Fatalf("LoadScreener returned %T, want *Client", s)
		}
		if c.model != "omni-moderation-2024-09-26" {
			t.Errorf("model = %q, want the pinned snapshot", c.model)
		}
	})

	for _, env := range []string{"development", "production", ""} {
		t.Run("key unset returns the word check and says so, ENV "+env, func(t *testing.T) {
			t.Setenv("OPENAI_API_KEY", "")
			t.Setenv("MODERATION_MODEL", "")
			t.Setenv("ENV", env)

			var buf bytes.Buffer
			prevWriter, prevFlags := log.Writer(), log.Flags()
			log.SetOutput(&buf)
			t.Cleanup(func() {
				log.SetOutput(prevWriter)
				log.SetFlags(prevFlags)
			})

			s, err := LoadScreener()
			if err != nil {
				t.Fatalf("LoadScreener returned error %v, want nil", err)
			}
			w, ok := s.(*WordListScreener)
			if !ok {
				t.Fatalf("LoadScreener returned %T, want *WordListScreener", s)
			}
			if d, _ := DefaultWordListScreener(); d != w {
				t.Errorf("LoadScreener built a second word check, want the process wide one")
			}

			res, err := s.Screen(context.Background(), "Water is rising near the bridge")
			if err != nil {
				t.Fatalf("Screen error %v", err)
			}
			if res.Model != WordListModel || res.Scores == nil || len(res.Scores) != 0 {
				t.Errorf("result = %+v, want model %q and an empty non nil map", res, WordListModel)
			}

			lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
			if len(lines) != 1 || !strings.Contains(lines[0], "built in word check") ||
				!strings.Contains(lines[0], "nothing is sent to another service") {
				t.Errorf("log output = %q, want one line naming the built in word check", buf.String())
			}
		})
	}

	t.Run("spaces only key counts as unset", func(t *testing.T) {
		t.Setenv("OPENAI_API_KEY", "   ")
		t.Setenv("MODERATION_MODEL", "")
		s, err := LoadScreener()
		if err != nil {
			t.Fatalf("LoadScreener returned error %v, want nil", err)
		}
		if _, ok := s.(*WordListScreener); !ok {
			t.Fatalf("LoadScreener returned %T, want *WordListScreener", s)
		}
	})

	t.Run("the pass screener is kept for tests and passes everything", func(t *testing.T) {
		res, err := PassScreener{}.Screen(context.Background(), "anything at all")
		if err != nil || res.Model != PassModel || res.Scores == nil || len(res.Scores) != 0 {
			t.Errorf("PassScreener = (%+v, %v), want model %q and an empty non nil map", res, err, PassModel)
		}
	})
}

func TestLoadScreenerModelOverride(t *testing.T) {
	t.Run("override is used", func(t *testing.T) {
		t.Setenv("OPENAI_API_KEY", "test-key")
		t.Setenv("MODERATION_MODEL", "omni-moderation-latest")
		s, err := LoadScreener()
		if err != nil {
			t.Fatalf("LoadScreener: %v", err)
		}
		if got := s.(*Client).model; got != "omni-moderation-latest" {
			t.Errorf("model = %q", got)
		}
	})

	t.Run("spaces only model falls back to the default", func(t *testing.T) {
		t.Setenv("OPENAI_API_KEY", "test-key")
		t.Setenv("MODERATION_MODEL", "   ")
		s, err := LoadScreener()
		if err != nil {
			t.Fatalf("LoadScreener: %v", err)
		}
		if got := s.(*Client).model; got != DefaultModel {
			t.Errorf("model = %q, want %q", got, DefaultModel)
		}
	})
}
