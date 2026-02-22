package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/evanleleux/simhash"
)

const defaultBase = "https://evanleleux.dev/simhash/page-"

func main() {
	args := os.Args[1:]
	if wantsHelp(args) {
		printUsage()
		return
	}
	if len(args) != 0 && len(args) != 2 {
		printUsage()
		os.Exit(2)
	}
	if len(args) >= 2 {
		if err := comparePair(args[0], args[1]); err != nil {
			must(err)
		}
		return
	}
	if err := compareDefaultPages(); err != nil {
		must(err)
	}
}

func comparePair(srcA, srcB string) error {
	a, err := readPathOrURL(srcA)
	if err != nil {
		return err
	}
	b, err := readPathOrURL(srcB)
	if err != nil {
		return err
	}

	textA, err := simhash.FingerprintHTMLText64(a)
	if err != nil {
		return err
	}
	textB, err := simhash.FingerprintHTMLText64(b)
	if err != nil {
		return err
	}
	domA, err := simhash.FingerprintHTMLDOM64(a)
	if err != nil {
		return err
	}
	domB, err := simhash.FingerprintHTMLDOM64(b)
	if err != nil {
		return err
	}

	fmt.Printf("A: %s\n", srcA)
	fmt.Printf("B: %s\n", srcB)
	fmt.Println("Text SimHash")
	printPair(textA, textB)
	fmt.Println()
	fmt.Println("DOM SimHash")
	printPair(domA, domB)
	return nil
}

func compareDefaultPages() error {
	urls := defaultPageURLs()
	type pageHash struct {
		url  string
		text uint64
		dom  uint64
	}

	pages := make([]pageHash, 0, len(urls))
	for _, u := range urls {
		b, err := readPathOrURL(u)
		if err != nil {
			return err
		}
		text, err := simhash.FingerprintHTMLText64(b)
		if err != nil {
			return err
		}
		dom, err := simhash.FingerprintHTMLDOM64(b)
		if err != nil {
			return err
		}
		pages = append(pages, pageHash{url: u, text: text, dom: dom})
	}

	fmt.Println("Default demo pages: page-01 through page-10")
	fmt.Println()
	for _, p := range pages {
		fmt.Printf("%s\n", p.url)
		fmt.Printf("  Text: 0x%016x\n", p.text)
		fmt.Printf("  DOM:  0x%016x\n", p.dom)
	}

	fmt.Println()
	fmt.Println("Adjacent page comparisons")
	for i := 0; i < len(pages)-1; i++ {
		a := pages[i]
		b := pages[i+1]
		fmt.Printf("%s vs %s\n", a.url, b.url)
		fmt.Printf("  Text: hamming=%d similarity=%.4f\n", simhash.Hamming64(a.text, b.text), simhash.Similarity64(a.text, b.text))
		fmt.Printf("  DOM:  hamming=%d similarity=%.4f\n", simhash.Hamming64(a.dom, b.dom), simhash.Similarity64(a.dom, b.dom))
	}
	return nil
}

func defaultPageURLs() []string {
	out := make([]string, 0, 10)
	for i := 1; i <= 10; i++ {
		n := strconv.Itoa(i)
		if i < 10 {
			n = "0" + n
		}
		out = append(out, defaultBase+n)
	}
	return out
}

func readPathOrURL(src string) ([]byte, error) {
	if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") {
		return fetchURL(src)
	}
	return os.ReadFile(src)
}

func fetchURL(u string) ([]byte, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("GET %s: status %s", u, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

func printPair(a, b uint64) {
	fmt.Printf("  A: 0x%016x\n", a)
	fmt.Printf("  B: 0x%016x\n", b)
	fmt.Printf("  Hamming: %d\n", simhash.Hamming64(a, b))
	fmt.Printf("  Similarity: %.4f\n", simhash.Similarity64(a, b))
}

func must(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func wantsHelp(args []string) bool {
	if len(args) != 1 {
		return false
	}
	switch args[0] {
	case "help", "-h", "--help":
		return true
	default:
		return false
	}
}

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  go run ./cmd/example")
	fmt.Println("    Fetch and compare https://evanleleux.dev/simhash/page-01 .. page-10")
	fmt.Println("  go run ./cmd/example <sourceA> <sourceB>")
	fmt.Println("    Compare two local HTML files or URLs")
	fmt.Println("  go run ./cmd/example help")
}
