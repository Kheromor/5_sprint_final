package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// Разделяем строку на слайс строк по запятой
	parts := strings.Split(datastring, ",")

	// Проверяем, что длина слайса равна 3
	if len(parts) != 3 {
		return errors.New("некорректный формат строки данных")
	}

	// Парсим количество шагов
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("ошибка парсинга количества шагов: %w", err)
	}
	if steps <= 0 {
		return errors.New("количество шагов должно быть положительным")
	}
	t.Steps = steps

	// Сохраняем тип тренировки
	t.TrainingType = parts[1]

	// Парсим продолжительность тренировки
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return fmt.Errorf("ошибка парсинга продолжительности: %w", err)
	}
	if duration <= 0 {
		return errors.New("продолжительность должна быть положительной")
	}
	t.Duration = duration

	return nil
}

// ActionInfo формирует строку с информацией о тренировке
func (t Training) ActionInfo() (string, error) {
	// Вычисляем дистанцию
	distance := spentenergy.Distance(t.Steps, t.Height)

	// Вычисляем среднюю скорость
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	// Рассчитываем калории в зависимости от типа тренировки
	var calories float64
	var err error

	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	if err != nil {
		return "", fmt.Errorf("ошибка расчёта калорий: %w", err)
	}

	// Формируем строку с результатами
	result := fmt.Sprintf("Тип тренировки: %s\n", t.TrainingType)
	result += fmt.Sprintf("Длительность: %.2f ч.\n", t.Duration.Hours())
	result += fmt.Sprintf("Дистанция: %.2f км.\n", distance)
	result += fmt.Sprintf("Скорость: %.2f км/ч\n", meanSpeed)
	result += fmt.Sprintf("Сожгли калорий: %.2f\n", calories)

	return result, nil
}
