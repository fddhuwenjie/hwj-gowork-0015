package clock

import "time"

// Clock 定义时间获取接口，便于测试注入。
type Clock interface {
	Now() time.Time
}

// RealClock 使用系统真实时间的时钟实现。
type RealClock struct{}

func NewRealClock() Clock {
	return &RealClock{}
}

func (c *RealClock) Now() time.Time {
	return time.Now()
}
