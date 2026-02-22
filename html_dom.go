package simhash

import (
	"bytes"
	"strings"

	"golang.org/x/net/html"
)

func TokenizeHTMLDOM(src []byte, sink func(tok []byte)) error {
	return tokenizeHTMLDOMWithConfig(src, defaultConfig(), sink)
}

func tokenizeHTMLDOMWithConfig(src []byte, cfg config, sink func(tok []byte)) error {
	root, err := html.Parse(bytes.NewReader(src))
	if err != nil {
		return err
	}

	t := &domTokenizer{
		cfg:  cfg,
		sink: sink,
	}
	t.walk(root)
	return nil
}

type domTokenizer struct {
	cfg   config
	sink  func([]byte)
	stack []string
	buf   []byte
}

func (t *domTokenizer) walk(n *html.Node) {
	if n == nil {
		return
	}
	if n.Type == html.ElementNode {
		tag := normalizeTag(n.Data, t.cfg.lowercaseTags)
		t.stack = append(t.stack, tag)
		depth := len(t.stack)
		withinDepth := t.cfg.domMaxDepth <= 0 || depth <= t.cfg.domMaxDepth
		if withinDepth && t.shouldEmit(tag) {
			t.emitPath()
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			t.walk(c)
		}
		t.stack = t.stack[:len(t.stack)-1]
		return
	}

	for c := n.FirstChild; c != nil; c = c.NextSibling {
		t.walk(c)
	}
}

func (t *domTokenizer) shouldEmit(tag string) bool {
	if !t.cfg.domFormOnly {
		return true
	}
	switch tag {
	case "form", "input", "button", "label", "select", "textarea", "option":
		return true
	default:
		return false
	}
}

func (t *domTokenizer) emitPath() {
	t.buf = t.buf[:0]
	for i, seg := range t.stack {
		if i > 0 {
			t.buf = append(t.buf, '/')
		}
		t.buf = append(t.buf, seg...)
	}
	t.sink(t.buf)
}

func normalizeTag(s string, lower bool) string {
	if lower {
		return strings.ToLower(s)
	}
	return s
}
