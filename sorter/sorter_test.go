package sorter

import (
	"os"
	"path/filepath"
	"testing"
)

func touch(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestPlanAndApply(t *testing.T) {
	root := t.TempDir()
	dl := filepath.Join(root, "dl")
	pics := filepath.Join(root, "Pictures")
	docs := filepath.Join(root, "Documents")
	os.MkdirAll(filepath.Join(dl, "sub"), 0o755)
	os.MkdirAll(pics, 0o755)

	for _, name := range []string{"a.png", "B.JPG", "report.pdf", "notes.docx", "song.mp3", "~$lock.docx"} {
		touch(t, filepath.Join(dl, name))
	}
	touch(t, filepath.Join(pics, "a.png")) // name clash: must not be overwritten

	rules := []Rule{
		{"Pictures", pics, []string{".png", ".jpg"}},
		{"Documents", docs, []string{".pdf", ".docx"}},
	}

	plan, err := PlanMoves(dl, rules)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Moves) != 4 || plan.Unmatched != 2 {
		t.Fatalf("got %d moves, %d unmatched; want 4 and 2", len(plan.Moves), plan.Unmatched)
	}
	if !exists(filepath.Join(dl, "a.png")) {
		t.Fatal("planning moved a file")
	}
	for _, m := range plan.Moves {
		if m.Name == "a.png" && (!m.Renamed || m.To != filepath.Join(pics, "a (1).png")) {
			t.Errorf("a.png should be renamed to 'a (1).png', got %+v", m)
		}
	}

	for _, r := range ApplyMoves(plan.Moves) {
		if r.Err != nil {
			t.Errorf("move %s failed: %v", r.Move.Name, r.Err)
		}
	}
	for _, p := range []string{
		filepath.Join(pics, "a.png"),
		filepath.Join(pics, "a (1).png"),
		filepath.Join(pics, "B.JPG"),
		filepath.Join(docs, "report.pdf"),
		filepath.Join(docs, "notes.docx"),
		filepath.Join(dl, "song.mp3"),
		filepath.Join(dl, "~$lock.docx"),
		filepath.Join(dl, "sub"),
	} {
		if !exists(p) {
			t.Errorf("expected %s to exist", p)
		}
	}
}

// Two files with the same name heading to the same folder in one plan
// must get different destinations.
func TestPlanAvoidsClashesWithinPlan(t *testing.T) {
	root := t.TempDir()
	dl := filepath.Join(root, "dl")
	out := filepath.Join(root, "out")
	os.MkdirAll(dl, 0o755)
	touch(t, filepath.Join(dl, "x.PNG"))
	touch(t, filepath.Join(dl, "x.png")) // on Windows these are the same name; elsewhere both exist

	plan, err := PlanMoves(dl, []Rule{{"Out", out, []string{".png"}}})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, m := range plan.Moves {
		if seen[m.To] {
			t.Fatalf("two moves share destination %s", m.To)
		}
		seen[m.To] = true
	}
}

// A file that appears at the destination after planning must not be overwritten.
func TestApplyRechecksDestination(t *testing.T) {
	root := t.TempDir()
	dl := filepath.Join(root, "dl")
	out := filepath.Join(root, "out")
	os.MkdirAll(dl, 0o755)
	touch(t, filepath.Join(dl, "c.pdf"))

	plan, _ := PlanMoves(dl, []Rule{{"Out", out, []string{".pdf"}}})
	os.MkdirAll(out, 0o755)
	os.WriteFile(filepath.Join(out, "c.pdf"), []byte("keep me"), 0o644)

	results := ApplyMoves(plan.Moves)
	if results[0].Err != nil {
		t.Fatal(results[0].Err)
	}
	data, _ := os.ReadFile(filepath.Join(out, "c.pdf"))
	if string(data) != "keep me" {
		t.Fatal("existing file was overwritten")
	}
	if !exists(filepath.Join(out, "c (1).pdf")) {
		t.Fatal("moved file should be renamed to 'c (1).pdf'")
	}
}
