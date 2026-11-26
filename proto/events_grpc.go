// Hand-written gRPC client stub for EventService.Subscribe.
// Uses the standard gRPC proto codec via vtprotobuf-compatible Marshal/Unmarshal.

package proto

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const eventServiceSubscribeMethod = "/grpc.trade.event.EventService/Subscribe"

// EventServiceClient is the client API for EventService.
type EventServiceClient interface {
	Subscribe(ctx context.Context, in *SubscribeRequest, opts ...grpc.CallOption) (EventService_SubscribeClient, error)
}

type eventServiceClient struct {
	cc grpc.ClientConnInterface
}

// NewEventServiceClient creates a new EventService client.
func NewEventServiceClient(cc grpc.ClientConnInterface) EventServiceClient {
	return &eventServiceClient{cc: cc}
}

// Subscribe opens a server-streaming RPC.
func (c *eventServiceClient) Subscribe(ctx context.Context, in *SubscribeRequest, opts ...grpc.CallOption) (EventService_SubscribeClient, error) {
	streamDesc := &grpc.StreamDesc{
		StreamName:    "Subscribe",
		ServerStreams: true,
	}
	// Use our custom codec that knows how to marshal/unmarshal our types.
	callOpts := append([]grpc.CallOption{grpc.ForceCodecV2(Codec())}, opts...)
	stream, err := c.cc.NewStream(ctx, streamDesc, eventServiceSubscribeMethod, callOpts...)
	if err != nil {
		return nil, err
	}
	if err := stream.SendMsg(in); err != nil {
		return nil, err
	}
	if err := stream.CloseSend(); err != nil {
		return nil, err
	}
	return &eventServiceSubscribeClient{stream: stream}, nil
}

// EventService_SubscribeClient is the client-side streaming interface.
type EventService_SubscribeClient interface {
	Recv() (*SubscribeResponse, error)
	grpc.ClientStream
}

type eventServiceSubscribeClient struct {
	stream grpc.ClientStream
}

func (x *eventServiceSubscribeClient) Recv() (*SubscribeResponse, error) {
	m := &SubscribeResponse{}
	if err := x.stream.RecvMsg(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (x *eventServiceSubscribeClient) Header() (metadata.MD, error) { return x.stream.Header() }
func (x *eventServiceSubscribeClient) Trailer() metadata.MD         { return x.stream.Trailer() }
func (x *eventServiceSubscribeClient) CloseSend() error             { return x.stream.CloseSend() }
func (x *eventServiceSubscribeClient) Context() context.Context     { return x.stream.Context() }
func (x *eventServiceSubscribeClient) SendMsg(m any) error          { return x.stream.SendMsg(m) }
func (x *eventServiceSubscribeClient) RecvMsg(m any) error          { return x.stream.RecvMsg(m) }
