package handler

import (
	"context"
	"encoding/json"
	"igt-manager/internal/domain"
	"igt-manager/internal/service"
	"igt-manager/internal/sysctrl"
	"log"
	"net/http"
	"strings"
	"time"
)

type CommandHandler struct {
	gatewayService *service.GatewayService
	sysctrl        *sysctrl.SysCtrl
}

func NewCommandHandler(gatewayService *service.GatewayService, sysctrl *sysctrl.SysCtrl) *CommandHandler {
	return &CommandHandler{gatewayService: gatewayService, sysctrl: sysctrl}
}

func (h *CommandHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /iiotgateway/command", h.postCommand)
}

func (h *CommandHandler) postCommand(w http.ResponseWriter, req *http.Request) {

	var cmdRequest domain.CommandRequest

	err := json.NewDecoder(req.Body).Decode(&cmdRequest)

	if err != nil {
		log.Println(COMMAND_FAILED_MESSAGE, err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)

	defer cancel()

	respData := domain.ResponseModel{
		Status:  "ok",
		Message: "",
	}

	switch strings.ToLower(strings.TrimSpace(cmdRequest.Command)) {
	case "start":
		if err := h.gatewayService.Start(ctx); err != nil {
			respData.Status = "error"
			respData.Message = "Failed to start the gateway!"
			log.Printf("%v %v\n", COMMAND_FAILED_MESSAGE, err)
		} else {
			respData.Message = "Gateway started successfully!"
		}
	case "stop":
		if err := h.gatewayService.Stop(ctx); err != nil {
			respData.Status = "error"
			respData.Message = "Failed to stop the gateway!"
			log.Printf("%v %v\n", COMMAND_FAILED_MESSAGE, err)
		} else {
			respData.Message = "Gateway stopped successfully!"
		}
	case "restart":
		if err := h.gatewayService.Restart(ctx); err != nil {
			respData.Status = "error"
			respData.Message = "Failed to restart the gateway!"
			log.Printf("%v %v\n", COMMAND_FAILED_MESSAGE, err)
		} else {
			respData.Message = "Gateway restarted successfully!"
		}
	case "reboot":
		if err := h.sysctrl.Reboot(); err != nil {
			respData.Status = "error"
			respData.Message = "Failed to reboot the gateway!"
			log.Printf("%v %v\n", COMMAND_FAILED_MESSAGE, err)
		} else {
			respData.Message = "Gateway will reboot in 3 seconds!"
		}
	default:
		respData.Status = "error"
		respData.Message = "Unknown command"
		log.Printf("%v %v\n", COMMAND_FAILED_MESSAGE, respData.Message)
	}

	err = json.NewEncoder(w).Encode(respData)

	if err != nil {
		log.Println(COMMAND_FAILED_MESSAGE, err)
		http.Error(w, INTERNAL_ERROR_MESSAGE, http.StatusInternalServerError)
	}
}
