package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

const dayInfoFormat = "Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n"

// DaySteps содержит шаги, длительность прогулки и персональные данные.
type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// Parse разбирает "шаги,длительность". При ошибке структура не меняется.
func (ds *DaySteps) Parse(datastring string) (err error) {
	fields := strings.Split(datastring, ",")
	if len(fields) != 2 {
		return fmt.Errorf("ожидалось 2 поля данных прогулки, получено %d", len(fields))
	}
	steps, err := strconv.Atoi(fields[0])
	if err != nil {
		return fmt.Errorf("количество шагов: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("количество шагов должно быть положительным: %d", steps)
	}
	duration, err := time.ParseDuration(fields[1])
	if err != nil {
		return fmt.Errorf("длительность прогулки: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("длительность прогулки должна быть положительной: %v", duration)
	}

	ds.Steps = steps
	ds.Duration = duration
	return nil
}

// ActionInfo возвращает сведения о прогулке, либо пустую строку и ошибку.
func (ds DaySteps) ActionInfo() (string, error) {
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	return fmt.Sprintf(dayInfoFormat, ds.Steps, distance, calories), nil
}
