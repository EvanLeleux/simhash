package simhash

// The token memory may be reused by the producer after sink returns.
type TokenStream func(sink func(tok []byte)) error

type Hasher64 struct {
	acc    [64]int16
	hash   HashFunc64
	weight WeightFunc
}

func NewHasher64(opts ...Option) *Hasher64 {
	cfg := applyOptions(opts...)
	return &Hasher64{
		hash:   cfg.hash,
		weight: cfg.weight,
	}
}

func newHasher64WithConfig(cfg config) *Hasher64 {
	return &Hasher64{
		hash:   cfg.hash,
		weight: cfg.weight,
	}
}

func (h *Hasher64) AddToken(tok []byte, weight int16) {
	if weight == 0 {
		return
	}
	v := h.hash(tok)
	for i := 0; i < 64; i++ {
		bit := int16((v >> uint(i)) & 1)
		sign := bit*2 - 1
		h.acc[i] += sign * weight
	}
}

func (h *Hasher64) AddStringToken(tok string, weight int16) {
	h.AddToken([]byte(tok), weight)
}

func (h *Hasher64) Sum64() uint64 {
	var out uint64
	for i := 0; i < 64; i++ {
		if h.acc[i] > 0 {
			out |= 1 << uint(i)
		}
	}
	return out
}

func (h *Hasher64) Reset() {
	h.acc = [64]int16{}
}

func FingerprintTokens64(tokens TokenStream, opts ...Option) (uint64, error) {
	cfg := applyOptions(opts...)
	h := newHasher64WithConfig(cfg)
	err := tokens(func(tok []byte) {
		h.AddToken(tok, h.weight(tok))
	})
	if err != nil {
		return 0, err
	}
	return h.Sum64(), nil
}

func FingerprintHTMLText64(html []byte, opts ...Option) (uint64, error) {
	cfg := applyOptions(opts...)
	h := newHasher64WithConfig(cfg)
	err := tokenizeHTMLTextWithConfig(html, cfg, func(tok []byte) {
		h.AddToken(tok, h.weight(tok))
	})
	if err != nil {
		return 0, err
	}
	return h.Sum64(), nil
}

func FingerprintHTMLDOM64(html []byte, opts ...Option) (uint64, error) {
	cfg := applyOptions(opts...)
	h := newHasher64WithConfig(cfg)
	err := tokenizeHTMLDOMWithConfig(html, cfg, func(tok []byte) {
		h.AddToken(tok, h.weight(tok))
	})
	if err != nil {
		return 0, err
	}
	return h.Sum64(), nil
}
