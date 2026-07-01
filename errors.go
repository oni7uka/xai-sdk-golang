package xai

import "errors"

var (
	ErrAPIKeyRequired        = errors.New("xai: API key required")
	ErrManagementKeyRequired = errors.New("xai: management API key required")
	ErrInvalidOption         = errors.New("xai: invalid option")
	ErrPollingExpired        = errors.New("xai: polling expired")
	ErrVideoGenerationFailed = errors.New("xai: video generation failed")
)
