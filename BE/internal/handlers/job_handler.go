package handlers

import (
	"net/http"

	"indico-test/internal/jobs"

	"github.com/gin-gonic/gin"
)

type JobHandler struct {
	jobManager *jobs.JobManager
}

func NewJobHandler(jobManager *jobs.JobManager) *JobHandler {
	return &JobHandler{
		jobManager: jobManager,
	}
}

// CreateSettlementJob handles POST /jobs/settlement
func (h *JobHandler) CreateSettlementJob(c *gin.Context) {
	job, err := h.jobManager.CreateSettlementJob()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"job_id": job.ID,
		"status": "QUEUED",
	})
}

// GetJobStatus handles GET /jobs/:id
func (h *JobHandler) GetJobStatus(c *gin.Context) {
	jobID := c.Param("id")
	
	job, err := h.jobManager.GetJobStatus(jobID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Job not found",
		})
		return
	}

	response := gin.H{
		"job_id":     job.ID,
		"type":       job.Type,
		"status":     job.Status,
		"progress":   job.Progress,
		"processed":  job.Processed,
		"total":      job.Total,
		"created_at": job.CreatedAt,
	}

	if job.Error != "" {
		response["error"] = job.Error
	}

	if job.DownloadURL != "" {
		response["download_url"] = job.DownloadURL
	}

	c.JSON(http.StatusOK, response)
}

// CancelJob handles POST /jobs/:id/cancel
func (h *JobHandler) CancelJob(c *gin.Context) {
	jobID := c.Param("id")
	
	err := h.jobManager.CancelJob(jobID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Job cancelled successfully",
		"job_id":  jobID,
	})
}
