package chanx

import (
	"encoding/json"
	"math"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"go.chanx.dev/v201/internal/schema"
)

// appendFrame appends v as jsonFloats and encoding/json write its frame tree,
// without building the tree. It reports false for a value only that path
// encodes: a map, bytes, a type marshaling itself, a ",string" field, NaN.
func appendFrame(b []byte, v reflect.Value) ([]byte, bool) {
	if !v.IsValid() {
		return append(b, "null"...), true
	}
	t := v.Type()
	if selfMarshaling(t) {
		return b, false
	}
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return append(b, "null"...), true
		}
		return appendFrame(b, v.Elem())
	case reflect.Bool:
		return strconv.AppendBool(b, v.Bool()), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.AppendInt(b, v.Int(), 10), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.AppendUint(b, v.Uint(), 10), true
	case reflect.Float32, reflect.Float64:
		return appendFloat(b, v.Float())
	case reflect.String:
		return appendString(b, v.String()), true
	case reflect.Slice:
		if v.IsNil() {
			return append(b, "null"...), true
		}
		if t.Elem().Kind() == reflect.Uint8 {
			return b, false
		}
		fallthrough
	case reflect.Array:
		b = append(b, '[')
		for i := range v.Len() {
			if i > 0 {
				b = append(b, ',')
			}
			var ok bool
			if b, ok = appendFrame(b, v.Index(i)); !ok {
				return b, false
			}
		}
		return append(b, ']'), true
	case reflect.Struct:
		b = append(b, '{')
		first := true
		for _, f := range frameFields(t) {
			if f.quoted {
				return b, false
			}
			fv, ok := fieldByIndex(v, f.index)
			if !ok || (f.omitEmpty && isEmpty(fv)) || (f.omitZero && fv.IsZero()) {
				continue
			}
			if !first {
				b = append(b, ',')
			}
			first = false
			b = append(b, f.key...)
			if b, ok = appendFrame(b, fv); !ok {
				return b, false
			}
		}
		return append(b, '}'), true
	}
	return b, false
}

var selfMarshals sync.Map // reflect.Type to bool

func selfMarshaling(t reflect.Type) bool {
	if known, ok := selfMarshals.Load(t); ok {
		return known.(bool)
	}
	// A pointer method counts whether or not the value is addressable: the tree
	// path then decides.
	self := t.Implements(jsonMarshalerType) || t.Implements(textMarshalerType) ||
		reflect.PointerTo(t).Implements(jsonMarshalerType) || reflect.PointerTo(t).Implements(textMarshalerType)
	selfMarshals.Store(t, self)
	return self
}

type frameField struct {
	key       string // `"name":`
	index     []int
	omitEmpty bool
	omitZero  bool
	quoted    bool
}

var frameFieldCache sync.Map // reflect.Type to []frameField

func frameFields(t reflect.Type) []frameField {
	if cached, ok := frameFieldCache.Load(t); ok {
		return cached.([]frameField)
	}
	fields := schema.Fields(t)
	out := make([]frameField, len(fields))
	for i, f := range fields {
		_, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
		opts = "," + opts + ","
		out[i] = frameField{
			key:       string(appendString(nil, f.Name)) + ":",
			index:     f.Index,
			omitEmpty: strings.Contains(opts, ",omitempty,"),
			omitZero:  strings.Contains(opts, ",omitzero,"),
			quoted:    strings.Contains(opts, ",string,"),
		}
	}
	frameFieldCache.Store(t, out)
	return out
}

// appendFloat writes an integral float as jsonFloats does and any other as
// encoding/json does.
func appendFloat(b []byte, x float64) ([]byte, bool) {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return b, false
	}
	abs := math.Abs(x)
	if x == math.Trunc(x) {
		if abs < 1e16 {
			return strconv.AppendFloat(b, x, 'f', 1, 64), true
		}
		return strconv.AppendFloat(b, x, 'e', -1, 64), true
	}
	format := byte('f')
	if abs < 1e-6 || abs >= 1e21 {
		format = 'e'
	}
	b = strconv.AppendFloat(b, x, format, -1, 64)
	if format == 'e' {
		// e-09 to e-9, as encoding/json
		if n := len(b); n >= 4 && b[n-4] == 'e' && (b[n-3] == '-' || b[n-3] == '+') && b[n-2] == '0' {
			b[n-2] = b[n-1]
			b = b[:n-1]
		}
	}
	return b, true
}

// appendString quotes s as encoding/json does; only a string needing no escape
// skips it.
func appendString(b []byte, s string) []byte {
	for i := range len(s) {
		if c := s[i]; c < 0x20 || c >= 0x7f || c == '"' || c == '\\' || c == '<' || c == '>' || c == '&' {
			quoted, _ := json.Marshal(s)
			return append(b, quoted...)
		}
	}
	b = append(b, '"')
	b = append(b, s...)
	return append(b, '"')
}
