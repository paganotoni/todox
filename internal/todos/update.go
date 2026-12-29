package todos

import (
	"net/http"
	"strings"

	"github.com/gofrs/uuid/v5"
	"go.leapkit.dev/core/server"
)

func Update(w http.ResponseWriter, r *http.Request) {
	todos := r.Context().Value("todoService").(*service)

	id := uuid.FromStringOrNil(r.PathValue("id"))
	todo, err := todos.Find(id)
	if err != nil {
		server.Error(w, err, http.StatusInternalServerError)

		return
	}

	r.ParseForm()
	if next := strings.TrimSpace(r.FormValue("content")); next != "" {
		todo.Content = next
	}

	err = todos.Update(&todo)
	if err != nil {
		server.Error(w, err, http.StatusInternalServerError)

		return
	}

	todoHTML(todo).Render(w)
}
