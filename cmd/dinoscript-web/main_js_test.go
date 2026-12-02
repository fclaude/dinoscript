package main

import (
	"strings"
	"syscall/js"
	"testing"
	"time"
)

func TestPlaygroundRerunsEditedRecipe(t *testing.T) {
	type message struct{ kind, text string }
	events := make(chan message, 8)
	postMessage := js.FuncOf(func(_ js.Value, args []js.Value) any {
		events <- message{args[0].Get("kind").String(), args[0].Get("text").String()}
		return nil
	})
	defer postMessage.Release()
	previous := js.Global().Get("postMessage")
	js.Global().Set("postMessage", postMessage)
	defer js.Global().Set("postMessage", previous)

	// The playground keeps its worker alive when the child edits and runs the
	// same file again. Each run must finish and print its own result.
	handler := workerHandler()
	defer handler.Release()
	const recipe = "function total_cost(price, count)\n  output price * count\nend function\n\n"
	for _, run := range []struct{ call, want string }{
		{"print(total_cost(4, 3))", "12\n"},
		{"print(total_cost(4, 5))", "20\n"},
	} {
		handler.Invoke(map[string]any{"data": map[string]any{
			"kind": "run", "source": recipe + run.call, "language": "en",
		}})
		var output strings.Builder
		deadline := time.After(5 * time.Second)
	readRun:
		for {
			select {
			case event := <-events:
				switch event.kind {
				case "output":
					output.WriteString(event.text)
				case "done":
					break readRun
				default:
					t.Fatalf("%s: unexpected worker message %+v", run.call, event)
				}
			case <-deadline:
				t.Fatalf("%s: worker did not finish; printed %q", run.call, output.String())
			}
		}
		if output.String() != run.want {
			t.Fatalf("%s: printed %q, want %q", run.call, output.String(), run.want)
		}
	}
}
