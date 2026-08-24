package handler

import (
	"net/http"

	"plantcare/internal/model"
	"plantcare/pkg/httpx"
)

func (s *Server) registerPestRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/pests", s.createPestRecord)
	mux.HandleFunc("GET /api/pests", s.listPestRecords)
	mux.HandleFunc("GET /api/pests/stats", s.statsPests)
	mux.HandleFunc("GET /api/pests/{id}", s.getPestRecord)
	mux.HandleFunc("POST /api/pests/{id}/resolve", s.resolvePest)
	mux.HandleFunc("DELETE /api/pests/{id}", s.deletePestRecord)
}

type createPestRecordRequest struct {
	PlantID   string `json:"plant_id"`
	PestType  string `json:"pest_type"`
	Severity  string `json:"severity"`
	Treatment string `json:"treatment"`
}

func (s *Server) createPestRecord(w http.ResponseWriter, r *http.Request) {
	var req createPestRecordRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreatePestRecord(req.PlantID, req.PestType, req.Severity, req.Treatment)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listPestRecords(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PestFilter{
		PlantID:  r.URL.Query().Get("plant_id"),
		Severity: r.URL.Query().Get("severity"),
		Status:   r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListPestRecords(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPestRecord(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.GetPestRecord(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) resolvePest(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.ResolvePest(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deletePestRecord(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeletePestRecord(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) statsPests(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.StatsPests())
}
