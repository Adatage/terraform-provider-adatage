package provider

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// The provider describes every resource and data source as a list of Attr and a few functions that call the API.

type Kind int

const (
	String Kind = iota
	Int
	Bool
	StringList
	StringMap
	List
	Object
)

type Attr struct {
	Name string
	Desc string
	Kind Kind

	Required, Optional, Computed bool
	ForceNew                     bool
	Stable                       bool
	Sensitive                    bool
	Local                        bool
	// Path is where the API's JSON object has the value, dotted ("spec.sizeGib", "nics.0.status.ipv4Address"); empty
	// means the name in camelCase.
	Path string
	// Enum is the prefix of the API's enum values; Terraform sees them lower case without it (IP_TYPE_IPV4_ONLY is
	// ipv4_only).
	Enum      string
	Nested    []Attr
	KeepPrior bool
	// Mask is the path in an update mask when it is not the Path: the API groups some fields, such as a route's next_hop.
	Mask string
	// Action marks an attribute that is changed by a call of its own, such as starting an instance, and not by the update mask.
	Action bool
	// Read computes the value from the whole object, for what no single path holds.
	Read func(obj map[string]any) any
}

func camel(s string) string {
	parts := strings.Split(s, "_")
	for i := 1; i < len(parts); i++ {
		if parts[i] != "" {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}

func (a Attr) path() string {
	if a.Path != "" {
		return a.Path
	}
	return camel(a.Name)
}

func (a Attr) tfType() tftypes.Type {
	switch a.Kind {
	case Int:
		return tftypes.Number
	case Bool:
		return tftypes.Bool
	case StringList:
		return tftypes.List{ElementType: tftypes.String}
	case StringMap:
		return tftypes.Map{ElementType: tftypes.String}
	case List:
		return tftypes.List{ElementType: objectType(a.Nested)}
	case Object:
		return objectType(a.Nested)
	}
	return tftypes.String
}

func objectType(attrs []Attr) tftypes.Object {
	types := map[string]tftypes.Type{}
	for _, a := range attrs {
		types[a.Name] = a.tfType()
	}
	return tftypes.Object{AttributeTypes: types}
}

type unknownValue struct{}

var unknown = unknownValue{}

func isUnknown(v any) bool { _, ok := v.(unknownValue); return ok }

type Values map[string]any

func (v Values) known(name string) any {
	x := v[name]
	if isUnknown(x) {
		return nil
	}
	return x
}

func (v Values) Has(name string) bool { return v.known(name) != nil }

func (v Values) Str(name string) string {
	switch x := v.known(name).(type) {
	case string:
		return x
	case int64:
		return strconv.FormatInt(x, 10)
	}
	return ""
}

func (v Values) Int(name string) int64 {
	switch x := v.known(name).(type) {
	case int64:
		return x
	case string:
		n, _ := strconv.ParseInt(x, 10, 64)
		return n
	}
	return 0
}

func (v Values) Bool(name string) bool { b, _ := v.known(name).(bool); return b }

func (v Values) List(name string) []any { l, _ := v.known(name).([]any); return l }

func (v Values) Strings(name string) []string {
	var out []string
	for _, x := range v.List(name) {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func (v Values) Map(name string) map[string]any { m, _ := v.known(name).(map[string]any); return m }

func (v Values) Objs(name string) []Values {
	var out []Values
	for _, x := range v.List(name) {
		if m, ok := x.(map[string]any); ok {
			out = append(out, Values(m))
		}
	}
	return out
}

func (v Values) Obj(name string) Values { return Values(v.Map(name)) }

func toGo(v tftypes.Value) (any, error) {
	if !v.IsKnown() {
		return unknown, nil
	}
	if v.IsNull() {
		return nil, nil
	}
	t := v.Type()
	switch {
	case t.Is(tftypes.String):
		var s string
		err := v.As(&s)
		return s, err
	case t.Is(tftypes.Number):
		var f big.Float
		if err := v.As(&f); err != nil {
			return nil, err
		}
		n, _ := f.Int64()
		return n, nil
	case t.Is(tftypes.Bool):
		var b bool
		err := v.As(&b)
		return b, err
	case t.Is(tftypes.List{}), t.Is(tftypes.Set{}):
		var items []tftypes.Value
		if err := v.As(&items); err != nil {
			return nil, err
		}
		out := make([]any, 0, len(items))
		for _, it := range items {
			x, err := toGo(it)
			if err != nil {
				return nil, err
			}
			out = append(out, x)
		}
		return out, nil
	case t.Is(tftypes.Map{}), t.Is(tftypes.Object{}):
		var items map[string]tftypes.Value
		if err := v.As(&items); err != nil {
			return nil, err
		}
		out := map[string]any{}
		for k, it := range items {
			x, err := toGo(it)
			if err != nil {
				return nil, err
			}
			out[k] = x
		}
		return out, nil
	}
	return nil, fmt.Errorf("unsupported type %s", t)
}

func fromGo(t tftypes.Type, x any) (tftypes.Value, error) {
	if x == nil {
		return tftypes.NewValue(t, nil), nil
	}
	if isUnknown(x) {
		return tftypes.NewValue(t, tftypes.UnknownValue), nil
	}
	switch {
	case t.Is(tftypes.String):
		if s, ok := x.(string); ok {
			return tftypes.NewValue(t, s), nil
		}
		return tftypes.NewValue(t, fmt.Sprint(x)), nil
	case t.Is(tftypes.Number):
		switch n := x.(type) {
		case int64:
			return tftypes.NewValue(t, n), nil
		case int:
			return tftypes.NewValue(t, int64(n)), nil
		case float64:
			return tftypes.NewValue(t, big.NewFloat(n)), nil
		}
		return tftypes.Value{}, fmt.Errorf("%v is not a number", x)
	case t.Is(tftypes.Bool):
		b, _ := x.(bool)
		return tftypes.NewValue(t, b), nil
	case t.Is(tftypes.List{}):
		items, _ := x.([]any)
		out := make([]tftypes.Value, 0, len(items))
		for _, it := range items {
			v, err := fromGo(t.(tftypes.List).ElementType, it)
			if err != nil {
				return tftypes.Value{}, err
			}
			out = append(out, v)
		}
		return tftypes.NewValue(t, out), nil
	case t.Is(tftypes.Map{}):
		items, _ := x.(map[string]any)
		out := map[string]tftypes.Value{}
		for k, it := range items {
			v, err := fromGo(t.(tftypes.Map).ElementType, it)
			if err != nil {
				return tftypes.Value{}, err
			}
			out[k] = v
		}
		return tftypes.NewValue(t, out), nil
	case t.Is(tftypes.Object{}):
		items, _ := x.(map[string]any)
		out := map[string]tftypes.Value{}
		for k, at := range t.(tftypes.Object).AttributeTypes {
			v, err := fromGo(at, items[k])
			if err != nil {
				return tftypes.Value{}, err
			}
			out[k] = v
		}
		return tftypes.NewValue(t, out), nil
	}
	return tftypes.Value{}, fmt.Errorf("unsupported type %s", t)
}

func lookup(obj any, path string) (any, bool) {
	cur := obj
	for _, part := range strings.Split(path, ".") {
		switch c := cur.(type) {
		case map[string]any:
			next, ok := c[part]
			if !ok {
				return nil, false
			}
			cur = next
		case []any:
			i, err := strconv.Atoi(part)
			if err != nil || i < 0 || i >= len(c) {
				return nil, false
			}
			cur = c[i]
		default:
			return nil, false
		}
	}
	return cur, cur != nil
}

func zero(a Attr) any {
	switch a.Kind {
	case Int:
		return int64(0)
	case Bool:
		return false
	case StringList, List:
		return []any{}
	case StringMap:
		return map[string]any{}
	case Object:
		return nil
	}
	return ""
}

func fromEnum(prefix, s string) string { return strings.ToLower(strings.TrimPrefix(s, prefix)) }

func Enum(prefix, s string) string {
	if s == "" {
		return ""
	}
	return prefix + strings.ToUpper(s)
}

func asInt(x any) (int64, bool) {
	switch n := x.(type) {
	case float64:
		return int64(n), true
	case string:
		v, err := strconv.ParseInt(n, 10, 64)
		return v, err == nil
	case int64:
		return n, true
	}
	return 0, false
}

func readObject(attrs []Attr, obj map[string]any, prior Values) Values {
	return readValues(attrs, obj, prior, false)
}

func readValues(attrs []Attr, obj map[string]any, prior Values, nested bool) Values {
	out := Values{}
	for _, a := range attrs {
		p := prior.known(a.Name)
		if a.Local {
			out[a.Name] = p
			continue
		}
		if !nested && p == nil && !a.Computed && !a.Required {
			out[a.Name] = nil
			continue
		}
		if a.Read != nil {
			out[a.Name] = convert(a, a.Read(obj))
			continue
		}
		raw, ok := lookup(obj, a.path())
		if !ok {
			out[a.Name] = zero(a)
			if a.KeepPrior && p != nil {
				out[a.Name] = p
			}
			continue
		}
		out[a.Name] = keepSpelling(a, p, unset(a, p, convert(a, raw)))
		if a.KeepPrior && out[a.Name] == "" && p != nil {
			out[a.Name] = p
		}
	}
	return out
}

// unset takes out of a nested value what the configuration leaves out: the API answers with an empty text or its default there, which
// Terraform would take for a change. Without a configuration, as in an import, only what is empty is left out.
func unset(a Attr, prior, got any) any {
	switch a.Kind {
	case Object:
		m, ok := got.(map[string]any)
		if !ok {
			return got
		}
		had, known := prior.(map[string]any)
		for _, n := range a.Nested {
			switch {
			case n.Computed || n.Required || had[n.Name] != nil:
				m[n.Name] = unset(n, had[n.Name], m[n.Name])
			case known || norm(m[n.Name]) == nil || m[n.Name] == int64(0):
				m[n.Name] = nil
			}
		}
	case List:
		had := asList(prior)
		item := a
		item.Kind = Object
		for i, x := range asList(got) {
			if i < len(had) && len(had) == len(asList(got)) {
				unset(item, had[i], x)
			} else {
				unset(item, nil, x)
			}
		}
	}

	return got
}

// keepSpelling returns what the plan or state had when the API's value only differs in what Terraform treats as
// the same thing: the whitespace around a text (a key file ends in a newline the API trims) and the order of a
// list the API sorts.
func keepSpelling(a Attr, prior, got any) any {
	switch a.Kind {
	case String:
		if p, ok := prior.(string); ok {
			if g, ok := got.(string); ok && strings.TrimSpace(p) == strings.TrimSpace(g) {
				return p
			}
		}
	case StringList:
		p, ok := prior.([]any)
		g, ok2 := got.([]any)
		if ok && ok2 && len(p) == len(g) {
			count := map[any]int{}
			for _, x := range g {
				count[x]++
			}
			for _, x := range p {
				count[x]--
			}
			for _, n := range count {
				if n != 0 {
					return got
				}
			}
			return prior
		}
	}
	return got
}

func convert(a Attr, raw any) any {
	switch a.Kind {
	case Int:
		if n, ok := asInt(raw); ok {
			return n
		}
		return int64(0)
	case Bool:
		b, _ := raw.(bool)
		return b
	case StringList:
		out := []any{}
		for _, x := range asList(raw) {
			if s, ok := x.(string); ok {
				out = append(out, enumOrPlain(a, s))
			}
		}
		return out
	case StringMap:
		out := map[string]any{}
		if m, ok := raw.(map[string]any); ok {
			for k, v := range m {
				out[k], _ = v.(string)
			}
		}
		return out
	case List:
		out := []any{}
		for _, x := range asList(raw) {
			if m, ok := x.(map[string]any); ok {
				out = append(out, map[string]any(readValues(a.Nested, m, nil, true)))
			}
		}
		return out
	case Object:
		if m, ok := raw.(map[string]any); ok {
			return map[string]any(readValues(a.Nested, m, nil, true))
		}
		return nil
	}
	s, _ := raw.(string)
	if s == "" {
		if n, ok := asInt(raw); ok {
			return strconv.FormatInt(n, 10)
		}
	}
	return enumOrPlain(a, s)
}

func asList(raw any) []any { l, _ := raw.([]any); return l }

func enumOrPlain(a Attr, s string) string {
	if a.Enum != "" {
		return fromEnum(a.Enum, s)
	}
	return s
}
