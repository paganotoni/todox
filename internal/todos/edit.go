package todos

import (
	"net/http"

	"github.com/gofrs/uuid/v5"
	"go.leapkit.dev/core/server"
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"

	hx "maragu.dev/gomponents-htmx"
)

func Edit(w http.ResponseWriter, r *http.Request) {
	todos := r.Context().Value("todoService").(*service)

	id := uuid.FromStringOrNil(r.PathValue("id"))
	todo, err := todos.Find(id)
	if err != nil {
		server.Error(w, err, http.StatusInternalServerError)

		return
	}

	el := Li(
		Class("todo-row is-editing-row"),

		hx.Get("/todos/"+todo.ID.String()+"/show"),
		hx.Swap("outerHTML"),
		hx.Trigger("keyup[event.keyCode==27] from:window"),

		Form(
			Class("edit-form"),

			hx.Put("/todos/"+todo.ID.String()),
			hx.Swap("outerHTML"),
			hx.Target("closest li"),

			Div(
				Class("edit-controls"),
				Label(For("edit-"+todo.ID.String()), Class("sr-only"), Text("Edit task")),
				Input(
					ID("edit-"+todo.ID.String()),
					Value(todo.Content),
					Type("text"),
					Name("content"),
					Class("todo-input"),
					AutoComplete("off"),
					Attr("autofocus"),
				),
				Button(
					Type("submit"),
					Class("btn btn-primary"),
					Text("Save"),
				),
				Button(
					Type("button"),
					Class("btn btn-ghost"),
					hx.Get("/todos/"+todo.ID.String()+"/show"),
					hx.Target("closest li"),
					hx.Swap("outerHTML"),
					Text("Cancel"),
				),
			),
			P(
				Class("edit-hint"),
				Text("Press Enter to save · Esc to cancel"),
			),
		),
	)

	el.Render(w)
}
