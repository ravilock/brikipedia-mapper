// Prototype query for one starting Article. Run from the repository root.
package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const maxClicks = 6

type article struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Clicks int    `json:"clicks"`
}

type result struct {
	Seed     string             `json:"seed"`
	Eligible int                `json:"eligible"`
	Counts   [maxClicks + 1]int `json:"counts"`
	Articles []article          `json:"articles"`
}

func main() {
	csvDir := flag.String("csv", "csv", "directory with the exported graph")
	seedTitle := flag.String("seed", "Paço_do_Frevo", "starting Article title in dump format")
	sample := flag.String("show", "Frevo,Recife,Pernambuco,Carnaval_do_Recife,Brasil,Olinda,Maracatu,Galo_da_Madrugada,Vassourinhas,Algoritmo,Ararinha-azul,Lei_de_Murphy,Caldo_verde,Inhambuguaçu,Mitologia_estoniana,Rio_Jundiá,Liero", "comma-separated Article titles to show")
	flag.Parse()

	titles := []string{*seedTitle}
	for _, title := range strings.Split(*sample, ",") {
		title = strings.TrimSpace(title)
		if title != "" && title != *seedTitle {
			titles = append(titles, title)
		}
	}
	eligible, selected, err := readArticles(filepath.Join(*csvDir, "articles.csv"), titles)
	if err != nil {
		log.Fatal(err)
	}
	seed, ok := selected[*seedTitle]
	if !ok {
		log.Fatalf("starting Article %q is missing or outside the traversal", *seedTitle)
	}
	links, err := readLinks(filepath.Join(*csvDir, "links.csv"), eligible)
	if err != nil {
		log.Fatal(err)
	}
	distances, counts := firstClicks(seed, links)
	output := result{Seed: *seedTitle, Eligible: len(eligible), Counts: counts}
	for _, title := range titles {
		id, ok := selected[title]
		if !ok {
			log.Fatalf("display Article %q is missing or outside the traversal", title)
		}
		clicks, reached := distances[id]
		if !reached {
			clicks = -1
		}
		output.Articles = append(output.Articles, article{ID: id, Title: title, Clicks: clicks})
	}
	if err := json.NewEncoder(os.Stdout).Encode(output); err != nil {
		log.Fatal(err)
	}
}

func readArticles(path string, titles []string) (map[int]bool, map[string]int, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()

	requested := make(map[string]bool, len(titles))
	for _, title := range titles {
		requested[title] = true
	}

	reader := csv.NewReader(file)
	reader.ReuseRecord = true
	header, err := reader.Read()
	if err != nil {
		return nil, nil, err
	}
	if strings.Join(header, ",") != "id:ID,title,is_redirect:boolean,excerpt,is_disambiguation:boolean,:LABEL" {
		return nil, nil, fmt.Errorf("unexpected Article CSV header in %s", path)
	}
	eligible := make(map[int]bool)
	selected := make(map[string]int)
	for {
		row, err := reader.Read()
		if err == io.EOF {
			return eligible, selected, nil
		}
		if err != nil {
			return nil, nil, err
		}
		if row[2] != "false" || row[4] != "false" {
			continue
		}
		id, err := strconv.Atoi(row[0])
		if err != nil {
			return nil, nil, err
		}
		eligible[id] = true
		if requested[row[1]] {
			selected[row[1]] = id
		}
	}
}

func readLinks(path string, eligible map[int]bool) (map[int][]int, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	if !scanner.Scan() || scanner.Text() != ":START_ID,:END_ID,:TYPE" {
		return nil, fmt.Errorf("unexpected Link CSV header in %s", path)
	}
	links := make(map[int][]int)
	for scanner.Scan() {
		source, rest, _ := strings.Cut(scanner.Text(), ",")
		from, err := strconv.Atoi(source)
		if err != nil {
			return nil, err
		}
		if !eligible[from] {
			continue
		}
		target, kind, _ := strings.Cut(rest, ",")
		to, err := strconv.Atoi(target)
		if err != nil {
			return nil, err
		}
		if kind == "LINKS_TO" && eligible[to] && from != to {
			links[from] = append(links[from], to)
		}
	}
	return links, scanner.Err()
}

func firstClicks(seed int, links map[int][]int) (map[int]int, [maxClicks + 1]int) {
	distances := map[int]int{seed: 0}
	counts := [maxClicks + 1]int{1}
	frontier := []int{seed}
	for clicks := 1; clicks <= maxClicks && len(frontier) > 0; clicks++ {
		var next []int
		for _, from := range frontier {
			for _, to := range links[from] {
				if _, seen := distances[to]; seen {
					continue
				}
				distances[to] = clicks
				next = append(next, to)
			}
		}
		counts[clicks] = len(next)
		frontier = next
	}
	return distances, counts
}
