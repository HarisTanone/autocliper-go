package processing

import (
	"context"
	"log/slog"
	"sync"
	"autocliper/internal/storage"
	"autocliper/pkg/ffmpeg"
)

type WorkerPool struct {
	workers   int
	jobs      chan Job
	results   chan Result
	logger    *slog.Logger
	processor *ffmpeg.Processor
	wg        sync.WaitGroup
}

type Job struct {
	VideoID   string
	InputPath string
	TempDir   string
	Segments  []storage.Segment
}

type Result struct {
	VideoID string
	Clips   []ClipResult
	Error   error
}

type ClipResult struct {
	SegmentID int
	Path      string
	Error     error
}

func NewWorkerPool(workers int, logger *slog.Logger, processor *ffmpeg.Processor) *WorkerPool {
	return &WorkerPool{
		workers:   workers,
		jobs:      make(chan Job, workers*2),
		results:   make(chan Result, workers*2),
		logger:    logger,
		processor: processor,
	}
}

func (wp *WorkerPool) Start(ctx context.Context) {
	for i := 0; i < wp.workers; i++ {
		wp.wg.Add(1)
		go wp.worker(ctx, i)
	}
}

func (wp *WorkerPool) Stop() {
	close(wp.jobs)
	wp.wg.Wait()
	close(wp.results)
}

func (wp *WorkerPool) Submit(job Job) {
	wp.jobs <- job
}

func (wp *WorkerPool) Results() <-chan Result {
	return wp.results
}

func (wp *WorkerPool) worker(ctx context.Context, id int) {
	defer wp.wg.Done()
	
	wp.logger.Info("worker started", slog.Int("worker_id", id))
	
	for job := range wp.jobs {
		result := wp.processJob(ctx, job)
		select {
		case wp.results <- result:
		case <-ctx.Done():
			return
		}
	}
	
	wp.logger.Info("worker stopped", slog.Int("worker_id", id))
}

func (wp *WorkerPool) processJob(ctx context.Context, job Job) Result {
	wp.logger.Info("processing job",
		slog.String("video_id", job.VideoID),
		slog.Int("segments", len(job.Segments)))
	
	var clips []ClipResult
	
	for _, segment := range job.Segments {
		clipPath, err := wp.processor.ProcessSegment(
			ctx,
			job.InputPath,
			job.TempDir,
			segment.ID,
			segment.StartTime,
			segment.EndTime,
		)
		
		clips = append(clips, ClipResult{
			SegmentID: segment.ID,
			Path:      clipPath,
			Error:     err,
		})
		
		if err != nil {
			wp.logger.Error("segment processing failed",
				slog.String("video_id", job.VideoID),
				slog.Int("segment_id", segment.ID),
				slog.String("error", err.Error()))
		}
	}
	
	return Result{
		VideoID: job.VideoID,
		Clips:   clips,
	}
}