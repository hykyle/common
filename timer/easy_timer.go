package timer

import (
	"time"

	"github.com/kyle-hy/zlog"
	"go.uber.org/zap"
)

// Timer 基于定时器实现ticker
// 适用于帧逻辑运算时间比较长,上一帧运行结束后才开始计时下一帧的场景。避免时帧堆积
// 若帧逻辑串行执行，直接设ticker为true即可
// 若帧逻辑异步执行,则ticker设为false；异步逻辑结束后调用NextTicker进行下一帧计时
type Timer struct {
	dur    time.Duration
	timer  *time.Timer
	stop   chan bool
	ticker bool
}

// NewTimer 定时执行器
func NewTimer(dur time.Duration, f func(), ticker bool) *Timer {
	et := &Timer{
		stop: make(chan bool, 1),
		dur:  dur,
	}
	et.startTimer(f, ticker)
	return et
}

// NewTimerAt 定期每天几点几分几秒
func NewTimerAt(f func(), hour, min, sec int) *Timer {
	et := &Timer{
		stop: make(chan bool, 1),
	}
	et.startTimerPoint(f, hour, min, sec)
	return et
}

// 适用于f串行执行且耗时较长的场景,防止执行任务堆叠
// 若f内部是异步执行，则ticker应设为false，异步执行f结束后由f调用NextTicker进行下一帧计时
func (t *Timer) startTimer(f func(), ticker bool) {
	t.ticker = ticker
	go func() {
		defer func() {
			if err := recover(); err != nil {
				zlog.Error("panic err", zap.Reflect("err", err))
			}
		}()
		t.timer = time.NewTimer(t.dur)
		for {
			select {
			case <-t.timer.C:
				f()
				if t.ticker {
					t.timer.Reset(t.dur)
				}

			case <-t.stop:
				t.timer.Stop()
				return
			}
		}
	}()
	return
}

// StartTimerPoint 定期每天几点几分几秒
func (t *Timer) startTimerPoint(f func(), hour, min, sec int) {
	go func() {
		defer func() {
			if err := recover(); err != nil {
				zlog.Error("panic err", zap.Reflect("err", err))
			}
		}()

		// 计算第一次执行时间点，若当前时间已经过了该时间点，则下次执行时间为下一天
		now := time.Now()
		nhour := now.Hour()
		nmin := now.Minute()
		nsec := now.Second()
		if nhour > hour || (nhour == hour && nmin > min) || (nhour == hour && nmin == min && nsec > sec) {
			next := now.Add(time.Hour * 24)
			next = time.Date(next.Year(), next.Month(), next.Day(), hour, min, sec, 0, next.Location())
			t.timer = time.NewTimer(next.Sub(now))
		} else {
			next := time.Date(now.Year(), now.Month(), now.Day(), hour, min, sec, 0, now.Location())
			t.timer = time.NewTimer(next.Sub(now))
		}

		for {
			select {
			case <-t.timer.C:
				f()
				next := now.Add(time.Hour * 24)
				next = time.Date(next.Year(), next.Month(), next.Day(), hour, min, sec, 0, next.Location())
				t.timer.Reset(next.Sub(now))

			case <-t.stop:
				t.timer.Stop()
				return
			}
		}

	}()
	return
}

// ResetTimer 调整定时器间隔时长
func (t *Timer) ResetTimer(dur time.Duration) {
	t.dur = dur
	t.timer.Reset(dur)
}

// NextTicker 开始下一次心跳倒计时,适用于f为异步执行的框架
// ticker 为false时生效
func (t *Timer) NextTicker() {
	if t.ticker {
		return
	}
	t.timer.Reset(t.dur)
}

// StopTimer 停止定时器
func (t *Timer) StopTimer() {
	t.stop <- true
}
