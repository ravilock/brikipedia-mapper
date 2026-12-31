package build

import (
	"compress/bzip2"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type xmlPage struct {
	ID        string `xml:"id"`
	Namespace int    `xml:"ns"`
	Revision  struct {
		Text string `xml:"text"`
	} `xml:"revision"`
}

type progressReader struct {
	r           io.Reader
	count, size int64
	last        time.Time
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.count += int64(n)
	if time.Since(p.last) >= 5*time.Second {
		fmt.Fprintf(os.Stdout, "XML: %d/%d compressed bytes\n", p.count, p.size)
		p.last = time.Now()
	}
	return n, err
}

func readArticles(path string, pages map[string]page, emit func(page, string, bool) error) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("XML dump: %w", err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	progress := &progressReader{r: f, size: info.Size(), last: time.Now()}
	fmt.Fprintf(os.Stdout, "XML: 0/%d compressed bytes\n", info.Size())
	d := xml.NewDecoder(bzip2.NewReader(progress))
	root := false
	closed := false
	seen := map[string]bool{}
	unmatchedXML := 0
	for {
		tok, e := d.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return fmt.Errorf("XML dump %s: %w", path, e)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if !root {
				if t.Name.Local != "mediawiki" {
					return fmt.Errorf("XML dump: expected mediawiki root")
				}
				root = true
				continue
			}
			if closed {
				return fmt.Errorf("XML dump: unexpected element after root")
			}
			if t.Name.Local == "page" {
				var x xmlPage
				if err := d.DecodeElement(&x, &t); err != nil {
					return fmt.Errorf("XML dump: %w", err)
				}
				if x.Namespace != 0 {
					continue
				}
				if x.ID == "" {
					return fmt.Errorf("XML dump: article missing page ID")
				}
				if seen[x.ID] {
					return fmt.Errorf("XML dump: duplicate article %s", x.ID)
				}
				seen[x.ID] = true
				p, ok := pages[x.ID]
				if !ok || p.ns != 0 {
					unmatchedXML++
					continue
				}
				if err := emit(p, excerpt(x.Revision.Text), isDisambiguation(x.Revision.Text)); err != nil {
					return err
				}
			}
		case xml.EndElement:
			if t.Name.Local == "mediawiki" {
				closed = true
			}
		}
	}
	if !root || !closed {
		return fmt.Errorf("XML dump: incomplete mediawiki document")
	}
	var unmatchedSQL []string
	for id, p := range pages {
		if p.ns == 0 && !seen[id] {
			unmatchedSQL = append(unmatchedSQL, id)
		}
	}
	sort.Strings(unmatchedSQL)
	for _, id := range unmatchedSQL {
		if err := emit(pages[id], "", false); err != nil {
			return err
		}
	}
	if unmatchedXML > 0 || len(unmatchedSQL) > 0 {
		fmt.Fprintf(os.Stderr, "XML dump: skipped %d XML articles without a matching SQL article, kept %d SQL articles without XML content\n", unmatchedXML, len(unmatchedSQL))
	}
	fmt.Fprintf(os.Stdout, "XML: %s/%s compressed bytes\n", strconv.FormatInt(progress.count, 10), strconv.FormatInt(progress.size, 10))
	return nil
}

var (
	refs           = regexp.MustCompile(`(?is)<ref\b[^>]*(?:/>|>.*?</ref\s*>)|<!--.*?-->`)
	tags           = regexp.MustCompile(`(?s)<[^>]*>`)
	links          = regexp.MustCompile(`\[\[([^\[\]]+)\]\]`)
	externalLinks  = regexp.MustCompile(`\[https?://[^\s\]]+\s*([^\]]*)\]`)
	disambiguation = regexp.MustCompile(`(?i)\{\{\s*(?:desamb(?:ig(?:uação|uacao)?)?|disambig(?:uation)?)(?:\s*[|}])|\[\[\s*categoria\s*:\s*desambiguaç(?:ão|ões)`)
)

func isDisambiguation(s string) bool {
	return disambiguation.MatchString(refs.ReplaceAllString(html.UnescapeString(s), ""))
}

func removeNested(s, open, close string) string {
	var out strings.Builder
	depth := 0
	for i := 0; i < len(s); {
		if strings.HasPrefix(s[i:], open) {
			depth++
			i += len(open)
			continue
		}
		if depth > 0 && strings.HasPrefix(s[i:], close) {
			depth--
			i += len(close)
			continue
		}
		if depth == 0 {
			out.WriteByte(s[i])
		}
		i++
	}
	return out.String()
}

func excerpt(s string) string {
	s = refs.ReplaceAllString(html.UnescapeString(s), "")
	s = removeNested(s, "{{", "}}")
	s = removeNested(s, "{|", "|}")
	s = links.ReplaceAllStringFunc(s, func(link string) string {
		parts := strings.Split(link[2:len(link)-2], "|")
		target := strings.ToLower(strings.TrimSpace(parts[0]))
		if strings.HasPrefix(target, "ficheiro:") || strings.HasPrefix(target, "imagem:") || strings.HasPrefix(target, "file:") || strings.HasPrefix(target, "image:") || strings.HasPrefix(target, "categoria:") || strings.HasPrefix(target, "category:") {
			return ""
		}
		return parts[len(parts)-1]
	})
	s = externalLinks.ReplaceAllString(s, "$1")
	s = tags.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "'''", "")
	s = strings.ReplaceAll(s, "''", "")
	for _, paragraph := range regexp.MustCompile(`\n\s*\n`).Split(s, -1) {
		var lines []string
		for _, line := range strings.Split(paragraph, "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "=") || strings.HasPrefix(strings.ToUpper(line), "#REDIRECT") || strings.HasPrefix(strings.ToUpper(line), "#REDIRECIONAMENTO") {
				continue
			}
			lines = append(lines, line)
		}
		if len(lines) > 0 {
			return strings.Join(strings.Fields(strings.Join(lines, " ")), " ")
		}
	}
	return ""
}
