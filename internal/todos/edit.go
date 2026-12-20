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
		Class("todo-item-edit"),

		hx.Get("/todos/"+todo.ID.String()+"/show"),
		hx.Swap("outerHTML"),
		hx.Trigger("keyup[event.keyCode==27] from:window"),

		Form(
			Class("todo-edit-form"),

			hx.Put("/todos/"+todo.ID.String()),
			hx.Swap("outerHTML"),
			hx.Target("closest li"),

			Input(
				Value(todo.Content), Type("text"), Name("content"), Class("todo-input"), Attr("autofocus"),
			),
			Button(
				Class("btn btn-success"),
				Text("Save"),
			),
		),
		P(
			Class("todo-edit-hint"),
			Text("Press Esc to cancel"),
		),
	)

	el.Render(w)
}
