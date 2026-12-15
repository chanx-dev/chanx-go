package inmemory_test

import (
	"context"
	"sync"
	"testing"

	"go.chanx.dev/layers/v201"
	"go.chanx.dev/layers/v201/inmemory"
)

func BenchmarkGroupSend(b *testing.B) {
	const members = 500
	ctx := context.Background()
	l := inmemory.New()
	var received sync.WaitGroup
	for range members {
		ch, _ := l.NewChannel(ctx, "specific.")
		_ = l.GroupAdd(ctx, "g", ch)
		go func() {
			for {
				if _, err := l.Receive(ctx, ch); err != nil {
					return
				}
				received.Done()
			}
		}()
	}
	msg := layers.Message{"type": "chanx.group", "message": map[string]any{
		"action": "broadcast_event", "payload": map[string]any{"data": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", "ts": 1.5},
	}}
	b.ReportAllocs()
	for b.Loop() {
		received.Add(members)
		if err := l.GroupSend(ctx, "g", msg); err != nil {
			b.Fatal(err)
		}
		received.Wait()
	}
	b.StopTimer()
	_ = l.Close()
}
