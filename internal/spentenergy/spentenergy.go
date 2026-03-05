package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// Distance рассчитывает дистанцию в километрах на основе количества шагов и роста пользователя
func Distance(steps int, height float64) float64 {
	// Длина шага = рост * коэффициент длины шага
	stepLength := height * stepLengthCoefficient

	// Дистанция в метрах = количество шагов * длина шага
	distanceInMeters := float64(steps) * stepLength

	// Переводим метры в километры
	return distanceInMeters / mInKm
}

// MeanSpeed рассчитывает среднюю скорость в км/ч на основе количества шагов, роста и продолжительности
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// Проверка на отрицательное количество шагов
	if steps < 0 {
		return 0
	}

	// Проверка на корректную продолжительность
	if duration <= 0 {
		return 0
	}

	// Рассчитываем дистанцию
	distance := Distance(steps, height)

	// Переводим продолжительность в часы
	durationInHours := duration.Hours()

	// Рассчитываем среднюю скорость
	return distance / durationInHours
}

// RunningSpentCalories рассчитывает количество калорий, потраченных при беге
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверка входных параметров на корректность
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть положительным")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть положительным")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть положительным")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть положительной")
	}

	// Рассчитываем среднюю скорость
	meanSpeed := MeanSpeed(steps, height, duration)

	// Переводим продолжительность в минуты
	durationInMinutes := duration.Minutes()

	// Рассчитываем калории по формуле: (weight * meanSpeed * durationInMinutes) / minInH
	calories := (weight * meanSpeed * durationInMinutes) / minInH

	return calories, nil
}

// WalkingSpentCalories рассчитывает количество калорий, потраченных при ходьбе
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверка входных параметров на корректность
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть положительным")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть положительным")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть положительным")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть положительной")
	}

	// Рассчитываем среднюю скорость
	meanSpeed := MeanSpeed(steps, height, duration)

	// Переводим продолжительность в минуты
	durationInMinutes := duration.Minutes()

	// Рассчитываем базовые калории по формуле: (weight * meanSpeed * durationInMinutes) / minInH
	baseCalories := (weight * meanSpeed * durationInMinutes) / minInH

	// Применяем корректирующий коэффициент для ходьбы
	calories := baseCalories * walkingCaloriesCoefficient

	return calories, nil
}
