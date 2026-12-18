package aquarium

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
	r.Get("/api/v1/tanks", h.listTanks)
	r.Post("/api/v1/tanks", h.createTank)
	r.Get("/api/v1/tanks/{id}", h.getTank)
	r.Put("/api/v1/tanks/{id}", h.updateTank)
	r.Delete("/api/v1/tanks/{id}", h.deleteTank)
	r.Get("/api/v1/tanks/{id}/shard", h.getShard)
	r.Get("/api/v1/tanks/{id}/inhabitants", h.listInhabitants)
	r.Post("/api/v1/tanks/{id}/inhabitants", h.addInhabitant)
	r.Delete("/api/v1/tanks/{id}/inhabitants/{iid}", h.removeInhabitant)
	r.Get("/api/v1/tanks/{id}/parameters", h.listParameters)
	r.Post("/api/v1/tanks/{id}/parameters", h.recordParameters)
	return r
}

func (h *HTTP) health(w http.ResponseWriter, _ *http.Request) {
	httpserver.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "aquarium-service"})
}

func (h *HTTP) createTank(w http.ResponseWriter, r *http.Request) {
	var req domain.Tank
	if err := httpserver.DecodeJSON(r, &req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, err)
		return
	}
	req.OwnerID = firstNonEmpty(req.OwnerID, httpserver.OwnerID(r))
	t, err := h.svc.CreateTank(r.Context(), req)
	if err != nil {
		httpserver.WriteError(w, httpserver.StatusFrom(err), err)
		return
	}
	httpserver.WriteJSON(w, http.StatusCreated, t)
}

func (h *HTTP) listTanks(w http.ResponseWriter, r *http.Request) {
	owner := r.URL.Query().Get("owner_id")
	if owner == "" {
		owner = httpserver.OwnerID(r)
	}
	tanks, err := h.svc.ListTanks(r.Context(), owner)
	if err != nil {
		httpserver.WriteError(w, httpserver.StatusFrom(err), err)
		return
	}
	if tanks == nil {
		tanks = []domain.Tank{}
	}
	httpserver.WriteJSON(w, http.StatusOK, tanks)
}

func (h *HTTP) getTank(w http.ResponseWriter, r *http.Request) {
	t, err := h.svc.GetTank(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httpserver.WriteError(w, httpserver.StatusFrom(err), err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, t)
}

func (h *HTTP) updateTank(w http.ResponseWriter, r *http.Request) {
	var req domain.Tank
	if err := httpserver.DecodeJSON(r, &req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, err)
		return
	}
	req.ID = chi.URLParam(r, "id")
	t, err := h.svc.UpdateTank(r.Context(), req)
	if err != nil {
		httpserver.WriteError(w, httpserver.StatusFrom(err), err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, t)
}

func (h *HTTP) deleteTank(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.DeleteTank(r.Context(), chi.URLParam(r, "id")); err != nil {
		httpserver.WriteError(w, httpserver.StatusFrom(err), err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *HTTP) getShard(w http.ResponseWriter, r *http.Request) {
	info, err := h.svc.ShardOf(chi.URLParam(r, "id"))
	if err != nil {
		httpserver.WriteError(w, httpserver.StatusFrom(err), err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, info)
}

func (h *HTTP) addInhabitant(w http.ResponseWriter, r *http.Request) {
	var req domain.Inhabitant
	if err := httpserver.DecodeJSON(r, &req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, err)
		return
	}
	req.TankID = chi.URLParam(r, "id")
	in, err := h.svc.AddInhabitant(r.Context(), req)
	if err != nil {
		httpserver.WriteError(w, httpserver.StatusFrom(err), err)
		return
	}
	httpserver.WriteJSON(w, http.StatusCreated, in)
}

func (h *HTTP) listInhabitants(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListInhabitants(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httpserver.WriteError(w, httpserver.StatusFrom(err), err)
		return
	}
	if list == nil {
		list = []domain.Inhabitant{}
	}
	httpserver.WriteJSON(w, http.StatusOK, list)
}

func (h *HTTP) removeInhabitant(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.RemoveInhabitant(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "iid")); err != nil {
		httpserver.WriteError(w, httpserver.StatusFrom(err), err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *HTTP) recordParameters(w http.ResponseWriter, r *http.Request) {
	var req domain.WaterParameters
	if err := httpserver.DecodeJSON(r, &req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, err)
		return
	}
	req.TankID = chi.URLParam(r, "id")
	p, err := h.svc.RecordParameters(r.Context(), req)
	if err != nil {
		httpserver.WriteError(w, httpserver.StatusFrom(err), err)
		return
	}
	httpserver.WriteJSON(w, http.StatusCreated, p)
}

func (h *HTTP) listParameters(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListParameters(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httpserver.WriteError(w, httpserver.StatusFrom(err), err)
		return
	}
	if list == nil {
		list = []domain.WaterParameters{}
	}
	httpserver.WriteJSON(w, http.StatusOK, list)
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
