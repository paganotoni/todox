package todos

import (
	"net/http"
	"strings"

	"github.com/gofrs/uuid/v5"
	"go.leapkit.dev/core/server"
	. "maragu.dev/gomponents"
)

func Complete(w http.ResponseWriter, r *http.Request) {
	todos := r.Context().Value("todoService").(*service)

	id := uuid.FromStringOrNil(r.PathValue("id"))
	todo, err := todos.Find(id)
	if err != nil {
		server.Error(w, err, http.StatusInternalServerError)

		return
	}

	todo.Completed = r.FormValue("Completed") != "false"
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

	keyword := r.FormValue("keyword")
	visible := all
	if strings.TrimSpace(keyword) != "" {
		visible, err = todos.Search(keyword)
		if err != nil {
			server.Error(w, err, http.StatusInternalServerError)

			return
		}
	}

	Group{
		todoListHTML(visible, keyword),
		headerTallyHTML(all, true),
		progressTrackHTML(all, true),
		stripHintHTML(len(visible), len(all), keyword, true),
	}.Render(w)
}
