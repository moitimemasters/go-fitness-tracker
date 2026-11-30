package actioninfo

import (
	"fmt"
	"log"
)

// DataParser разбирает запись активности и формирует сведения о ней.
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info выводит сведения об активности, логирует ошибки и продолжает обработку.
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		if err := dp.Parse(data); err != nil {
			log.Printf("разбор записи %q: %v", data, err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("сведения о записи %q: %v", data, err)
			continue
		}
		fmt.Println(info)
	}
}
