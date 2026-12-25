package headlessjs

// SetJobQueueNotifier registers a host callback that is invoked when an
// asynchronous operation queues work for this Runtime, and immediately when
// registration finds work already pending. The callback may be
// invoked synchronously by the goroutine that enqueues work or registers the
// notifier, including concurrently from multiple producers. It must schedule
// RunJobs on the Runtime's owner goroutine; it must not execute JavaScript or call
// RunJobs inline. The callback must be concurrency-safe. A callback panic is
// propagated to the invoking goroutine; work already queued remains pending.
// Replacing or clearing the notifier affects future enqueue snapshots only; it
// does not cancel or wait for callbacks that already captured the old function.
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
	for i, job := range jobs {
		func() {
			defer func() {
				if recovered := recover(); recovered != nil {
					// Keep older jobs ahead of work enqueued while this batch
					// was running, then propagate the original panic.
					r.asyncJobsMu.Lock()
					pending := make([]func(), 0, len(jobs)-i-1+len(r.asyncJobs))
					pending = append(pending, jobs[i+1:]...)
					pending = append(pending, r.asyncJobs...)
					r.asyncJobs = pending
					r.asyncJobsMu.Unlock()
					panic(recovered)
				}
			}()
			job()
		}()
	}
}

// RunJobs executes pending asynchronous completions and Promise reactions.
// It must be called on the same goroutine that owns the Runtime. A reentrant
// call from a running job returns immediately; the outer drain processes newly
// queued work after completing its current detached batch.
func (r *Runtime) RunJobs() {
	// A nested drain would observe only jobs queued after the outer drain
	// detached its current batch, allowing those jobs to overtake the batch
	// tail. The owner-side outer drain will process new work in phase order.
	if r.runJobsRunning {
		return
	}
	r.runJobsRunning = true
	defer func() { r.runJobsRunning = false }()

	for {
		r.drainAsyncJobs()
		if len(r.jobQueue) > 0 {
			jobs := r.jobQueue
			r.jobQueue = nil
			for i, job := range jobs {
				func() {
					defer func() {
						if recovered := recover(); recovered != nil {
							// Preserve FIFO order for the detached tail and any
							// Promise jobs enqueued before the panic.
							pending := make([]func(), 0, len(jobs)-i-1+len(r.jobQueue))
							pending = append(pending, jobs[i+1:]...)
							pending = append(pending, r.jobQueue...)
							r.jobQueue = pending
							panic(recovered)
						}
					}()
					job()
				}()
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


// RunOneJob executes at most one pending asynchronous completion/Promise job
// sequence step on the Runtime owner goroutine. afterJob runs after a Promise
// job and before the Runtime permits a nested RunJobs call to drain later jobs.
// This lets hosts interleave per-job bookkeeping with ECMAScript job execution.
func (r *Runtime) RunOneJob(afterJob func()) bool {
	if r == nil || r.runJobsRunning {
		return false
	}
	r.runJobsRunning = true
	defer func() { r.runJobsRunning = false }()

	for {
		r.drainAsyncJobs()
		if len(r.jobQueue) > 0 {
			break
		}
		r.asyncJobsMu.Lock()
		pending := len(r.asyncJobs) > 0
		r.asyncJobsMu.Unlock()
		if !pending {
			return false
		}
	}
	job := r.jobQueue[0]
	r.jobQueue[0] = nil
	r.jobQueue = r.jobQueue[1:]
	job()
	if afterJob != nil {
		afterJob()
	}
	return true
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
