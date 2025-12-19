package daysteps

import (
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

func (ds *DaySteps) Parse(datastring string) (err error) {
  slice := strings.Split(datastring, ",")
  if len(slice) != 2 {
    return fmt.Errorf("invalid data format: expected 2 fields, got %d", len(slice))
  }
  steps, err := strconv.Atoi(slice[0])
  if err != nil {
    return fmt.Errorf("invalid number format: %w", err)
  }
  if steps <= 0 {
    return fmt.Errorf("steps cannot be negative: %d", steps)
  }
  ds.Steps = steps
  duration, err := time.ParseDuration(slice[1])
  if err != nil {
    return fmt.Errorf("invalid duration format: %w", err)
  }
  if duration <= 0 {
    return fmt.Errorf("duration must be positive: %v", duration)
  }
  ds.Duration = duration
  return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
  var (
    calories float64
    err      error
  )
  distance := spentenergy.Distance(ds.Steps, ds.Height)
  calories, err = spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
  if err != nil {
    return "", err
  }
  return fmt.Sprintf(`Количество шагов: %d.
Дистанция составила %.2f км.
Вы сожгли %.2f ккал.
`, ds.Steps, distance, calories), nil
}