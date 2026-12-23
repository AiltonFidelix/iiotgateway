package handler

import (
	"context"
	"encoding/json"
	"igt-manager/internal/domain"
	"igt-manager/internal/service"
	"log"
	"net/http"
	"time"
)

type StatusHandler struct {
	gatewayService *service.GatewayService
}

func NewStatusHandler(gatewayService *service.GatewayService) *StatusHandler {
	return &StatusHandler{gatewayService: gatewayService}
}

func (h *StatusHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /iiotgateway/status", h.getStatus)
}

func (h *StatusHandler) getStatus(w http.ResponseWriter, req *http.Request) {

	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)

	defer cancel()

	respData := domain.ResponseModel{
		Status:  "ok",      // error
		Message: "Stopped", // Running
	}

	isRunning, err := h.gatewayService.IsRunning(ctx)

	if isRunning {
		respData.Message = "Running"
	} else if !isRunning && err != nil {
		log.Println(STATUS_FAILED_MESSAGE, err)
		respData.Status = "error"
		respData.Message = err.Error()
	}

	err = json.NewEncoder(w).Encode(respData)

	if err != nil {
		log.Println(STATUS_FAILED_MESSAGE, err)
		http.Error(w, INTERNAL_ERROR_MESSAGE, http.StatusInternalServerError)
	}
}
