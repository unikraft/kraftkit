package textinput

import (
	"charm.land/lipgloss/v2"
	"github.com/erikgeiser/promptkit/textinput"

	"kraftkit.sh/tui"
)

var queryMark = tui.AdaptiveRenderer(lipgloss.NewStyle().
	Background(lipgloss.Color("12")),
	lipgloss.Color("0"), lipgloss.Color("15"))

// NewSpecify is a utility method used in a CLI context to prompt the user with
// a question to specify answer as string.
func NewTextInput(question, placeholder, defaultAns string) (string, error) {
	input := textinput.New(queryMark("[?] ") + question)
	input.Placeholder = placeholder
	input.InitialValue = defaultAns
	return input.RunPrompt()
}
