package schedule

import (
	"net/http"

	"github.com/aquariumcare/planner/internal/domain"
	"github.com/aquariumcare/planner/internal/pkg/httpserver"
	"github.com/go-chi/chi/v5"
)

type HTTP struct {
	svc *Service
}

func NewHTTP(svc *Service) *HTTP {
	return &HTTP{svc: svc}
}

func (h *HTTP) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/healthz", h.health)
	r.Post("/api/v1/tanks/{id}/schedules", h.createSchedule)
	r.Get("/api/v1/tanks/{id}/schedules", h.listSchedules)
	r.Get("/api/v1/tanks/{id}/tasks", h.listTasks)
	r.Get("/api/v1/tanks/{id}/history", h.history)
	r.Get("/api/v1/reminders", h.reminders)
	r.Post("/api/v1/tasks/{id}/complete", h.complete)
	r.Post("/api/v1/scanner/run", h.scan)
	return r
}

func (h *HTTP) health(w http.ResponseWriter, _ *http.Request) {
	httpserver.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "schedule-service"})
}

func (h *HTTP) createSchedule(w http.ResponseWriter, r *http.Request) {
	var req domain.CareSchedule
	if err := httpserver.DecodeJSON(r, &req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, err)
		return
	}
	req.TankID = chi.URLParam(r, "id")
	out, err := h.svc.CreateSchedule(r.Context(), req)
	if err != nil {
		httpserver.WriteError(w, httpserver.StatusFrom(err), err)
		return
	}
	httpserver.WriteJSON(w, http.StatusCreated, out)
}

func (h *HTTP) listSchedules(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListSchedules(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httpserver.WriteError(w, httpserver.StatusFrom(err), err)
		return
	}
	if list == nil {
		list = []domain.CareSchedule{}
	}
	httpserver.WriteJSON(w, http.StatusOK, list)
}

func (h *HTTP) listTasks(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListTasks(r.Context(), chi.URLParam(r, "id"), ParseStatuses(r.URL.Query().Get("status")))
	if err != nil {
		httpserver.WriteError(w, httpserver.StatusFrom(err), err)
		return
	}
	if list == nil {
		list = []domain.CareTask{}
	}
	httpserver.WriteJSON(w, http.StatusOK, list)
}

func (h *HTTP) history(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.History(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httpserver.WriteError(w, httpserver.StatusFrom(err), err)
		return
	}
	if list == nil {
		list = []domain.CareTask{}
	}
	httpserver.WriteJSON(w, http.StatusOK, list)
}

func (h *HTTP) reminders(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.Reminders(r.Context(), r.URL.Query().Get("tank_id"))
	if err != nil {
		httpserver.WriteError(w, httpserver.StatusFrom(err), err)
		return
	}
	if list == nil {
		list = []domain.CareTask{}
	}
	httpserver.WriteJSON(w, http.StatusOK, list)
}

type completeRequest struct {
	TankID string `json:"tank_id"`
	Notes  string `json:"notes"`
}

func (h *HTTP) complete(w http.ResponseWriter, r *http.Request) {
	var req completeRequest
	_ = httpserver.DecodeJSON(r, &req)
	if req.TankID == "" {
		req.TankID = r.URL.Query().Get("tank_id")
	}
	out, err := h.svc.CompleteTask(r.Context(), req.TankID, chi.URLParam(r, "id"), req.Notes)
	if err != nil {
		httpserver.WriteError(w, httpserver.StatusFrom(err), err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, out)
}

func (h *HTTP) scan(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.ScanDue(r.Context())
	if err != nil {
		httpserver.WriteError(w, httpserver.StatusFrom(err), err)
		return
	}
	if out == nil {
		out = []domain.CareTask{}
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"notified": out, "count": len(out)})
}
