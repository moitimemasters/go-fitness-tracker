package daysteps

import (
	"testing"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
)

func TestParsePreservesDayStepsOnError(t *testing.T) {
	steps := DaySteps{Personal: personaldata.Personal{Name: "Иван", Weight: 75, Height: 1.75}}
	if err := steps.Parse("1000,30m"); err != nil {
		t.Fatal(err)
	}
	want := steps
	for _, input := range []string{"", "0,1h", "2000,invalid", "2000,0s", "999999999999999999999999,1h"} {
		t.Run(input, func(t *testing.T) {
			if err := steps.Parse(input); err == nil {
				t.Fatal("ожидалась ошибка")
			}
			if steps != want {
				t.Fatalf("ошибка изменила прогулку: %+v, ожидалось %+v", steps, want)
			}
		})
	}
	if err := steps.Parse("2000,1h"); err != nil {
		t.Fatal(err)
	}
	if steps.Steps != 2000 || steps.Duration != time.Hour || steps.Personal != want.Personal {
		t.Fatalf("следующая запись разобрана неверно: %+v", steps)
	}
}
