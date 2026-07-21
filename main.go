package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"
)

type Bookmark struct {
	Title string   `json:"title"`
	URL   string   `json:"url"`
	Tags  []string `json:"tags,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: stash  <add|list|count> [args]")
		os.Exit(2)
	}

	switch os.Args[1] {
	case "add":
		runAdd(os.Args[2:])
	case "list":
		runList()
	case "count":
		fmt.Printf("%d\n", runCount())
	default:
		fmt.Printf("stash: unknown command %q\n", os.Args[1])
		os.Exit(2)
	}
}

const storePath = "stash.json"

func save(stash []Bookmark) error {
	f, err := os.Create(storePath)
	if err != nil {
		return fmt.Errorf("save: %w", err)
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(stash)
}

func load() ([]Bookmark, error) {
	f, err := os.Open(storePath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load: %w", err)
	}
	defer f.Close()

	var stash []Bookmark
	if err := json.NewDecoder(f).Decode(&stash); err != nil {
		return nil, fmt.Errorf("load: %w", err)
	}
	return stash, nil
}


func addBookmark(stash []Bookmark, title, url string, tags []string) ([]Bookmark, error) {
	createTime := time.Now()
	if title == "" {
		return stash, errors.New("add: title must not be empty")
	}
	if url == "" {
		return stash, errors.New("add: url must not be empty")
	}
	if !isURL(url) {
		return stash, errors.New("add: url must start with http:// or https://")
	}
	return append(stash, Bookmark{Title: title, URL: url, Tags: tags, CreatedAt: createTime}), nil
}

func runAdd(args []string) {
	if len(args) < 2 {
		fmt.Println("usage: stash add <title> <url> [tags...]")
		os.Exit(2)
	}
	stash, err := load()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	stash, err = addBookmark(stash, args[0], args[1], args[2:])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	if err := save(stash); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Printf("added %q (%d total)\n", args[0], len(stash))
}

func runList() {
	stash, err := load()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	if len(stash) == 0 {
		fmt.Println("no bookmarks yet")
		return
	}
	for i, b := range stash {
		fmt.Printf("%d. %-30s %s %v\n", i+1, b.Title, b.URL, b.Tags)
	}
}

func runCount() int {
	stash, err := load()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	return len(stash)
}

 func isURL(url string) bool {
      return strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://")
}

