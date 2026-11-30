package cli

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/aleksandergregersen/opsquest/internal/game"
	"github.com/aleksandergregersen/opsquest/internal/mission"
	"github.com/aleksandergregersen/opsquest/internal/profile"
)

const scaleWorker = "kubectl scale deployment/checkout-worker --replicas=3"

// Both the scale response and the first status check see a pending rollout.
type delayedRollout struct {
	scaled       bool
	workerChecks int
	closeErr     error
}

func (e *delayedRollout) Execute(_ context.Context, line string) (game.Execution, error) {
	if line != scaleWorker {
		return game.Execution{}, fmt.Errorf("unexpected lab command %q", line)
	}
	e.scaled = true
	return game.Execution{PracticedCommands: []string{"kubectl"}}, nil
}

func (e *delayedRollout) Observe(_ context.Context, c mission.Condition) (bool, error) {
	switch c.Value {
	case "checkout-api":
		return true, nil
	case "checkout-worker":
		if e.scaled {
			e.workerChecks++
		}
		return e.workerChecks >= 3, nil
	default:
		return false, fmt.Errorf("unexpected rollout check %q", c.Value)
	}
}

func (e *delayedRollout) PromptLabel() string                     { return "checkout" }
func (e *delayedRollout) CompletionSource() game.CompletionSource { return nil }
func (e *delayedRollout) Close() error                            { return e.closeErr }

func TestStatusCompletesDelayedRollout(t *testing.T) {
	store := profile.NewStore(filepath.Join(t.TempDir(), "profile.json"), "operator")
	const input = "hint\n" + scaleWorker + "\nstatus\nstatus\nquit\n"
	var stages []int
	factory := game.FactoryFunc(func(_ context.Context, m mission.Mission) (game.Environment, error) {
		stages = append(stages, m.Number)
		return &delayedRollout{}, nil
	})

	app, out, _ := testApp(t, input, store)
	app.factory = factory
	if err := app.Run([]string{"play", "--once", "45"}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(stages, []int{45}) || !strings.Contains(out.String(), "Outcome checks satisfied: 1/2") || strings.Count(out.String(), "Mission complete!") != 1 {
		t.Fatalf("one-shot rollout visited %v:\n%s", stages, out.String())
	}
	first, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	const id = "k8s-lunch-rush"
	if !first.IsComplete(id) || first.XP != 90 || first.Completed[id].HintsUsed != 1 || first.Commands["kubectl"] != 1 || len(first.Commands) != 1 {
		t.Fatalf("first completion: %+v", first)
	}

	stages = nil
	app, _, _ = testApp(t, input, store)
	app.factory = factory
	companion := &testWebCompanion{}
	app.startCompanion = func(context.Context) (Companion, error) { return companion, nil }
	if err := app.Run([]string{"play", "--web", "45"}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(stages, []int{45, 46}) {
		t.Fatalf("continuous play visited %v", stages)
	}
	var completed []game.AttemptSnapshot
	for _, event := range companion.events {
		if event.Type == game.AttemptCompleted {
			completed = append(completed, event.Snapshot)
		}
	}
	if len(completed) != 1 {
		t.Fatalf("completion events: %v", eventTypesForCLI(companion.events))
	}
	snapshot := completed[0]
	if snapshot.MissionID != id || snapshot.State != game.AttemptStateCompleted || snapshot.SatisfiedOutcomes != 2 || snapshot.FirstCompletion || snapshot.XPAwarded != 0 || !snapshot.Replaying {
		t.Fatalf("completed companion snapshot: %+v", snapshot)
	}
	replay, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if replay.XP != first.XP || replay.Completed[id] != first.Completed[id] || replay.Commands["kubectl"] != 2 || len(replay.Commands) != 1 {
		t.Fatalf("replay changed reward or credited status: %+v", replay)
	}
}

func TestStatusCleanupFailureKeepsMissionIncomplete(t *testing.T) {
	store := profile.NewStore(filepath.Join(t.TempDir(), "profile.json"), "operator")
	app, out, _ := testApp(t, scaleWorker+"\nstatus\nstatus\n", store)
	closeErr := errors.New("cluster cleanup failed")
	app.factory = game.FactoryFunc(func(context.Context, mission.Mission) (game.Environment, error) {
		return &delayedRollout{closeErr: closeErr}, nil
	})
	companion := &testWebCompanion{}
	app.startCompanion = func(context.Context) (Companion, error) { return companion, nil }
	err := app.Run([]string{"play", "--once", "--web", "45"})
	if !errors.Is(err, closeErr) || !strings.Contains(err.Error(), "close environment before awarding XP") {
		t.Fatalf("expected cleanup error, got %v", err)
	}
	p, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Completed) != 0 || p.XP != 0 || strings.Contains(out.String(), "Mission complete!") || slices.Contains(eventTypesForCLI(companion.events), game.AttemptCompleted) {
		t.Fatalf("cleanup failure recorded completion: %+v, events %v", p, eventTypesForCLI(companion.events))
	}
}
