package main

import (
	"fmt"
	"strconv"
	"strings"

	"position-size-calculator/internal/calculator"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.NewWithID("com.codex.position-size-calculator")
	a.Settings().SetTheme(theme.LightTheme())

	w := a.NewWindow("Position Size Calculator")
	w.Resize(fyne.NewSize(820, 560))
	w.SetContent(buildUI(w))
	w.ShowAndRun()
}

func buildUI(w fyne.Window) fyne.CanvasObject {
	accountBalance := entry("10000")
	riskPercent := entry("1")
	entryPrice := entry("100")
	stopPrice := entry("95")
	targetPrice := entry("115")
	feePercent := entry("0")
	leverage := entry("1")

	outputs := map[string]*widget.Label{
		"risk":     resultLabel(),
		"distance": resultLabel(),
		"units":    resultLabel(),
		"value":    resultLabel(),
		"fees":     resultLabel(),
		"margin":   resultLabel(),
		"profit":   resultLabel(),
		"rr":       resultLabel(),
	}

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Account balance", Widget: accountBalance},
			{Text: "Risk %", Widget: riskPercent},
			{Text: "Entry price", Widget: entryPrice},
			{Text: "Stop price", Widget: stopPrice},
			{Text: "Target price", Widget: targetPrice},
			{Text: "Fee % per side", Widget: feePercent},
			{Text: "Leverage", Widget: leverage},
		},
	}

	calculate := func() {
		input, err := readInput(accountBalance, riskPercent, entryPrice, stopPrice, targetPrice, feePercent, leverage)
		if err != nil {
			dialog.ShowError(err, w)
			return
		}

		result, err := calculator.Calculate(input)
		if err != nil {
			dialog.ShowError(err, w)
			return
		}

		outputs["risk"].SetText(money(result.RiskAmount))
		outputs["distance"].SetText(fmt.Sprintf("%s (%s)", number(result.StopDistance), percent(result.StopDistancePct)))
		outputs["units"].SetText(number(result.PositionUnits))
		outputs["value"].SetText(money(result.PositionValue))
		outputs["fees"].SetText(fmt.Sprintf("%s total", money(result.EstimatedOpenFee+result.EstimatedCloseFee)))
		outputs["margin"].SetText(money(result.EstimatedMargin))

		if result.RewardRiskRatio > 0 {
			outputs["profit"].SetText(money(result.PotentialProfit))
			outputs["rr"].SetText(fmt.Sprintf("%.2f : 1", result.RewardRiskRatio))
		} else {
			outputs["profit"].SetText("-")
			outputs["rr"].SetText("-")
		}
	}

	calculateButton := widget.NewButtonWithIcon("Calculate", theme.ConfirmIcon(), calculate)
	resetButton := widget.NewButtonWithIcon("Reset", theme.ViewRefreshIcon(), func() {
		accountBalance.SetText("10000")
		riskPercent.SetText("1")
		entryPrice.SetText("100")
		stopPrice.SetText("95")
		targetPrice.SetText("115")
		feePercent.SetText("0")
		leverage.SetText("1")
		calculate()
	})

	for _, field := range []*widget.Entry{accountBalance, riskPercent, entryPrice, stopPrice, targetPrice, feePercent, leverage} {
		field.OnSubmitted = func(_ string) {
			calculate()
		}
	}

	results := container.NewVBox(
		widget.NewLabelWithStyle("Results", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		resultRow("Risk amount", outputs["risk"]),
		resultRow("Stop distance", outputs["distance"]),
		resultRow("Position units", outputs["units"]),
		resultRow("Position value", outputs["value"]),
		resultRow("Estimated fees", outputs["fees"]),
		resultRow("Estimated margin", outputs["margin"]),
		resultRow("Potential profit", outputs["profit"]),
		resultRow("Reward / risk", outputs["rr"]),
	)

	content := container.NewBorder(
		container.NewVBox(
			widget.NewLabelWithStyle("Position Size Calculator", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			widget.NewLabel("Size trades from account risk, entry, stop, target, fees, and leverage."),
		),
		container.NewHBox(calculateButton, resetButton),
		nil,
		nil,
		container.NewHSplit(
			container.NewPadded(form),
			container.NewPadded(results),
		),
	)

	calculate()
	return content
}

func entry(value string) *widget.Entry {
	e := widget.NewEntry()
	e.SetText(value)
	return e
}

func resultLabel() *widget.Label {
	label := widget.NewLabel("-")
	label.TextStyle = fyne.TextStyle{Bold: true}
	return label
}

func resultRow(name string, value *widget.Label) fyne.CanvasObject {
	return container.NewBorder(nil, nil, widget.NewLabel(name), nil, value)
}

func readInput(fields ...*widget.Entry) (calculator.Input, error) {
	values := make([]float64, len(fields))
	for i, field := range fields {
		value, err := parseNumber(field.Text)
		if err != nil {
			return calculator.Input{}, fmt.Errorf("%s must be a valid number", field.Text)
		}
		values[i] = value
	}

	return calculator.Input{
		AccountBalance: values[0],
		RiskPercent:    values[1],
		EntryPrice:     values[2],
		StopPrice:      values[3],
		TargetPrice:    values[4],
		FeePercent:     values[5],
		Leverage:       values[6],
	}, nil
}

func parseNumber(value string) (float64, error) {
	normalized := strings.ReplaceAll(strings.TrimSpace(value), ",", "")
	if normalized == "" {
		return 0, nil
	}
	return strconv.ParseFloat(normalized, 64)
}

func money(value float64) string {
	if value == 0 {
		return "-"
	}
	return "$" + number(value)
}

func percent(value float64) string {
	return fmt.Sprintf("%.2f%%", value)
}

func number(value float64) string {
	return strconv.FormatFloat(value, 'f', 2, 64)
}
