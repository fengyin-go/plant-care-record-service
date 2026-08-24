package handler

import (
	"net/http"

	"plantcare/internal/model"
	"plantcare/pkg/httpx"
)

func (s *Server) registerWateringRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/waterings", s.createWatering)
	mux.HandleFunc("GET /api/waterings", s.listWaterings)
	mux.HandleFunc("GET /api/waterings/stats", s.statsWater)
	mux.HandleFunc("DELETE /api/waterings/{id}", s.deleteWatering)
}

type createWateringRequest struct {
	PlantID string `json:"plant_id"`
	Amount  int    `json:"amount"`
	Note    string `json:"note"`
}

func (s *Server) createWatering(w http.ResponseWriter, r *http.Request) {
	var req createWateringRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	w2, err := s.svc.CreateWatering(req.PlantID, req.Amount, req.Note)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, w2)
}

func (s *Server) listWaterings(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.WateringFilter{PlantID: r.URL.Query().Get("plant_id")}
	items, total, err := s.svc.ListWaterings(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) deleteWatering(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteWatering(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) statsWater(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.StatsWater(r.URL.Query().Get("plant_id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}
