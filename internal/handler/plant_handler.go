package handler

import (
	"net/http"

	"plantcare/internal/model"
	"plantcare/pkg/httpx"
)

func (s *Server) registerPlantRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/plants", s.createPlant)
	mux.HandleFunc("GET /api/plants", s.listPlants)
	mux.HandleFunc("GET /api/plants/stats", s.statsPlants)
	mux.HandleFunc("GET /api/plants/locations", s.statsLocations)
	mux.HandleFunc("GET /api/plants/species", s.statsSpecies)
	mux.HandleFunc("GET /api/plants/{id}", s.getPlant)
	mux.HandleFunc("GET /api/plants/{id}/care", s.statsCare)
	mux.HandleFunc("GET /api/plants/{id}/water-reminder", s.checkWaterReminder)
	mux.HandleFunc("PUT /api/plants/{id}", s.updatePlant)
	mux.HandleFunc("POST /api/plants/{id}/status", s.setPlantStatus)
	mux.HandleFunc("DELETE /api/plants/{id}", s.deletePlant)
}

type createPlantRequest struct {
	Name      string `json:"name"`
	Species   string `json:"species"`
	Location  string `json:"location"`
	PlantDate string `json:"plant_date"`
}

func (s *Server) createPlant(w http.ResponseWriter, r *http.Request) {
	var req createPlantRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreatePlant(req.Name, req.Species, req.Location, req.PlantDate)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listPlants(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PlantFilter{
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListPlants(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPlant(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.GetPlant(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) updatePlant(w http.ResponseWriter, r *http.Request) {
	var req createPlantRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.UpdatePlant(r.PathValue("id"), req.Name, req.Species, req.Location, req.PlantDate)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deletePlant(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeletePlant(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type setPlantStatusRequest struct {
	Status string `json:"status"`
}

func (s *Server) setPlantStatus(w http.ResponseWriter, r *http.Request) {
	var req setPlantStatusRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.SetPlantStatus(r.PathValue("id"), req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) statsPlants(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.StatsPlants())
}

func (s *Server) statsLocations(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.StatsLocations())
}

func (s *Server) statsSpecies(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.StatsSpecies())
}

func (s *Server) statsCare(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.StatsCare(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) checkWaterReminder(w http.ResponseWriter, r *http.Request) {
	reminder, err := s.svc.CheckWaterReminder(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, reminder)
}
