package todos

import (
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func page(yield Node) Node {
	return Doctype(
		HTML(
			Lang("en"),
			Head(
				Meta(Name("viewport"), Content("width=device-width, initial-scale=1")),
				Meta(Charset("utf-8")),

				TitleEl(Text("TodoX")),
				Link(Rel("stylesheet"), Href("/public/application.css")),
				Script(Src("https://unpkg.com/htmx.org@2.0.0/dist/htmx.min.js")),
				Script(Src("https://unpkg.com/hyperscript.org@0.9.8")),
			),

			Body(
				Main(
					Class("container"),
					Header(
						Class("page-header"),
						H1(
							Class("page-title"),
							Text("TodoX List"),
						),
						P(
							Class("page-subtitle"),
							Text("Stay focused on what matters today."),
						),
					),

					// here goes the thing you want to render.
					yield,
				),
			),
		),
	)
}
