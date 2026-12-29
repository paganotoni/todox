package todos

import (
	"net/http"
	"strings"

	"github.com/gofrs/uuid/v5"
	"go.leapkit.dev/core/form"
	"go.leapkit.dev/core/form/validate"
	"go.leapkit.dev/core/server"
)

func Update(w http.ResponseWriter, r *http.Request) {
	todos := ServiceKey.MustGet(r.Context())

	id := uuid.FromStringOrNil(r.PathValue("id"))
	todo, err := todos.Find(id)
	if err != nil {
		server.Error(w, err, http.StatusInternalServerError)

		return
	}

	var input struct {
		Content string `form:"content"`
	}
	if err := form.Decode(r, &input); err != nil {
		server.Error(w, err, http.StatusBadRequest)

		return
	}

	errs := form.Validate(r, validate.Fields(
		validate.Field("content", validate.Required()),
	))
	if !errs.HasAny() {
		todo.Content = strings.TrimSpace(input.Content)
	}

	if err := todos.Update(&todo); err != nil {
		server.Error(w, err, http.StatusInternalServerError)

		return
	}

	todoHTML(todo).Render(w)
}
