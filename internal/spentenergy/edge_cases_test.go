package spentenergy

import (
	"math"
	"testing"
	"time"
)

func TestMeanSpeedNegativeSteps(t *testing.T) {
	if speed := MeanSpeed(-1, 1.75, time.Hour); speed != 0 {
		t.Fatalf("отрицательные шаги дали скорость %v", speed)
	}
}

func TestCaloriesRejectNonFiniteAndZeroDimensions(t *testing.T) {
	calculations := []struct {
		name      string
		calculate func(int, float64, float64, time.Duration) (float64, error)
	}{
		{"бег", RunningSpentCalories},
		{"ходьба", WalkingSpentCalories},
	}
	for _, calculation := range calculations {
		t.Run(calculation.name, func(t *testing.T) {
			for _, value := range []float64{0, math.NaN(), math.Inf(1), math.Inf(-1)} {
				if calories, err := calculation.calculate(1000, value, 1.75, time.Hour); calories != 0 || err == nil {
					t.Fatalf("некорректный вес %v: калории %v, ошибка %v", value, calories, err)
				}
				if calories, err := calculation.calculate(1000, 75, value, time.Hour); calories != 0 || err == nil {
					t.Fatalf("некорректный рост %v: калории %v, ошибка %v", value, calories, err)
				}
			}
		})
	}
}
