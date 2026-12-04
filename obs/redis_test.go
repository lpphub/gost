package obs

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/lpphub/gost/log"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

// 默认级别（warn）下正常命令不打日志：CmdString 的格式化也不该执行。
func TestRedisLoggerSkipsFastCommandAtWarnLevel(t *testing.T) {
	var buf bytes.Buffer
	log.Init(log.WithWriter(&buf))

	l := NewRedisLogger(RedisConfig{SlowThreshold: time.Second, Level: zerolog.WarnLevel})
	err := l.ProcessHook(func(context.Context, redis.Cmder) error { return nil })(context.Background(), redis.NewStringCmd(context.Background(), "GET", "k"))

	if err != nil {
		t.Fatalf("hook error = %v", err)
	}
	if buf.Len() != 0 {
		t.Errorf("want no log for fast command, got: %s", buf.String())
	}
}

// 慢命令按 warn 记一条，带 cmd 与 cost_ms。
func TestRedisLoggerLogsSlowCommand(t *testing.T) {
	var buf bytes.Buffer
	log.Init(log.WithWriter(&buf))

	l := NewRedisLogger(RedisConfig{SlowThreshold: time.Nanosecond, Level: zerolog.WarnLevel})
	hook := l.ProcessHook(func(context.Context, redis.Cmder) error {
		time.Sleep(time.Millisecond)
		return nil
	})
	if err := hook(context.Background(), redis.NewStringCmd(context.Background(), "GET", "k")); err != nil {
		t.Fatalf("hook error = %v", err)
	}

	out := buf.String()
	for _, want := range []string{"redis slow", `"cmd":"GET k"`, `"cost_ms":`} {
		if !strings.Contains(out, want) {
			t.Errorf("log missing %q: %s", want, out)
		}
	}
}

// 出错按 error 记，并带 error 字段。
func TestRedisLoggerLogsError(t *testing.T) {
	var buf bytes.Buffer
	log.Init(log.WithWriter(&buf))

	l := NewRedisLogger(RedisConfig{Level: zerolog.WarnLevel})
	hook := l.ProcessHook(func(context.Context, redis.Cmder) error { return errors.New("boom") })
	_ = hook(context.Background(), redis.NewStringCmd(context.Background(), "GET", "k"))

	out := buf.String()
	if !strings.Contains(out, "redis error") || !strings.Contains(out, `"error":"boom"`) {
		t.Errorf("want error log with err field, got: %s", out)
	}
}
