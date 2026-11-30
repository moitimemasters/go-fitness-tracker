package spentenergy

import (
	"fmt"
	"math"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// WalkingSpentCalories возвращает калории при ходьбе или ноль и ошибку
// при некорректных входных данных.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	calories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}
	return calories * walkingCaloriesCoefficient, nil
}

// RunningSpentCalories требует положительные шаги и длительность,
// а также положительные конечные вес (кг) и рост (м).
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть положительным: %d", steps)
	}
	if !positiveFinite(weight) {
		return 0, fmt.Errorf("вес должен быть положительным конечным числом: %v", weight)
	}
	if !positiveFinite(height) {
		return 0, fmt.Errorf("рост должен быть положительным конечным числом: %v", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("длительность должна быть положительной: %v", duration)
	}

	speed := MeanSpeed(steps, height, duration)
	return weight * speed * duration.Minutes() / minInH, nil
}

// MeanSpeed возвращает скорость в км/ч; при некорректных параметрах — ноль.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps < 0 || !positiveFinite(height) || duration <= 0 {
		return 0
	}
	return Distance(steps, height) / duration.Hours()
}

// Distance переводит число шагов и рост в метрах в дистанцию в километрах.
func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	return float64(steps) * stepLength / mInKm
}

func positiveFinite(value float64) bool {
	return value > 0 && !math.IsInf(value, 0)
}
