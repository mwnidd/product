package usecase

import "time"

type fixedTime struct {
	value time.Time
}

func (f fixedTime) Now() time.Time {
	return f.value
}
