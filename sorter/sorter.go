// Package sorter decides where downloaded files belong and moves them there.
// It has no user interface: the GUI (main.go) and the command-line tool
// (cmd/sortcli) both use it.
package sorter

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Rule sends every file whose extension is in Extensions to Folder.
type Rule struct {
	Name       string   // shown in the app, e.g. "Pictures"
	Folder     string   // where matching files go
	Extensions []string // lowercase, with the dot
}

// DefaultRules lists where each file type goes. Add new categories or extensions here.
func DefaultRules(home string) []Rule {
	docs := filepath.Join(home, "Documents")
	return []Rule{
		{"Pictures", filepath.Join(home, "Pictures"), []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".heic"}},
		{"Documents", docs, []string{
			".pdf", ".doc", ".docx", ".txt", ".rtf", ".odt",
			".pka", ".sql", // Packet Tracer labs and database scripts
		}},
		{"Slides", filepath.Join(docs, "Slides"), []string{".pptx", ".ppt", ".odp"}},
		{"Spreadsheets", filepath.Join(docs, "Spreadsheets"), []string{".xlsx", ".xls", ".csv", ".ods"}},
		{"Music", filepath.Join(home, "Music"), []string{".mp3", ".wav", ".m4a", ".flac"}},
		{"Videos", filepath.Join(home, "Videos"), []string{".mp4", ".mov", ".mkv", ".avi", ".webm", ".wmv"}},
		{"Books", filepath.Join(docs, "Books"), []string{".epub", ".fb2", ".mobi", ".azw3"}},
	}
}

// Move is one planned file move.
type Move struct {
	Name     string // file name, e.g. "cats.png"
	From     string // full current path
	To       string // full destination path (already renamed if the name was taken)
	Category string // the rule's Name, e.g. "Pictures"
	Renamed  bool   // true if To has " (1)" etc. added because the name was taken
}

// Plan is the result of looking at a folder without changing anything.
type Plan struct {
	Moves     []Move
	Unmatched int // files no rule covers; they stay where they are
}

// ruleFor returns the rule a file name matches, or nil.
func ruleFor(name string, rules []Rule) *Rule {
	// "~$" files are temporary lock files Office creates while a document is open.
	if strings.HasPrefix(name, "~$") {
		return nil
	}
	ext := strings.ToLower(filepath.Ext(name))
	for i := range rules {
		for _, e := range rules[i].Extensions {
			if ext == e {
				return &rules[i]
			}
		}
	}
	return nil
}

// uniquePath adds " (1)", " (2)", ... to the name if target already exists
// or is already claimed by another planned move, so nothing gets overwritten.
func uniquePath(target string, claimed map[string]bool) string {
	free := func(p string) bool {
		if claimed[strings.ToLower(p)] {
			return false
		}
		_, err := os.Stat(p)
		return os.IsNotExist(err)
	}
	if free(target) {
		return target
	}
	ext := filepath.Ext(target)
	base := strings.TrimSuffix(target, ext)
	for n := 1; ; n++ {
		candidate := fmt.Sprintf("%s (%d)%s", base, n, ext)
		if free(candidate) {
			return candidate
		}
	}
}

// PlanMoves looks at the files in source and works out where each would go.
// It does not move anything. Sub-folders are left alone.
func PlanMoves(source string, rules []Rule) (Plan, error) {
	entries, err := os.ReadDir(source)
	if err != nil {
		return Plan{}, err
	}
	sort.Slice(entries, func(i, j int) bool {
		return strings.ToLower(entries[i].Name()) < strings.ToLower(entries[j].Name())
	})

	var plan Plan
	claimed := map[string]bool{}
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		rule := ruleFor(entry.Name(), rules)
		if rule == nil {
			plan.Unmatched++
			continue
		}
		want := filepath.Join(rule.Folder, entry.Name())
		to := uniquePath(want, claimed)
		claimed[strings.ToLower(to)] = true
		plan.Moves = append(plan.Moves, Move{
			Name:     entry.Name(),
			From:     filepath.Join(source, entry.Name()),
			To:       to,
			Category: rule.Name,
			Renamed:  to != want,
		})
	}
	return plan, nil
}

// Result says what happened to one move.
type Result struct {
	Move Move
	Err  error // nil if the file was moved
}

// ApplyMoves carries out the given moves, creating folders as needed.
// It checks each destination again just before moving, so a file that
// appeared since the plan was made is never overwritten.
func ApplyMoves(moves []Move) []Result {
	results := make([]Result, 0, len(moves))
	for _, m := range moves {
		if _, err := os.Stat(m.To); err == nil {
			m.To = uniquePath(m.To, nil)
			m.Renamed = true
		}
		err := os.MkdirAll(filepath.Dir(m.To), 0o755)
		if err == nil {
			err = os.Rename(m.From, m.To)
		}
		results = append(results, Result{Move: m, Err: err})
	}
	return results
}
