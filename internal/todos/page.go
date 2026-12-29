package todos

import (
	"todox/public"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func page(all []Instance, yield Node) Node {
	return Doctype(
		HTML(
			Lang("en"),
			Head(
				Meta(Name("viewport"), Content("width=device-width, initial-scale=1")),
				Meta(Charset("utf-8")),

				TitleEl(Text("TodoX")),
				Link(Rel("stylesheet"), Href(public.Path("application.css"))),
				Script(Src("https://unpkg.com/htmx.org@2.0.0/dist/htmx.min.js")),
				Script(Src("https://unpkg.com/hyperscript.org@0.9.8")),
				Script(Raw(`
					(function(){
						try {
							var t = localStorage.getItem('todox-theme');
							if (t === 'light' || t === 'dark') document.documentElement.setAttribute('data-theme', t);
						} catch(e) {}
					})();
				`)),
			),

			Body(
				Main(
					Class("sheet"),
					Attr("aria-label", "TodoX Task Sheet"),
					Header(
						Class("sheet-header"),
						Div(
							Class("brand"),
							H1(
								Class("page-title"),
								Text("TodoX"),
							),
							P(
								Class("page-subtitle"),
								Text("Stay focused on what matters today."),
							),
						),
						Div(
							Class("header-meta"),
							headerTallyHTML(all, false),
							Button(
								Type("button"),
								Class("theme-btn"),
								ID("themeToggle"),
								Attr("aria-label", "Toggle light and dark theme"),
								TitleAttr("Toggle light / dark theme"),
								Raw(`<svg id="themeIconSun" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="4"></circle><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41"></path></svg>`),
								Raw(`<svg id="themeIconMoon" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" style="display:none"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"></path></svg>`),
							),
						),
						progressTrackHTML(all, false),
					),

					yield,
				),
				Footer(
					Class("sheet-footer"),
					Span(Text("Go · HTMX · SQLite")),
					Span(
						Raw(`<kbd class="kbd">N</kbd> new · <kbd class="kbd">/</kbd> search · <kbd class="kbd">Esc</kbd> cancel`),
					),
				),
				Script(Raw(`
					(function(){
						var btn = document.getElementById('themeToggle');
						var sun = document.getElementById('themeIconSun');
						var moon = document.getElementById('themeIconMoon');
						function current() {
							var explicit = document.documentElement.getAttribute('data-theme');
							if (explicit === 'light' || explicit === 'dark') return explicit;
							return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
						}
						function sync() {
							var dark = current() === 'dark';
							if (sun) sun.style.display = dark ? 'block' : 'none';
							if (moon) moon.style.display = dark ? 'none' : 'block';
						}
						if (btn) {
							btn.addEventListener('click', function(){
								var next = current() === 'dark' ? 'light' : 'dark';
								document.documentElement.setAttribute('data-theme', next);
								try { localStorage.setItem('todox-theme', next); } catch(e) {}
								sync();
							});
							sync();
						}
						document.addEventListener('keydown', function(e){
							var tag = document.activeElement && document.activeElement.tagName;
							if (tag === 'INPUT' || tag === 'TEXTAREA') return;
							if (e.key === '/') {
								e.preventDefault();
								var s = document.getElementById('search');
								if (s) s.focus();
							} else if (e.key === 'n' || e.key === 'N') {
								e.preventDefault();
								var c = document.getElementById('content');
								if (c) c.focus();
							}
						});
					})();
				`)),
			),
		),
	)
}
