package build_test

import (
	"compress/gzip"
	"encoding/csv"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ravilock/brikipedia-mapper/internal/build"
)

func TestBuildGraph(t *testing.T) {
	dir, out := t.TempDir(), t.TempDir()
	dumps := map[string]string{
		"page":          "(1,0,'Alpha',0),(2,0,'O\\'Brien\\\\Road',1),(3,14,'Group',0),(4,14,'Parent',0),(5,6,'File',0)",
		"linktarget":    "(10,0,'O\\'Brien\\\\Road'),(11,0,'Missing'),(12,6,'File'),(13,14,'Group'),(14,14,'Parent')",
		"pagelinks":     "(1,0,10),(1,0,11),(1,0,12),(5,6,10)",
		"categorylinks": "(1,'',0,'','page',0,13),(3,'',0,'','subcat',0,14),(5,'',0,'','file',0,13)",
		"redirect":      "(2,0,'Alpha','',''),(1,0,'Missing','','')",
	}
	for name, rows := range dumps {
		f, err := os.Create(filepath.Join(dir, "ptwiki-20261201-"+name+".sql.gz"))
		if err != nil {
			t.Fatal(err)
		}
		z := gzip.NewWriter(f)
		_, err = z.Write([]byte("CREATE TABLE `" + name + "` (id int);\nINSERT INTO `" + name + "` VALUES\n" + rows + ";\n-- Dump completed on 2026-12-01 18:08:25\n"))
		if err != nil {
			t.Fatal(err)
		}
		if err = z.Close(); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
	if err := build.Run(dir, out); err != nil {
		t.Fatal(err)
	}
	want := map[string][][]string{
		"articles.csv":       {{"id:ID", "title", "is_redirect:boolean", ":LABEL"}, {"1", "Alpha", "false", "Article"}, {"2", "O'Brien\\Road", "true", "Article"}},
		"categories.csv":     {{"id:ID", "title", ":LABEL"}, {"3", "Group", "Category"}, {"4", "Parent", "Category"}},
		"links.csv":          {{":START_ID", ":END_ID", ":TYPE"}, {"1", "2", "LINKS_TO"}},
		"category-links.csv": {{":START_ID", ":END_ID", ":TYPE"}, {"1", "3", "IN_CATEGORY"}, {"3", "4", "IN_CATEGORY"}},
		"redirects.csv":      {{":START_ID", ":END_ID", ":TYPE"}, {"2", "1", "REDIRECTS_TO"}},
	}
	for name, expected := range want {
		f, err := os.Open(filepath.Join(out, name))
		if err != nil {
			t.Error(err)
			continue
		}
		rows, err := csv.NewReader(f).ReadAll()
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(rows, expected) {
			t.Errorf("%s: got %#v, want %#v", name, rows, expected)
		}
	}
}

func TestBuildRejectsIncompleteDumpAndAcceptsEmptyTable(t *testing.T) {
	dir, out := t.TempDir(), t.TempDir()
	for _, name := range []string{"page", "linktarget", "pagelinks", "categorylinks", "redirect"} {
		f, err := os.Create(filepath.Join(dir, "ptwiki-20261201-"+name+".sql.gz"))
		if err != nil {
			t.Fatal(err)
		}
		z := gzip.NewWriter(f)
		content := "CREATE TABLE `" + name + "` (id int);\n-- Dump completed on 2026-12-01 18:08:25\n"
		if name == "redirect" {
			content = "CREATE TABLE `redirect` (id int);\nINSERT INTO `redirect` VALUES (1,0,'Missing','','');\n"
		}
		if _, err = z.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
		if err = z.Close(); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
	if err := build.Run(dir, out); err == nil {
		t.Fatal("accepted dump without completion footer")
	}
	f, err := os.Create(filepath.Join(dir, "ptwiki-20261201-redirect.sql.gz"))
	if err != nil {
		t.Fatal(err)
	}
	z := gzip.NewWriter(f)
	z.Write([]byte("CREATE TABLE `redirect` (id int);\n-- Dump completed on 2026-12-01 18:08:25\n"))
	z.Close()
	f.Close()
	if err := build.Run(dir, out); err != nil {
		t.Fatalf("rejected complete empty tables: %v", err)
	}
}
