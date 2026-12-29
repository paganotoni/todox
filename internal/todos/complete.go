package todos

import (
	"net/http"
	"strings"

	"github.com/gofrs/uuid/v5"
	"go.leapkit.dev/core/form"
	"go.leapkit.dev/core/server"
	. "maragu.dev/gomponents"
)

func Complete(w http.ResponseWriter, r *http.Request) {
	todos := ServiceKey.MustGet(r.Context())

	id := uuid.FromStringOrNil(r.PathValue("id"))
	todo, err := todos.Find(id)
	if err != nil {
		server.Error(w, err, http.StatusInternalServerError)

		return
	}

	var input struct {
		Completed string `form:"Completed"`
		Keyword   string `form:"keyword"`
	}
	if err := form.Decode(r, &input); err != nil {
		server.Error(w, err, http.StatusBadRequest)

		return
	}

	todo.Completed = input.Completed != "false"
	err = todos.SetCompleted(todo.ID, todo.Completed)
	if err != nil {
		server.Error(w, err, http.StatusInternalServerError)

		return
	}

	all, err := todos.List()
	if err != nil {
		server.Error(w, err, http.StatusInternalServerError)

		return
	}

	visible := all
	if strings.TrimSpace(input.Keyword) != "" {
		visible, err = todos.Search(input.Keyword)
		if err != nil {
			server.Error(w, err, http.StatusInternalServerError)

			return
		}
	}

	Group{
		todoListHTML(visible, input.Keyword),
		headerTallyHTML(all, true),
		progressTrackHTML(all, true),
		stripHintHTML(len(visible), len(all), input.Keyword, true),
	}.Render(w)
}
