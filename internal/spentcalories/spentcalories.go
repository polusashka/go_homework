package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	dataError := errors.New("not enough data or invalid data")
	stepsConvError := errors.New("steps convertation error")
	durParseError := errors.New("duration convertation error")
	parsedData := strings.Split(data, ",")
	if len(parsedData) != 3 {
		return 0, "", 0, dataError
	}
	steps, errInt := strconv.Atoi(parsedData[0])
	if errInt != nil {
		return 0, "", 0, stepsConvError
	}
	duration, errDur := time.ParseDuration(parsedData[2])
	if errDur != nil {
		return 0, "", 0, durParseError
	}
	if steps <= 0 || duration <= 0 {
		return 0, "", 0, dataError
	}
	return steps, parsedData[1], duration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	return stepLength * float64(steps) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	return distance(steps, height) / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	activityTypeError := errors.New("неизвестный тип тренировки")
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
	}
	switch activity {
	case "Ходьба":
		distance := distance(steps, height)
		speed := meanSpeed(steps, height, duration)
		calories, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, duration.Hours(), distance, speed, calories), nil
	case "Бег":
		distance := distance(steps, height)
		speed := meanSpeed(steps, height, duration)
		calories, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, duration.Hours(), distance, speed, calories), nil
	default:
		return "", activityTypeError
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	dataError := errors.New("incorrect input data")
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, dataError
	}
	speed := meanSpeed(steps, height, duration)
	return weight * speed * duration.Minutes() / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	dataError := errors.New("incorrect input data")
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, dataError
	}
	speed := meanSpeed(steps, height, duration)
	calories := weight * speed * duration.Minutes() / minInH
	return calories * walkingCaloriesCoefficient, nil
}
