package xai

import (
	"fmt"
	"os"
	"time"

	"google.golang.org/grpc"
)

const (
	defaultAPIHost           = "api.x.ai"
	defaultManagementAPIHost = "management-api.x.ai"
	defaultTimeout           = 27 * time.Minute
	defaultMessageBytes      = 20 * (1 << 20)
)

const defaultServiceConfig = `{"methodConfig":[{"name":[{}],"retryPolicy":{"maxAttempts": 5,"initialBackoff":"0.1s","maxBackoff":"1s","backoffMultiplier":2,"retryableStatusCodes":["UNAVAILABLE"]}}]}`

type Option func(*clientConfig) error

type clientConfig struct {
	apiKey           string
	managementAPIKey string

	apiHost           string
	managementAPIHost string

	metadata []metadataPair
	timeout  time.Duration
	insecure bool

	maxSendMessageBytes    int
	maxReceiveMessageBytes int
	serviceConfig          string
	dialOptions            []grpc.DialOption
}

type metadataPair struct {
	key   string
	value string
}

func defaultClientConfig() clientConfig {
	return clientConfig{
		apiHost:                defaultAPIHost,
		managementAPIHost:      defaultManagementAPIHost,
		timeout:                defaultTimeout,
		maxSendMessageBytes:    defaultMessageBytes,
		maxReceiveMessageBytes: defaultMessageBytes,
		serviceConfig:          defaultServiceConfig,
	}
}

func resolveConfig(options []Option) (clientConfig, error) {
	cfg := defaultClientConfig()
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option(&cfg); err != nil {
			return clientConfig{}, err
		}
	}
	if cfg.apiKey == "" {
		cfg.apiKey = os.Getenv("XAI_API_KEY")
	}
	if cfg.managementAPIKey == "" {
		cfg.managementAPIKey = os.Getenv("XAI_MANAGEMENT_KEY")
	}
	if cfg.apiKey == "" {
		return clientConfig{}, fmt.Errorf("%w: set XAI_API_KEY or use WithAPIKey", ErrAPIKeyRequired)
	}
	return cfg, nil
}

func WithAPIKey(apiKey string) Option {
	return func(cfg *clientConfig) error {
		cfg.apiKey = apiKey
		return nil
	}
}

func WithManagementAPIKey(apiKey string) Option {
	return func(cfg *clientConfig) error {
		cfg.managementAPIKey = apiKey
		return nil
	}
}

func WithHost(host string) Option {
	return func(cfg *clientConfig) error {
		if host == "" {
			return fmt.Errorf("%w: empty API host", ErrInvalidOption)
		}
		cfg.apiHost = host
		return nil
	}
}

func WithManagementHost(host string) Option {
	return func(cfg *clientConfig) error {
		if host == "" {
			return fmt.Errorf("%w: empty management API host", ErrInvalidOption)
		}
		cfg.managementAPIHost = host
		return nil
	}
}

func WithMetadata(key, value string) Option {
	return func(cfg *clientConfig) error {
		if key == "" {
			return fmt.Errorf("%w: empty metadata key", ErrInvalidOption)
		}
		cfg.metadata = append(cfg.metadata, metadataPair{key: key, value: value})
		return nil
	}
}

func WithTimeout(timeout time.Duration) Option {
	return func(cfg *clientConfig) error {
		if timeout <= 0 {
			return fmt.Errorf("%w: timeout must be positive", ErrInvalidOption)
		}
		cfg.timeout = timeout
		return nil
	}
}

func WithInsecure() Option {
	return func(cfg *clientConfig) error {
		cfg.insecure = true
		return nil
	}
}

func WithDialOption(option grpc.DialOption) Option {
	return func(cfg *clientConfig) error {
		cfg.dialOptions = append(cfg.dialOptions, option)
		return nil
	}
}
