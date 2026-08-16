package clock

import "time"

// Clock 定义可注入的时钟接口。
type Clock interface {
	Now() time.Time
}

// RealClock 返回真实时间的时钟。
type RealClock struct{}

func NewRealClock() Clock {
	return RealClock{}
}

func (RealClock) Now() time.Time {
	return time.Now()
}

// FixedClock 用于测试的固定时钟。
type FixedClock struct {
	T time.Time
}

func NewFixedClock(t time.Time) Clock {
	return FixedClock{T: t}
}

func (fc FixedClock) Now() time.Time {
	return fc.T
}
