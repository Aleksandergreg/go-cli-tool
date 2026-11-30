package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/aleksandergregersen/opsquest/internal/profile"
)

// Re-enter the executable's normal startup in a separate process.
func TestProfileCLIProcess(t *testing.T) {
	if os.Getenv("OPSQUEST_TEST_CLI") != "1" {
		return
	}
	i := slices.Index(os.Args, "--")
	if i < 0 {
		t.Fatal("missing CLI arguments")
	}
	os.Args = append([]string{os.Args[0]}, os.Args[i+1:]...)
	main()
	os.Exit(0)
}

func profileCommand(t *testing.T, home string, args ...string) *exec.Cmd {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, os.Args[0], append([]string{"-test.run=^TestProfileCLIProcess$", "--"}, args...)...)
	cmd.Env = append(os.Environ(), "OPSQUEST_TEST_CLI=1", "OPSQUEST_HOME="+home, "NO_COLOR=1")
	return cmd
}

func startHeldMission(t *testing.T, home string) (*exec.Cmd, io.WriteCloser, *bufio.Scanner) {
	t.Helper()
	cmd := profileCommand(t, home, "play", "--once", "1")
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		input.Close()
		if cmd.ProcessState == nil {
			cmd.Process.Kill()
			cmd.Wait()
		}
	})
	// The mission header is emitted after the profile is loaded and the lab is ready.
	scanner := bufio.NewScanner(output)
	for scanner.Scan() {
		if strings.Contains(scanner.Text(), "MISSION 01:") {
			return cmd, input, scanner
		}
	}
	t.Fatalf("mission exited before its header: %v", scanner.Err())
	return nil, nil, nil
}

func TestConcurrentProfileCommands(t *testing.T) {
	home := t.TempDir()
	first, input, output := startHeldMission(t, home)
	// Wait for practice credit to reach disk before asking a second CLI to read it.
	if _, err := fmt.Fprintln(input, "ls"); err != nil {
		t.Fatal(err)
	}
	for {
		if !output.Scan() {
			t.Fatalf("mission ended before practice was saved: %v", output.Err())
		}
		if strings.Contains(output.Text(), "outcome checks satisfied") {
			break
		}
	}
	mastery, err := profileCommand(t, home, "commands").CombinedOutput()
	if err != nil || !strings.Contains(string(mastery), "used successfully 1 time") || !strings.Contains(string(mastery), "ls") {
		t.Fatalf("reader missed live practice credit: %s, %v", mastery, err)
	}

	store := profile.NewStore(filepath.Join(home, "profile.json"), "test")
	before, err := os.ReadFile(store.Path())
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"play", "--once", "2"}, {"play", "--web", "43"}, {"play", "20"}, {"profile", "--name", "replacement"}, {"reset"}, {"reset", "--yes"}} {
		out, err := profileCommand(t, home, args...).CombinedOutput()
		if err == nil || !bytes.Contains(out, []byte("profile is in use")) {
			t.Fatalf("%v: %s, %v", args, out, err)
		}
	}
	for _, args := range [][]string{{"profile"}, {"map"}, {"show", "1"}, {"achievements"}, {"guide"}, {"play", "--help"}} {
		if out, err := profileCommand(t, home, args...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s, %v", args, out, err)
		}
	}
	after, err := os.ReadFile(store.Path())
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("competing CLI commands changed the saved profile", err)
	}
	other := profileCommand(t, t.TempDir(), "play", "--once", "1")
	other.Stdin = strings.NewReader("pwd\n")
	if out, err := other.CombinedOutput(); err != nil {
		t.Fatalf("independent profile: %s, %v", out, err)
	}
	if _, err := fmt.Fprintln(input, "pwd"); err != nil {
		t.Fatal(err)
	}
	if err := first.Wait(); err != nil {
		t.Fatalf("first mission: %v", err)
	}
	second := profileCommand(t, home, "play", "--once", "2")
	second.Stdin = strings.NewReader("cd /srv/web/config/live\n")
	if out, err := second.CombinedOutput(); err != nil {
		t.Fatalf("retry: %s, %v", out, err)
	}
	player, err := store.Load()
	if err != nil || player.XP != 85 || !player.IsComplete("linux-orientation") || !player.IsComplete("linux-config-crawl") {
		t.Fatalf("saved progress: %+v, %v", player, err)
	}
}

func TestKilledProfileWriter(t *testing.T) {
	home := t.TempDir()
	writer, _, _ := startHeldMission(t, home)
	if err := writer.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := writer.Wait(); err == nil {
		t.Fatal("killed CLI exited successfully")
	}
	cmd := profileCommand(t, home, "play", "--once", "1")
	cmd.Stdin = strings.NewReader("pwd\n")
	if out, err := cmd.CombinedOutput(); err != nil || !bytes.Contains(out, []byte("+40 XP")) {
		t.Fatalf("play after killed writer: %s, %v", out, err)
	}
}
