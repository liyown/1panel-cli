package waiter

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type TaskState struct{ Status, Message string }
type TaskError struct{ Message string }

func (e *TaskError) Error() string { return "background task failed: " + e.Message }

type Fetch func(context.Context) (TaskState, error)

func Wait(ctx context.Context, interval time.Duration, fetch Fetch) error {
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for {
		state, e := fetch(ctx)
		if e != nil && !strings.Contains(strings.ToLower(e.Error()), "not found") {
			return e
		}
		if e == nil {
			switch state.Status {
			case "Success", "Done":
				return nil
			case "Failed", "Canceled":
				return &TaskError{Message: state.Message}
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
}
func TimeoutError(id string) error { return fmt.Errorf("timed out waiting for task %q", id) }
