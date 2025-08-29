package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	slice := strings.Split(datastring, ",")

	if len(slice) != 2 {
		err = fmt.Errorf("daysteps parse expected 2 elements, but received %d", len(slice))
		return err
	}

	ds.Steps, err = strconv.Atoi(slice[0])
	if err != nil {
		return fmt.Errorf("error converting steps: %w", err)
	}
	if ds.Steps <= 0 {
		return fmt.Errorf("error, steps <= 0 ")
	}

	ds.Duration, err = time.ParseDuration(slice[1])
	if err != nil {
		return fmt.Errorf("error parsing duration: %w", err)
	}
	if ds.Duration <= 0 {
		return fmt.Errorf("error, duration <= 0 ")
	}

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	dist := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	spentCal, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("error calculating daysteps spentenergy: %w", err)
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, spentCal), nil
}
