package schema

import (
	"encoding"
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
)

var (
	unmarshalerType     = reflect.TypeFor[json.Unmarshaler]()
	textUnmarshalerType = reflect.TypeFor[encoding.TextUnmarshaler]()
)

// A decoder fills a value from a parsed instance, or reports false for any
// instance the schema validator and encoding/json have to judge: the caller then
// takes that path, which produces the same value or the issues.
type decoder func(inst any, out reflect.Value) bool

// fastDecoder returns a decoder for t, or nil when t has a shape only the
// schema validator knows how to check: a hook, a type that unmarshals itself,
// a pointer, a map or an interface.
func fastDecoder(t reflect.Type) decoder {
	return decoderOf(t, map[reflect.Type]bool{})
}

func decoderOf(t reflect.Type, seen map[reflect.Type]bool) decoder {
	if t == timeType || seen[t] || implements(t, hookType) || implements(t, unmarshalerType) ||
		implements(t, textUnmarshalerType) || implements(t, marshalerTyp) || implements(t, textMarshTyp) {
		return nil
	}
	switch t.Kind() {
	case reflect.String:
		return func(inst any, out reflect.Value) bool {
			s, ok := inst.(string)
			if ok {
				out.SetString(s)
			}
			return ok
		}
	case reflect.Bool:
		return func(inst any, out reflect.Value) bool {
			b, ok := inst.(bool)
			if ok {
				out.SetBool(b)
			}
			return ok
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		bits := t.Bits()
		return func(inst any, out reflect.Value) bool {
			n, ok := inst.(json.Number)
			if !ok {
				return false
			}
			i, err := strconv.ParseInt(string(n), 10, bits)
			if err != nil {
				return false
			}
			out.SetInt(i)
			return true
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		bits := t.Bits()
		return func(inst any, out reflect.Value) bool {
			n, ok := inst.(json.Number)
			if !ok {
				return false
			}
			u, err := strconv.ParseUint(string(n), 10, bits)
			if err != nil {
				return false
			}
			out.SetUint(u)
			return true
		}
	case reflect.Float32, reflect.Float64:
		bits := t.Bits()
		return func(inst any, out reflect.Value) bool {
			n, ok := inst.(json.Number)
			if !ok {
				return false
			}
			f, err := strconv.ParseFloat(string(n), bits)
			if err != nil {
				return false
			}
			out.SetFloat(f)
			return true
		}
	case reflect.Slice:
		if t == bytesType || t == rawType {
			return nil
		}
		elem := decoderOf(t.Elem(), seen)
		if elem == nil {
			return nil
		}
		return func(inst any, out reflect.Value) bool {
			items, ok := inst.([]any)
			if !ok {
				return false
			}
			s := reflect.MakeSlice(t, len(items), len(items))
			for i, item := range items {
				if !elem(item, s.Index(i)) {
					return false
				}
			}
			out.Set(s)
			return true
		}
	case reflect.Struct:
		seen[t] = true
		defer delete(seen, t)
		return structDecoder(t, seen)
	}
	return nil
}

func structDecoder(t reflect.Type, seen map[reflect.Type]bool) decoder {
	type field struct {
		index    int
		required bool
		decode   decoder
	}
	fields := Fields(t)
	byName := make(map[string]field, len(fields))
	required := 0
	for _, f := range fields {
		_, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
		if len(f.Index) != 1 || strings.Contains(","+opts+",", ",string,") {
			return nil
		}
		d := decoderOf(f.Type, seen)
		if d == nil {
			return nil
		}
		byName[f.Name] = field{f.Index[0], !f.Optional, d}
		if !f.Optional {
			required++
		}
	}
	return func(inst any, out reflect.Value) bool {
		obj, ok := inst.(map[string]any)
		if !ok {
			return false
		}
		found := 0
		for key, val := range obj {
			// An unknown key may still name a field: encoding/json folds case.
			f, ok := byName[key]
			if !ok || !f.decode(val, out.Field(f.index)) {
				return false
			}
			if f.required {
				found++
			}
		}
		return found == required
	}
}

// hasDefaults reports whether ApplyDefaults would change a value of t.
func hasDefaults(t reflect.Type) bool {
	if t.Kind() != reflect.Struct {
		return false
	}
	for i := range t.NumField() {
		f := t.Field(i)
		if _, ok := f.Tag.Lookup("default"); ok {
			return true
		}
		if f.Type.Kind() == reflect.Struct && f.Type != t && hasDefaults(f.Type) {
			return true
		}
	}
	return false
}
