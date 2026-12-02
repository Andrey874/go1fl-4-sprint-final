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

var (
	errorConvToInt  = errors.New("Ошибка преобразования в целое число")
	errorConvtoTime = errors.New("Ошибка преобразования строки во время")
)

func parseTraining(data string) (int, string, time.Duration, error) {
	stringsSlice := strings.Split(data, ",")
	if len(stringsSlice) == 3 {
		stepsCount, err := strconv.Atoi(stringsSlice[0])
		if err != nil {
			return 0, "", 0, errorConvToInt
		} else if stepsCount <= 0 {
			return 0, "", 0, fmt.Errorf("Не валдиные данные")
		}
		walkTime, err := time.ParseDuration(stringsSlice[2])
		if err != nil {
			return 0, "", 0, errorConvtoTime
		} else if walkTime <= 0 {
			return 0, "", 0, fmt.Errorf("Не валдиные данные")
		}
		return stepsCount, stringsSlice[1], walkTime, nil
	}
	return 0, "", 0, fmt.Errorf("Не валдиные данные")
}

func distance(steps int, height float64) float64 {
	lenghtStep := height * stepLengthCoefficient
	return float64(steps) * lenghtStep / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration > 0 {
		distance := distance(steps, height)
		return distance / duration.Hours()
	}
	return 0
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	stepsCount, kindTraining, walkTime, err := parseTraining(data)
	if err != nil {
		log.Println(err)
	}
	switch kindTraining {
	case "Ходьба":
		distance := distance(stepsCount, height)
		speed := meanSpeed(stepsCount, height, walkTime)
		spentCalories, err := WalkingSpentCalories(stepsCount, weight, height, walkTime)
		if err != nil {
			return "", err
		}
		result_string := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", kindTraining, walkTime.Hours(), distance, speed, spentCalories)
		return result_string, nil
	case "Бег":
		distance := distance(stepsCount, height)
		speed := meanSpeed(stepsCount, height, walkTime)
		spentCalories, err := RunningSpentCalories(stepsCount, weight, height, walkTime)
		if err != nil {
			return "", err
		}
		result_string := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", kindTraining, walkTime.Hours(), distance, speed, spentCalories)
		return result_string, nil
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps < 1 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("Некорректные параметры")
	}
	meanSpeed := meanSpeed(steps, height, duration)
	durationMinutes := duration.Minutes()
	return (weight * meanSpeed * durationMinutes) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps < 1 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("Некорректные параметры")
	}
	meanSpeed := meanSpeed(steps, height, duration)
	durationMinutes := duration.Minutes()
	caloriesCount := (weight * meanSpeed * durationMinutes) / minInH
	return caloriesCount * walkingCaloriesCoefficient, nil
}
