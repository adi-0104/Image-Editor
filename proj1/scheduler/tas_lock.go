package scheduler

import (
	"sync/atomic"
)

type TASLock struct {
	flag uint32
}
// TODO: try TTAS
func (lock *TASLock) Lock() {
	// TAS Logic - tries to swap the state from 0 to 1
	// if false loops/spins 
	for !atomic.CompareAndSwapUint32(&lock.flag, 0, 1){
		// spin
	}
}

func (lock *TASLock) UnLock() {
	atomic.StoreUint32(&lock.flag, 0)
}


// Queue manager
type Queue struct {
	tasks []Task
	lock TASLock
}
// push task to queue 
func (q *Queue) push(t Task){
	q.tasks = append(q.tasks, t)
} 
// pop task from queue 
func (q *Queue) pop() (Task, bool){
	q.lock.Lock()
	defer q.lock.UnLock()

	if len(q.tasks) == 0 {
		return Task{}, false
	}

	t := q.tasks[0]
	q.tasks = q.tasks[1:]
	return t, true
}