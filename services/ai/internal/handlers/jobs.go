package handlers

import (
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/services"
)

var jobStatuses = []string{models.JobQueued, models.JobRunning, models.JobDone, models.JobFailed}

// jobView is a job as the API shows it.
type jobView struct {
	ID          uuid.UUID         `json:"id"`
	BrandID     uuid.UUID         `json:"brand_id"`
	Kind        string            `json:"kind"`
	Prompt      string            `json:"prompt"`
	FullPrompt  string            `json:"full_prompt"`
	Options     models.JobOptions `json:"options"`
	Provider    string            `json:"provider"`
	Status      string            `json:"status"`
	Progress    float64           `json:"progress"`
	Error       *string           `json:"error"`
	ContentType *string           `json:"content_type"`
	SizeBytes   *int64            `json:"size_bytes"`
	FileName    *string           `json:"file_name"`
	ResourceID  *uuid.UUID        `json:"resource_id"`
	CreatedBy   uuid.UUID         `json:"created_by"`
	CreatedAt   time.Time         `json:"created_at"`
	StartedAt   *time.Time        `json:"started_at"`
	FinishedAt  *time.Time        `json:"finished_at"`
}

func newJobView(j *models.Job) jobView {
	v := jobView{
		ID:         j.ID,
		BrandID:    j.BrandID,
		Kind:       j.Kind,
		Prompt:     j.Prompt,
		FullPrompt: j.FullPrompt,
		Options:    j.Options,
		Provider:   j.Provider,
		Status:     j.Status,
		// Stored as a real: keep the figure short.
		Progress:    float64(int(j.Progress*1000+0.5)) / 1000,
		Error:       j.Error,
		ContentType: j.ContentType,
		SizeBytes:   j.SizeBytes,
		ResourceID:  j.ResourceID,
		CreatedBy:   j.CreatedBy,
		CreatedAt:   j.CreatedAt,
		StartedAt:   j.StartedAt,
		FinishedAt:  j.FinishedAt,
	}
	if j.Status == models.JobDone {
		name := fileName(j)
		v.FileName = &name
	}
	return v
}

type capabilityView struct {
	Kind       string   `json:"kind"`
	Configured bool     `json:"configured"`
	Provider   *string  `json:"provider"`
	Voices     []string `json:"voices,omitempty"`
}

type createJobRequest struct {
	Kind        string `json:"kind" binding:"required,oneof=image video voice"`
	Prompt      string `json:"prompt" binding:"required,max=4096"`
	Size        string `json:"size" binding:"omitempty,oneof=square portrait landscape"`
	Orientation string `json:"orientation" binding:"omitempty,oneof=landscape portrait"`
	Seconds     int    `json:"seconds" binding:"omitempty,oneof=4 8 12"`
	Voice       string `json:"voice" binding:"omitempty,max=40"`
}

type setResourceRequest struct {
	ResourceID string `json:"resource_id" binding:"required,uuid"`
}

func (h *Handler) capabilities(c *gin.Context) {
	caps := h.jobs.Capabilities()
	out := make([]capabilityView, len(caps))
	for i, cp := range caps {
		out[i] = capabilityView{Kind: cp.Kind, Configured: cp.Configured, Voices: cp.Voices}
		if cp.Configured {
			name := cp.Provider
			out[i].Provider = &name
		}
	}
	c.JSON(http.StatusOK, gin.H{"kinds": out})
}

func (h *Handler) listJobs(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	filter := repositories.JobFilter{Kind: c.Query("kind"), Status: c.Query("status"), Sort: c.DefaultQuery("sort", "-created_at")}
	if filter.Kind != "" && !slices.Contains(models.Kinds, filter.Kind) {
		respondError(c, http.StatusBadRequest, "invalid_query", "kind must be one of "+strings.Join(models.Kinds, ", "))
		return
	}
	if filter.Status != "" && !slices.Contains(jobStatuses, filter.Status) {
		respondError(c, http.StatusBadRequest, "invalid_query", "status must be one of "+strings.Join(jobStatuses, ", "))
		return
	}
	if !repositories.ValidJobSort(filter.Sort) {
		respondError(c, http.StatusBadRequest, "invalid_query", "sort must be created_at, optionally prefixed with - for descending")
		return
	}
	if filter.Page, ok = pageQuery(c); !ok {
		return
	}
	jobs, total, err := h.jobs.List(c.Request.Context(), caller(c), brandID, filter)
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]jobView, len(jobs))
	for i := range jobs {
		data[i] = newJobView(&jobs[i])
	}
	listResponse(c, data, filter.Page, total)
}

func (h *Handler) createJob(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	var req createJobRequest
	if !bind(c, &req) {
		return
	}
	job, err := h.jobs.Create(c.Request.Context(), caller(c), brandID, services.NewJob{
		Kind:   req.Kind,
		Prompt: req.Prompt,
		Options: models.JobOptions{
			Size:        req.Size,
			Orientation: req.Orientation,
			Seconds:     req.Seconds,
			Voice:       req.Voice,
		},
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, newJobView(job))
}

func (h *Handler) getJob(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrJobNotFound)
	if !ok {
		return
	}
	job, err := h.jobs.Get(c.Request.Context(), caller(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newJobView(job))
}

func (h *Handler) downloadJob(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrJobNotFound)
	if !ok {
		return
	}
	job, path, err := h.jobs.File(c.Request.Context(), caller(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	if job.ContentType != nil {
		c.Header("Content-Type", *job.ContentType)
	}
	// FileAttachment serves ranges and conditional requests too.
	c.FileAttachment(path, fileName(job))
}

func (h *Handler) setJobResource(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrJobNotFound)
	if !ok {
		return
	}
	var req setResourceRequest
	if !bind(c, &req) {
		return
	}
	job, err := h.jobs.SetResource(c.Request.Context(), caller(c), id, uuid.MustParse(req.ResourceID))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newJobView(job))
}

func (h *Handler) deleteJob(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrJobNotFound)
	if !ok {
		return
	}
	if err := h.jobs.Delete(c.Request.Context(), caller(c), id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// extensions are the file extensions of the types providers return.
var extensions = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/webp": ".webp",
	"audio/mpeg": ".mp3",
	"audio/wav":  ".wav",
	"video/mp4":  ".mp4",
}

// maxNameRunes caps the part of a file name taken from the prompt.
const maxNameRunes = 60

// fileName names a result after the start of its prompt, cut at a word,
// with the extension of its type. Control characters, path separators and
// quotes become spaces.
func fileName(j *models.Job) string {
	clean := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || strings.ContainsRune(`/\"`, r) {
			return ' '
		}
		return r
	}, j.Prompt)
	words := strings.Fields(clean)
	name := ""
	for _, w := range words {
		next := strings.TrimSpace(name + " " + w)
		if len([]rune(next)) > maxNameRunes {
			if name == "" {
				name = string([]rune(w)[:maxNameRunes])
			}
			break
		}
		name = next
	}
	name = strings.TrimRight(name, ".,;: ")
	if name == "" || name == "." || name == ".." {
		name = j.Kind
	}
	if j.ContentType != nil {
		name += extensions[*j.ContentType]
	}
	return name
}
