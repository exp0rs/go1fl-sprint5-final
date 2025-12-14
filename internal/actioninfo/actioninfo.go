package actioninfo

import "log"

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		// Парсинг данных
		err := dp.Parse(data)
		if err != nil {
			log.Printf("Ошибка парсинга данных: %v\n", err)
			continue
		}

		// Формирование и вывод информации
		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Ошибка формирования информации: %v\n", err)
			continue
		}

		log.Println(info)
	}
}
