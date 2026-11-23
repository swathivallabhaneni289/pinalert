//go:build !race

package moderation

// raceOn is true in a -race build, where timing checks are skipped.
const raceOn = false
