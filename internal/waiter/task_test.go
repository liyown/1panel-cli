package waiter

import (
	"context"
	"testing"
	"time"
)

func TestWaitTransitions(t *testing.T) {
	n := 0
	e := Wait(context.Background(), time.Millisecond, func(context.Context) (TaskState, error) {
		n++
		if n < 3 {
			return TaskState{Status: "Executing"}, nil
		}
		return TaskState{Status: "Success"}, nil
	})
	if e != nil || n != 3 {
		t.Fatal(n, e)
	}
}
func TestWaitFailed(t *testing.T) {
	e := Wait(context.Background(), time.Millisecond, func(context.Context) (TaskState, error) { return TaskState{Status: "Failed", Message: "boom"}, nil })
	if _, ok := e.(*TaskError); !ok {
		t.Fatal(e)
	}
}
