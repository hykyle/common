package batchworker

import (
	"fmt"
	"sync/atomic"
)

type poolWorker struct {
	worker  Worker
	errChan chan error
}

// WorkerPool 工作协程池(预先启动固定数量的协程)
type WorkerPool struct {
	idx       uint64 // 任务分配索引
	poolSize  int64
	workChans []chan poolWorker
	stoped    int32
}

// NewWorkerPool ...
func NewWorkerPool(poolSize int64, chanSize int64) *WorkerPool {
	wp := &WorkerPool{
		poolSize:  poolSize,
		workChans: make([]chan poolWorker, poolSize),
	}
	for i := 0; i < int(poolSize); i++ {
		wp.workChans[i] = make(chan poolWorker, chanSize)
		go wp.doWork(i)
	}
	return wp
}

// Do ...
func (p *WorkerPool) Do(w Worker, c chan error, idx ...uint64) {
	if atomic.LoadInt32(&p.stoped) == 1 {
		return
	}

	var i uint64
	if len(idx) == 0 {
		i = atomic.AddUint64(&p.idx, 1) % uint64(p.poolSize)
	} else {
		i = idx[0] % uint64(p.poolSize)
	}

	p.workChans[int(i)] <- poolWorker{
		worker:  w,
		errChan: c,
	}
}

// Stop ...
func (p *WorkerPool) Stop() {
	atomic.CompareAndSwapInt32(&p.stoped, 0, 1)
	for _, c := range p.workChans {
		close(c)
	}
}

func (p *WorkerPool) doWork(idx int) {
	idx = idx % int(p.poolSize)
	for {
		select {
		case w, ok := <-p.workChans[idx]:
			// 管道关闭则退出
			if !ok {
				return
			}

			// for循环内使用defer要新起一个闭包
			func() {
				defer func() {
					if pn := recover(); pn != nil {
						w.errChan <- fmt.Errorf("worker panic recovered: %v", pn)
					}
				}()
				err := w.worker()
				if err != nil && w.errChan != nil {
					w.errChan <- err
				}
			}()
		}
	}
}
