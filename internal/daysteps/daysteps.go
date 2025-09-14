package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	personaldata "github.com/Yandex-Practicum/tracker/internal/personaldata"
	spentenergy "github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	var splitData []string
	splitData = strings.Split(datastring, ",")

	if len(splitData) != 2 {
		return fmt.Errorf("error data")
	}

	steps, err := strconv.Atoi(splitData[0])
	if err != nil {
		return err
	}

	times, err := time.ParseDuration(splitData[1])
	if err != nil {
		return err
	}
	if steps <= 0 || times <= 0 {
		return fmt.Errorf("error steps or duration")
	}
	ds.Steps = steps
	ds.Duration = times
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	if ds.Steps <= 0 || ds.Duration < 0 {
		return "", fmt.Errorf("error daysteps")
	}
	dist := spentenergy.Distance(ds.Steps, ds.Personal.Height)

	callories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, callories), nil

}
