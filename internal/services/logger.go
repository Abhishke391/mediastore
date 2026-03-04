package services

import (
	"log"
	"time"

	"github.com/Abhishke391/mediastore/internal/models"
	"gorm.io/gorm"
)

type LoggerService struct {
	db *gorm.DB
	logChan chan *models.LogEntry
	batchSize int
	flushInterval time.Duration
}

func NewLoggerService(db *gorm.DB) *LoggerService {
	service := &LoggerService{
		db: db,
		logChan: make(chan *models.LogEntry, 1000),
		batchSize: 100,
		flushInterval: 5 * time.Second,
	}

	go service.worker()

	log.Println("✓ Async logger service started")
	return service

}

func (s *LoggerService) Log(entry *models.LogEntry) {
	select {
		case s.logChan <- entry:
		default:
			log.Println("Log channel full, dropping log entry")
	}
}

func (s *LoggerService) worker() {
	batch := make([]*models.LogEntry, 0, s.batchSize)
	ticker := time.NewTicker(s.flushInterval)
	defer ticker.Stop()

	for {
		select {
		case entry := <-s.logChan:
			batch = append(batch, entry)
			
			// Flush if batch is full
			if len(batch) >= s.batchSize {
				s.flush(batch)
				batch = make([]*models.LogEntry, 0, s.batchSize)
			}

		case <-ticker.C:
			// Flush periodically even if batch not full
			if len(batch) > 0 {
				s.flush(batch)
				batch = make([]*models.LogEntry, 0, s.batchSize)
			}
		}
	}
}

func (s *LoggerService) flush(batch []*models.LogEntry) {
	if len(batch) == 0 {
		return
	}

	// Batch insert
	if err := s.db.Create(&batch).Error; err != nil {
		log.Printf("⚠️  Failed to save %d log entries: %v", len(batch), err)
	} else {
		log.Printf("✓ Saved %d log entries to database", len(batch))
	}
}

// Close gracefully shuts down the logger
func (s *LoggerService) Close() {
	close(s.logChan)
	log.Println("✓ Logger service stopped")
}
