package services

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"indico-test/internal/database"
	"indico-test/internal/repository"
)

type SettlementService struct {
	transactionRepo *repository.TransactionRepository
	settlementRepo  *repository.SettlementRepository
	jobRepo         *repository.JobRepository
}

func NewSettlementService(
	transactionRepo *repository.TransactionRepository,
	settlementRepo *repository.SettlementRepository,
	jobRepo *repository.JobRepository,
) *SettlementService {
	return &SettlementService{
		transactionRepo: transactionRepo,
		settlementRepo:  settlementRepo,
		jobRepo:         jobRepo,
	}
}

// ProcessSettlementJob processes settlement for a job
func (s *SettlementService) ProcessSettlementJob(jobID string) error {
	// Update job status to running
	if err := s.jobRepo.UpdateJobStatus(jobID, "RUNNING", 0, 0, 0); err != nil {
		return err
	}

	// Get total transactions
	total, err := s.transactionRepo.GetTotalTransactions()
	if err != nil {
		s.jobRepo.UpdateJobError(jobID, err.Error())
		return err
	}

	// Update job with total
	if err := s.jobRepo.UpdateJobStatus(jobID, "RUNNING", 0, 0, int(total)); err != nil {
		return err
	}

	// Process in batches
	batchSize := 10000
	offset := 0
	processed := 0

	// Create CSV file
	csvPath := filepath.Join("/tmp", "settlements", fmt.Sprintf("%s.csv", jobID))
	if err := os.MkdirAll(filepath.Dir(csvPath), 0755); err != nil {
		s.jobRepo.UpdateJobError(jobID, err.Error())
		return err
	}

	csvFile, err := os.Create(csvPath)
	if err != nil {
		s.jobRepo.UpdateJobError(jobID, err.Error())
		return err
	}
	defer csvFile.Close()

	csvWriter := csv.NewWriter(csvFile)
	defer csvWriter.Flush()

	// Write CSV header
	csvWriter.Write([]string{"merchant_id", "date", "total_amount", "transaction_count"})

	// Process batches
	for offset < int(total) {
		// Check if job was cancelled
		job, err := s.jobRepo.GetJob(jobID)
		if err == nil && job.Status == "CANCELLED" {
			return fmt.Errorf("job cancelled")
		}

		transactions, err := s.transactionRepo.GetTransactionsBatch(offset, batchSize)
		if err != nil {
			s.jobRepo.UpdateJobError(jobID, err.Error())
			return err
		}

		// Process batch
		if err := s.processBatch(transactions, jobID, csvWriter); err != nil {
			s.jobRepo.UpdateJobError(jobID, err.Error())
			return err
		}

		processed += len(transactions)
		offset += batchSize

		// Update progress
		progress := int(float64(processed) / float64(total) * 100)
		s.jobRepo.UpdateJobStatus(jobID, "RUNNING", progress, processed, int(total))
	}

	// Update job as completed
	downloadURL := fmt.Sprintf("/tmp/settlements/%s.csv", jobID)
	return s.jobRepo.UpdateJobDownloadURL(jobID, downloadURL)
}

// processBatch processes a batch of transactions
func (s *SettlementService) processBatch(transactions []database.Transaction, jobID string, csvWriter *csv.Writer) error {
	// Group by merchant_id and date
	settlements := make(map[string]*database.Settlement)
	var mu sync.Mutex

	// Process transactions in parallel
	var wg sync.WaitGroup
	workerCount := 4
	chunkSize := len(transactions) / workerCount

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		start := i * chunkSize
		end := start + chunkSize
		if i == workerCount-1 {
			end = len(transactions)
		}

		go func(chunk []database.Transaction) {
			defer wg.Done()
			s.processChunk(chunk, settlements, &mu)
		}(transactions[start:end])
	}

	wg.Wait()

	// Write to database and CSV
	for _, settlement := range settlements {
		// Upsert to database
		if err := s.settlementRepo.UpsertSettlement(settlement); err != nil {
			return err
		}

		// Write to CSV
		csvWriter.Write([]string{
			fmt.Sprintf("%d", settlement.MerchantID),
			settlement.Date,
			fmt.Sprintf("%.2f", settlement.TotalAmount),
			fmt.Sprintf("%d", settlement.TransactionCount),
		})
	}

	return nil
}

// processChunk processes a chunk of transactions
func (s *SettlementService) processChunk(transactions []database.Transaction, settlements map[string]*database.Settlement, mu *sync.Mutex) {
	for _, tx := range transactions {
		key := fmt.Sprintf("%d-%s", tx.MerchantID, tx.Date)
		
		mu.Lock()
		if settlement, exists := settlements[key]; exists {
			settlement.TotalAmount += tx.Amount
			settlement.TransactionCount++
		} else {
			settlements[key] = &database.Settlement{
				MerchantID:       tx.MerchantID,
				Date:            tx.Date,
				TotalAmount:     tx.Amount,
				TransactionCount: 1,
				JobID:           "temp", // Will be updated later
				CreatedAt:       time.Now(),
				UpdatedAt:       time.Now(),
			}
		}
		mu.Unlock()
	}
}
