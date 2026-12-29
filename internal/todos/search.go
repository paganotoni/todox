package todos

import (
	"net/http"

	"go.leapkit.dev/core/server"
	. "maragu.dev/gomponents"
)

func SearchItem(w http.ResponseWriter, r *http.Request) {
	todos := r.Context().Value("todoService").(*service)
	keyword := r.FormValue("keyword")

	list, err := todos.Search(keyword)
	if err != nil {
		server.Error(w, err, http.StatusInternalServerError)

		return
	}

	all, err := todos.List()
	if err != nil {
		server.Error(w, err, http.StatusInternalServerError)

		return
	}

	Group{
		todoListHTML(list, keyword),
		stripHintHTML(len(list), len(all), keyword, true),
	}.Render(w)
}
