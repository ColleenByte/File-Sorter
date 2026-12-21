// Sorting App: a window that previews and sorts the files in Downloads
// (or any folder you choose) into folders based on file type.
// The sorting itself lives in the sorter package; this file is only the window.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"sorting_app/sorter"
)

type ui struct {
	win      fyne.Window
	rules    []sorter.Rule
	source   string      // folder being sorted
	plan     sorter.Plan // what would move right now
	selected []bool      // selected[i] is true if plan.Moves[i] is ticked

	folderLabel *widget.Label
	list        *widget.List
	summary     *widget.Label
	sortBtn     *widget.Button
}

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal("Could not find your home folder: ", err)
	}

	a := app.New()
	w := a.NewWindow("Sorting App")
	u := &ui{
		win:    w,
		rules:  sorter.DefaultRules(home),
		source: filepath.Join(home, "Downloads"),
	}
	w.SetContent(u.build())
	w.Resize(fyne.NewSize(800, 600))
	u.refresh()
	w.ShowAndRun()
}

// build lays out the window: folder bar at the top, file list in the middle,
// buttons at the bottom.
func (u *ui) build() fyne.CanvasObject {
	u.folderLabel = widget.NewLabel("")
	u.folderLabel.Truncation = fyne.TextTruncateEllipsis
	chooseBtn := widget.NewButtonWithIcon("Choose folder…", theme.FolderOpenIcon(), u.chooseFolder)
	refreshBtn := widget.NewButtonWithIcon("Refresh", theme.ViewRefreshIcon(), u.refresh)
	top := container.NewBorder(nil, nil,
		widget.NewLabelWithStyle("Folder:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewHBox(chooseBtn, refreshBtn),
		u.folderLabel)

	u.list = widget.NewList(
		func() int { return len(u.plan.Moves) },
		func() fyne.CanvasObject {
			check := widget.NewCheck("", nil)
			name := widget.NewLabel("")
			name.Truncation = fyne.TextTruncateEllipsis
			category := widget.NewLabel("")
			// Border puts the centre object first in Objects: [name, check, category].
			return container.NewBorder(nil, nil, check, category, name)
		},
		u.updateRow,
	)
	// Clicking anywhere on a row ticks or unticks it.
	u.list.OnSelected = func(id widget.ListItemID) {
		u.selected[id] = !u.selected[id]
		u.list.Unselect(id)
		u.list.RefreshItem(id)
		u.updateSummary()
	}

	u.summary = widget.NewLabel("")
	selectAll := widget.NewButton("Select all", func() { u.setAll(true) })
	selectNone := widget.NewButton("Select none", func() { u.setAll(false) })
	u.sortBtn = widget.NewButtonWithIcon("Sort now", theme.ConfirmIcon(), u.confirmSort)
	u.sortBtn.Importance = widget.HighImportance
	bottom := container.NewBorder(nil, nil,
		container.NewHBox(selectAll, selectNone),
		u.sortBtn,
		u.summary)

	return container.NewBorder(
		container.NewVBox(top, widget.NewSeparator()),
		container.NewVBox(widget.NewSeparator(), bottom),
		nil, nil,
		u.list)
}

// updateRow fills in one row of the list.
func (u *ui) updateRow(id widget.ListItemID, obj fyne.CanvasObject) {
	row := obj.(*fyne.Container)
	name := row.Objects[0].(*widget.Label)
	check := row.Objects[1].(*widget.Check)
	category := row.Objects[2].(*widget.Label)
	m := u.plan.Moves[id]

	check.OnChanged = nil // don't fire while we set the state
	check.SetChecked(u.selected[id])
	check.OnChanged = func(on bool) {
		u.selected[id] = on
		u.updateSummary()
	}

	text := m.Name
	if m.Renamed {
		text += "   (name taken, will be saved as " + filepath.Base(m.To) + ")"
	}
	name.SetText(text)
	category.SetText("→ " + m.Category)
}

// refresh looks at the folder again and rebuilds the list. Nothing is moved.
func (u *ui) refresh() {
	u.folderLabel.SetText(u.source)
	plan, err := sorter.PlanMoves(u.source, u.rules)
	if err != nil {
		dialog.ShowError(err, u.win)
		plan = sorter.Plan{}
	}
	u.plan = plan
	u.selected = make([]bool, len(plan.Moves))
	for i := range u.selected {
		u.selected[i] = true
	}
	u.list.UnselectAll()
	u.list.Refresh()
	u.list.ScrollToTop()
	u.updateSummary()
}

func (u *ui) countSelected() int {
	n := 0
	for _, on := range u.selected {
		if on {
			n++
		}
	}
	return n
}

func (u *ui) updateSummary() {
	n := u.countSelected()
	if len(u.plan.Moves) == 0 {
		u.summary.SetText(fmt.Sprintf("Nothing to sort · %d other file(s) will stay", u.plan.Unmatched))
	} else {
		u.summary.SetText(fmt.Sprintf("%d of %d selected · %d other file(s) will stay",
			n, len(u.plan.Moves), u.plan.Unmatched))
	}
	if n == 0 {
		u.sortBtn.Disable()
	} else {
		u.sortBtn.Enable()
	}
}

func (u *ui) setAll(on bool) {
	for i := range u.selected {
		u.selected[i] = on
	}
	u.list.Refresh()
	u.updateSummary()
}

func (u *ui) chooseFolder() {
	d := dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
		if err != nil {
			dialog.ShowError(err, u.win)
			return
		}
		if uri == nil {
			return // cancelled
		}
		u.source = uri.Path()
		u.refresh()
	}, u.win)
	if loc, err := storage.ListerForURI(storage.NewFileURI(u.source)); err == nil {
		d.SetLocation(loc)
	}
	d.Resize(fyne.NewSize(700, 500))
	d.Show()
}

func (u *ui) confirmSort() {
	n := u.countSelected()
	dialog.ShowConfirm("Sort files?",
		fmt.Sprintf("Move %d file(s) out of %s?", n, filepath.Base(u.source)),
		func(ok bool) {
			if ok {
				u.doSort()
			}
		}, u.win)
}

func (u *ui) doSort() {
	var moves []sorter.Move
	for i, m := range u.plan.Moves {
		if u.selected[i] {
			moves = append(moves, m)
		}
	}

	moved := 0
	var failures []string
	for _, r := range sorter.ApplyMoves(moves) {
		if r.Err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", r.Move.Name, r.Err))
		} else {
			moved++
		}
	}

	msg := fmt.Sprintf("Moved %d file(s).", moved)
	if len(failures) > 0 {
		shown := failures
		if len(shown) > 10 {
			shown = append(shown[:10:10], fmt.Sprintf("…and %d more", len(failures)-10))
		}
		msg += fmt.Sprintf("\n\n%d could not be moved:\n%s", len(failures), strings.Join(shown, "\n"))
	}
	u.refresh()
	dialog.ShowInformation("Done", msg, u.win)
}
