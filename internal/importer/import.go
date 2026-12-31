// Package importer loads graph CSVs into the local Neo4j database.
package importer

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

// Run replaces the Neo4j database with the graph in dir.
func Run(dir, compose string, stdout, stderr io.Writer) error {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	for _, name := range []string{"articles.csv", "categories.csv", "links.csv", "category-links.csv", "redirects.csv"} {
		path := filepath.Join(dir, name)
		f, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("open %s: %w", path, err)
		}
		info, err := f.Stat()
		f.Close()
		if err != nil {
			return fmt.Errorf("stat %s: %w", path, err)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s is not a regular file", path)
		}
	}
	compose, err = filepath.Abs(compose)
	if err != nil {
		return err
	}
	if _, err := os.Stat(compose); err != nil {
		return fmt.Errorf("compose file: %w", err)
	}
	run := func(args ...string) error {
		cmd := exec.Command("docker", append([]string{"compose", "-f", compose}, args...)...)
		cmd.Stdout, cmd.Stderr = stdout, stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("docker compose %s: %w", args[0], err)
		}
		return nil
	}
	if err := run("stop", "neo4j"); err != nil {
		return err
	}
	if err := run("run", "--rm", "--no-deps", "-T", "--volume", dir+":/import:ro", "neo4j",
		"neo4j-admin", "database", "import", "full", "neo4j", "--overwrite-destination=true",
		"--nodes=/import/articles.csv", "--nodes=/import/categories.csv",
		"--relationships=/import/links.csv", "--relationships=/import/category-links.csv", "--relationships=/import/redirects.csv"); err != nil {
		return fmt.Errorf("import failed; Neo4j remains stopped: %w", err)
	}
	if err := run("up", "-d", "neo4j"); err != nil {
		return fmt.Errorf("import succeeded but Neo4j did not start: %w", err)
	}
	return nil
}
