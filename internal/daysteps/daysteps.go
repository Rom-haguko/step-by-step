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
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, time.Duration(0), fmt.Errorf("некорректные данные")
	}

	stepCount, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, time.Duration(0), err
	}
	if stepCount <= 0 {
		return 0, time.Duration(0), fmt.Errorf("некорректные данные")
	}

	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return 0, time.Duration(0), err
	}
	if duration <= 0 {
		return 0, time.Duration(0), fmt.Errorf("некорректные данные")
	}
	return stepCount, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	stepCount, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if stepCount <= 0 || duration <= 0 {
		return ""
	}

	dist := float64(stepCount) * stepLength / mInKm
	cal, err := spentcalories.WalkingSpentCalories(stepCount, weight, height, duration)
	if err != nil {
		log.Println(err)
		return ""
	}
	message := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		stepCount,
		dist,
		cal,
	)
	return message
}
