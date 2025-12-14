package daysteps

import (
	"errors"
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

func (ds *DaySteps) Parse(datastring string) error {
	// Проверяем наличие пробелов вокруг запятой
	if strings.Contains(datastring, " ,") || strings.Contains(datastring, ", ") {
		return errors.New("ошибка парсинга шагов")
	}

	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return errors.New("некорректный формат данных")
	}

	stepsPart := parts[0]
	durationPart := parts[1]

	// Проверяем наличие пробелов в начале или конце шагов
	if strings.HasPrefix(stepsPart, " ") || strings.HasSuffix(stepsPart, " ") {
		return errors.New("ошибка парсинга шагов")
	}

	// Убираем плюс, если он есть
	stepsPart = strings.TrimPrefix(stepsPart, "+")

	// Парсим шаги
	steps, err := strconv.Atoi(stepsPart)
	if err != nil {
		return errors.New("ошибка парсинга шагов")
	}

	if steps <= 0 {
		return errors.New("шаги должны быть положительным числом")
	}
	ds.Steps = steps

	// Проверяем наличие пробелов в начале или конце продолжительности
	if strings.HasPrefix(durationPart, " ") || strings.HasSuffix(durationPart, " ") {
		return errors.New("ошибка парсинга продолжительности")
	}

	// Парсим продолжительность
	duration, err := time.ParseDuration(durationPart)
	if err != nil {
		return errors.New("ошибка парсинга продолжительности")
	}

	if duration <= 0 {
		return errors.New("продолжительность должна быть положительной")
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// Вычисление дистанции
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	// Вычисление калорий
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	info := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distance, calories)

	return info, nil
}
