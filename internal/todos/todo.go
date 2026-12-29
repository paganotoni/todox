package todos

import (
	"fmt"
	"strings"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"

	hx "maragu.dev/gomponents-htmx"
)

func countTodos(list []Instance) (remaining, completed, total int) {
	total = len(list)
	for _, t := range list {
		if t.Completed {
			completed++
		} else {
			remaining++
		}
	}
	return remaining, completed, total
}

func headerTallyHTML(all []Instance, oob bool) Node {
	remaining, completed, _ := countTodos(all)

	attrs := []Node{
		Class("tally"),
		ID("tally"),
		Attr("aria-live", "polite"),
	}
	if oob {
		attrs = append(attrs, hx.SwapOOB("outerHTML"))
	}

	attrs = append(attrs,
		Span(
			Strong(Class("tally-strong"), Text(fmt.Sprintf("%d", remaining))),
			Text(" left"),
		),
		Span(Class("tally-sep"), Attr("aria-hidden", "true"), Text("/")),
		Span(Text(fmt.Sprintf("%d done", completed))),
	)

	return Div(attrs...)
}

func progressTrackHTML(all []Instance, oob bool) Node {
	_, completed, total := countTodos(all)
	ratio := 0.0
	if total > 0 {
		ratio = float64(completed) / float64(total)
	}

	attrs := []Node{
		Class("progress-track"),
		ID("progressTrack"),
		Attr("aria-hidden", "true"),
	}
	if oob {
		attrs = append(attrs, hx.SwapOOB("outerHTML"))
	}

	attrs = append(attrs,
		Div(
			Class("progress-fill"),
			Style(fmt.Sprintf("transform: scaleX(%.4f)", ratio)),
		),
	)

	return Div(attrs...)
}

func stripHintHTML(filteredCount, totalCount int, query string, oob bool) Node {
	text := "Click any active task to edit"
	if strings.TrimSpace(query) != "" {
		text = fmt.Sprintf("%d of %d matching", filteredCount, totalCount)
	}

	attrs := []Node{
		Class("strip-hint"),
		ID("stripHint"),
	}
	if oob {
		attrs = append(attrs, hx.SwapOOB("outerHTML"))
	}
	attrs = append(attrs, Text(text))

	return Span(attrs...)
}

func todoHTML(t Instance) Node {
	itemClass := "todo-row"
	if t.Completed {
		itemClass += " is-completed"
	}

	checkLabel := "Complete task: " + t.Content
	if t.Completed {
		checkLabel = "Reopen task: " + t.Content
	}

	return Li(
		Class(itemClass),

		Div(
			Class("check-wrap"),
			Input(
				Name("Completed"),
				If(t.Completed, Checked()),
				Type("checkbox"),
				ID("complete_"+t.ID.String()),
				Class("check-input"),
				Attr("aria-label", checkLabel),
				hx.Put("/todos/"+t.ID.String()+"/complete"),
				hx.Include("#not_complete_"+t.ID.String()+", #search"),
				hx.Target("#todoList"),
				hx.Swap("innerHTML"),
			),
			Input(
				Name("Completed"),
				Type("hidden"),
				Value("false"),
				ID("not_complete_"+t.ID.String()),
			),
		),

		Div(
			Class("todo-text-wrap"),
			If(t.Completed, Span(Class("todo-completed-text"), Text(t.Content))),
			If(!t.Completed,
				Button(
					Type("button"),
					Class("todo-trigger"),
					Attr("aria-label", "Edit task: "+t.Content),
					Attr("hx-on::after-request", "if(event.detail.successful){document.getElementById('content').value=''}"),
					hx.Get("/todos/"+t.ID.String()+"/edit"),
					hx.Target("closest li"),
					hx.Swap("outerHTML settle:0ms"),

					Span(Text(t.Content)),
					Raw(`<svg class="todo-edit-glyph" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M17 3a2.85 2.83 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z"></path></svg>`),
				),
			),
		),

		Div(
			Class("row-actions"),
			Button(
				Type("button"),
				Class("icon-action icon-action-danger"),
				TitleAttr("Delete"),
				Attr("aria-label", "Delete task: "+t.Content),
				hx.Confirm("Are you sure you wish to delete this TODO?"),
				hx.Delete("/todos/"+t.ID.String()),
				hx.Include("#search"),
				hx.Target("#todoList"),
				hx.Swap("innerHTML"),
				Raw(`<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3 6h18"></path><path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"></path></svg>`),
				Span(Class("sr-only"), Text("Delete")),
			),
		),
	)
}

func todoListHTML(todos []Instance, query string) Group {
	if len(todos) == 0 {
		trimmed := strings.TrimSpace(query)
		if trimmed != "" {
			return Group{
				Li(
					Class("empty-state"),
					Role("status"),
					P(Class("empty-title"), Text("No matching tasks")),
					P(Class("empty-body"), Text(fmt.Sprintf("Nothing in your list matches “%s”.", trimmed))),
				),
			}
		}

		return Group{
			Li(
				Class("empty-state"),
				Role("status"),
				P(Class("empty-title"), Text("All clear")),
				P(Class("empty-body"), Text("Type a task above and press Enter to start your day.")),
			),
		}
	}

	active := make([]Instance, 0, len(todos))
	completed := make([]Instance, 0, len(todos))
	for _, t := range todos {
		if t.Completed {
			completed = append(completed, t)
		} else {
			active = append(active, t)
		}
	}

	els := make([]Node, 0, len(todos)+1)
	for _, todo := range active {
		els = append(els, todoHTML(todo))
	}

	if len(completed) > 0 {
		els = append(els,
			Li(
				Class("section-divider"),
				Role("presentation"),
				Attr("aria-hidden", "true"),
				Span(Text("Completed")),
				Span(Text(fmt.Sprintf("%d", len(completed)))),
			),
		)
		for _, todo := range completed {
			els = append(els, todoHTML(todo))
		}
	}

	return els
}
