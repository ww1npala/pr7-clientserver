package server

import (
	"context"
	"log"
	mediapb "media-service/proto"
	"sync"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type JobRecord struct {
	ID              string
	ClientID        string
	Filename        string
	TargetFormat    mediapb.MediaFormat
	QualityLevel    int32
	Status          string
	ProgressPercent int32
	CreatedAt       int64
	CompletedAt     int64
}

type MediaServer struct {
	mediapb.UnimplementedMediaServiceServer
	mu   sync.RWMutex
	jobs map[string]*JobRecord
}

func NewMediaServer() *MediaServer {
	return &MediaServer{
		jobs: make(map[string]*JobRecord),
	}
}

func (s *MediaServer) SubmitJob(ctx context.Context, req *mediapb.ProcessMediaRequest) (*mediapb.JobResponse, error) {
	jobID := uuid.NewString()
	now := time.Now().Unix()

	record := &JobRecord{
		ID:           jobID,
		ClientID:     req.GetClientId(),
		Filename:     req.GetFilename(),
		TargetFormat: req.GetTargetFormat(),
		QualityLevel: req.GetQualityLevel(),
		Status:       "QUEUED",
		CreatedAt:    now,
	}

	s.mu.Lock()
	s.jobs[jobID] = record
	s.mu.Unlock()

	log.Printf("[STORAGE] Job registered: ID=%s Filename=%s TargetFormat=%s Status=QUEUED", jobID, record.Filename, record.TargetFormat.String())

	return &mediapb.JobResponse{
		JobId:     jobID,
		Status:    "QUEUED",
		CreatedAt: now,
	}, nil
}

func (s *MediaServer) GetJobStatus(ctx context.Context, req *mediapb.GetJobStatusRequest) (*mediapb.JobStatusResponse, error) {
	jobID := req.GetJobId()

	s.mu.RLock()
	record, exists := s.jobs[jobID]
	if !exists {
		s.mu.RUnlock()
		return nil, status.Errorf(codes.NotFound, "job %s not found", jobID)
	}
	resp := &mediapb.JobStatusResponse{
		JobId:           record.ID,
		Status:          record.Status,
		ProgressPercent: record.ProgressPercent,
		CompletedAt:     record.CompletedAt,
	}
	s.mu.RUnlock()

	return resp, nil
}

func (s *MediaServer) TrackProgress(req *mediapb.GetJobStatusRequest, stream mediapb.MediaService_TrackProgressServer) error {
	jobID := req.GetJobId()

	s.mu.RLock()
	_, exists := s.jobs[jobID]
	s.mu.RUnlock()
	if !exists {
		return status.Errorf(codes.NotFound, "job %s not found", jobID)
	}

	log.Printf("[STREAM] Client connected to track progress for JobID=%s", jobID)

	stages := []struct {
		percent int32
		name    string
	}{
		{25, "Завантаження файлу"},
		{50, "Аналіз медіапотоку"},
		{75, "Обробка та конвертація"},
		{100, "Збереження результату"},
	}

	for _, stage := range stages {
		select {
		case <-stream.Context().Done():
			log.Printf("[STREAM] Client canceled tracking for JobID=%s", jobID)
			return status.Error(codes.Canceled, "client canceled tracking")
		case <-time.After(2 * time.Second):
			isDone := stage.percent == 100

			s.mu.Lock()
			if record, ok := s.jobs[jobID]; ok {
				record.ProgressPercent = stage.percent
				if isDone {
					record.Status = "COMPLETED"
					record.CompletedAt = time.Now().Unix()
				} else {
					record.Status = "PROCESSING"
				}
			}
			s.mu.Unlock()

			update := &mediapb.ProgressUpdate{
				JobId:           jobID,
				CurrentStage:    stage.name,
				ProgressPercent: stage.percent,
				IsCompleted:     isDone,
			}

			if err := stream.Send(update); err != nil {
				return err
			}

			log.Printf("[STREAM] JobID=%s -> Sent stage %q (%d%%)", jobID, stage.name, stage.percent)
		}
	}

	log.Printf("[STREAM] Progress tracking finished for JobID=%s", jobID)
	return nil
}
