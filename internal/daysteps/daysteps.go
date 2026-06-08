package daysteps

import (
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
	// TODO: реализовать функцию
	parts := strings.Split(data, ",")

	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("неверный формат данных: ожидается 'шаги,продолжительность', получено '%s'", data)
	}

	stepsStr := parts[0] // не убираем пробелы
	// Проверяем, что строка не начинается с пробела и не равна после TrimSpace исходной
	if stepsStr != strings.TrimSpace(stepsStr) {
		return 0, 0, fmt.Errorf("ошибка парсинга количества шагов '%s': присутствуют пробелы", stepsStr)
	}
	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка парсинга количества шагов '%s': %w", stepsStr, err)
	}

	if steps <= 0 {
		return 0, 0, fmt.Errorf("количество шагов должно быть больше нуля, получено %d", steps)
	}

	durationStr := strings.TrimSpace(parts[1])
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка парсинга продолжительности '%s': %w", durationStr, err)
	}
	if duration <= 0 {
		return 0, 0, fmt.Errorf("продолжительность должна быть больше нуля, получено %v", duration)
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println("Ошибка:", err)
		return ""
	}

	// Вычисляем дистанцию в метрах
	distanceInMeters := float64(steps) * stepLength

	// Переводим в километры
	distanceInKm := distanceInMeters / mInKm

	// Вычисляем калории
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println("Ошибка:", err)
		return ""
	}

	// Формируем результат
	result := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps,
		distanceInKm,
		calories,
	)

	return result
}
