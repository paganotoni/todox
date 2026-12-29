package todos

import (
	"net/http"

	"go.leapkit.dev/core/server"
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"

	hx "maragu.dev/gomponents-htmx"
)

func Index(w http.ResponseWriter, r *http.Request) {
	todos := ServiceKey.MustGet(r.Context())

	list, err := todos.List()
	if err != nil {
		server.Error(w, err, http.StatusInternalServerError)

		return
	}

	cssPath := "/public/application.css"
	if vlr := server.Valuer(r.Context()); vlr != nil {
		if assetPath, ok := vlr.Value("assetPath").(func(string) (string, error)); ok {
			if p, err := assetPath("application.css"); err == nil {
				cssPath = p
			}
		}
	}

	p := page(
		cssPath,
		list,
		Group{
			Section(
				Class("capture-zone"),
				Attr("aria-label", "Add a new task"),
				Form(
					Class("todo-form"),
					hx.Post("/todos/"),
					hx.Target("#todoList"),
					Attr("hx-on::after-request", "if(event.detail.successful){this.reset();document.getElementById('search').value=''}"),
					Div(
						Class("capture-field"),
						Label(For("content"), Class("sr-only"), Text("New task")),
						Input(
							Type("text"),
							ID("content"),
							Name("Content"),
							Class("todo-input"),
							Placeholder("Add a task and press Enter..."),
							AutoComplete("off"),
							Attr("autofocus"),
							Required(),
						),
					),
					Button(Type("submit"), Class("btn btn-primary"), Text("Add task")),
				),
			),

			Section(
				Class("search-strip"),
				Attr("aria-label", "Search tasks"),
				Div(
					Class("search-field"),
					Raw(`<svg class="search-icon" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="11" cy="11" r="8"></circle><path d="m21 21-4.3-4.3"></path></svg>`),
					Label(For("search"), Class("sr-only"), Text("Search tasks")),
					Input(
						Class("search-input"),
						ID("search"),
						Type("search"),
						Name("keyword"),
						AutoComplete("off"),
						hx.Trigger("input changed delay:200ms, search, keyup delay:200ms"),
						hx.Get("/todos/search"),
						hx.Target("#todoList"),
						hx.Swap("innerHTML"),
						Placeholder("Search tasks..."),
					),
				),
				stripHintHTML(len(list), len(list), "", false),
			),

			Ul(
				ID("todoList"),
				Class("todo-list"),
				Attr("aria-label", "Tasks"),
				todoListHTML(list, ""),
			),
		},
	)

	p.Render(w)
}
