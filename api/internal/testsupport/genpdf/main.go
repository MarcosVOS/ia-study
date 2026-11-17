// Command genpdf writes a PDF of text pages, for the DEV proofs that need one at the
// page limit of RNF-07 (item 0011). The same generator the Go tests use builds it, so
// what the DEV stack processes is what the tests processed.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

func main() {
	pages := flag.Int("pages", 1, "how many pages the PDF has")
	out := flag.String("out", "", "where to write it")
	flag.Parse()
	if *out == "" || *pages < 1 {
		fmt.Fprintln(os.Stderr, "usage: genpdf -pages N -out FILE")
		os.Exit(2)
	}
	texts := make([]string, *pages)
	for i := range texts {
		texts[i] = fmt.Sprintf("Pagina %d: qualidade de software, metricas e criterios de aceite da aula", i+1)
	}
	if err := os.WriteFile(*out, testsupport.PDF(texts...), 0o600); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
