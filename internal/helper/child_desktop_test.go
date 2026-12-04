//go:build linux || windows

package helper

import (
	"testing"
	"time"
)

func TestKeyboardQueueKeepsInputMovingWhileOutputStalls(t *testing.T) {
	outputStarted := make(chan struct{})
	resumeOutput := make(chan struct{})
	defer close(resumeOutput)
	delivered := make(chan Event, 3)
	enqueue, closeQueue := queueKeyboardEvents(func(event Event) {
		if event.On {
			close(outputStarted)
			<-resumeOutput
		}
		delivered <- event
	})
	inputDone := make(chan struct{})
	go func() {
		defer closeQueue()
		hold := triggerHold{emit: enqueue}
		hold.trigger(true)
		<-outputStarted
		hold.selectKey('N', false, false)
		hold.trigger(false)
		close(inputDone)
	}()
	select {
	case <-inputDone:
	case <-time.After(3 * time.Second):
		t.Fatal("keyboard input waited for output")
	}
	// Deliver the original hold and then the queued selection and release.
	resumeOutput <- struct{}{}

	for _, want := range []Event{
		{Event: "hold", On: true, HoldID: 1},
		{Event: "letter", Letter: "n", HoldID: 1},
		{Event: "hold", HoldID: 1},
	} {
		select {
		case got := <-delivered:
			if got.Event != want.Event || got.Letter != want.Letter || got.On != want.On || got.HoldID != want.HoldID {
				t.Fatalf("event = %+v, want %+v", got, want)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("missing event %+v", want)
		}
	}
}
