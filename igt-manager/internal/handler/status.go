package handler

import (
	"context"
	"encoding/json"
	"igt-manager/internal/domain"
	"log"
	"net/http"
	"time"
)

type StatusHandler struct {
}

func NewStatusHandler() *StatusHandler {
	return &StatusHandler{}
}

func (h *StatusHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /iiotgateway/status", h.getStatus)
}

func (h *StatusHandler) getStatus(w http.ResponseWriter, req *http.Request) {

	// TODO Remove comment
	// if controller == nil {
	// 	log.Println("Get status failed, controller not valid!")
	// 	http.Error(w, INTERNAL_ERROR_MESSAGE, http.StatusInternalServerError)
	// 	return
	// }

	ctx := req.Context()

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)

	defer cancel()

	respData := domain.ResponseModel{
		Status:  "ok",      // error
		Message: "Stopped", // Running
	}

	// TODO Read gateway status using the controller

	err := json.NewEncoder(w).Encode(respData)

	if err != nil {
		log.Println(STATUS_FAILED_MESSAGE, err)
		http.Error(w, INTERNAL_ERROR_MESSAGE, http.StatusInternalServerError)
	}
}
