package runtime

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/MichaelKinsy/PiG/ai"
	"github.com/MichaelKinsy/PiG/durable"
	dh "github.com/MichaelKinsy/PiG/durable/harness"
)

func TestRuntimeDurableHistoryForkAndRecovery(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	opts := Options{DataDir: filepath.Join(t.TempDir(), "instance"), DisableChord: true}
	rt, err := Start(ctx, opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		closeCtx, closeCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer closeCancel()
		if err := rt.Close(closeCtx); err != nil {
			t.Error(err)
		}
	})
	h := rt.DurableHarness()
	root, err := h.Root(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	entry, err := durable.Commit(ctx, root, func(tx durable.Tx) (durable.EntryRecord, error) {
		return tx.AppendEntry(root.Id(), durable.EntryDraft{Kind: "message", Model: []ai.Message{ai.UserMessage{Content: ai.UserText("persist me")}}})
	})
	if err != nil {
		t.Fatal(err)
	}
	branch, err := root.Fork(ctx, entry.Id, dh.ConversationCreateOptions{Ownership: durable.ConversationOwnership{Kind: durable.ConversationOwnerless}})
	if err != nil {
		t.Fatal(err)
	}
	type checkpoint struct {
		Phase string `json:"phase"`
	}
	task := durable.DefineTask(durable.TaskDefinition[string, checkpoint, string, any]{
		Name: "test.piggy.recovery", Version: 1,
		Initial: func(string) checkpoint { return checkpoint{Phase: "run"} },
		Phases: map[string]durable.PhaseHandler[string, checkpoint, string, any]{
			"run": func(ctx context.Context, record durable.RunningTask[string, checkpoint, string], runtime durable.TaskRuntime[string, checkpoint, string, any]) error {
				return runtime.Commit(ctx, func(durable.Tx, durable.RunningTask[string, checkpoint, string]) (*durable.NextTaskState[checkpoint, string], error) {
					return &durable.NextTaskState[checkpoint, string]{Status: durable.TaskTerminal, Outcome: &durable.TaskOutcome[string]{Status: durable.OutcomeCompleted, Result: &record.Input}}, nil
				})
			},
		},
	})
	taskID, err := durable.Commit(ctx, root, func(tx durable.Tx) (durable.TaskId, error) {
		return durable.CreateTask(tx, task, "recovered", durable.TaskOptions{Ownership: durable.TaskOwnership{Kind: durable.TaskOwnedByConversation}})
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Close(ctx); err != nil {
		t.Fatal(err)
	}
	registry := dh.CreateRegistry()
	if err := registry.Install(&durable.Extension{Name: "test.recovery", Tasks: []durable.AnyTask{task.Erased()}}); err != nil {
		t.Fatal(err)
	}
	opts.Harness.Registry = registry
	rt, err = Start(ctx, opts)
	if err != nil {
		t.Fatal(err)
	}
	h = rt.DurableHarness()
	// Startup Resume must run the persisted task without a progress-enabling Wait call.
	for {
		record, err := h.GetTask(ctx, taskID)
		if err != nil {
			t.Fatal(err)
		}
		if record != nil && record.State.Status == durable.TaskTerminal {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("startup did not resume pending task")
		case <-time.After(10 * time.Millisecond):
		}
	}
	for _, id := range []durable.ConversationId{root.Id(), branch.Id()} {
		conversation, err := h.Conversation(ctx, id)
		if err != nil || conversation == nil {
			t.Fatalf("conversation %d: %v", id, err)
		}
		page, err := conversation.Entries(ctx, durable.EntryQuery{}, 10, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Items) != 1 || page.Items[0].Id != entry.Id {
			t.Fatalf("conversation %d lost fork history: %+v", id, page)
		}
	}
}
