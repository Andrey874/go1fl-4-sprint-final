package daysteps

import (
	"errors"
	"fmt"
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

var (
	errorConvToInt  = errors.New("Ошибка преобразования в целое число")
	errorConvtoTime = errors.New("Ошибка преобразования строки во время")
)

func parsePackage(data string) (int, time.Duration, error) {
	splitString := strings.Split(data, ",")
	if len(splitString) == 2 {
		stepsCount, err := strconv.Atoi(splitString[0])
		if err != nil {
			return 0, 0, errorConvToInt
		} else if stepsCount < 1 {
			return 0, 0, fmt.Errorf("Недостаточно шагов")
		}
		walkTime, err := time.ParseDuration(splitString[1])
		if err != nil {
			return 0, 0, errorConvtoTime
		} else if walkTime <= 0 {
			return 0, 0, fmt.Errorf("Не валдиные данные")
		}
		return stepsCount, walkTime, nil
	}
	return 0, 0, fmt.Errorf("Не валдиные данные")
}

func DayActionInfo(data string, weight, height float64) string {
	stepsCount, duration, err := parsePackage(data)
	if err != nil {
		fmt.Println(err)
		return ""
	} else if stepsCount < 1 {
		return ""
	}
	distance := float64(stepsCount) * stepLength / mInKm
	spentCalories, err := spentcalories.WalkingSpentCalories(stepsCount, weight, height, duration)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	result_string := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", stepsCount, distance, spentCalories)
	return result_string
}
