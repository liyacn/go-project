package handler

import (
	"encoding/json/v2"
	"time"

	"project/model/queue"
	"project/pkg/core"
	"project/pkg/logger"

	"github.com/nsqio/go-nsq"
)

func (h *Handler) Example1(ctx *core.Context) {
	l := logger.FromContext(ctx)
	count, err := h.service.ExampleLLen(ctx)
	if err != nil {
		l.Error("service.ExampleLLen error", err)
		return
	}
	if count > 1000 {
		l.Warn("service.ExampleLLen long", count)
	}
}

func (h *Handler) Example2(ctx *core.Context) {
	l := logger.FromContext(ctx)
	b, err := h.service.ExampleRPop(ctx)
	if err != nil {
		l.Error("service.ExampleRPop error", err)
		time.Sleep(3 * time.Second)
		return
	}
	if len(b) == 0 {
		time.Sleep(2 * time.Second)
		return
	}
	// ... more logic
}

func (h *Handler) ExampleNSQ(ctx *core.Context, msg *nsq.Message) error {
	var data queue.Example
	_ = json.Unmarshal(msg.Body, &data)
	ctx.Set("v2", data.Openid)
	l := logger.FromContext(ctx)
	// ... some logic with data, such as media-check, upload to cdn ...
	l.Info("finish task", &data)
	return nil
}
