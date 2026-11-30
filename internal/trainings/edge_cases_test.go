package trainings

import (
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
)

func TestParsePreservesTrainingOnError(t *testing.T) {
	training := Training{Personal: personaldata.Personal{Name: "Иван", Weight: 75, Height: 1.75}}
	if err := training.Parse("1000,Бег,30m"); err != nil {
		t.Fatal(err)
	}
	want := training
	for _, input := range []string{"", "0,Ходьба,1h", "2000,Ходьба,invalid", "2000,Ходьба,0s", "999999999999999999999999,Бег,1h"} {
		t.Run(input, func(t *testing.T) {
			if err := training.Parse(input); err == nil {
				t.Fatal("ожидалась ошибка")
			}
			if training != want {
				t.Fatalf("ошибка изменила тренировку: %+v, ожидалось %+v", training, want)
			}
		})
	}
	if err := training.Parse("2000,Ходьба,1h"); err != nil {
		t.Fatal(err)
	}
	if training.Steps != 2000 || training.Duration != time.Hour || training.TrainingType != "Ходьба" || training.Personal != want.Personal {
		t.Fatalf("следующая запись разобрана неверно: %+v", training)
	}
}

func TestParseWrapsStepError(t *testing.T) {
	var training Training
	err := training.Parse("abc,Бег,1h")
	var numberError *strconv.NumError
	if !errors.As(err, &numberError) {
		t.Fatalf("потеряна причина ошибки числа: %v", err)
	}
}

func TestActionInfoErrors(t *testing.T) {
	training := Training{Steps: 1000, Duration: time.Hour, Personal: personaldata.Personal{Weight: 75, Height: 1.75}}
	if err := training.Parse("1000,Плавание,1h"); err != nil {
		t.Fatalf("парсер должен сохранить неизвестный тип: %v", err)
	}
	info, err := training.ActionInfo()
	if info != "" || err == nil || err.Error() != "неизвестный тип тренировки" {
		t.Fatalf("неверная ошибка неизвестного типа: %q, %v", info, err)
	}
	for _, trainingType := range []string{"Бег", "Ходьба"} {
		training.TrainingType = trainingType
		training.Duration = 0
		if info, err := training.ActionInfo(); info != "" || err == nil {
			t.Fatalf("некорректная длительность дала отчёт: %q, %v", info, err)
		}
	}
}
