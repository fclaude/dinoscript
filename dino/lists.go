package dino

// MaxList bounds a list supplied by a host or constructed in a program.
const MaxList = 4096

func (r *runner) allocateList(at Span, size int) error {
	r.listItems += size
	if size > MaxList || r.listItems > maxSteps {
		return problem(at, "This list is too long. Use fewer numbers.")
	}
	return nil
}

func (r *runner) listCall(expr *expression, locals map[string]value) (value, error) {
	arity := 1
	if expr.at.text == "at" {
		arity = 2
	}
	if len(expr.args) != arity {
		return value{}, problem(expr.at.span, "%s expects %d argument(s). This call gives it %d.", expr.at.text, arity, len(expr.args))
	}
	row, err := r.requireValue(expr.args[0], locals)
	if err != nil {
		return value{}, err
	}
	if row.kind != listValue {
		return value{}, problem(expr.at.span, "Give %s a list of whole numbers.", expr.at.text)
	}
	size := len(*row.items)
	switch expr.at.text {
	case "length":
		return integer(int64(size)), nil
	case "positions":
		if err := r.allocateList(expr.at.span, size); err != nil {
			return value{}, err
		}
		positions := make([]int64, size)
		for i := range positions {
			positions[i] = int64(i)
		}
		return list(positions), nil
	default:
		i, err := r.requireValue(expr.args[1], locals)
		if err != nil {
			return value{}, err
		}
		if i.kind != intValue || i.num < 0 || i.num >= int64(size) {
			return value{}, problem(expr.at.span, "Choose a whole-number position from 0 up to the length of the list, excluding the length.")
		}
		return integer((*row.items)[i.num]), nil
	}
}
