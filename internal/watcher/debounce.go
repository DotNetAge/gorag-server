package watcher

import (
	"sync"
	"time"
)

// Debouncer 防抖处理器
type Debouncer struct {
	delay   time.Duration
	timer   *time.Timer
	mu      sync.Mutex
	callback func(string)
}

// NewDebouncer 创建防抖处理器
func NewDebouncer(delay time.Duration, callback func(string)) *Debouncer {
	return &Debouncer{
		delay:    delay,
		callback: callback,
	}
}

// Trigger 触发事件（带防抖）
func (d *Debouncer) Trigger(event string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	
	if d.timer != nil {
		d.timer.Stop()
	}
	
	d.timer = time.AfterFunc(d.delay, func() {
		d.callback(event)
	})
}

// Stop 停止定时器
func (d *Debouncer) Stop() {
	d.mu.Lock()
	defer d.mu.Unlock()
	
	if d.timer != nil {
		d.timer.Stop()
	}
}
