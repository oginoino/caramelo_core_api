package response

import (
	"time"
)

// Response is the standard structure for all API responses.
type Response struct {
	Status     interface{} `json:"status"`               // string or number indicating success or error
	Message    string      `json:"message"`              // human-readable feedback
	Data       interface{} `json:"data"`                 // payload (object or array)
	Timestamp  string      `json:"timestamp"`            // ISO 8601 format
	ErrorCode  string      `json:"errorCode,omitempty"`  // optional specific error identification
	Pagination *Pagination `json:"pagination,omitempty"` // optional pagination details
	Meta       interface{} `json:"meta,omitempty"`       // optional additional metadata
}

// Pagination holds pagination details for data-heavy endpoints.
type Pagination struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}

// New creates a new Response with the mandatory fields.
func New(status interface{}, message string, data interface{}) *Response {
	return &Response{
		Status:    status,
		Message:   message,
		Data:      data,
		Timestamp: time.Now().Format(time.RFC3339),
	}
}

// Success creates a standard success response.
func Success(message string, data interface{}) *Response {
	return New("success", message, data)
}

// Error creates a standard error response.
func Error(message string, errorCode string) *Response {
	return &Response{
		Status:    "error",
		Message:   message,
		Data:      nil,
		Timestamp: time.Now().Format(time.RFC3339),
		ErrorCode: errorCode,
	}
}

// WithPagination adds pagination details to the response.
func (r *Response) WithPagination(page, limit int, total int64) *Response {
	r.Pagination = &Pagination{
		Page:  page,
		Limit: limit,
		Total: total,
	}
	return r
}

// WithMeta adds metadata to the response.
func (r *Response) WithMeta(meta interface{}) *Response {
	r.Meta = meta
	return r
}
