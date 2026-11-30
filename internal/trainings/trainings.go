package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

const (
	running            = "Бег"
	walking            = "Ходьба"
	trainingInfoFormat = "Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n"
)

// Training содержит данные тренировки и встроенные персональные данные.
type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// Parse разбирает "шаги,тип,длительность". При ошибке структура не меняется.
// Неизвестный тип сохраняется; его проверяет ActionInfo.
func (t *Training) Parse(datastring string) (err error) {
	fields := strings.Split(datastring, ",")
	if len(fields) != 3 {
		return fmt.Errorf("ожидалось 3 поля данных тренировки, получено %d", len(fields))
	}
	steps, err := strconv.Atoi(fields[0])
	if err != nil {
		return fmt.Errorf("количество шагов: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("количество шагов должно быть положительным: %d", steps)
	}
	duration, err := time.ParseDuration(fields[2])
	if err != nil {
		return fmt.Errorf("длительность тренировки: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("длительность тренировки должна быть положительной: %v", duration)
	}

	t.Steps = steps
	t.TrainingType = fields[1]
	t.Duration = duration
	return nil
}

// ActionInfo возвращает сведения о беге или ходьбе, либо пустую строку и ошибку.
func (t Training) ActionInfo() (string, error) {
	var calories float64
	var err error
	switch t.TrainingType {
	case running:
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case walking:
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	if err != nil {
		return "", err
	}

	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	return fmt.Sprintf(trainingInfoFormat, t.TrainingType, t.Duration.Hours(), distance, speed, calories), nil
}
