package handler

import (
	"net/http"

	"plantcare/internal/model"
	"plantcare/pkg/httpx"
)

func (s *Server) registerFertilizingRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/fertilizings", s.createFertilizing)
	mux.HandleFunc("GET /api/fertilizings", s.listFertilizings)
	mux.HandleFunc("GET /api/fertilizings/stats", s.statsFertilizing)
	mux.HandleFunc("DELETE /api/fertilizings/{id}", s.deleteFertilizing)
}

type createFertilizingRequest struct {
	PlantID        string `json:"plant_id"`
	FertilizerType string `json:"fertilizer_type"`
	Amount         int    `json:"amount"`
	Note           string `json:"note"`
}

func (s *Server) createFertilizing(w http.ResponseWriter, r *http.Request) {
	var req createFertilizingRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	f, err := s.svc.CreateFertilizing(req.PlantID, req.FertilizerType, req.Amount, req.Note)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, f)
}

func (s *Server) listFertilizings(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.FertilizingFilter{
		PlantID:        r.URL.Query().Get("plant_id"),
		FertilizerType: r.URL.Query().Get("fertilizer_type"),
	}
	items, total, err := s.svc.ListFertilizings(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) deleteFertilizing(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteFertilizing(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) statsFertilizing(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.StatsFertilizing(r.URL.Query().Get("plant_id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}
