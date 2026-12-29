package provider

import (
	"reflect"
	"strings"
)

// The API's messages are built from the attributes of a plan: an attribute is written to the message at its Path, enums get their prefix
// back, and the update mask lists the paths of what changed.

func writable(a Attr) bool { return (a.Required || a.Optional) && !a.Local }

func setPath(m map[string]any, path string, v any) {
	parts := strings.Split(path, ".")
	cur := m
	for _, p := range parts[:len(parts)-1] {
		next, ok := cur[p].(map[string]any)
		if !ok {
			next = map[string]any{}
			cur[p] = next
		}
		cur = next
	}
	cur[parts[len(parts)-1]] = v
}

// apiValue turns the value of an attribute into what the API takes. ok is false when there is nothing to send.
func apiValue(a Attr, x any, update bool) (any, bool) {
	if x == nil || isUnknown(x) {
		return nil, false
	}
	switch a.Kind {
	case String:
		s, _ := x.(string)
		if s == "" && !update {
			return nil, false
		}
		if a.Enum != "" {
			return Enum(a.Enum, s), true
		}

		return s, true
	case Int:
		n, _ := asInt(x)

		return n, true
	case Bool:
		b, _ := x.(bool)

		return b, true
	case StringList:
		l := asStrings(x)
		if len(l) == 0 && !update {
			return nil, false
		}
		out := make([]any, 0, len(l))
		for _, s := range l {
			if a.Enum != "" {
				s = Enum(a.Enum, s)
			}
			out = append(out, s)
		}

		return out, true
	case StringMap:
		m, _ := x.(map[string]any)
		if len(m) == 0 && !update {
			return nil, false
		}
		out := map[string]any{}
		for k, v := range m {
			if s, ok := v.(string); ok {
				out[k] = s
			}
		}

		return out, true
	case List:
		items := asList(x)
		if len(items) == 0 && !update {
			return nil, false
		}
		out := make([]any, 0, len(items))
		for _, it := range items {
			if m, ok := it.(map[string]any); ok {
				out = append(out, message(a.Nested, Values(m), update))
			}
		}

		return out, true
	case Object:
		m, ok := x.(map[string]any)
		if !ok {
			return nil, false
		}

		return message(a.Nested, Values(m), update), true
	}

	return nil, false
}

// message builds the API message of the attributes the user can set.
func message(attrs []Attr, v Values, update bool) map[string]any {
	out := map[string]any{}
	for _, a := range attrs {
		if !writable(a) {
			continue
		}
		if x, ok := apiValue(a, v.known(a.Name), update); ok {
			setPath(out, a.path(), x)
		}
	}

	return out
}

// changes builds the message of what differs between the plan and the state, and the update mask for it.
func changes(attrs []Attr, plan, state Values) (map[string]any, string) {
	out := map[string]any{}
	var paths []string
	seen := map[string]bool{}
	for _, a := range attrs {
		if !writable(a) || a.ForceNew || a.Action {
			continue
		}
		if reflect.DeepEqual(norm(plan.known(a.Name)), norm(state.known(a.Name))) {
			continue
		}
		x, ok := apiValue(a, plan.known(a.Name), true)
		if want, set := plan[a.Name]; a.Kind == StringMap && !a.Computed && set && want == nil {
			x, ok = map[string]any{}, true
		}
		switch {
		case ok:
			setPath(out, a.path(), x)
		case a.Kind != Object || plan.known(a.Name) != nil:
			// A removed block is named in the mask with no value, which clears it. Anything else without a value is left alone.
			continue
		}
		p := a.Mask
		if p == "" {
			p = a.path()
		}
		if !seen[p] {
			seen[p] = true
			paths = append(paths, p)
		}
	}

	return out, strings.Join(paths, ",")
}

// norm makes an empty list or map equal to none, because the API does not tell them apart.
func norm(x any) any {
	switch v := x.(type) {
	case []any:
		if len(v) == 0 {
			return nil
		}
	case map[string]any:
		if len(v) == 0 {
			return nil
		}
	case string:
		if v == "" {
			return nil
		}
	}

	return x
}
