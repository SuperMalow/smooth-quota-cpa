package web

import (
	_ "embed"
	"strings"
)

//go:embed index.html
var IndexHTML string

//go:embed app.css
var AppCSS string

//go:embed app.js
var AppJS string

// BundledHTML returns a self-contained HTML document with CSS and JS inlined
// so CPA's single /v0/resource/plugins/smooth-quota-cpa/ui resource route serves
// the full dashboard with zero extra asset route noise in the Management Center menu.
func BundledHTML() string {
	html := strings.Replace(
		IndexHTML,
		`<link rel="stylesheet" href="./app.css" />`,
		"<style>\n"+AppCSS+"\n</style>",
		1,
	)
	html = strings.Replace(
		html,
		`<script defer src="./app.js"></script>`,
		"<script>\n"+AppJS+"\n</script>",
		1,
	)
	return html
}
