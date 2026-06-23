package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/kolozjnr/techgistblog/internal/models"
	"github.com/kolozjnr/techgistblog/internal/services"
)

// type CreateUserRequest struct {
// 	Name     string `json:"name"`
// 	Email    string `json:"email"`
// 	Phone    string `json:"phone_number"`
// 	Password string `json:"password"`
// }

type UserHandler struct {
	UserService *services.UserService
}
type APIResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}
type UpdateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone_number"`
}

//userupadtesrevcemapping
func NewUserHandler(UserService *services.UserService) *UserHandler {
	return &UserHandler{UserService: UserService}
}
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Message: "Invalid request payload"})
		return
	}
	if user.Name == "" || user.Email == "" || user.Phone == "" || user.Password == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Message: "All fields are required"})
		return
	}
	emailExists, err := h.UserService.UserRepo.EmailExist(user.Email)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Message: "Failed to check email existence"})
		return
	}
	if emailExists {
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Message: "Email already exists"})
		return
	}
	err = h.UserService.CreateUser(&user)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Message: "Failed to create user"})
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(APIResponse{Success: true, Message: "User created successfully", Data: user})
}
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	var updateReq UpdateUserRequest
	err := json.NewDecoder(r.Body).Decode(&updateReq)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	err = h.UserService.UpdateUser(&models.User{
		Name:  updateReq.Name,
		Email: updateReq.Email,
		Phone: updateReq.Phone,
	})
	if err != nil {
		http.Error(w, "Update Failed", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updateReq); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}
	user, err := h.UserService.GetUserByID(id)
	if err != nil {
		if err.Error() == "user not found" {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(APIResponse{Success: false, Message: "User not found"})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Message: "Failed to retrieve user"})
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(APIResponse{Success: true, Message: "User retrieved successfully", Data: user})
}
