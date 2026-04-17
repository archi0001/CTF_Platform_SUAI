package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/archi0001/CTF_Platform_New_Front/internal/models"
	"github.com/archi0001/CTF_Platform_New_Front/internal/service"
)

type EventHandler struct {
	eventService *service.EventService
	userService  *service.UserService
}

func NewEventHandler(eventService *service.EventService, userService *service.UserService) *EventHandler {
	return &EventHandler{
		eventService: eventService,
		userService:  userService,
	}
}

// GetEvents получает список всех событий
func (h *EventHandler) GetEvents(c *gin.Context) {
	limit := 50
	offset := 0

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	events, total, err := h.eventService.GetAll(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_server_error",
			"message": "Failed to fetch events",
		})
		return
	}

	responses := make([]interface{}, 0, len(events))
	for _, event := range events {
		responses = append(responses, event.ToResponse())
	}

	c.JSON(http.StatusOK, gin.H{
		"data":   responses,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// Захардкодить соревнование
func (h EventHandler) GetHardcodedEvent(c *gin.Context) {
	c.JSON(200, gin.H{
		"id":          1,
		"title":       "CTF TEST",
		"description": "Hardcoded event",
		"status":      "active",
	})
}

// CreateCredential создаёт учётные данные для пользователя (только для админа)
func (h *EventHandler) CreateCredential(c *gin.Context) {
	var req models.CreateCredentialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": err.Error()})
		return
	}
	cred, err := h.eventService.CreateCredential(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_server_error", "message": "Failed to create credential"})
		return
	}
	c.JSON(http.StatusOK, cred)
}

// CreateEvent создаёт новое событие (только для админа)
func (h *EventHandler) CreateEvent(c *gin.Context) {
	var req models.CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": err.Error()})
		return
	}
	event, err := h.eventService.Create(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_server_error", "message": "Failed to create event"})
		return
	}
	c.JSON(http.StatusOK, event.ToResponse())
}

// GetMyCredentials возвращает учётные данные текущего пользователя для события
func (h *EventHandler) GetMyCredentials(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized", "message": "User not found in context"})
		return
	}

	eventIDStr := c.Param("id")
	eventID, err := strconv.ParseUint(eventIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": "Invalid event ID"})
		return
	}

	user, err := h.userService.GetByID(c.Request.Context(), userID.(uint))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not_found", "message": "User not found"})
		return
	}

	cred, err := h.eventService.GetCredential(c.Request.Context(), uint(eventID), user.Nickname)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not_found", "message": "No credentials assigned for this event"})
		return
	}

	c.JSON(http.StatusOK, models.EventCredentialResponse{
		CtfLogin:    cred.CtfLogin,
		CtfPassword: cred.CtfPassword,
	})
}

// UpdateEvent обновляет событие (только для админа)
func (h *EventHandler) UpdateEvent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": "Invalid event ID"})
		return
	}

	var req models.UpdateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": err.Error()})
		return
	}

	event, err := h.eventService.Update(c.Request.Context(), uint(id), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_server_error", "message": "Failed to update event"})
		return
	}

	c.JSON(http.StatusOK, event.ToResponse())
}

// DeleteEvent удаляет событие (только для админа)
func (h *EventHandler) DeleteEvent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": "Invalid event ID"})
		return
	}

	if err := h.eventService.Delete(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal_server_error", 
			"message": "Failed to delete event: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Event deleted successfully"})
}
