package calculator

import (
	"errors"
	"math"
)

type Input struct {
	AccountBalance float64
	RiskPercent    float64
	EntryPrice     float64
	StopPrice      float64
	TargetPrice    float64
	FeePercent     float64
	Leverage       float64
}

type Result struct {
	RiskAmount        float64
	StopDistance      float64
	StopDistancePct   float64
	PositionUnits     float64
	PositionValue     float64
	EstimatedOpenFee  float64
	EstimatedCloseFee float64
	EstimatedMargin   float64
	PotentialProfit   float64
	RewardRiskRatio   float64
}

func Calculate(in Input) (Result, error) {
	if in.AccountBalance <= 0 {
		return Result{}, errors.New("account balance must be greater than zero")
	}
	if in.RiskPercent <= 0 {
		return Result{}, errors.New("risk percent must be greater than zero")
	}
	if in.EntryPrice <= 0 {
		return Result{}, errors.New("entry price must be greater than zero")
	}
	if in.StopPrice <= 0 {
		return Result{}, errors.New("stop price must be greater than zero")
	}
	if in.EntryPrice == in.StopPrice {
		return Result{}, errors.New("entry and stop prices must be different")
	}
	if in.FeePercent < 0 {
		return Result{}, errors.New("fee percent cannot be negative")
	}
	if in.Leverage < 0 {
		return Result{}, errors.New("leverage cannot be negative")
	}

	stopDistance := math.Abs(in.EntryPrice - in.StopPrice)
	riskAmount := in.AccountBalance * (in.RiskPercent / 100)
	positionUnits := riskAmount / stopDistance
	positionValue := positionUnits * in.EntryPrice
	feeRate := in.FeePercent / 100
	openFee := positionValue * feeRate
	closeFee := positionValue * feeRate

	result := Result{
		RiskAmount:        riskAmount,
		StopDistance:      stopDistance,
		StopDistancePct:   stopDistance / in.EntryPrice * 100,
		PositionUnits:     positionUnits,
		PositionValue:     positionValue,
		EstimatedOpenFee:  openFee,
		EstimatedCloseFee: closeFee,
	}

	if in.Leverage > 0 {
		result.EstimatedMargin = positionValue / in.Leverage
	}

	if in.TargetPrice > 0 && in.TargetPrice != in.EntryPrice {
		rewardDistance := math.Abs(in.TargetPrice - in.EntryPrice)
		result.PotentialProfit = rewardDistance * positionUnits
		result.RewardRiskRatio = rewardDistance / stopDistance
	}

	return result, nil
}
