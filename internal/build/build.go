// Package build converts Wikimedia dumps into Neo4j import CSVs.
package build

import (
	"bufio"
	"compress/gzip"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type page struct {
	id, title string
	ns        int
	redirect  bool
}

// Run reads one snapshot from dir and writes graph CSV files to out.
func Run(dir, out string) error {
	files := map[string]string{}
	var snapshot string
	for _, table := range []string{"page", "linktarget", "pagelinks", "categorylinks", "redirect"} {
		matches, err := filepath.Glob(filepath.Join(dir, "ptwiki-*-"+table+".sql.gz"))
		if err != nil {
			return err
		}
		if len(matches) != 1 {
			return fmt.Errorf("expected one %s dump in %s, found %d", table, dir, len(matches))
		}
		name := filepath.Base(matches[0])
		date := strings.TrimSuffix(strings.TrimPrefix(name, "ptwiki-"), "-"+table+".sql.gz")
		if snapshot == "" {
			snapshot = date
		}
		if date != snapshot {
			return fmt.Errorf("dump snapshots do not match")
		}
		files[table] = matches[0]
	}
	if err := os.MkdirAll(out, 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(out, ".build-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	type output struct {
		f *os.File
		w *csv.Writer
	}
	outputs := map[string]output{}
	defer func() {
		for _, v := range outputs {
			v.f.Close()
		}
	}()
	for name, header := range map[string][]string{"articles.csv": {"id:ID", "title", "is_redirect:boolean", "excerpt", "is_disambiguation:boolean", ":LABEL"}, "categories.csv": {"id:ID", "title", ":LABEL"}, "links.csv": {":START_ID", ":END_ID", ":TYPE"}, "category-links.csv": {":START_ID", ":END_ID", ":TYPE"}, "redirects.csv": {":START_ID", ":END_ID", ":TYPE"}} {
		f, err := os.Create(filepath.Join(stage, name))
		if err != nil {
			return err
		}
		w := csv.NewWriter(f)
		outputs[name] = output{f, w}
		if err = w.Write(header); err != nil {
			return err
		}
	}
	pages := map[string]page{}
	titles := map[string]string{}
	err = readDump(files["page"], func(r []string) error {
		if len(r) < 4 {
			return fmt.Errorf("short page row")
		}
		ns, e := strconv.Atoi(r[1])
		if e != nil {
			return e
		}
		if ns != 0 && ns != 14 {
			return nil
		}
		p := page{r[0], r[2], ns, r[3] == "1"}
		pages[p.id] = p
		titles[fmt.Sprintf("%d:%s", ns, p.title)] = p.id
		if ns == 0 {
			return nil
		}
		return outputs["categories.csv"].w.Write([]string{p.id, p.title, "Category"})
	})
	if err != nil {
		return err
	}
	xmlPath := filepath.Join(dir, "ptwiki-"+snapshot+"-pages-articles-multistream.xml.bz2")
	if err := readArticles(xmlPath, pages, func(p page, excerpt string, disambiguation bool) error {
		return outputs["articles.csv"].w.Write([]string{p.id, p.title, strconv.FormatBool(p.redirect), excerpt, strconv.FormatBool(disambiguation), "Article"})
	}); err != nil {
		return err
	}
	targets := map[string]string{}
	err = readDump(files["linktarget"], func(r []string) error {
		if len(r) < 3 {
			return fmt.Errorf("short linktarget row")
		}
		if id, ok := titles[r[1]+":"+r[2]]; ok {
			targets[r[0]] = id
		}
		return nil
	})
	if err != nil {
		return err
	}
	err = readDump(files["pagelinks"], func(r []string) error {
		if len(r) < 3 {
			return fmt.Errorf("short pagelinks row")
		}
		a, ok := pages[r[0]]
		b, ok2 := pages[targets[r[2]]]
		if ok && ok2 && a.ns == 0 && b.ns == 0 {
			return outputs["links.csv"].w.Write([]string{a.id, b.id, "LINKS_TO"})
		}
		return nil
	})
	if err != nil {
		return err
	}
	err = readDump(files["categorylinks"], func(r []string) error {
		if len(r) < 7 {
			return fmt.Errorf("short categorylinks row")
		}
		a, ok := pages[r[0]]
		b, ok2 := pages[targets[r[6]]]
		if ok && ok2 && b.ns == 14 {
			return outputs["category-links.csv"].w.Write([]string{a.id, b.id, "IN_CATEGORY"})
		}
		return nil
	})
	if err != nil {
		return err
	}
	err = readDump(files["redirect"], func(r []string) error {
		if len(r) < 4 {
			return fmt.Errorf("short redirect row")
		}
		a, ok := pages[r[0]]
		id, ok2 := titles[r[1]+":"+r[2]]
		if ok && ok2 && (r[3] == "" || r[3] == "NULL") && a.ns == 0 && pages[id].ns == 0 {
			return outputs["redirects.csv"].w.Write([]string{a.id, id, "REDIRECTS_TO"})
		}
		return nil
	})
	if err != nil {
		return err
	}
	for name, v := range outputs {
		v.w.Flush()
		if err := v.w.Error(); err != nil {
			return fmt.Errorf("write %s: %w", name, err)
		}
		if err := v.f.Close(); err != nil {
			return err
		}
		delete(outputs, name)
	}
	for _, name := range []string{"articles.csv", "categories.csv", "links.csv", "category-links.csv", "redirects.csv"} {
		if err := os.Rename(filepath.Join(stage, name), filepath.Join(out, name)); err != nil {
			return fmt.Errorf("publish %s: %w", name, err)
		}
	}
	return nil
}

func readDump(path string, row func([]string) error) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	defer z.Close()
	r := bufio.NewReaderSize(z, 64*1024)
	table := strings.TrimSuffix(filepath.Base(path), ".sql.gz")
	table = table[strings.LastIndex(table, "-")+1:]
	foundTable, completed := false, false
	for {
		prefix, peekErr := r.Peek(len("INSERT INTO "))
		if string(prefix) == "INSERT INTO " {
			var header strings.Builder
			for !strings.HasSuffix(header.String(), "VALUES") {
				c, e := r.ReadByte()
				if e != nil {
					return fmt.Errorf("%s: incomplete INSERT header: %w", path, e)
				}
				header.WriteByte(c)
				if header.Len() > 4096 {
					return fmt.Errorf("%s: invalid INSERT header", path)
				}
			}
			if e := readValues(r, row); e != nil {
				return fmt.Errorf("%s: %w", path, e)
			}
		} else {
			line, e := r.ReadSlice('\n')
			if strings.HasPrefix(string(line), "CREATE TABLE `"+table+"`") {
				foundTable = true
			}
			if strings.HasPrefix(string(line), "-- Dump completed on ") {
				completed = true
			}
			if e == bufio.ErrBufferFull {
				continue
			}
			if e == io.EOF {
				if peekErr != nil && peekErr != io.EOF {
					return fmt.Errorf("%s: %w", path, peekErr)
				}
				if !foundTable || !completed {
					return fmt.Errorf("%s: incomplete SQL dump", path)
				}
				return nil
			}
			if e != nil {
				return fmt.Errorf("%s: %w", path, e)
			}
		}
	}
}
func readValues(r *bufio.Reader, emit func([]string) error) error {
	var fields []string
	var value strings.Builder
	inRow, quoted, escaped, afterQuote := false, false, false, false
	for {
		c, err := r.ReadByte()
		if err != nil {
			return fmt.Errorf("incomplete INSERT: %w", err)
		}
		if quoted {
			if escaped {
				switch c {
				case '0':
					value.WriteByte(0)
				case 'n':
					value.WriteByte('\n')
				case 'r':
					value.WriteByte('\r')
				case 't':
					value.WriteByte('\t')
				case 'b':
					value.WriteByte('\b')
				case 'Z':
					value.WriteByte(26)
				default:
					value.WriteByte(c)
				}
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
				continue
			}
			if c == '\'' {
				quoted = false
				afterQuote = true
				continue
			}
			value.WriteByte(c)
			continue
		}
		if afterQuote && c == '\'' {
			value.WriteByte('\'')
			quoted = true
			afterQuote = false
			continue
		}
		if !inRow {
			if c == '(' {
				inRow = true
				fields = nil
				value.Reset()
				afterQuote = false
			} else if c == ';' {
				return nil
			} else if c != ',' && c != ' ' && c != '\n' && c != '\r' && c != '\t' {
				return fmt.Errorf("unexpected character %q", c)
			}
			continue
		}
		switch c {
		case '\'':
			if value.Len() != 0 || afterQuote {
				return fmt.Errorf("unexpected quote")
			}
			quoted = true
		case ',', ')':
			v := value.String()
			if !afterQuote {
				v = strings.TrimSpace(v)
			}
			fields = append(fields, v)
			value.Reset()
			afterQuote = false
			if c == ')' {
				if err := emit(fields); err != nil {
					return err
				}
				inRow = false
			}
		default:
			if afterQuote {
				if c != ' ' && c != '\n' && c != '\r' && c != '\t' {
					return fmt.Errorf("unexpected character after string")
				}
			} else {
				value.WriteByte(c)
			}
		}
	}
}
