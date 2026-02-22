/*
Package simhash provides fast 64-bit SimHash for text and HTML structure.

Quick example:

	h1, _ := FingerprintHTMLText64([]byte(`<html><body>Hello world</body></html>`))
	h2, _ := FingerprintHTMLText64([]byte(`<html><body>Hello brave world</body></html>`))
	d := Hamming64(h1, h2)
	s := Similarity64(h1, h2)
	_, _ = d, s

For HTML inputs, use:
  - FingerprintHTMLText64 for visible text similarity.
  - FingerprintHTMLDOM64 for structure similarity.
*/
package simhash
