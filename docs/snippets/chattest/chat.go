// Package chattest holds the examples of the Testing guide.
package chattest

import chanx "go.chanx.dev/v201"

type ChatPayload struct {
	Message string `json:"message"`
}

type ChatMessage struct {
	chanx.BaseMessage `action:"chat"`
	Payload           ChatPayload `json:"payload"`
}

type ChatNotification struct {
	chanx.BaseMessage `action:"chat_notification"`
	Payload           ChatPayload `json:"payload"`
}

type MessagePosted struct {
	chanx.BaseMessage `action:"message_posted"`
	Payload           ChatPayload `json:"payload"`
}

type ChatConsumer struct{}

func (ChatConsumer) Groups(c *chanx.Conn) []string { return []string{"room." + c.Param("room")} }

// HandleChat tells other services through an event, then broadcasts to the room: a
// client that sees the notification knows the event is out.
func (ChatConsumer) HandleChat(ctx *chanx.Context, m ChatMessage) error {
	if err := ctx.Publisher().BroadcastEvent(ctx, MessagePosted{Payload: m.Payload}, "audit"); err != nil {
		return err
	}
	return ctx.Broadcast(ChatNotification{Payload: m.Payload})
}

func (ChatConsumer) Operations() map[string]chanx.Operation {
	return map[string]chanx.Operation{"HandleChat": {Replies: []chanx.Message{ChatNotification{}}}}
}

func (ChatConsumer) HandlePing(ctx *chanx.Context, _ chanx.PingMessage) (chanx.PongMessage, error) {
	return chanx.PongMessage{}, nil
}

func NewEngine(cfg chanx.Config) *chanx.Engine {
	e := chanx.New(cfg)
	e.Handle("/ws/chat/{room}", ChatConsumer{})
	return e
}
