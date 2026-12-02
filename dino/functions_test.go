package dino

import (
	"context"
	"strings"
	"testing"
)

func TestRecipeRunsInConsoleAndAsFunction(t *testing.T) {
	ctx := context.Background()
	const src = "function pick(row)\n  let best = 0\n  for i in positions(row) do\n    if at(row,i) > at(row,best) then\n      let best = i\n    end if\n  end for\n  output best\nend function"
	fn, err := CompileFunction(ctx, src, "pick", 1)
	if err != nil {
		t.Fatal(err)
	}
	raw := []int64{2, 9, 9}
	row := List(raw)
	raw[0] = 100
	a, err := fn.Call(ctx, row)
	if err != nil || !a.Value.Equal(Int(1)) || a.Steps <= 0 {
		t.Fatal(a, err)
	}
	b, err := fn.Call(ctx, row)
	if err != nil || a != b {
		t.Fatal(b, err)
	}
	out, err := collect(ctx, src+"\nprint(pick([2,9,9]))", nil)
	if err != nil || out != "1\n" {
		t.Fatal(out, err)
	}
	out, err = collect(ctx, "let total = 0\nfor n in [] do\n  let total = 1\nend for\nprint(total, positions([1,2]), [1,2] = [1,2])", nil)
	if err != nil || out != "0[0, 1]true\n" {
		t.Fatal(out, err)
	}
}

func TestListErrorsAndRecipeBoundaries(t *testing.T) {
	for _, src := range []string{"print(at([],0))", "print(at([1],-1))", "let row = [true]", "for n in 3 do\nend for", "print(length(1))", "print(positions())"} {
		if err := Run(context.Background(), src, Console{}); err == nil {
			t.Errorf("accepted %s", src)
		}
	}
	src := "# function ghost()\nfunction one()\n  output 1\nend function\nprint(one())\nfunction unfinished(x)\n  output"
	defs, err := Definitions(src)
	if err != nil || len(defs) != 2 || strings.Contains(defs[0].Source, "print") || defs[1].Name != "unfinished" {
		t.Fatal(defs, err)
	}
	fn, err := CompileFunction(context.Background(), defs[0].Source, "one", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = fn.Call(context.Background(), Int(1)); err == nil {
		t.Fatal("extra argument accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = fn.Call(ctx); err == nil {
		t.Fatal("cancelled call ran")
	}
}

func TestRecipeRequiresReturnedValueAndFreshState(t *testing.T) {
	ctx := context.Background()
	for _, src := range []string{"print(3)\nfunction f()\n  output 3\nend function", "function other()\n  output 3\nend function"} {
		if _, err := CompileFunction(ctx, src, "f", 0); err == nil {
			t.Errorf("accepted %q", src)
		}
	}
	fn, err := CompileFunction(ctx, "function f()\n  print(3)\nend function", "f", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fn.Call(ctx); err == nil {
		t.Fatal("printing a number satisfied a function result")
	}
	const src = "function for(in)\n  output in * 2\nend function\nfunction visit(row)\n  let total = 0\n  for item in row do\n    let total = total + for(item)\n  end for\n  output total\nend function"
	fn, err = CompileFunction(ctx, src, "visit", 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, values := range [][]int64{{1, 2}, {}, {4}} {
		t.Run("fresh call", func(t *testing.T) {
			t.Parallel()
			r, err := fn.Call(ctx, List(values))
			var want int64
			for _, n := range values {
				want += 2 * n
			}
			if err != nil || !r.Value.Equal(Int(want)) {
				t.Fatal(r, err)
			}
		})
	}
}
