package capture

import (
	"log"
	"sync"
	"sync/atomic"
	"time"
)

type Recorder struct {
	store         Store
	queue         chan Record
	dropped       atomic.Uint64
	sequence      atomic.Uint64
	done          chan struct{}
	closeOnce     sync.Once
	wg            sync.WaitGroup
	persisted     atomic.Uint64
	storageErrors atomic.Uint64
}

func NewRecorder(store Store, capacity int) *Recorder {
	if capacity < 1 {
		capacity = 1
	}
	r := &Recorder{store: store, queue: make(chan Record, capacity), done: make(chan struct{})}
	r.wg.Add(1)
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

type Stats struct {
	Queued        uint64
	Persisted     uint64
	Dropped       uint64
	StorageErrors uint64
}

func (r *Recorder) Stats() Stats {
	return Stats{Queued: r.sequence.Load(), Persisted: r.persisted.Load(), Dropped: r.dropped.Load(), StorageErrors: r.storageErrors.Load()}
}

func (r *Recorder) NextID(now time.Time) string {
	return newRecordID(now, r.sequence.Add(1))
}

func (r *Recorder) Close() {
	r.closeOnce.Do(func() {
		close(r.done)
		r.wg.Wait()
	})
}

func (r *Recorder) run() {
	defer r.wg.Done()
	for {
		select {
		case record := <-r.queue:
			if err := r.store.Save(record); err != nil {
				r.storageErrors.Add(1)
				log.Printf("recording persistence failed: %v", err)
			} else {
				r.persisted.Add(1)
			}
		case <-r.done:
			for {
				select {
				case record := <-r.queue:
					if err := r.store.Save(record); err != nil {
						r.storageErrors.Add(1)
					} else {
						r.persisted.Add(1)
					}
				default:
					return
				}
			}
		}
	}
}
