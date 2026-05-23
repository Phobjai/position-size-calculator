package calculator

import "testing"

func TestCalculateLongPosition(t *testing.T) {
	got, err := Calculate(Input{
		AccountBalance: 10000,
		RiskPercent:    1,
		EntryPrice:     50,
		StopPrice:      48,
		TargetPrice:    56,
		FeePercent:     0.1,
		Leverage:       5,
	})
	if err != nil {
		t.Fatalf("Calculate returned error: %v", err)
	}

	assertClose(t, got.RiskAmount, 100)
	assertClose(t, got.StopDistance, 2)
	assertClose(t, got.PositionUnits, 50)
	assertClose(t, got.PositionValue, 2500)
	assertClose(t, got.EstimatedOpenFee, 2.5)
	assertClose(t, got.EstimatedCloseFee, 2.5)
	assertClose(t, got.EstimatedMargin, 500)
	assertClose(t, got.PotentialProfit, 300)
	assertClose(t, got.RewardRiskRatio, 3)
}

func TestCalculateRejectsEqualEntryAndStop(t *testing.T) {
	_, err := Calculate(Input{
		AccountBalance: 10000,
		RiskPercent:    1,
		EntryPrice:     50,
		StopPrice:      50,
	})
	if err == nil {
		t.Fatal("expected error for equal entry and stop")
	}
}

func assertClose(t *testing.T, got, want float64) {
	t.Helper()
	const epsilon = 0.0000001
	if got < want-epsilon || got > want+epsilon {
		t.Fatalf("got %f, want %f", got, want)
	}
}
