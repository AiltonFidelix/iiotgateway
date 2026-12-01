package handler

import (
	"context"
	"encoding/json"
	"igt-manager/internal/domain"
	"igt-manager/internal/service"
	"log"
	"net/http"
	"strings"
	"time"
)

type ProtocolHandler struct {
	protocolService *service.ProtocolService
}

func NewProtocolHandler(protocolService *service.ProtocolService) *ProtocolHandler {
	return &ProtocolHandler{protocolService: protocolService}
}

func (h *ProtocolHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /iiotgateway/protocol", h.getProtocol)
	mux.HandleFunc("POST /iiotgateway/protocol", h.postProtocol)
}

func (h *ProtocolHandler) getProtocol(w http.ResponseWriter, req *http.Request) {

	ctx := req.Context()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)

	defer cancel()

	obj := make(map[string]any)

	for key, values := range req.URL.Query() {

		if strings.ToLower(key) != "protocol" {
			continue
		}

		for _, value := range values {
			protocolType := strings.ToUpper(value)
			protocol, err := h.protocolService.FindProtocol(ctx, protocolType)

			if err == nil {
				obj[protocol.Type] = json.RawMessage(protocol.Settings)
			}
		}
	}

	data, err := json.Marshal(obj)

	if err != nil {
		http.Error(w, INTERNAL_ERROR_MESSAGE, http.StatusInternalServerError)
		return
	}

	_, err = w.Write(data)

	if err != nil {
		log.Println(RESPONSE_FAILED_MESSAGE, err)
	}
}

func (h *ProtocolHandler) postProtocol(w http.ResponseWriter, req *http.Request) {

	var settingsRequest domain.SettingsModel

	err := json.NewDecoder(req.Body).Decode(&settingsRequest)

	if err != nil {
		log.Println(LOGIN_FAILED_MESSAGE, err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	ctx := req.Context()

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)

	defer cancel()

	respData := domain.ResponseModel{
		Status:  "ok",
		Message: "Protocols successfully saved!",
	}

	var cloudProtocol domain.ProtocolModel
	var edgeProtocol domain.ProtocolModel

	_ = json.Unmarshal([]byte(settingsRequest.CloudProtocol), &cloudProtocol)
	_ = json.Unmarshal([]byte(settingsRequest.EdgeProtocol), &edgeProtocol)

	err = h.protocolService.SaveProtocols(ctx, &cloudProtocol, &edgeProtocol)

	if err != nil {
		respData.Status = "error"
		respData.Message = err.Error()
		log.Printf("%v %v\n", PROTOCOL_SAVE_FAILED_MESSAGE, respData.Message)
	}

	err = json.NewEncoder(w).Encode(respData)

	if err != nil {
		log.Println(PROTOCOL_SAVE_FAILED_MESSAGE, err)
		http.Error(w, INTERNAL_ERROR_MESSAGE, http.StatusInternalServerError)
	}
}
