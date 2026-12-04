package obs

import (
	"context"
	"testing"
)

// 没 Init 过就 Shutdown 不应该 panic（进程提前退出、测试环境都会遇到）。
func TestShutdownWithoutInit(t *testing.T) {
	if err := Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() error = %v, want nil", err)
	}
}

// Init 之后日志可用，重复 Shutdown 不 panic。
func TestInitAndShutdown(t *testing.T) {
	if err := Init(Config{Service: "gost-test", SpanID: true}); err != nil {
		t.Fatalf("Init() error = %v", err)
	}
	ctx, span := Start(context.Background(), "op")
	span.End()
	if ctx == nil {
		t.Fatal("Start() returned nil ctx")
	}
	_ = Shutdown(context.Background())
	_ = Shutdown(context.Background())
}
