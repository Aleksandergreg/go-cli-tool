package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/aleksandergregersen/opsquest/internal/profile"
)

func TestProfileReadersLeaveLegacyAchievementsForWriter(t *testing.T) {
	store := profile.NewStore(filepath.Join(t.TempDir(), "profile.json"), "alex")
	seedCompletedMissions(t, store, "linux-orientation")
	before, err := os.ReadFile(store.Path())
	if err != nil {
		t.Fatal(err)
	}
	app, _, _ := testApp(t, "quit\n", store)
	for _, args := range [][]string{{"profile"}, {"map"}, {"show", "1"}, {"achievements"}, {"commands"}, {"doctor"}} {
		if err := app.Run(args); err != nil {
			t.Fatal(err)
		}
	}
	after, err := os.ReadFile(store.Path())
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("read-only command wrote legacy profile", err)
	}
	if err := app.Run([]string{"play", "1"}); err != nil {
		t.Fatal(err)
	}
	p, err := store.Load()
	if err != nil || !p.HasAchievement(profile.AchievementFirstFix) {
		t.Fatal("writer did not persist earned achievement", err)
	}
}

func TestInterruptedProfileWriter(t *testing.T) {
	store := profile.NewStore(filepath.Join(t.TempDir(), "profile.json"), "alex")
	app, _, _ := testApp(t, "", store)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	app.ctx = ctx
	input := &stalledInput{started: make(chan struct{}, 1), release: make(chan struct{})}
	defer close(input.release)
	app.in = input
	done := make(chan error, 1)
	go func() { done <- app.Run([]string{"play", "--once", "1"}) }()
	select {
	case <-input.started:
	case err := <-done:
		t.Fatalf("mission failed before waiting for input: %v", err)
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("interrupted play: %v", err)
	}
	retry, _, _ := testApp(t, "pwd\n", store)
	if err := retry.Run([]string{"play", "--once", "1"}); err != nil {
		t.Fatalf("retry after interrupt: %v", err)
	}
}
