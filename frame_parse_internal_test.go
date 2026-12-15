package chanx

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func decodeStd(data []byte) (any, bool) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil || !jsonSpace(data[dec.InputOffset():]) {
		return nil, false
	}
	return v, true
}

var parseFrameSeeds = []string{
	benchFrame,
	`{}`, `[]`, `null`, `true`, `false`, `0`, `-0`, `1.5e+10`, `"s"`, `""`,
	` { "a" : [ 1 , 2.0 , -3e-2 , { "b" : null } ] , "a" : true } `,
	"\t{\"a\":\n1}\r\n",
	`{"a":"é"}`, `{"a":"\n"}`, `{"a":"é"}`, `{"a\"":1}`,
	`{"a":01}`, `{"a":1.}`, `{"a":.5}`, `{"a":1e}`, `{"a":-}`, `{"a":+1}`,
	`{"a":1,}`, `{,}`, `[1,]`, `[,1]`, `{"a"}`, `{"a":}`, `{a:1}`, `{"a":1} x`, `{"a":1}{}`,
	`tru`, `nul`, `truex`, `[1 2]`, `{"a":1 "b":2}`, `"unterminated`, `{"a":"x`, ``, ` `,
	"{\"a\":\"\x01\"}", "{\"a\":\"\xff\"}", `[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[1]]]]]]]]]]]]]]]]]]]]]]]]]]]]]]]]]]]]]]]]`,
	`123456789012345678901234567890`, `1E5`, `{"":""}`, `[[],{}]`,
}

// Whatever parseFrame accepts, encoding/json accepts with the same value.
func checkParseFrame(t *testing.T, data []byte) {
	t.Helper()
	got, ok := parseFrame(data)
	if !ok {
		return
	}
	want, valid := decodeStd(data)
	if !valid {
		t.Fatalf("parseFrame accepted %q, which encoding/json refuses", data)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseFrame(%q) = %#v, encoding/json gives %#v", data, got, want)
	}
}

func TestParseFrameAgreesWithEncodingJSON(t *testing.T) {
	for _, seed := range parseFrameSeeds {
		checkParseFrame(t, []byte(seed))
	}
	if _, ok := parseFrame([]byte(benchFrame)); !ok {
		t.Fatal("parseFrame left a plain frame to encoding/json")
	}
}

func FuzzParseFrame(f *testing.F) {
	for _, seed := range parseFrameSeeds {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) { checkParseFrame(t, data) })
}
