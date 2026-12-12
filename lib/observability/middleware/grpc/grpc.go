package grpc

import (
	"context"
	"errors"
	"io"
	"sync"
	"time"

	"github.com/distributed-programming-2026/lib/observability/metrics"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
	grpcgo "google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type carrier struct {
	metadata.MD
}

func (c carrier) Get(key string) string {
	values := c.MD.Get(key)
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func (c carrier) Set(key, value string) {
	c.MD.Set(key, value)
}

func (c carrier) Keys() []string {
	keys := make([]string, 0, len(c.MD))
	for key := range c.MD {
		keys = append(keys, key)
	}
	return keys
}

func UnaryServer(ctx context.Context, req any, info *grpcgo.UnaryServerInfo, handler grpcgo.UnaryHandler) (any, error) {
	ctx, span := otel.Tracer("aura/grpc").Start(extract(ctx), info.FullMethod, trace.WithSpanKind(trace.SpanKindServer))
	defer span.End()
	return metrics.UnaryServerInterceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
		result, err := handler(ctx, req)
		if err != nil {
			span.RecordError(err)
		}
		return result, err
	})
}

func StreamServer(srv any, stream grpcgo.ServerStream, info *grpcgo.StreamServerInfo, handler grpcgo.StreamHandler) error {
	ctx, span := otel.Tracer("aura/grpc").Start(
		extract(stream.Context()),
		info.FullMethod,
		trace.WithSpanKind(trace.SpanKindServer))
	defer span.End()
	err := metrics.StreamServerInterceptor(srv, serverStream{stream, ctx}, info, handler)
	if err != nil {
		span.RecordError(err)
	}
	return err
}

type serverStream struct {
	grpcgo.ServerStream
	ctx context.Context
}

func (s serverStream) Context() context.Context {
	return s.ctx
}

func UnaryClient(
	ctx context.Context,
	method string,
	req,
	reply any,
	conn *grpcgo.ClientConn,
	invoker grpcgo.UnaryInvoker,
	opts ...grpcgo.CallOption,
) error {
	start := time.Now()
	ctx, span := otel.Tracer("aura/grpc").Start(ctx, method, trace.WithSpanKind(trace.SpanKindClient))
	defer span.End()
	err := invoker(inject(ctx), method, req, reply, conn, opts...)
	if err != nil {
		span.RecordError(err)
	}
	metrics.RecordGRPCClient(conn.Target(), method, status.Code(err).String(), time.Since(start))
	return err
}

func StreamClient(
	ctx context.Context,
	desc *grpcgo.StreamDesc,
	conn *grpcgo.ClientConn,
	method string,
	streamer grpcgo.Streamer,
	opts ...grpcgo.CallOption,
) (grpcgo.ClientStream, error) {
	start := time.Now()
	ctx, span := otel.Tracer("aura/grpc").Start(ctx, method, trace.WithSpanKind(trace.SpanKindClient))
	stream, err := streamer(inject(ctx), desc, conn, method, opts...)
	if err != nil {
		span.RecordError(err)
		span.End()
		metrics.RecordGRPCClient(conn.Target(), method, status.Code(err).String(), time.Since(start))
		return nil, err
	}
	return &clientStream{ClientStream: stream, span: span, target: conn.Target(), method: method, start: start}, nil
}

type clientStream struct {
	grpcgo.ClientStream
	span   trace.Span
	target string
	method string
	start  time.Time
	once   sync.Once
}

func (s *clientStream) finish(err error) {
	s.once.Do(func() {
		if errors.Is(err, io.EOF) {
			err = nil
		}
		if err != nil {
			s.span.RecordError(err)
		}
		metrics.RecordGRPCClient(s.target, s.method, status.Code(err).String(), time.Since(s.start))
		s.span.End()
	})
}

func (s *clientStream) CloseSend() error {
	err := s.ClientStream.CloseSend()
	if err != nil {
		s.finish(err)
	}
	return err
}

func (s *clientStream) RecvMsg(m any) error {
	err := s.ClientStream.RecvMsg(m)
	if err != nil {
		s.finish(err)
	}
	return err
}

func (s *clientStream) SendMsg(m any) error {
	err := s.ClientStream.SendMsg(m)
	if err != nil {
		s.finish(err)
	}
	return err
}

func NewClient(target string, options ...grpcgo.DialOption) (*grpcgo.ClientConn, error) {
	options = append(options, grpcgo.WithChainUnaryInterceptor(UnaryClient), grpcgo.WithChainStreamInterceptor(StreamClient))
	return grpcgo.NewClient(target, options...)
}

func extract(ctx context.Context) context.Context {
	md, _ := metadata.FromIncomingContext(ctx)
	return otel.GetTextMapPropagator().Extract(ctx, carrier{md})
}

func inject(ctx context.Context) context.Context {
	md, _ := metadata.FromOutgoingContext(ctx)
	md = md.Copy()
	otel.GetTextMapPropagator().Inject(ctx, carrier{md})
	return metadata.NewOutgoingContext(ctx, md)
}
