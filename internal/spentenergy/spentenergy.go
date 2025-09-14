package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || duration <= 0 || weight <= 0 || height <= 0 {
		return 0.0, fmt.Errorf("error WalkingSpentCallories")
	}
	return ((weight * MeanSpeed(steps, height, duration) * duration.Minutes()) / float64(minInH)) * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверяем данные на корректность: шаги,время, вес, рост > 0.
	if steps <= 0 || duration <= 0 || weight <= 0 || height <= 0 {
		return 0.0, fmt.Errorf("error RunningSpentCallories")
	}
	//Возвращаем соженные калории
	return (weight * MeanSpeed(steps, height, duration) * duration.Minutes()) / float64(minInH), nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// Проверяем данные на корректность: шаги >0, время > 0, вес > 0.
	if steps <= 0 || duration <= 0 || height <= 0 {
		fmt.Println("error MeanSpeed")
		return 0.0
	}
	//Определяем среднюю скорость.
	return Distance(steps, height) / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	//Определяем длину шага.
	steplenght := height * stepLengthCoefficient
	//Опредялем дистанцию в км.
	distance := (steplenght * float64(steps)) / float64(mInKm)
	return distance
}
