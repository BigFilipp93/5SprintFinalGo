package actioninfo

import (
  "fmt"
  "log"
)

type DataParser interface {
  Parse(string) error
  ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
  for i, data := range dataset {
    err := dp.Parse(data)
    if err != nil {
      log.Printf("Element parsing error %d: %v", i, err)
      continue
    }
    info, err := dp.ActionInfo()
    if err != nil {
      log.Printf("Error receiving element information %d: %v", i, err)
      continue
    }
    fmt.Println(info)
  }
}