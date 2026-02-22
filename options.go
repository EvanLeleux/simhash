package simhash

import "github.com/cespare/xxhash/v2"

type HashFunc64 func([]byte) uint64

type WeightFunc func([]byte) int16

type config struct {
	hash          HashFunc64
	weight        WeightFunc
	maxTextBytes  int
	domMaxDepth   int
	ignoreHidden  bool
	lowercaseTags bool
	domFormOnly   bool
}

type Option func(*config)

func defaultConfig() config {
	return config{
		hash:          xxhash.Sum64,
		weight:        func([]byte) int16 { return 1 },
		maxTextBytes:  0,
		domMaxDepth:   8,
		ignoreHidden:  true,
		lowercaseTags: true,
		domFormOnly:   false,
	}
}

func applyOptions(opts ...Option) config {
	cfg := defaultConfig()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if cfg.hash == nil {
		cfg.hash = xxhash.Sum64
	}
	if cfg.weight == nil {
		cfg.weight = func([]byte) int16 { return 1 }
	}
	return cfg
}

func WithHashFunc(fn HashFunc64) Option {
	return func(c *config) {
		c.hash = fn
	}
}

func WithWeightFunc(fn WeightFunc) Option {
	return func(c *config) {
		c.weight = fn
	}
}

// A value <= 0 means unlimited.
func WithMaxTextBytes(n int) Option {
	return func(c *config) {
		c.maxTextBytes = n
	}
}

// A value <= 0 means unlimited.
func WithDOMMaxDepth(depth int) Option {
	return func(c *config) {
		c.domMaxDepth = depth
	}
}

func WithIgnoreHidden(enabled bool) Option {
	return func(c *config) {
		c.ignoreHidden = enabled
	}
}

func WithLowercaseTags(enabled bool) Option {
	return func(c *config) {
		c.lowercaseTags = enabled
	}
}

func WithDOMFormOnly(enabled bool) Option {
	return func(c *config) {
		c.domFormOnly = enabled
	}
}
