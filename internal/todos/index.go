package todos

import (
	"net/http"

	"go.leapkit.dev/core/server"
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"

	hx "maragu.dev/gomponents-htmx"
)

func Index(w http.ResponseWriter, r *http.Request) {
	todos := r.Context().Value("todoService").(*service)

	list, err := todos.List()
	if err != nil {
		server.Error(w, err, http.StatusInternalServerError)

		return
	}

	p := page(
		Div(
			Class("todo-app"),
			Div(
				Class("search-wrap"),
				Input(
					Class("search-input"),
					ID("search"), Type("search"), Name("keyword"),
					hx.Trigger("keyup delay:200ms"), hx.Get("/todos/search"), hx.Target("#todoList"), hx.Swap("innerHTML"),
					Placeholder("Type in to search"),
				),
			),

			Div(
				Class("todo-form-card"),
				Attr("_", "on htmx:afterRequest if detail.successful tell [#content,#search] set you.value to ''"),
				Form(
					Class("todo-form"),
					hx.Post("/todos/"), hx.Target("#todoList"),
					Input(Type("text"), ID("content"), Name("Content"), Class("todo-input"), Placeholder("TODO Content"), Attr("autofocus")),
					Button(Class("btn btn-primary"), Text("Create")),
				),
			),

			Hr(Class("divider")),
			Ul(
				ID("todoList"),
				Class("todo-list"),
				todoListHTML(list),
			),
		),
	)

	p.Render(w)
}
