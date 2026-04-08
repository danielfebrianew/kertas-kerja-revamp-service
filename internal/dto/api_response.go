package dto

import "net/http"

// ApiResponse is the standard envelope for all API responses.
type ApiResponse[T any] struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

func Success[T any](data T, message string) ApiResponse[T] {
	return ApiResponse[T]{Status: http.StatusOK, Message: message, Data: data}
}

func Created[T any](data T) ApiResponse[T] {
	return ApiResponse[T]{Status: http.StatusCreated, Message: "Data berhasil dibuat", Data: data}
}

func Updated[T any](data T) ApiResponse[T] {
	return ApiResponse[T]{Status: http.StatusOK, Message: "Data berhasil diperbarui", Data: data}
}

func Deleted() ApiResponse[any] {
	return ApiResponse[any]{Status: http.StatusOK, Message: "Data berhasil dihapus", Data: nil}
}

// Swagger-compatible type aliases (generics not supported in swag annotations).
type ApiResponseAny = ApiResponse[any]
type ApiResponseTree = ApiResponse[TreeResponse]
type ApiResponseTreeList = ApiResponse[[]TreeResponse]
type ApiResponseTematik = ApiResponse[TematikWrapper]
type ApiResponseDetail = ApiResponse[DetailResponse]
type ApiResponseOpdTree = ApiResponse[OpdTreeResponse]
type ApiResponseCountPohon = ApiResponse[CountPohonResponse]
