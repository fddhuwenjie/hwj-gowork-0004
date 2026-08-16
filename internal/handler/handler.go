package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/example/hydrological-sampling-bottle/internal/model"
	"github.com/example/hydrological-sampling-bottle/internal/service"
	"github.com/example/hydrological-sampling-bottle/internal/store"
)

type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/batches", h.handleBatches)
	mux.HandleFunc("/bottles/assign", h.handleAssign)
	mux.HandleFunc("/bottles/sample", h.handleSample)
	mux.HandleFunc("/bottles/handover", h.handleHandover)
	mux.HandleFunc("/samples/pending", h.handlePendingSamples)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func (h *Handler) handleBatches(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var req struct {
			BatchID   string   `json:"batch_id"`
			BottleIDs []string `json:"bottle_ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		if req.BatchID == "" || len(req.BottleIDs) == 0 {
			writeError(w, http.StatusBadRequest, errors.New("batch_id and bottle_ids are required"))
			return
		}
		// 检查瓶编号是否重复（简单检查）
		seen := make(map[string]bool)
		for _, id := range req.BottleIDs {
			if seen[id] {
				writeError(w, http.StatusBadRequest, errors.New("duplicate bottle id in request"))
				return
			}
			seen[id] = true
		}

		batch, err := h.svc.CreateBatch(model.Batch{ID: req.BatchID, BottleIDs: req.BottleIDs})
		if err != nil {
			if err == store.ErrBatchExists || err == store.ErrBottleExists {
				writeError(w, http.StatusConflict, err)
			} else {
				writeError(w, http.StatusInternalServerError, err)
			}
			return
		}
		writeJSON(w, http.StatusCreated, batch)
	case http.MethodGet:
		batches := h.svc.ListBatches()
		writeJSON(w, http.StatusOK, batches)
	default:
		writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
	}
}

func (h *Handler) handleAssign(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}
	var req struct {
		BottleID string `json:"bottle_id"`
		Assignee string `json:"assignee"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.BottleID == "" || req.Assignee == "" {
		writeError(w, http.StatusBadRequest, errors.New("bottle_id and assignee are required"))
		return
	}
	bottle, err := h.svc.AssignBottle(req.BottleID, req.Assignee)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, bottle)
}

func (h *Handler) handleSample(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}
	var req struct {
		BottleID  string `json:"bottle_id"`
		River     string `json:"river"`
		Sampler   string `json:"sampler"`
		SampledAt string `json:"sampled_at"` // RFC3339
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.BottleID == "" || req.River == "" || req.Sampler == "" {
		writeError(w, http.StatusBadRequest, errors.New("bottle_id, river, sampler are required"))
		return
	}
	var sampledAt time.Time
	var err error
	if req.SampledAt != "" {
		sampledAt, err = time.Parse(time.RFC3339, req.SampledAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, errors.New("invalid sampled_at format, use RFC3339"))
			return
		}
	}
	bottle, err := h.svc.RegisterSample(req.BottleID, req.River, req.Sampler, sampledAt)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, bottle)
}

func (h *Handler) handleHandover(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}
	var req struct {
		BottleID     string `json:"bottle_id"`
		HandedOverBy string `json:"handed_over_by"`
		ReceivedBy   string `json:"received_by"`
		HandedOverAt string `json:"handed_over_at"` // RFC3339
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.BottleID == "" || req.HandedOverBy == "" || req.ReceivedBy == "" {
		writeError(w, http.StatusBadRequest, errors.New("bottle_id, handed_over_by, received_by are required"))
		return
	}
	var handedOverAt time.Time
	var err error
	if req.HandedOverAt != "" {
		handedOverAt, err = time.Parse(time.RFC3339, req.HandedOverAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, errors.New("invalid handed_over_at format, use RFC3339"))
			return
		}
	}
	bottle, err := h.svc.HandoverBottle(req.BottleID, req.HandedOverBy, req.ReceivedBy, handedOverAt)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, bottle)
}

func (h *Handler) handlePendingSamples(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}
	river := r.URL.Query().Get("river")
	if river == "" {
		writeError(w, http.StatusBadRequest, errors.New("river query parameter is required"))
		return
	}
	samples := h.svc.GetPendingSamples(river)
	writeJSON(w, http.StatusOK, samples)
}

func handleServiceError(w http.ResponseWriter, err error) {
	switch err {
	case service.ErrBottleNotFound:
		writeError(w, http.StatusNotFound, err)
	case service.ErrInvalidTransition, service.ErrSampleTimeTooEarly, service.ErrHandoverTimeTooEarly:
		writeError(w, http.StatusConflict, err)
	default:
		writeError(w, http.StatusInternalServerError, err)
	}
}
