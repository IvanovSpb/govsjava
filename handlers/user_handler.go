package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"

	"go-microservice/models"
	"go-microservice/services"
	"go-microservice/utils"
)

type UserHandler struct {
	Service           services.UserService
	Integration       *services.IntegrationService
}

func NewUserHandler(s services.UserService, integration *services.IntegrationService) *UserHandler {
	return &UserHandler{
		Service:     s,
		Integration: integration,
	}
}

// вспомогательная функция: отправка audit-лога в MinIO асинхронно
func (h *UserHandler) writeAudit(action string, userID int, metadata interface{}) {
	if h.Integration == nil {
		return
	}
	entry := services.AuditLogEntry{
		Timestamp: time.Now().UTC(),
		Action:    action,
		UserID:    userID,
		Metadata:  metadata,
	}
	h.Integration.WriteAuditLogAsync(entry)
}

func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users := h.Service.GetAll()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(users)
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	user, err := h.Service.GetByID(id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		utils.HandleErrorAsync(err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(user)

	// audit: просмотр пользователя
	h.writeAudit("READ", user.ID, map[string]any{
		"endpoint": "/api/users/{id}",
	})
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		utils.HandleErrorAsync(err)
		return
	}

	savedUser := h.Service.Create(user)

	utils.LogUserActionAsync("CREATE", savedUser.ID)
	utils.SendNotificationAsync("USER_CREATED", savedUser.ID)

	// audit: создание пользователя
	h.writeAudit("CREATE", savedUser.ID, savedUser)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(savedUser)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		utils.HandleErrorAsync(err)
		return
	}

	updated, err := h.Service.Update(id, user)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		utils.HandleErrorAsync(err)
		return
	}

	utils.LogUserActionAsync("UPDATE", updated.ID)
	utils.SendNotificationAsync("USER_UPDATED", updated.ID)

	// audit: обновление пользователя
	h.writeAudit("UPDATE", updated.ID, updated)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(updated)
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	err = h.Service.Delete(id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		utils.HandleErrorAsync(err)
		return
	}

	utils.LogUserActionAsync("DELETE", id)
	utils.SendNotificationAsync("USER_DELETED", id)

	// audit: удаление пользователя
	h.writeAudit("DELETE", id, map[string]any{
		"endpoint": "/api/users/{id}",
	})

	w.WriteHeader(http.StatusNoContent)
}