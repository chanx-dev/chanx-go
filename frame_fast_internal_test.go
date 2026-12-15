package chanx

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"
	"time"
)

type fastFrameInner struct {
	Name  string   `json:"name"`
	Tags  []string `json:"tags,omitempty"`
	Score float32  `json:"score,omitzero"`
}

type fastFrame struct {
	Text    string            `json:"text"`
	Escaped string            `json:"escaped"`
	Count   int               `json:"count"`
	Big     uint64            `json:"big"`
	Floats  []float64         `json:"floats"`
	On      bool              `json:"on"`
	Inner   fastFrameInner    `json:"inner"`
	Ptr     *fastFrameInner   `json:"ptr"`
	Any     any               `json:"any"`
	Array   [2]uint8          `json:"array"`
	Empty   []int             `json:"empty"`
	Nil     []int             `json:"nil"`
	Hidden  string            `json:"-"`
	Named   map[string]string `json:"named,omitempty"`
}

// The direct encoder must write the bytes the tree encoder writes.
func TestAppendFrameAgreesWithTheTree(t *testing.T) {
	floats := []float64{0, math.Copysign(0, -1), 1, 2.5, 1e15, 1e16, 1e21, 1.5e21, 1e-7, 0.000001, -3.25, 123456789.125, 1e300, 5e-324}
	full := fastFrame{
		Text: "plain", Escaped: "<a href=\"x\">&é\n\x7f</a>", Count: -7, Big: math.MaxUint64, Floats: floats, On: true,
		Inner: fastFrameInner{Name: "n", Tags: []string{"a"}, Score: 0.1}, Ptr: &fastFrameInner{Name: "p"},
		Any: fastFrameInner{Name: "any"}, Array: [2]uint8{1, 2}, Empty: []int{},
	}
	values := []any{
		full, &full, fastFrame{}, nil, "s", 1, 2.0, true, []any{1, "a", nil, 2.5}, []fastFrameInner{{Name: "x"}},
		struct{}{}, struct{ F32 float32 }{0.1},
	}
	for _, v := range values {
		got, ok := appendFrame(nil, reflect.ValueOf(v))
		if !ok {
			t.Errorf("%#v: left to the tree encoder", v)
			continue
		}
		tree, err := frameTree(reflect.ValueOf(v))
		if err != nil {
			t.Fatal(err)
		}
		want, err := json.Marshal(jsonFloats(tree))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(want) {
			t.Errorf("appendFrame wrote\n%s\nthe tree encoder writes\n%s", got, want)
		}
	}
}

func TestAppendFrameLeavesOtherValuesToTheTree(t *testing.T) {
	for _, v := range []any{
		map[string]int{"a": 1}, []byte("x"), time.Now(), json.RawMessage(`1`), math.NaN(), math.Inf(1),
		fastFrame{Named: map[string]string{"a": "b"}},
		struct {
			N int `json:"n,string"`
		}{1},
	} {
		if _, ok := appendFrame(nil, reflect.ValueOf(v)); ok {
			t.Errorf("%#v: encoded directly", v)
		}
	}
}
