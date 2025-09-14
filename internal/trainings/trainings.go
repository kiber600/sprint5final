package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	personaldata "github.com/Yandex-Practicum/tracker/internal/personaldata"
	spentenergy "github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	Personal     personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	//Разделяем строку на отдельные значения в местах ",".
	splitData := strings.Split(datastring, ",")
	if len(splitData) != 3 {
		return fmt.Errorf("error Parse")
	}
	//Преобразовываем значение кол-ва шагов из типа string в int.
	steps, err := strconv.Atoi(splitData[0])
	if err != nil {
		return err
	} else if steps <= 0 {
		return fmt.Errorf("error steps")
	}
	//Записываем тип тренировки.
	t.TrainingType = splitData[1]
	//Получаем продолжительность тренировки.
	times, err := time.ParseDuration(splitData[2])
	if err != nil {
		return err
	} else if times <= 0 {
		return fmt.Errorf("error duration")
	}
	t.Duration = times //Записываем продолжительность тренировки в структуру Training.
	t.Steps = steps    //Записываем кол-во шагов в структуру Training.
	return nil

}

func (t Training) ActionInfo() (string, error) {

	//Получаем дистанцию в км из пакета spentenergy.
	dist := spentenergy.Distance(t.Steps, t.Personal.Height)
	//Получаем среднюю скорость из пакета spentenergy.
	aveSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	walkingCalories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	runningCalories, err := spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	if err != nil {
		return "", err
	}

	switch t.TrainingType {
	case "Ходьба":
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), dist, aveSpeed, walkingCalories), nil

	case "Бег":
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), dist, aveSpeed, runningCalories), nil

	default:
		return "", fmt.Errorf("error")
	}
}
