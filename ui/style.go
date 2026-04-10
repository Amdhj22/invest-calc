package ui

import (
	"charm.land/lipgloss/v2"
)

var (
	BoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#7D54F4")).
			Padding(1, 3).
			Width(80)

	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#7D56F4"))

	FocusedLabelStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#7D56F4")).
				Bold(true)

	LabelStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFFFFF"))
				
	BlurredLabelStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#555555"))

	ErrorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF5555"))

	HintStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#555555")).
			Italic(true)

	BarStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#04B575"))

	ValueStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#AAAAAA"))

	FinalStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#04B575"))

	ProfitStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFB86C")) 
)
