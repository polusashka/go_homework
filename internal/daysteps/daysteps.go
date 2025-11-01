package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	dataError := errors.New("invalid data input")
	converIntError := errors.New("steps covertation error")
	zeroStepsError := errors.New("there are 0 steps in input data")
	durParseError := errors.New("duration convertation error")
	splited := strings.Split(data, ",")
	if len(splited) != 2 {
		return 0, 0, dataError
	}
	steps, errInt := strconv.Atoi(splited[0])
	if errInt != nil {
		return 0, 0, converIntError
	}
	if steps == 0 {
		return 0, 0, zeroStepsError
	}
	duration, errDur := time.ParseDuration(splited[1])
	if errDur != nil {
		return 0, 0, durParseError
	}
	if duration <= 0 || steps <= 0 {
		return 0, 0, dataError
	}
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	if weight <= 0 || height <= 0 {
		return ""
	}
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if steps == 0 {
		return ""
	}
	distation := float64(steps) * stepLength
	distationKm := distation / mInKm
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println(err)
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distationKm, calories)
}
