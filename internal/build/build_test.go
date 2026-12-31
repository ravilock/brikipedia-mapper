package build_test

import (
	"compress/gzip"
	"encoding/csv"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/ravilock/brikipedia-mapper/internal/build"
	"github.com/stretchr/testify/require"
)

func TestBuildGraph(t *testing.T) {
	dir, out := t.TempDir(), t.TempDir()
	dumps := map[string]string{
		"page":          "(1,0,'Alpha',0),(2,0,'O\\'Brien\\\\Road',1),(3,14,'Group',0),(4,14,'Parent',0),(5,6,'File',0),(6,0,'SQL_Only',0)",
		"linktarget":    "(10,0,'O\\'Brien\\\\Road'),(11,0,'Missing'),(12,6,'File'),(13,14,'Group'),(14,14,'Parent')",
		"pagelinks":     "(1,0,10),(1,0,11),(1,0,12),(5,6,10)",
		"categorylinks": "(1,'',0,'','page',0,13),(3,'',0,'','subcat',0,14),(5,'',0,'','file',0,13)",
		"redirect":      "(2,0,'Alpha','',''),(1,0,'Missing','','')",
	}
	for name, rows := range dumps {
		f, err := os.Create(filepath.Join(dir, "ptwiki-20261201-"+name+".sql.gz"))
		require.NoError(t, err)
		z := gzip.NewWriter(f)
		_, err = z.Write([]byte("CREATE TABLE `" + name + "` (id int);\nINSERT INTO `" + name + "` VALUES\n" + rows + ";\n-- Dump completed on 2026-12-01 18:08:25\n"))
		require.NoError(t, err)
		require.NoError(t, z.Close())
		f.Close()
	}
	copyXML(t, dir, "articles.xml.bz2")
	require.NoError(t, build.Run(dir, out))
	want := map[string][][]string{
		"articles.csv":       {{"id:ID", "title", "is_redirect:boolean", "excerpt", "is_disambiguation:boolean", ":LABEL"}, {"1", "Alpha", "false", "Alpha é brasileiro e histórico, Voyager.", "false", "Article"}, {"2", "O'Brien\\Road", "true", "Uma página de escolhas.", "true", "Article"}, {"6", "SQL_Only", "false", "", "false", "Article"}},
		"categories.csv":     {{"id:ID", "title", ":LABEL"}, {"3", "Group", "Category"}, {"4", "Parent", "Category"}},
		"links.csv":          {{":START_ID", ":END_ID", ":TYPE"}, {"1", "2", "LINKS_TO"}},
		"category-links.csv": {{":START_ID", ":END_ID", ":TYPE"}, {"1", "3", "IN_CATEGORY"}, {"3", "4", "IN_CATEGORY"}},
		"redirects.csv":      {{":START_ID", ":END_ID", ":TYPE"}, {"2", "1", "REDIRECTS_TO"}},
	}
	for name, expected := range want {
		f, err := os.Open(filepath.Join(out, name))
		require.NoError(t, err, name)
		rows, err := csv.NewReader(f).ReadAll()
		f.Close()
		require.NoError(t, err)
		require.Equal(t, expected, rows, name)
	}
}

func TestBuildRejectsIncompleteDumpAndAcceptsEmptyTable(t *testing.T) {
	dir, out := t.TempDir(), t.TempDir()
	for _, name := range []string{"page", "linktarget", "pagelinks", "categorylinks", "redirect"} {
		f, err := os.Create(filepath.Join(dir, "ptwiki-20261201-"+name+".sql.gz"))
		require.NoError(t, err)
		z := gzip.NewWriter(f)
		content := "CREATE TABLE `" + name + "` (id int);\n-- Dump completed on 2026-12-01 18:08:25\n"
		if name == "redirect" {
			content = "CREATE TABLE `redirect` (id int);\nINSERT INTO `redirect` VALUES (1,0,'Missing','','');\n"
		}
		_, err = z.Write([]byte(content))
		require.NoError(t, err)
		require.NoError(t, z.Close())
		f.Close()
	}
	require.Error(t, build.Run(dir, out), "accepted dump without completion footer")
	f, err := os.Create(filepath.Join(dir, "ptwiki-20261201-redirect.sql.gz"))
	require.NoError(t, err)
	z := gzip.NewWriter(f)
	z.Write([]byte("CREATE TABLE `redirect` (id int);\n-- Dump completed on 2026-12-01 18:08:25\n"))
	z.Close()
	f.Close()
	copyXML(t, dir, "empty.xml.bz2")
	require.NoError(t, build.Run(dir, out), "rejected complete empty tables")
}

func copyXML(t *testing.T, dir, fixture string) {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", fixture))
	require.NoError(t, err)
	defer f.Close()
	dst, err := os.Create(filepath.Join(dir, "ptwiki-20261201-pages-articles-multistream.xml.bz2"))
	require.NoError(t, err)
	_, err = io.Copy(dst, f)
	require.NoError(t, err)
	require.NoError(t, dst.Close())
}

func TestBuildRejectsMissingOrCorruptXML(t *testing.T) {
	dir, out := t.TempDir(), t.TempDir()
	for _, name := range []string{"page", "linktarget", "pagelinks", "categorylinks", "redirect"} {
		f, err := os.Create(filepath.Join(dir, "ptwiki-20261201-"+name+".sql.gz"))
		require.NoError(t, err)
		z := gzip.NewWriter(f)
		_, err = z.Write([]byte("CREATE TABLE `" + name + "` (id int);\n-- Dump completed on 2026-12-01\n"))
		require.NoError(t, err)
		require.NoError(t, z.Close())
		require.NoError(t, f.Close())
	}
	require.Error(t, build.Run(dir, out))
	copyXML(t, dir, "malformed.xml.bz2")
	require.Error(t, build.Run(dir, out))
	copyXML(t, dir, "empty.xml.bz2")
	path := filepath.Join(dir, "ptwiki-20261201-pages-articles-multistream.xml.bz2")
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, data[:len(data)-8], 0600))
	require.Error(t, build.Run(dir, out))
}
