package main

import (
	"flag"
	"fmt"
	"html"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/htogta/modoc/libraries/go-modoc"
)

func main() {
	templatePath := flag.String("t", "", "Path to HTML template file")
	outputPath := flag.String("o", "", "Output file (default: name of input file with HTML extension)")
	flag.Parse()

	if flag.NArg() < 1 {
		log.Fatal("usage: mo2html [-t layout.html] [-o output.html] input.mo")
	}

	inputPath := flag.Arg(0)

	inputBytes, err := os.ReadFile(inputPath)
	if err != nil {
		log.Fatal(err)
	}

	doc, err := modoc.Parse(string(inputBytes))
	if err != nil {
		log.Fatal(err)
	}

	// render body into buffer
	var body strings.Builder
	renderDocument(&body, doc)

	output := body.String()

	// if template path provided, inject body
	if *templatePath != "" {
		templateBytes, err := os.ReadFile(*templatePath)
		if err != nil {
			log.Fatal(err)
		}

		template := string(templateBytes)

		if !strings.Contains(template, "%%%") {
			log.Fatal("template does not contain '%%%' insertion token")
		}

		output = strings.Replace(template, "%%%", output, 1)
	}

	outPath := *outputPath

	if outPath == "" {
		ext := filepath.Ext(inputPath)
		base := strings.TrimSuffix(inputPath, ext)
		outPath = base + ".html"
	}

	// write output file
	err = os.WriteFile(outPath, []byte(output), 0644)
	if err != nil {
		log.Fatal(err)
	}
}

func renderDocument(w *strings.Builder, doc *modoc.Document) {
	for _, block := range doc.Blocks {
		switch b := block.(type) {
		case modoc.Paragraph:
			w.WriteString("<p>")
			for _, inline := range b.Inlines {
				renderInline(w, inline)
			}
			w.WriteString("</p>\n")

		case modoc.CodeBlock:
			fmt.Fprintf(w, "<pre><code class=\"language-%s\">%s</code></pre>\n",
				html.EscapeString(b.Language),
				html.EscapeString(b.Content))

		case modoc.Attachment:
			fmt.Fprintf(w, "<figure><img src=\"%s\" alt=\"%s\"><figcaption>%s</figcaption></figure>\n",
				b.URL, b.AltText, b.AltText)
		}
	}

}

func renderInline(w *strings.Builder, inline modoc.Inline) {
	switch i := inline.(type) {
	case modoc.Text:
		w.WriteString(html.EscapeString(string(i)))
	case modoc.InlineCode:
		fmt.Fprintf(w, "<code>%s</code>", html.EscapeString(string(i)))
	case modoc.Link:
		fmt.Fprintf(w, "<a href=\"%s\">%s</a>", i.URL, html.EscapeString(i.Label))
	}
}
