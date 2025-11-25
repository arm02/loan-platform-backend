package workerpool

import "log"

type Job func()

type WorkerPool struct {
	workerCount int
	JobQueue    chan Job
}

func NewWorkerPool(workerCount int) *WorkerPool {
	return &WorkerPool{
		workerCount: workerCount,
		JobQueue:    make(chan Job),
	}
}

func (wp *WorkerPool) Start() {
	for i := 0; i < wp.workerCount; i++ {
		go wp.worker(i)
	}
}

func (wp *WorkerPool) worker(id int) {
	log.Printf("Worker #%d started", id)
	for job := range wp.JobQueue {
		job()
		log.Printf("Worker #%d finished a job", id)
	}
}

func (wp *WorkerPool) Stop() {
	close(wp.JobQueue)
}
