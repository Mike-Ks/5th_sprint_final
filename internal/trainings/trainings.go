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

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	slice := strings.Split(datastring, ",")
	if len(slice) != 3 {
		err = fmt.Errorf("training parse expected 3 elements, but received %d", len(slice))
		return err
	}

	t.Steps, err = strconv.Atoi(slice[0])
	if err != nil {
		return err
	}
	if t.Steps <= 0 {
		return fmt.Errorf("incorrect steps value: %d", t.Steps)
	}

	t.TrainingType = slice[1]

	t.Duration, err = time.ParseDuration(slice[2])
	if err != nil {
		return err
	}
	if t.Duration <= 0 {
		return fmt.Errorf("incorrect duration value: %d", t.Duration)
	}
	return nil

}

func (t Training) ActionInfo() (string, error) {
	dist := spentenergy.Distance(t.Steps, t.Personal.Height)
	meanSpd := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)

	if t.TrainingType == "Ходьба" {
		cal, _ := spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), dist, meanSpd, cal), nil
	}

	if t.TrainingType == "Бег" {
		cal, _ := spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), dist, meanSpd, cal), nil
	}

	return "", errors.New("неизвестный тип тренировки")
}
