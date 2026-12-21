// sortcli is the command-line version of the Sorting App.
//
// Usage:
//
//	sortcli                        preview only: shows what would move, moves nothing
//	sortcli -run                   actually move the files
//	sortcli -source "D:\Folder" -run
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"sorting_app/sorter"
)

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Could not find your home folder:", err)
		os.Exit(1)
	}

	source := flag.String("source", filepath.Join(home, "Downloads"), "folder to sort")
	run := flag.Bool("run", false, "actually move files (without this, it only previews)")
	flag.Parse()

	plan, err := sorter.PlanMoves(*source, sorter.DefaultRules(home))
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	if !*run {
		for _, m := range plan.Moves {
			fmt.Printf("WOULD MOVE: %s -> %s\n", m.Name, m.To)
		}
		fmt.Printf("\nWould move %d file(s); left %d unmatched file(s) in place.\n", len(plan.Moves), plan.Unmatched)
		if len(plan.Moves) > 0 {
			fmt.Println("This was a preview. Run again with -run to actually move the files.")
		}
		return
	}

	moved, failed := 0, 0
	for _, r := range sorter.ApplyMoves(plan.Moves) {
		if r.Err != nil {
			fmt.Printf("FAILED: %s: %v\n", r.Move.Name, r.Err)
			failed++
			continue
		}
		fmt.Printf("MOVED: %s -> %s\n", r.Move.Name, r.Move.To)
		moved++
	}
	fmt.Printf("\nMoved %d file(s); left %d unmatched file(s) in place.\n", moved, plan.Unmatched)
	if failed > 0 {
		fmt.Printf("%d file(s) could not be moved (see FAILED lines above).\n", failed)
		os.Exit(1)
	}
}
