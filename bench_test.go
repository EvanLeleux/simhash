package simhash

import "testing"

var mediumHTML = []byte(`
<!doctype html>
<html>
<head>
  <title>Example</title>
  <style>.hide{display:none}</style>
  <script>console.log("ignore me")</script>
</head>
<body>
  <header><h1>Acme Product</h1></header>
  <main>
    <article>
      <p>Fast onboarding for teams with secure defaults and clear workflows.</p>
      <p>Build once, deploy anywhere, and monitor outcomes continuously.</p>
      <form action="/signup">
        <label>Email</label>
        <input type="email" name="email"/>
        <button>Start trial</button>
      </form>
    </article>
    <aside class="hide">hidden text</aside>
  </main>
</body>
</html>
`)

func BenchmarkFingerprintHTMLText64(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, err := FingerprintHTMLText64(mediumHTML)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFingerprintHTMLDOM64(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, err := FingerprintHTMLDOM64(mediumHTML)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkHasher64AddToken(b *testing.B) {
	h := NewHasher64()
	tok := []byte("onboarding")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.AddToken(tok, 1)
	}
	_ = h.Sum64()
}
