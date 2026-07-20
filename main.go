package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

type Bookmark struct {
	Title string
	URL   string
	Tags  []string
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: stash <add|list> [args]")
		os.Exit(2)
	}

	switch os.Args[1] {
	case "add":
		runAdd(os.Args[2:])
	case "list":
		runList()
	case "count":
		fmt.Printf("%d\n", runCount(nil))
	default:
		fmt.Printf("stash: unknown command %q\n", os.Args[1])
		os.Exit(2)
	}
}


func addBookmark(stash []Bookmark, title, url string, tags []string) ([]Bookmark, error) {
	if title == "" {
		return stash, errors.New("add: title must not be empty")
	}
	if url == "" {
		return stash, errors.New("add: url must not be empty")
	}
	if !isUrl(url) {
		return stash, errors.New("add: url must start with http:// or https://")
	}
	return append(stash, Bookmark{Title: title, URL: url, Tags: tags}), nil
}

func runAdd(args []string) {
	if len(args) < 2 {
		fmt.Println("usage: stash add <title> <url> [tags...]")
		os.Exit(2)
	}
	var stash []Bookmark
	stash, err := addBookmark(stash, args[0], args[1], args[2:])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Printf("added %q (%d total)\n", args[0], len(stash))
}

func runList() {
	var stash []Bookmark
	if len(stash) == 0 {
		fmt.Println("no bookmarks yet")
		return
	}
	for i, b := range stash {
		fmt.Printf("%d. %-30s %s %v\n", i+1, b.Title, b.URL, b.Tags)
	}
}

func runCount(stash []Bookmark) int {
	return len(stash)
}

 func isUrl(url string) bool {
      return strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://")
}