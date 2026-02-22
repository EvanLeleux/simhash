package simhash

import (
	"bytes"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
)

func TokenizeHTMLText(src []byte, sink func(tok []byte)) error {
	return tokenizeHTMLTextWithConfig(src, defaultConfig(), sink)
}

func tokenizeHTMLTextWithConfig(src []byte, cfg config, sink func(tok []byte)) error {
	root, err := html.Parse(bytes.NewReader(src))
	if err != nil {
		return err
	}

	t := &textTokenizer{
		cfg:  cfg,
		sink: sink,
	}
	t.walk(root, false)
	return nil
}

type textTokenizer struct {
	cfg       config
	sink      func(tok []byte)
	tokenBuf  []byte
	processed int
	stop      bool
}

func (t *textTokenizer) walk(n *html.Node, hidden bool) {
	if n == nil || t.stop {
		return
	}

	nextHidden := hidden
	if n.Type == html.ElementNode {
		tag := normalizeTag(n.Data, true)
		if tag == "script" || tag == "style" {
			return
		}
		if t.cfg.ignoreHidden && hasHiddenStyleOrAttr(n) {
			nextHidden = true
		}
	}

	if n.Type == html.TextNode && !nextHidden {
		t.emitText(n.Data)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		t.walk(c, nextHidden)
		if t.stop {
			return
		}
	}
}

func (t *textTokenizer) emitText(s string) {
	for i := 0; i < len(s); {
		if t.cfg.maxTextBytes > 0 && t.processed >= t.cfg.maxTextBytes {
			t.flushToken()
			t.stop = true
			return
		}

		r, size := utf8.DecodeRuneInString(s[i:])
		if size <= 0 {
			size = 1
		}

		if t.cfg.maxTextBytes > 0 && t.processed+size > t.cfg.maxTextBytes {
			t.flushToken()
			t.stop = true
			return
		}
		t.processed += size
		i += size

		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			t.tokenBuf = utf8.AppendRune(t.tokenBuf, unicode.ToLower(r))
			continue
		}
		t.flushToken()
	}
	t.flushToken()
}

func (t *textTokenizer) flushToken() {
	if len(t.tokenBuf) == 0 {
		return
	}
	t.sink(t.tokenBuf)
	t.tokenBuf = t.tokenBuf[:0]
}

func hasHiddenStyleOrAttr(n *html.Node) bool {
	for _, a := range n.Attr {
		key := normalizeTag(a.Key, true)
		if key == "hidden" {
			return true
		}
		if key != "style" {
			continue
		}
		v := strings.ToLower(a.Val)
		v = strings.ReplaceAll(v, " ", "")
		v = strings.ReplaceAll(v, "\t", "")
		v = strings.ReplaceAll(v, "\n", "")
		if strings.Contains(v, "display:none") || strings.Contains(v, "visibility:hidden") {
			return true
		}
	}
	return false
}
