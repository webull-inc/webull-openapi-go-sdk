package streaming

import (
	"context"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// Subscribe subscribes to real-time market data for the given symbols and types.
// Call only after an MQTT connection for the same session ID is established
// (the gateway answers 417 INVALID_SESSION otherwise).
//
// API: POST /market-data/streaming/subscribe (x-version: v3). On production the API
// and quotes hosts both accept the route; on gateways where the endpoints are
// split, only the trading API host does.
// Supported regions: US, HK, JP
func (s *Service) Subscribe(ctx context.Context, req *SubscribeRequest) (*SubscribeResponse, error) {
	if req == nil {
		return nil, &webull.ValidationError{Field: "request", Message: "required"}
	}
	if req.SessionID == "" {
		return nil, &webull.ValidationError{Field: "session_id", Message: "required"}
	}
	if len(req.Symbols) == 0 {
		return nil, &webull.ValidationError{Field: "symbols", Message: "required"}
	}
	if req.Category == "" {
		return nil, &webull.ValidationError{Field: "category", Message: "required"}
	}
	if len(req.SubTypes) == 0 {
		return nil, &webull.ValidationError{Field: "sub_types", Message: "required"}
	}
	var resp SubscribeResponse
	err := s.client.DoPostV(ctx, webull.ModuleAPI, "/market-data/streaming/subscribe", webull.APIVersionV3, req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// Unsubscribe cancels real-time market data subscriptions.
// API: POST /market-data/streaming/unsubscribe
// Supported regions: US, HK, JP
func (s *Service) Unsubscribe(ctx context.Context, req *UnsubscribeRequest) (*SubscribeResponse, error) {
	if req == nil {
		return nil, &webull.ValidationError{Field: "request", Message: "required"}
	}
	if req.SessionID == "" {
		return nil, &webull.ValidationError{Field: "session_id", Message: "required"}
	}
	var resp SubscribeResponse
	err := s.client.DoPostV(ctx, webull.ModuleAPI, "/market-data/streaming/unsubscribe", webull.APIVersionV3, req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
