package raw

import (
	"context"
	"sync/atomic"
)

var lastContextId atomic.Int64

type CancelableContext struct {
	Id     int64
	Cancel context.CancelFunc
}

func (ctx *CancelableContext) GenerateId() {
	ctx.Id = lastContextId.Add(1)
}
