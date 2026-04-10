package ui

import (
	"fmt"
	"investment-calc/calc"
	"investment-calc/types"
	"math"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
)

// fieldLabels must match the order of Field* constants in the types package.
var fieldLabels = []string{"Amount", "Additional", "Years", "Rate"}

func InputView(inputs []textinput.Model, focused int, err string) string {
	var sb strings.Builder
	sb.WriteString(TitleStyle.Render("Investment Calculator"))
	sb.WriteString("\n\n")

	for i, input := range inputs {
		if i == focused {
			sb.WriteString(FocusedLabelStyle.Render("> " + fieldLabels[i]))
		} else {
			sb.WriteString(BlurredLabelStyle.Render("  " + fieldLabels[i]))
		}
		sb.WriteString("\n")
		sb.WriteString(input.View())
		sb.WriteString("\n\n")
	}

	if err != "" {
		sb.WriteString(ErrorStyle.Render("⚠ " + err))
		sb.WriteString("\n\n")
	}

	sb.WriteString(HintStyle.Render("Tab to switch fields, Enter to calculate, Ctrl+C or q to quit."))
	return sb.String()
}

func ResultView(inputs []textinput.Model) string {
	amount, _ := strconv.ParseFloat(inputs[types.FieldAmount].Value(), 64)
	additional, _ := strconv.ParseFloat(inputs[types.FieldAdd].Value(), 64)
	years, _ := strconv.Atoi(inputs[types.FieldYears].Value())
	rate, _ := strconv.ParseFloat(inputs[types.FieldRate].Value(), 64)

	results := calc.Growth(amount, additional, rate, years)
	final := results[len(results)-1].Value
	principal := calc.TotalPrincipal(amount, additional, years)
	profit := final - principal
	profitRatio := profit / principal * 100
	maxBar := 28.0

	var sb strings.Builder
	sb.WriteString(TitleStyle.Render("📊 Investment Growth Over Time"))
	sb.WriteString("\n\n")

	for _, r := range results {
		ratio := r.Value / final
		barLen := int(math.Round(ratio * maxBar))
		if barLen < 1 {
			barLen = 1
		}

		bar := BarStyle.Render(strings.Repeat("█", barLen))
		val := ValueStyle.Render(fmt.Sprintf(" %s$", calc.FormatNumber(int64(r.Value))))
		sb.WriteString(fmt.Sprintf("%2dY %s%s\n", r.Year, bar, val))
	}

	sb.WriteString("\n")
	sb.WriteString(fmt.Sprintf("%s %s$\n",
		LabelStyle.Render("Total Investment:  "),
		ValueStyle.Render(calc.FormatNumber(int64(principal))),
	))
	sb.WriteString(fmt.Sprintf("%s %s$ (%.2f%%)\n",
		LabelStyle.Render("Total Profit:  "),
		ProfitStyle.Render(calc.FormatNumber(int64(profit))),
		profitRatio,
	))
	sb.WriteString(fmt.Sprintf("%s %s$\n\n",
		LabelStyle.Render("Final Value:  "),
		FinalStyle.Render(calc.FormatNumber(int64(final))),
	))
	sb.WriteString(HintStyle.Render("r Retry •  ctrl+c or q Quit"))
	return sb.String()
}
