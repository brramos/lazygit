package presentation

import (
	"github.com/jesseduffield/lazygit/pkg/gui/style"
)

// StatusSection renders a titled section of the status panel's main view. The
// body is either a rendered table or, when there's nothing to show or the fetch
// failed, a single line explaining why; the title is there either way so that a
// failure is attributed to the right section.
func StatusSection(title string, body string) string {
	return style.AttrBold.Sprint(title) + "\n\n" + body
}
