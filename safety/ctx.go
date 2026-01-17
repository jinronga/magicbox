package safety

import (
	"context"
	"time"

	"github.com/aide-family/magicbox/strutil"
)

// traceIDKey 用于在 context 中存储链路追踪ID的 key 类型
type traceIDKey struct{}

// getTraceIDKey 返回链路追踪ID的 context key
func getTraceIDKey() traceIDKey {
	return traceIDKey{}
}

type valueOnlyContext struct{ context.Context }

func (valueOnlyContext) Deadline() (deadline time.Time, ok bool) { return }
func (valueOnlyContext) Done() <-chan struct{}                   { return nil }
func (valueOnlyContext) Err() error                              { return nil }

func CopyValueCtx(ctx context.Context) context.Context {
	// 检查是否已有链路追踪ID
	traceKey := getTraceIDKey()
	traceID, ok := ctx.Value(traceKey).(string)
	
	// 如果没有链路追踪ID或类型不匹配，生成一个
	if !ok || traceID == "" {
		traceID = strutil.RandomID()
		ctx = context.WithValue(ctx, traceKey, traceID)
	}
	
	return valueOnlyContext{ctx}
}
