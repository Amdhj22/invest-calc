package model

import (
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"investment-calc/calc"
	"investment-calc/types"
	"investment-calc/ui"
)

type Step int

const (
	StepInput Step = iota
	StepResult
)

type Model struct {
	Step    Step
	Inputs  [types.FieldCount]textinput.Model
	Focused int
	Err     string
}

func New() Model {
	placeholders := []string{"Amount", "Additional", "Years", "Rate"}

	var inputs [types.FieldCount]textinput.Model
	for i := range types.FieldCount {
		ti := textinput.New()
		ti.Placeholder = placeholders[i]
		ti.CharLimit = 20
		ti.SetWidth(30)
		inputs[i] = ti
	}

	inputs[0].Focus()

	return Model{
		Step:    StepInput,
		Inputs:  inputs,
		Focused: 0,
	}
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "r":
			if m.Step == StepResult {
				return New(), textinput.Blink
			}
		case "tab", "down":
			if m.Step == StepInput {
				m = m.nextFocus()
				return m, textinput.Blink
			}
		case "shift+tab", "up":
			if m.Step == StepInput {
				m = m.prevFocus()
				return m, textinput.Blink
			}
		case "enter":
			if m.Step == StepInput {
				if m.Focused < types.FieldCount-1 {
					m = m.nextFocus()
					return m, textinput.Blink
				}
				errMsg := calc.Validate(
					m.Inputs[types.FieldAmount].Value(),
					m.Inputs[types.FieldAdd].Value(),
					m.Inputs[types.FieldYears].Value(),
					m.Inputs[types.FieldRate].Value(),
				)
				if errMsg != "" {
					m.Err = errMsg
					return m, nil
				}
				m.Err = ""
				m.Step = StepResult
				return m, nil
			}
		}
	}

	if m.Step == StepInput {
		var cmd tea.Cmd
		m.Inputs[m.Focused], cmd = m.Inputs[m.Focused].Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) View() tea.View {
	var content string
	switch m.Step {
	case StepInput:
		content = ui.BoxStyle.Render(ui.InputView(m.Inputs[:], m.Focused, m.Err))
	case StepResult:
		content = ui.BoxStyle.Render(ui.ResultView(m.Inputs[:]))
	}

	v := tea.NewView(content)
	v.AltScreen = false

	return v
}

func (m Model) nextFocus() Model {
	m.Inputs[m.Focused].Blur()
	m.Focused = (m.Focused + 1) % types.FieldCount
	m.Inputs[m.Focused].Focus()
	return m
}

func (m Model) prevFocus() Model {
	m.Inputs[m.Focused].Blur()
	m.Focused = (m.Focused - 1 + types.FieldCount) % types.FieldCount
	m.Inputs[m.Focused].Focus()
	return m
}
