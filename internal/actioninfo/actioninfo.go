package actioninfo

import (
	"log"
)

// DataParser определяет методы для парсинга данных и получения информации об активности
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info обрабатывает набор строк с данными об активностях
func Info(dataset []string, dp DataParser) {
	// Перебираем все строки в наборе данных
	for _, dataString := range dataset {
		// Парсим строку с данными
		err := dp.Parse(dataString)
		if err != nil {
			log.Printf("Ошибка парсинга строки %q: %v\n", dataString, err)
			continue // переходим к следующей итерации
		}

		// Получаем информацию об активности
		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Ошибка получения информации для строки %q: %v\n", dataString, err)
			continue // переходим к следующей итерации
		}

		// Выводим информацию об активности
		log.Println(info)
	}
}
