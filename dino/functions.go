// Package dino runs Dinoscript programs and lets hosts call a learner's functions directly.
package dino

import (
	"context"
	"strings"
)

// Function is a parsed entry point and its helpers. Calls use fresh locals,
// globals and budgets. The function can be shared between concurrent calls.
type Function struct {
	entry     statement
	functions map[string]statement
}

// Result includes the deterministic number of evaluator steps in a successful call.
type Result struct {
	Value Value
	Steps int
}

// CompileFunction reads a recipe consisting of function definitions. Arity is
// the number of inputs supplied by the host, regardless of parameter spelling.
func CompileFunction(ctx context.Context, source, name string, arity int) (*Function, error) {
	r := newRunner(ctx, Console{})
	body, err := parseSource(r, source)
	if err != nil {
		return nil, err
	}
	for _, s := range body {
		if s.start.text != "function" {
			return nil, problem(s.start.span, "Put the recipe inside a function. Run examples in the playground.")
		}
		if _, err := r.statement(s, r.globals); err != nil {
			return nil, err
		}
	}
	fn, ok := r.functions[name]
	if !ok {
		return nil, problem(Span{Line: 1, Column: 1}, "This recipe needs function %s.", name)
	}
	if len(fn.parameters) != arity {
		return nil, problem(fn.name.span, "%s expects %d argument(s). This call gives it %d.", name, len(fn.parameters), arity)
	}
	return &Function{entry: fn, functions: r.functions}, nil
}

func (f *Function) Call(ctx context.Context, args ...Value) (Result, error) {
	at := f.entry.name.span
	if len(args) != len(f.entry.parameters) {
		return Result{}, problem(at, "%s expects %d argument(s). This call gives it %d.", f.entry.name.text, len(f.entry.parameters), len(args))
	}
	for _, arg := range args {
		if arg.kind == noValue {
			return Result{}, problem(at, "Give this function a value for each input.")
		}
		if arg.kind == listValue && len(*arg.items) > MaxList {
			return Result{}, problem(at, "This list is too long. Use fewer numbers.")
		}
	}
	r := newRunner(ctx, Console{})
	r.functions = f.functions
	if err := r.step(at); err != nil {
		return Result{}, err
	}
	v, err := r.invoke(f.entry, args, at)
	if err != nil {
		return Result{}, err
	}
	if v.kind == noValue {
		return Result{}, problem(at, "This call didn't give back a value. Use an output statement in the function.")
	}
	return Result{Value: v, Steps: r.steps}, nil
}

// Definition contains a function name and its original source text.
type Definition struct{ Name, Source string }

// Definitions locates named recipes even while the player is editing an unfinished body.
func Definitions(source string) ([]Definition, error) {
	if len(source) > MaxSourceBytes {
		return nil, problem(Span{Line: 1, Column: 1}, "This program is too large. Try a smaller file.")
	}
	tokens, err := lex(context.Background(), source)
	if err != nil {
		return nil, err
	}
	var definitions []Definition
	var start int
	open := false
	finish := func(end int) {
		definitions[len(definitions)-1].Source = strings.TrimSpace(source[start:end])
		open = false
	}
	for i, t := range tokens {
		if t.kind != word || t.text != "function" {
			continue
		}
		if i > 0 && tokens[i-1].text == "end" {
			if open {
				finish(t.span.End)
			}
		} else if i+1 < len(tokens) && tokens[i+1].kind == word && (i == 0 || tokens[i-1].kind == newline) {
			if open {
				finish(t.span.Start)
			}
			start, open = t.span.Start, true
			definitions = append(definitions, Definition{Name: tokens[i+1].text})
		}
	}
	if open {
		finish(len(source))
	}
	return definitions, nil
}
