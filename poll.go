package xai

import "time"

const (
	defaultPollTimeout  = 10 * time.Minute
	defaultPollInterval = time.Second
)

type PollOption interface {
	applyPoll(*pollConfig) error
}

type pollConfig struct {
	timeout  time.Duration
	interval time.Duration
}

type pollOptionFunc func(*pollConfig) error

func (f pollOptionFunc) applyPoll(cfg *pollConfig) error {
	return f(cfg)
}

func WithPollTimeout(timeout time.Duration) PollOption {
	return pollOptionFunc(func(cfg *pollConfig) error {
		cfg.timeout = timeout
		return nil
	})
}

func WithPollInterval(interval time.Duration) PollOption {
	return pollOptionFunc(func(cfg *pollConfig) error {
		cfg.interval = interval
		return nil
	})
}

func newPollConfig(options ...PollOption) (pollConfig, error) {
	cfg := pollConfig{
		timeout:  defaultPollTimeout,
		interval: defaultPollInterval,
	}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option.applyPoll(&cfg); err != nil {
			return pollConfig{}, err
		}
	}
	return cfg, nil
}
