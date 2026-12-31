// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2022, Unikraft GmbH and The KraftKit Authors.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.
package tui

import (
	"image/color"
	"sync"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/muesli/termenv"
)

// HasDarkBackground queries the terminal one time. Call it before a program
// reads the terminal, because the program can get the reply.
var HasDarkBackground = sync.OnceValue(func() bool {
	if lipgloss.Writer.Profile <= colorprofile.ASCII {
		return true
	}

	return termenv.HasDarkBackground()
})

// Renderer returns a render function which reduces colors to the stdout profile.
func Renderer(style lipgloss.Style) func(...string) string {
	return func(strs ...string) string {
		return lipgloss.Sprint(style.Render(strs...))
	}
}

// AdaptiveRenderer is Renderer with the foreground set to light or dark from
// the terminal background, which it queries on the first render.
func AdaptiveRenderer(style lipgloss.Style, light, dark color.Color) func(...string) string {
	resolved := sync.OnceValue(func() lipgloss.Style {
		return style.Foreground(lipgloss.LightDark(HasDarkBackground())(light, dark))
	})

	return func(strs ...string) string {
		return lipgloss.Sprint(resolved().Render(strs...))
	}
}

var (
	TextTitle = Renderer(lipgloss.NewStyle().
			Bold(true))

	TextRed = Renderer(lipgloss.NewStyle().
		Foreground(lipgloss.Color("9")))

	TextWhiteBgRed = AdaptiveRenderer(lipgloss.NewStyle().
			Background(lipgloss.Color("9")),
		lipgloss.Color("15"), lipgloss.Color("0"))

	TextGreen = Renderer(lipgloss.NewStyle().
			Foreground(lipgloss.Color("10")))

	TextWhiteBgGreen = AdaptiveRenderer(lipgloss.NewStyle().
				Background(lipgloss.Color("10")),
		lipgloss.Color("15"), lipgloss.Color("0"))

	TextBlue = Renderer(lipgloss.NewStyle().
			Foreground(lipgloss.Color("12")))

	TextLightBlue = Renderer(lipgloss.NewStyle().
			Foreground(lipgloss.Color("14")))

	TextWhiteBgBlue = AdaptiveRenderer(lipgloss.NewStyle().
			Background(lipgloss.Color("12")),
		lipgloss.Color("15"), lipgloss.Color("0"))

	TextLightGray = Renderer(lipgloss.NewStyle().
			Foreground(lipgloss.Color("245")))

	TextYellow = Renderer(lipgloss.NewStyle().
			Foreground(lipgloss.Color("11")))
)
