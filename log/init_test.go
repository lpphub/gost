package log

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/rs/zerolog"
)

func TestCtxInfo(t *testing.T) {
	var buf bytes.Buffer
	Init(WithLevel(zerolog.DebugLevel), WithWriter(&buf))

	t.Run("no fields returns global logger", func(t *testing.T) {
		buf.Reset()
		Ctx(context.Background()).Info().Msg("no fields")
		if !strings.Contains(buf.String(), "no fields") {
			t.Error("expected log output")
		}
	})
}
