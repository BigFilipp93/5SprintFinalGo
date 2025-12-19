package trainings

import (
  "fmt"
  "strconv"
  "strings"
  "time"

  "github.com/Yandex-Practicum/tracker/internal/personaldata"
  "github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
  Steps        int
  TrainingType string
  Duration     time.Duration
  personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
  slice := strings.Split(datastring, ",")
  if len(slice) != 3 {
    return fmt.Errorf("invalid data format: expected 3 fields, got %d", len(slice))
  }
  steps, err := strconv.Atoi(slice[0])
  if err != nil {
    return fmt.Errorf("invalid number format: %w", err)
  }
  if steps <= 0 {
    return fmt.Errorf("steps cannot be negative: %d", steps)
  }
  t.Steps = steps
  t.TrainingType = slice[1]
  duration, err := time.ParseDuration(slice[2])
  if err != nil {
    return fmt.Errorf("invalid duration format: %w", err)
  }
  if duration <= 0 {
    return fmt.Errorf("duration must be positive: %v", duration)
  }
  t.Duration = duration
  return nil
}

func (t Training) ActionInfo() (string, error) {
  var (
    calories float64
    err      error
  )
  if t.Weight <= 0 || t.Height <= 0 {
    return "", fmt.Errorf("weight and height must be positive")
  }
  distance := spentenergy.Distance(t.Steps, t.Height)
  meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
  switch t.TrainingType {
  case "Ходьба":
    calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
  case "Бег":
    calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
  default:
    return "", fmt.Errorf("неизвестный тип тренировки")
  }
  if err != nil {
    return "", err
  }
  return fmt.Sprintf(`Тип тренировки: %s
Длительность: %.2f ч.
Дистанция: %.2f км.
Скорость: %.2f км/ч
Сожгли калорий: %.2f
`, t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories), nil
}