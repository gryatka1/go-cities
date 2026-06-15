package clock

import "time"

type ClockFactory struct{}

func NewClockFactory() *ClockFactory {
	return &ClockFactory{}
}

func (cf *ClockFactory) Now() time.Time {
	return time.Now().UTC()
}

func (cf *ClockFactory) NowInTimezone(timezone *time.Location) time.Time {
	return time.Now().In(timezone)
}
