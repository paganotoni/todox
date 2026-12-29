package todos

import (
	"net/http"
	"strings"

	"go.leapkit.dev/core/server"
	. "maragu.dev/gomponents"
)

func Create(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		server.Error(w, err, http.StatusInternalServerError)

		return
	}

	todos := r.Context().Value("todoService").(*service)
	content := strings.TrimSpace(r.FormValue("Content"))

	if content != "" {
		todo := Instance{
			Content:   content,
			Completed: false,
		}

		err = todos.Create(&todo)
		if err != nil {
			server.Error(w, err, http.StatusInternalServerError)

			return
		}
	}

	list, err := todos.List()
	if err != nil {
		server.Error(w, err, http.StatusInternalServerError)

		return
	}

	Group{
		todoListHTML(list, ""),
		headerTallyHTML(list, true),
		progressTrackHTML(list, true),
		stripHintHTML(len(list), len(list), "", true),
	}.Render(w)
}
