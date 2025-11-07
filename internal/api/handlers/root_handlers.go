package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"iterapp/internal/pkg/httpx"
	"iterapp/internal/pkg/types"
	"iterapp/internal/services/solver"
)

type RootHandlers struct{ svc solver.Service }

func NewRootHandlers(s solver.Service) *RootHandlers { return &RootHandlers{svc: s} }

func (h *RootHandlers) Bracket(c *gin.Context) {
	var req types.BracketReq
	if err := c.ShouldBindJSON(&req); err != nil { httpx.BadRequest(c, err); return }
	ints, err := h.svc.Bracket(req)
	if err != nil { httpx.Error(c, http.StatusBadRequest, err); return }
	httpx.OK(c, types.BracketResp{Intervals: ints})
}

func (h *RootHandlers) FixedCheck(c *gin.Context) {
	var req types.FixedCheckReq
	if err := c.ShouldBindJSON(&req); err != nil { httpx.BadRequest(c, err); return }
	resp, err := h.svc.FixedCheck(req)
	if err != nil { httpx.Error(c, http.StatusBadRequest, err); return }
	httpx.OK(c, resp)
}

func (h *RootHandlers) Solve(c *gin.Context) {
	var req types.RootReq
	if err := c.ShouldBindJSON(&req); err != nil { httpx.BadRequest(c, err); return }
	resp, err := h.svc.Solve(req)
	if err != nil { httpx.Error(c, http.StatusBadRequest, err); return }
	httpx.OK(c, resp)
}

func (h *RootHandlers) SweepTol(c *gin.Context) {
	var req types.SweepTolReq
	if err := c.ShouldBindJSON(&req); err != nil { httpx.BadRequest(c, err); return }
	resp, err := h.svc.SweepTol(req)
	if err != nil { httpx.Error(c, http.StatusBadRequest, err); return }
	httpx.OK(c, resp)
}

func (h *RootHandlers) Compare(c *gin.Context) {
	var req types.CompareReq
	if err := c.ShouldBindJSON(&req); err != nil { httpx.BadRequest(c, err); return }
	resp, err := h.svc.Compare(req)
	if err != nil { httpx.Error(c, http.StatusBadRequest, err); return }
	httpx.OK(c, resp)
}
