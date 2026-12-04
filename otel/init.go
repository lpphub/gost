package otel

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	metricsdk "go.opentelemetry.io/otel/sdk/metric"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
)

type providers struct {
	tracer *tracesdk.TracerProvider
	meter  *metricsdk.MeterProvider
	once   sync.Once
}

// newProviders 是「按环境变量解析 + 构建」的 seam：Init 与测试共用。
func newProviders(ctx context.Context, service string) (*providers, error) {
	pl, err := resolve(settingsFrom(service), defaultRegistries)
	if err != nil {
		return nil, err
	}
	return pl.build(ctx)
}

func (p *providers) shutdown(ctx context.Context) error {
	if p == nil {
		return nil
	}
	var errs []error
	p.once.Do(func() {
		errs = append(errs, p.tracer.Shutdown(ctx))
		if p.meter != nil {
			errs = append(errs, p.meter.Shutdown(ctx))
		}
	})
	return errors.Join(errs...)
}

var installed *providers

// Init 构建 provider 并安装为 otel 进程级全局（含 W3C tracecontext/baggage 传播器）。
func Init(service string) error {
	p, err := newProviders(context.Background(), service)
	if err != nil {
		return err
	}

	otel.SetTracerProvider(p.tracer)
	if p.meter != nil { // 不设时 otel 的全局 meter 本来就是 noop
		otel.SetMeterProvider(p.meter)
	}
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	installed = p
	return nil
}

// MustInit 是 Init 的 panic 版本：配置错误属于启动期编码错误，早炸早发现。
func MustInit(service string) {
	if err := Init(service); err != nil {
		panic(fmt.Errorf("otel: init failed: %w", err))
	}
}

// Shutdown 关闭 Init 安装的 provider，幂等，未 Init 时返回 nil。
func Shutdown(ctx context.Context) error {
	p := installed
	installed = nil
	return p.shutdown(ctx)
}
