package todos

import (
	"net/http"
	"strings"

	"go.leapkit.dev/core/form"
	"go.leapkit.dev/core/form/validate"
	"go.leapkit.dev/core/server"
	. "maragu.dev/gomponents"
)

func Create(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Content string `form:"Content"`
	}
	if err := form.Decode(r, &input); err != nil {
		server.Error(w, err, http.StatusBadRequest)

		return
	}

	todos := ServiceKey.MustGet(r.Context())
	errs := form.Validate(r, validate.Fields(
		validate.Field("Content", validate.Required()),
	))

	if !errs.HasAny() {
		todo := Instance{
			Content:   strings.TrimSpace(input.Content),
			Completed: false,
		}

		if err := todos.Create(&todo); err != nil {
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
