// Package events provides Webull OpenAPI trade event push (order, position
// and option events). Two transports are available:
//
//   - GRPCClient, a gRPC server-streaming subscription (NewGRPCClient);
//   - SSEClient, a Server-Sent Events subscription (NewSSEClient).
//
// An app key can hold only one active trade-event subscription across the two
// transports.
package events
