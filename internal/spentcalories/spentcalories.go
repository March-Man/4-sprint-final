package spentcalories

import (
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
	// TODO: реализовать функцию
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("Неверный формат данных. Ожидается:шаги,активность,продолжительность, получено %s", data)
	}
	stepsStr := parts[0] // не убираем пробелы
	// Проверяем, что строка не начинается с пробела и не равна после TrimSpace исходной
	if stepsStr != strings.TrimSpace(stepsStr) {
		return 0, "", 0, fmt.Errorf("ошибка парсинга количества шагов '%s': присутствуют пробелы", stepsStr)
	}
	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return 0, "", 0, fmt.Errorf("Ошибка парсинга количества шагов '%s':%w", stepsStr, err)
	}
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("количество шагов должно быть больше нуля, получено %d", steps)
	}
	activity := strings.TrimSpace(parts[1])
	if activity == "" {
		return 0, "", 0, fmt.Errorf("вид активности не может быть пустым")
	}
	durationStr := strings.TrimSpace(parts[2])
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка парсинга продолжительности '%s': %w", durationStr, err)
	}
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("продолжительность должна быть больше нуля, получено %v", duration)
	}
	return steps, activity, duration, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLenght := height * stepLengthCoefficient
	distanceInMeters := float64(steps) * stepLenght
	distanceInKm := distanceInMeters / mInKm
	return distanceInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)
	hours := duration.Hours()
	return dist / hours
}

// TrainingInfo формирует информационную строку о тренировке.
func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	dist := distance(steps, height)
	speed := meanSpeed(steps, height, duration)
	var calories float64
	switch activity {
	case "Бег":
		cal, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
		calories = cal
	case "Ходьба":
		cal, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
		calories = cal
	default:
		err := fmt.Errorf("неизвестный тип тренировки: %s", activity)
		log.Println(err)
		return "", err
	}
	result := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activity,
		duration.Hours(),
		dist,
		speed,
		calories,
	)
	return result, nil
}

// RunningSpentCalories вычисляет количество калорий, потраченных при беге.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть больше нуля, получено %d", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть больше нуля, получено %.2f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть больше нуля, получено %.2f", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть больше нуля, получено %v", duration)
	}
	speed := meanSpeed(steps, height, duration)
	if speed <= 0 {
		return 0, nil
	}
	durationInMinutes := duration.Minutes()
	calories := (weight * speed * durationInMinutes) / minInH
	return calories, nil
}

// WalkingSpentCalories вычисляет количество калорий, потраченных при ходьбе.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть больше нуля, получено %d", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть больше нуля, получено %.2f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть больше нуля, получено %.2f", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть больше нуля, получено %v", duration)
	}
	speed := meanSpeed(steps, height, duration)
	if speed <= 0 {
		return 0, nil
	}
	durationInMinutes := duration.Minutes()
	baseCalories := (weight * speed * durationInMinutes) / minInH
	calories := baseCalories * walkingCaloriesCoefficient
	return calories, nil
}
