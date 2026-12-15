package chanx

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"go.chanx.dev/v201/transport"
)

type benchPayload struct {
	Data string  `json:"data"`
	Ts   float64 `json:"ts"`
}

type benchEcho struct {
	BaseMessage `action:"echo"`
	Payload     benchPayload `json:"payload"`
}

type benchEchoResponse struct {
	BaseMessage `action:"echo_response"`
	Payload     benchPayload `json:"payload"`
}

type benchConsumer struct{}

func (benchConsumer) HandleEcho(_ *Context, m benchEcho) (benchEchoResponse, error) {
	return benchEchoResponse{Payload: m.Payload}, nil
}

const benchFrame = `{"action":"echo","payload":{"data":"xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx","ts":0}}`

func benchContent(b *testing.B) map[string]any {
	dec := json.NewDecoder(bytes.NewReader([]byte(benchFrame)))
	dec.UseNumber()
	var content map[string]any
	if err := dec.Decode(&content); err != nil {
		b.Fatal(err)
	}
	return content
}

func BenchmarkParseFrame(b *testing.B) {
	frame := []byte(benchFrame)
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := parseFrame(frame); !ok {
			b.Fatal("not parsed")
		}
	}
}

func BenchmarkDecodeMessage(b *testing.B) {
	def, err := buildAny(benchConsumer{})
	if err != nil {
		b.Fatal(err)
	}
	content := benchContent(b)
	b.ReportAllocs()
	for b.Loop() {
		if _, _, issues, err := decodeMessage(def.handlers, content); err != nil || len(issues) > 0 {
			b.Fatal(err, issues)
		}
	}
}

func BenchmarkEncodeFrame(b *testing.B) {
	payload := benchPayload{Data: benchFrame[30:94]}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := encodeFrame("echo_response", payload, stamp{}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEchoRoundTrip(b *testing.B)           { benchRoundTrip(b) }
func BenchmarkEchoRoundTripSequential(b *testing.B) { benchRoundTrip(b, Sequential()) }

func benchRoundTrip(b *testing.B, opts ...Option) {
	engine := New(Config{})
	engine.Handle("/ws/echo", benchConsumer{}, opts...)
	route, params, _ := engine.Lookup("/ws/echo")
	req := &Request{Path: "/ws/echo", Params: params, ClientIP: "127.0.0.1", Header: http.Header{}, Query: url.Values{}}
	ready := make(chan struct{})
	req.OnReady = func() { close(ready) }
	server, client := transport.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		engine.Serve(context.Background(), route, server, req)
	}()
	<-ready
	ctx := context.Background()
	frame := []byte(benchFrame)
	b.ReportAllocs()
	for b.Loop() {
		if err := client.Write(ctx, frame); err != nil {
			b.Fatal(err)
		}
		if _, _, err := client.Read(ctx); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	_ = client.Close(transport.StatusNormalClosure, "")
	<-done
}

func BenchmarkPipeRoundTrip(b *testing.B) {
	server, client := transport.Pipe()
	ctx := context.Background()
	go func() {
		for {
			_, data, err := server.Read(ctx)
			if err != nil {
				return
			}
			_ = server.Write(ctx, data)
		}
	}()
	frame := []byte(benchFrame)
	b.ReportAllocs()
	for b.Loop() {
		_ = client.Write(ctx, frame)
		_, _, _ = client.Read(ctx)
	}
	b.StopTimer()
	_ = client.Close(transport.StatusNormalClosure, "")
}
