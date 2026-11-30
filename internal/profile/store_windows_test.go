package profile

import (
	"encoding/json"
	"io"
	"path/filepath"
	"testing"
)

func TestProfileReaderSurvivesReplacementAndReset(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "profile.json"), "new")
	if err := store.Save(New("first")); err != nil {
		t.Fatal(err)
	}
	first, err := openProfile(store.Path())
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	if err := store.Save(New("second")); err != nil {
		t.Fatal(err)
	}
	second, err := openProfile(store.Path())
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if removed, err := store.Reset(); err != nil || !removed {
		t.Fatalf("reset: %v, %v", removed, err)
	}
	for _, snapshot := range []struct {
		reader io.Reader
		name   string
	}{{first, "first"}, {second, "second"}} {
		var player Profile
		if err := json.NewDecoder(snapshot.reader).Decode(&player); err != nil || player.Name != snapshot.name {
			t.Fatalf("snapshot %s: %q, %v", snapshot.name, player.Name, err)
		}
	}
	player, err := store.Load()
	if err != nil || player.Name != "new" {
		t.Fatalf("post-reset profile: %+v, %v", player, err)
	}
}
