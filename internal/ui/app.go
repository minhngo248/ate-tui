package ui

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/minhngo248/ate-tui/internal/ateclient"
	"github.com/minhngo248/ate-tui/internal/model"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type App struct {
	app      *tview.Application
	client   *ateclient.Client
	refresh  time.Duration
	actors   *tview.Table
	workers  *tview.Table
	status   *tview.TextView
	errorsMu sync.Mutex
	errors   map[model.ActorKey]string
	rowsMu   sync.Mutex
	rows     []model.ActorRow
}

func New(client *ateclient.Client, refresh time.Duration) *App {
	a := &App{
		app:     tview.NewApplication().EnableMouse(true),
		client:  client,
		refresh: refresh,
		actors: tview.NewTable().
			SetBorders(false).
			SetSelectable(true, true).
			SetFixed(1, 0).
			SetSelectedStyle(tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorDarkCyan)),
		workers: tview.NewTable().
			SetBorders(false).
			SetSelectable(true, false).
			SetFixed(1, 0).
			SetSelectedStyle(tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorDarkCyan)),
		status: tview.NewTextView().SetDynamicColors(true),
		errors: map[model.ActorKey]string{},
	}
	a.actors.SetTitle(" Actors ").SetBorder(true)
	a.workers.SetTitle(" Workers ").SetBorder(true)
	a.status.SetBorder(true).SetTitle(" Status ")
	a.bindActions()
	return a
}

func (a *App) Run(ctx context.Context) error {
	root := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(a.actors, 0, 3, true).
		AddItem(a.workers, 0, 2, false).
		AddItem(a.status, 3, 0, false)

	a.app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyCtrlC:
			a.app.Stop()
			return nil
		}
		if event.Rune() == 'q' {
			a.app.Stop()
			return nil
		}
		return event
	})

	go a.poll(ctx)
	return a.app.SetRoot(root, true).Run()
}

func (a *App) bindActions() {
	a.actors.SetSelectedFunc(func(row, col int) {
		if row == 0 {
			return
		}
		a.rowsMu.Lock()
		if row-1 < 0 || row-1 >= len(a.rows) {
			a.rowsMu.Unlock()
			return
		}
		actor := a.rows[row-1]
		a.rowsMu.Unlock()

		switch col {
		case 5:
			a.runActorAction(actor, "Resume", a.client.ResumeActor)
		case 6:
			a.runActorAction(actor, "Suspend", a.client.SuspendActor)
		}
	})
}

func (a *App) runActorAction(row model.ActorRow, verb string, fn func(context.Context, string, string) error) {
	// This callback runs on tview's event loop, so update the primitive directly.
	// QueueUpdateDraw waits for the event loop and would deadlock here.
	a.status.SetText(fmt.Sprintf("[yellow]%s %s/%s...", verb, row.Atespace, row.Name))
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := fn(ctx, row.Atespace, row.Name)
		a.errorsMu.Lock()
		if err != nil {
			a.errors[row.Key] = err.Error()
		} else {
			delete(a.errors, row.Key)
		}
		a.errorsMu.Unlock()
		if err != nil {
			a.setStatus("[red]" + err.Error())
		} else {
			a.setStatus(fmt.Sprintf("[green]%s %s/%s succeeded", verb, row.Atespace, row.Name))
		}
		a.refreshOnce(context.Background())
	}()
}

func (a *App) poll(ctx context.Context) {
	a.refreshOnce(ctx)
	ticker := time.NewTicker(a.refresh)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			a.app.Stop()
			return
		case <-ticker.C:
			a.refreshOnce(ctx)
		}
	}
}

func (a *App) refreshOnce(ctx context.Context) {
	callCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	actors, actorErr := a.client.ListActors(callCtx)
	workers, workerErr := a.client.ListWorkers(callCtx)

	a.errorsMu.Lock()
	errorsCopy := make(map[model.ActorKey]string, len(a.errors))
	for k, v := range a.errors {
		errorsCopy[k] = v
	}
	a.errorsMu.Unlock()

	actorRows := model.ActorRows(actors, errorsCopy)
	workerRows := model.WorkerRows(workers)
	status := "[green]Connected"
	if actorErr != nil || workerErr != nil {
		status = "[red]" + strings.TrimSpace(fmt.Sprintf("%v %v", actorErr, workerErr))
	}

	a.app.QueueUpdateDraw(func() {
		a.rowsMu.Lock()
		a.rows = actorRows
		a.rowsMu.Unlock()
		renderActors(a.actors, actorRows)
		renderWorkers(a.workers, workerRows)
		a.status.SetText(status)
	})
}

func (a *App) setStatus(msg string) {
	a.app.QueueUpdateDraw(func() { a.status.SetText(msg) })
}

func renderActors(table *tview.Table, rows []model.ActorRow) {
	table.Clear()
	actorHeaders := []string{"Actor", "Status", "Atespace", "Worker Pool", "Error", "Resume", "Suspend"}
	for col, header := range actorHeaders {
		table.SetCell(0, col, headerCell(header))
	}
	for i, row := range rows {
		r := i + 1
		table.SetCell(r, 0, cell(row.Name))
		table.SetCell(r, 1, cell(row.Status))
		table.SetCell(r, 2, cell(row.Atespace))
		table.SetCell(r, 3, cell(row.WorkerPool))
		table.SetCell(r, 4, cell(row.Error))
		table.SetCell(r, 5, actionCell("Resume"))
		table.SetCell(r, 6, actionCell("Suspend"))
	}
}

func renderWorkers(table *tview.Table, rows []model.WorkerRow) {
	table.Clear()
	workerHeaders := []string{"Worker Pod", "Worker Pool", "Assigned Actor", "Status"}
	for col, header := range workerHeaders {
		table.SetCell(0, col, headerCell(header))
	}
	for i, row := range rows {
		r := i + 1
		table.SetCell(r, 0, cell(row.WorkerPod))
		table.SetCell(r, 1, cell(row.WorkerPool))
		table.SetCell(r, 2, cell(row.AssignedActor))
		table.SetCell(r, 3, cell(row.Status))
	}
}

func headerCell(text string) *tview.TableCell {
	return tview.NewTableCell(text).SetSelectable(false).SetTextColor(tcell.ColorYellow).SetAttributes(tcell.AttrBold)
}

func cell(text string) *tview.TableCell {
	return tview.NewTableCell(text).
		SetTextColor(tcell.ColorWhite).
		SetAlign(tview.AlignLeft).
		SetExpansion(1)
}

func actionCell(text string) *tview.TableCell {
	return tview.NewTableCell("[" + text + "]").
		SetTextColor(tcell.ColorAqua).
		SetAlign(tview.AlignCenter).
		SetAttributes(tcell.AttrBold).
		SetExpansion(1)
}
