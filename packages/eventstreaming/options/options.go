package options

import (
	"context"
	"time"
)

type Options struct {
	BatchSize          uint64
	MaxHandlerRetries  uint64
	MaxParseRetries    uint64
	RetryDelay         time.Duration
	HandlerBaseContext context.Context
	HandlerTimeout     time.Duration
}

type OptionFn func(o *Options)

// Get default options and override with option functions
func New(overrides ...OptionFn) Options {
	o := Options{
		BatchSize:          100,
		MaxHandlerRetries:  3,
		MaxParseRetries:    3,
		RetryDelay:         5 * time.Second,
		HandlerTimeout:     30 * time.Second,
		HandlerBaseContext: context.Background(),
	}

	for _, fn := range overrides {
		fn(&o)
	}

	return o
}

// BatchSize is an Option to set max number of messages delivered at once to a subscriber
// Default: 100
func WithBatchSize(size uint64) OptionFn {
	return func(o *Options) {
		o.BatchSize = size
	}
}

// Retry if subscription handler returns an error
// Duration can be provided to customize retry behavior.
// By default a re delivery will be attempted after (numAttemtps * delay) seconds
// Useful when message processing can fail due to temporary system issues such as a db timeout
// Warning: not recommended when subscription handlers are not idempotent
// Default: 3 attempts over 5 second delay
func WithHandlerRetries(count uint64, delay time.Duration) OptionFn {
	return func(o *Options) {
		o.MaxHandlerRetries = count
		o.RetryDelay = delay
	}
}

// Specify if retry should be done when raw message data failes to parse
// Eg: Invalid JSON data in message:  `{`
// Default: 3 attempts over 5 second delay
func WithParseRetires(count uint64, delay time.Duration) OptionFn {
	return func(o *Options) {
		o.MaxParseRetries = count
		o.RetryDelay = delay
	}
}

// Provides the base context passed to the subscription handler
// Default: nil
func WithContext(ctx context.Context) OptionFn {
	return func(o *Options) {
		o.HandlerBaseContext = ctx
	}
}

// If a message is not processed within this duration, it may will be re delivered
// Default: 30s
func WithTimeout(d time.Duration) OptionFn {
	return func(o *Options) {
		o.HandlerTimeout = d
	}
}
