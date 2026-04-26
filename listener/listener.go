package listener

import (
	"log/slog"

	"github.com/df-mc/dragonfly/server/player"
)

type ListenerHandler struct {
	player.NopHandler
	Threshold ThresholdConfig
}

func (l ListenerHandler) HandleChat(ctx *player.Context, msg *string) {
	result, err := DetectToxify(*msg)
	if err != nil {
		slog.Error("Failed to check toxicity", "error", err, "text", *msg)
		return
	}

	category, _, _, blocked := l.Threshold.TriggerCategory(result)
	if !blocked {
		return
	}

	ctx.Cancel()
	if p := ctx.Val(); p != nil {
		p.Messagef("BadWord detected: %s. Please repharse your word", category)
	}
}
