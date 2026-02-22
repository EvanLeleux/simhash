package simhash

import (
	"encoding/binary"
	"testing"
)

func TestHamming64(t *testing.T) {
	a := uint64(0x0F0F0F0F0F0F0F0F)
	b := uint64(0xF0F0F0F0F0F0F0F0)
	if got := Hamming64(a, b); got != 64 {
		t.Fatalf("expected 64, got %d", got)
	}
	if got := Hamming64(a, a); got != 0 {
		t.Fatalf("expected 0, got %d", got)
	}
}

func TestDeterminism(t *testing.T) {
	html := []byte(`<html><body>Hello world hello world</body></html>`)
	h1, err := FingerprintHTMLText64(html)
	if err != nil {
		t.Fatalf("hash1 error: %v", err)
	}
	h2, err := FingerprintHTMLText64(html)
	if err != nil {
		t.Fatalf("hash2 error: %v", err)
	}
	if h1 != h2 {
		t.Fatalf("expected deterministic hash, %016x != %016x", h1, h2)
	}
}

func TestTextIgnoresScriptStyle(t *testing.T) {
	a := []byte(`<html><body>Hello<script>alert(1)</script><style>.x{display:none}</style>world</body></html>`)
	b := []byte(`<html><body>Hello world</body></html>`)
	h1, err := FingerprintHTMLText64(a)
	if err != nil {
		t.Fatalf("hash a: %v", err)
	}
	h2, err := FingerprintHTMLText64(b)
	if err != nil {
		t.Fatalf("hash b: %v", err)
	}
	if h1 != h2 {
		t.Fatalf("expected equal hashes, got %016x vs %016x", h1, h2)
	}
}

func TestDOMIgnoresAttributes(t *testing.T) {
	a := []byte(`<html><body><div id="a" class="x"><form action="/a"><input name="u"></form></div></body></html>`)
	b := []byte(`<html><body><div id="b" class="y"><form action="/b"><input name="v"></form></div></body></html>`)
	h1, err := FingerprintHTMLDOM64(a)
	if err != nil {
		t.Fatalf("hash a: %v", err)
	}
	h2, err := FingerprintHTMLDOM64(b)
	if err != nil {
		t.Fatalf("hash b: %v", err)
	}
	if h1 != h2 {
		t.Fatalf("expected equal hashes, got %016x vs %016x", h1, h2)
	}
}

func TestFingerprintTokens64(t *testing.T) {
	stream := func(sink func([]byte)) error {
		sink([]byte("alpha"))
		sink([]byte("beta"))
		return nil
	}
	h1, err := FingerprintTokens64(stream)
	if err != nil {
		t.Fatalf("hash1 error: %v", err)
	}
	h2, err := FingerprintTokens64(stream)
	if err != nil {
		t.Fatalf("hash2 error: %v", err)
	}
	if h1 != h2 {
		t.Fatalf("expected equal hashes, got %016x vs %016x", h1, h2)
	}
}

func TestHasher64AddStringToken(t *testing.T) {
	h := NewHasher64(WithHashFunc(func(b []byte) uint64 {
		if len(b) >= 8 {
			return binary.LittleEndian.Uint64(b[:8])
		}
		var x [8]byte
		copy(x[:], b)
		return binary.LittleEndian.Uint64(x[:])
	}))
	h.AddStringToken("aaaaaaaa", 1)
	if got := h.Sum64(); got == 0 {
		t.Fatalf("expected non-zero sum")
	}
	h.Reset()
	if got := h.Sum64(); got != 0 {
		t.Fatalf("expected reset to zero, got %016x", got)
	}
}
