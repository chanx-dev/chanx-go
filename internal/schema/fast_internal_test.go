package schema

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	santhosh "github.com/santhosh-tekuri/jsonschema/v6"
)

type fastInner struct {
	Name string   `json:"name"`
	Tags []string `json:"tags,omitempty"`
}

type fastPlain struct {
	Text   string      `json:"text"`
	Count  int         `json:"count"`
	Small  int8        `json:"small,omitempty"`
	Size   uint16      `json:"size,omitempty"`
	Ratio  float64     `json:"ratio"`
	Single float32     `json:"single,omitempty"`
	On     bool        `json:"on"`
	Level  string      `json:"level" default:"info"`
	Inner  fastInner   `json:"inner"`
	Items  []fastInner `json:"items,omitempty"`
	Skip   string      `json:"-"`
}

type fastChecked struct {
	Age int `json:"age"`
}

func (c fastChecked) Validate() error {
	if c.Age < 0 {
		return errNegative
	}
	return nil
}

var errNegative = &json.UnsupportedValueError{Str: "age is negative"}

// The direct decoder must agree with the schema validator and encoding/json
// on every input: the same value, or the same issues.
func TestFastDecoderAgreesWithValidator(t *testing.T) {
	const full = `"text":"a","count":1,"ratio":1.5,"on":true,"inner":{"name":"n"}`
	plain := []string{
		`{` + full + `}`,
		`{` + full + `,"small":-128,"size":65535,"single":0.25,"level":"debug"}`,
		`{` + full + `,"items":[{"name":"x","tags":["a","b"]},{"name":"y"}]}`,
		`{` + full + `,"items":[]}`,
		`{` + full + `,"extra":1}`,
		`{` + full + `,"TEXT":"folded"}`,
		`{` + full + `,"small":128}`,
		`{` + full + `,"size":-1}`,
		`{` + full + `,"single":1e300}`,
		`{` + full + `,"items":null}`,
		`{` + full + `,"items":[{"tags":[]}]}`,
		`{` + full + `,"level":null}`,
		`{"text":"a","count":1.0,"ratio":2,"on":false,"inner":{"name":""}}`,
		`{"text":"a","count":1e2,"ratio":1e400,"on":true,"inner":{"name":"n"}}`,
		`{"text":"a","count":1.5,"ratio":1,"on":true,"inner":{"name":"n"}}`,
		`{"text":"a","count":"1","ratio":1,"on":true,"inner":{"name":"n"}}`,
		`{"text":1,"count":1,"ratio":1,"on":true,"inner":{"name":"n"}}`,
		`{"text":"a","count":1,"ratio":"x","on":1,"inner":[]}`,
		`{"text":"a","count":9223372036854775808,"ratio":1,"on":true,"inner":{"name":"n"}}`,
		`{"text":"a","count":1,"ratio":-0,"on":true,"inner":{}}`,
		`{"count":1}`,
		`{}`,
		`[]`,
		`null`,
		`"text"`,
		`{"text":"<&>é\"","count":-0,"ratio":0.1,"on":true,"inner":{"name":"n","tags":null}}`,
	}
	cases := []struct {
		typ    reflect.Type
		inputs []string
	}{
		{reflect.TypeFor[fastPlain](), plain},
		{reflect.TypeFor[fastChecked](), []string{`{"age":1}`, `{"age":-1}`, `{"age":"x"}`, `{}`}},
		{reflect.TypeFor[string](), []string{`"a"`, `1`, `null`}},
		{reflect.TypeFor[[]int](), []string{`[1,2]`, `[]`, `[1,"a"]`, `[1.0]`, `null`}},
		{reflect.TypeFor[float64](), []string{`1`, `1.5`, `"1"`, `true`}},
	}
	for _, c := range cases {
		fast, err := NewValidator(c.typ)
		if err != nil {
			t.Fatal(err)
		}
		if fast.fast == nil {
			t.Fatalf("%s: expected a direct decoder", c.typ)
		}
		slow := *fast
		slow.fast = nil
		for _, input := range c.inputs {
			parse := func() any {
				inst, err := santhosh.UnmarshalJSON(bytes.NewReader([]byte(input)))
				if err != nil {
					t.Fatalf("%s: %v", input, err)
				}
				return inst
			}
			got, gotIssues := fast.DecodeValue(parse(), []any{"p"})
			want, wantIssues := slow.DecodeValue(parse(), []any{"p"})
			if !reflect.DeepEqual(gotIssues, wantIssues) {
				t.Errorf("%s %s: issues %v, the validator reports %v", c.typ, input, gotIssues, wantIssues)
			}
			if len(wantIssues) == 0 && !reflect.DeepEqual(got.Interface(), want.Interface()) {
				t.Errorf("%s %s: decoded %+v, the validator decodes %+v", c.typ, input, got, want)
			}
		}
	}
}

func TestFastDecoderLeavesOtherShapesToTheValidator(t *testing.T) {
	for _, typ := range []reflect.Type{
		reflect.TypeFor[map[string]int](),
		reflect.TypeFor[struct{ P *int }](),
		reflect.TypeFor[struct{ A any }](),
		reflect.TypeFor[struct{ B []byte }](),
		reflect.TypeFor[struct {
			N int `json:"n,string"`
		}](),
		reflect.TypeFor[json.RawMessage](),
	} {
		if fastDecoder(typ) != nil {
			t.Errorf("%s: got a direct decoder", typ)
		}
	}
}
