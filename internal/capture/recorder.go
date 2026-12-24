package capture

import (
	"log"
	"sync/atomic"
	"time"
)

type Recorder struct {
	store    Store
	queue    chan Record
	dropped  atomic.Uint64
	sequence atomic.Uint64
	done     chan struct{}
}

func NewRecorder(store Store, capacity int) *Recorder {
	if capacity < 1 {
		capacity = 1
	}
	r := &Recorder{store: store, queue: make(chan Record, capacity), done: make(chan struct{})}
	go r.run()
	return r
}

func (r *Recorder) Submit(record Record) bool {
	select {
	case r.queue <- record:
		return true
	default:
		r.dropped.Add(1)
		return false
	}
}

func (r *Recorder) Dropped() uint64 { return r.dropped.Load() }

func (r *Recorder) NextID(now time.Time) string {
	return newRecordID(now, r.sequence.Add(1))
}

func (r *Recorder) Close() {
	close(r.done)
	for len(r.queue) > 0 {
		record := <-r.queue
		if err := r.store.Save(record); err != nil {
			log.Printf("recording persistence failed during shutdown: %v", err)
		}
	}
}

func (r *Recorder) run() {
	for {
		select {
		case record := <-r.queue:
			if err := r.store.Save(record); err != nil {
				log.Printf("recording persistence failed: %v", err)
			}
		case <-r.done:
			return
		}
	}
}
