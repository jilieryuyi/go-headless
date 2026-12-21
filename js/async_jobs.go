package headlessjs

// SetJobQueueNotifier registers a host callback that is invoked when an
// asynchronous operation queues work for this Runtime. The callback may be
// invoked from any goroutine and must schedule RunJobs on the Runtime's owner
// goroutine; it must not execute JavaScript or call RunJobs inline.
func (r *Runtime) SetJobQueueNotifier(notifier func()) {
	r.asyncJobsMu.Lock()
	r.jobQueueNotifier = notifier
	pending := len(r.asyncJobs) > 0
	r.asyncJobsMu.Unlock()
	if pending && notifier != nil {
		notifier()
	}
}

// enqueueAsyncJob is safe to call from host goroutines. The queued job itself
// is always executed later by RunJobs on the Runtime's owner goroutine.
func (r *Runtime) enqueueAsyncJob(job func()) {
	r.asyncJobsMu.Lock()
	r.asyncJobs = append(r.asyncJobs, job)
	notifier := r.jobQueueNotifier
	r.asyncJobsMu.Unlock()
	if notifier != nil {
		notifier()
	}
}

func (r *Runtime) drainAsyncJobs() {
	r.asyncJobsMu.Lock()
	jobs := r.asyncJobs
	r.asyncJobs = nil
	r.asyncJobsMu.Unlock()
	for _, job := range jobs {
		job()
	}
}

// RunJobs executes pending asynchronous completions and Promise reactions.
// It must be called on the same goroutine that owns the Runtime.
func (r *Runtime) RunJobs() {
	for {
		r.drainAsyncJobs()
		if len(r.jobQueue) > 0 {
			jobs := r.jobQueue
			r.jobQueue = nil
			for _, job := range jobs {
				job()
			}
			continue
		}
		r.asyncJobsMu.Lock()
		pending := len(r.asyncJobs) > 0
		r.asyncJobsMu.Unlock()
		if !pending {
			return
		}
	}
}


// EnqueueJob adds a host-created job to the Runtime's ECMAScript job queue.
// The job is executed by RunJobs on the Runtime owner goroutine, in FIFO order
// with Promise reaction jobs. EnqueueJob itself must be called by the owner.
func (r *Runtime) EnqueueJob(job func()) {
	if r == nil || job == nil {
		return
	}
	r.enqueuePromiseJob(job)
}
