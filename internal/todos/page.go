package todos

import (
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func page(yield Node) Node {
	return HTML(
		Head(
			Meta(Name("viewport"), Content("width=device-width, initial-scale=1")),
			Meta(Charset("utf-8")),

			TitleEl(Text("TodoX")),
			Link(Rel("stylesheet"), Href("/public/application.css")),
			Script(Src("https://unpkg.com/htmx.org@2.0.0/dist/htmx.min.js")),
			Script(Src("https://unpkg.com/hyperscript.org@0.9.8")),
		),

		Body(
			Div(
				Class("container"),
				H1(
					Class("page-title"),
					Text("TodoX List"),
				),

				// here goes the thing you want to render.
				yield,
			),
		),
	)
}
