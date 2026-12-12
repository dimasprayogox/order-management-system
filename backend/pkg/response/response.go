package response

import "github.com/gofiber/fiber/v3"

// Meta represents pagination metadata for list responses.
type Meta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int64 `json:"total_pages"`
}

// NewMeta constructs pagination metadata with computed total_pages.
func NewMeta(page, limit int, total int64) Meta {
	var totalPages int64
	if limit > 0 && total > 0 {
		totalPages = (total + int64(limit) - 1) / int64(limit)
	}
	return Meta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}
}

// SuccessResponse represents a standard single-resource or action JSON response.
type SuccessResponse struct {
	Data    any    `json:"data"`
	Message string `json:"message,omitempty"`
}

// PaginatedResponse represents a standard paginated list JSON response.
type PaginatedResponse struct {
	Data any  `json:"data"`
	Meta Meta `json:"meta"`
}

// ErrorDetail describes a structured API error payload.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// ErrorResponse wraps ErrorDetail under the top-level "error" field.
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// OK writes a 200 OK JSON response with data and an optional message.
func OK(c fiber.Ctx, data any, message string) error {
	return JSON(c, fiber.StatusOK, data, message)
}

// Created writes a 201 Created JSON response with data and an optional message.
func Created(c fiber.Ctx, data any, message string) error {
	return JSON(c, fiber.StatusCreated, data, message)
}

// JSON writes a success JSON response with the given HTTP status code.
func JSON(c fiber.Ctx, status int, data any, message string) error {
	return c.Status(status).JSON(SuccessResponse{
		Data:    data,
		Message: message,
	})
}

// Paginated writes a 200 OK JSON response containing list data and pagination metadata.
func Paginated(c fiber.Ctx, data any, meta Meta) error {
	return c.Status(fiber.StatusOK).JSON(PaginatedResponse{
		Data: data,
		Meta: meta,
	})
}

// Error writes a structured JSON error response with the given HTTP status code.
func Error(c fiber.Ctx, status int, code, message string, details any) error {
	return c.Status(status).JSON(ErrorResponse{
		Error: ErrorDetail{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}

// BadRequest writes a 400 Bad Request JSON error response.
func BadRequest(c fiber.Ctx, code, message string, details any) error {
	if code == "" {
		code = "BAD_REQUEST"
	}
	return Error(c, fiber.StatusBadRequest, code, message, details)
}

// Unauthorized writes a 401 Unauthorized JSON error response.
func Unauthorized(c fiber.Ctx, code, message string) error {
	if code == "" {
		code = "UNAUTHORIZED"
	}
	return Error(c, fiber.StatusUnauthorized, code, message, nil)
}

// Forbidden writes a 403 Forbidden JSON error response.
func Forbidden(c fiber.Ctx, code, message string) error {
	if code == "" {
		code = "FORBIDDEN"
	}
	return Error(c, fiber.StatusForbidden, code, message, nil)
}

// NotFound writes a 404 Not Found JSON error response.
func NotFound(c fiber.Ctx, code, message string) error {
	if code == "" {
		code = "NOT_FOUND"
	}
	return Error(c, fiber.StatusNotFound, code, message, nil)
}

// Conflict writes a 409 Conflict JSON error response.
func Conflict(c fiber.Ctx, code, message string, details any) error {
	if code == "" {
		code = "CONFLICT"
	}
	return Error(c, fiber.StatusConflict, code, message, details)
}

// InternalError writes a 500 Internal Server Error JSON response without leaking internals.
func InternalError(c fiber.Ctx, message string) error {
	if message == "" {
		message = "Internal server error"
	}
	return Error(c, fiber.StatusInternalServerError, "INTERNAL_SERVER_ERROR", message, nil)
}
