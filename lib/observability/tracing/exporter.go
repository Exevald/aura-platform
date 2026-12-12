package tracing

import (
	"context"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	collect "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	common "go.opentelemetry.io/proto/otlp/common/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/grpc"
)

type exporter struct {
	client collect.TraceServiceClient
}

func newExporter(conn *grpc.ClientConn) *exporter {
	return &exporter{client: collect.NewTraceServiceClient(conn)}
}

func (e *exporter) ExportSpans(ctx context.Context, spans []sdktrace.ReadOnlySpan) error {
	if len(spans) == 0 {
		return nil
	}
	groups := make(map[string]*tracepb.ResourceSpans)
	for _, span := range spans {
		res := span.Resource()
		key := res.Encoded(attribute.DefaultEncoder())
		group := groups[key]
		if group == nil {
			group = &tracepb.ResourceSpans{
				Resource: &resourcepb.Resource{
					Attributes: attributes(res.Attributes())},
				ScopeSpans: []*tracepb.ScopeSpans{{}},
			}
			groups[key] = group
		}
		spanContext := span.SpanContext()
		parent := span.Parent()
		traceID, spanID := spanContext.TraceID(), spanContext.SpanID()
		item := &tracepb.Span{
			TraceId:           traceID[:],
			SpanId:            spanID[:],
			Name:              span.Name(),
			Kind:              spanKind(span.SpanKind()),
			StartTimeUnixNano: uint64(span.StartTime().UnixNano()),
			EndTimeUnixNano:   uint64(span.EndTime().UnixNano()),
			Attributes:        attributes(span.Attributes()),
		}

		if parent.IsValid() {
			parentID := parent.SpanID()
			item.ParentSpanId = parentID[:]
		}
		if status := span.Status(); status.Code != codes.Unset {
			code := tracepb.Status_STATUS_CODE_OK
			if status.Code == codes.Error {
				code = tracepb.Status_STATUS_CODE_ERROR
			}
			item.Status = &tracepb.Status{Code: code, Message: status.Description}
		}
		for _, event := range span.Events() {
			item.Events = append(
				item.Events,
				&tracepb.Span_Event{
					Name:         event.Name,
					TimeUnixNano: uint64(event.Time.UnixNano()),
					Attributes:   attributes(event.Attributes),
				},
			)
		}
		group.ScopeSpans[0].Spans = append(group.ScopeSpans[0].Spans, item)
	}
	request := &collect.ExportTraceServiceRequest{}
	for _, group := range groups {
		request.ResourceSpans = append(request.ResourceSpans, group)
	}
	callCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := e.client.Export(callCtx, request)
	return err
}

func (e *exporter) Shutdown(context.Context) error {
	return nil
}

func spanKind(kind trace.SpanKind) tracepb.Span_SpanKind {
	switch kind {
	case trace.SpanKindInternal:
		return tracepb.Span_SPAN_KIND_INTERNAL
	case trace.SpanKindServer:
		return tracepb.Span_SPAN_KIND_SERVER
	case trace.SpanKindClient:
		return tracepb.Span_SPAN_KIND_CLIENT
	case trace.SpanKindProducer:
		return tracepb.Span_SPAN_KIND_PRODUCER
	case trace.SpanKindConsumer:
		return tracepb.Span_SPAN_KIND_CONSUMER
	default:
		return tracepb.Span_SPAN_KIND_UNSPECIFIED
	}
}

func attributes(values []attribute.KeyValue) []*common.KeyValue {
	result := make([]*common.KeyValue, 0, len(values))
	for _, value := range values {
		var anyValue *common.AnyValue
		switch value.Value.Type() {
		case attribute.BOOL:
			anyValue = &common.AnyValue{Value: &common.AnyValue_BoolValue{BoolValue: value.Value.AsBool()}}
		case attribute.INT64:
			anyValue = &common.AnyValue{Value: &common.AnyValue_IntValue{IntValue: value.Value.AsInt64()}}
		case attribute.FLOAT64:
			anyValue = &common.AnyValue{Value: &common.AnyValue_DoubleValue{DoubleValue: value.Value.AsFloat64()}}
		default:
			anyValue = &common.AnyValue{Value: &common.AnyValue_StringValue{StringValue: value.Value.String()}}
		}
		result = append(result, &common.KeyValue{Key: string(value.Key), Value: anyValue})
	}
	return result
}
