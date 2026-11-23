package moderation

import (
	"context"
	"log"
	"os"
	"strings"
)

// PassModel is the model name a pass result carries. It can never be mistaken
// for a real provider snapshot.
const PassModel = "development-pass"

// PassScreener approves everything locally. It holds no HTTP client and never
// touches the network. Tests that need a screener which passes everything use
// it; nothing selects it at run time any more (quick 261123-k2n).
type PassScreener struct{}

// Screen returns an empty score map, which the policy reads as clean.
func (PassScreener) Screen(ctx context.Context, text string) (Result, error) {
	return Result{Model: PassModel, Scores: map[string]float64{}}, nil
}

var _ Screener = PassScreener{}

// LoadScreener selects a Screener from the process environment:
//
//   - OPENAI_API_KEY set: return the real Client. The model comes from
//     MODERATION_MODEL and defaults to DefaultModel.
//   - OPENAI_API_KEY unset, in every ENV including development: return the
//     built in word check and log one line saying so. Nothing is sent to
//     another service.
//
// Amended 2026-11-23 (quick 261123-k2n, owner at Phase 4 check 12: "nope i
// want only free and something safe"): a missing key no longer stops startup
// outside development, and development no longer passes everything, so ENV
// no longer decides anything here. The only error left is a malformed
// embedded word list, which the list tests catch before a build ships.
// LoadScreener never calls log.Fatal; main turns the error into log.Fatalf.
// The key is never logged.
func LoadScreener() (Screener, error) {
	apiKey := strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
	if apiKey != "" {
		model := strings.TrimSpace(os.Getenv("MODERATION_MODEL"))
		if model == "" {
			model = DefaultModel
		}
		return NewClient(apiKey, model), nil
	}

	s, err := DefaultWordListScreener()
	if err != nil {
		return nil, err
	}
	log.Printf("text check: OPENAI_API_KEY unset, so the built in word check (%s) is in use; nothing is sent to another service", WordListModel)
	return s, nil
}
