package exception

import (
	"errors"
	"net/http"

	"strings"

	"github.com/labstack/echo/v4"
)

// ============================================================
// CUSTOM ERROR TYPES
// ============================================================

// 400 - Bad Request
type BadRequestException struct{ Message string }

func (e *BadRequestException) Error() string { return e.Message }
func NewBadRequestException(message string) *BadRequestException {
	return &BadRequestException{Message: message}
}

// 400 - Invalid Input
type InvalidInputException struct{ Message string }

func (e *InvalidInputException) Error() string { return e.Message }
func NewInvalidInputException(message string) *InvalidInputException {
	return &InvalidInputException{Message: message}
}

// 400 - Validation
type ValidationException struct{ Message string }

func (e *ValidationException) Error() string { return e.Message }
func NewValidationException(message string) *ValidationException {
	return &ValidationException{Message: message}
}

// 401 - Unauthentication
type UnauthenticationException struct{ Message string }

func (e *UnauthenticationException) Error() string { return e.Message }
func NewUnauthenticationException(message string) *UnauthenticationException {
	return &UnauthenticationException{Message: message}
}

// 401 - Invalid Token
type InvalidTokenException struct{ Message string }

func (e *InvalidTokenException) Error() string { return e.Message }
func NewInvalidTokenException(message string) *InvalidTokenException {
	return &InvalidTokenException{Message: message}
}

// 401 - Unauthorized
type UnauthorizedException struct{ Message string }

func (e *UnauthorizedException) Error() string { return e.Message }
func NewUnauthorizedException(message string) *UnauthorizedException {
	return &UnauthorizedException{Message: message}
}

// 403 - Forbidden
type ForbiddenException struct{ Message string }

func (e *ForbiddenException) Error() string { return e.Message }
func NewForbiddenException(message string) *ForbiddenException {
	return &ForbiddenException{Message: message}
}

// 403 - Access Denied
type AccessDeniedException struct{ Message string }

func (e *AccessDeniedException) Error() string { return e.Message }
func NewAccessDeniedException(message string) *AccessDeniedException {
	return &AccessDeniedException{Message: message}
}

// 404 - Resource Not Found
type ResourceNotFoundException struct{ Message string }

func (e *ResourceNotFoundException) Error() string { return e.Message }
func NewResourceNotFoundException(message string) *ResourceNotFoundException {
	return &ResourceNotFoundException{Message: message}
}

// 409 - Conflict
type ConflictException struct{ Message string }

func (e *ConflictException) Error() string { return e.Message }
func NewConflictException(message string) *ConflictException {
	return &ConflictException{Message: message}
}

// 409 - Duplicate Resource
type DuplicateResourceException struct{ Message string }

func (e *DuplicateResourceException) Error() string { return e.Message }
func NewDuplicateResourceException(message string) *DuplicateResourceException {
	return &DuplicateResourceException{Message: message}
}

// 429 - Rate Limit
type RateLimitException struct{ Message string }

func (e *RateLimitException) Error() string { return e.Message }
func NewRateLimitException(message string) *RateLimitException {
	return &RateLimitException{Message: message}
}

// 500 - Internal Server Error
type InternalServerException struct{ Message string }

func (e *InternalServerException) Error() string { return e.Message }
func NewInternalServerException(message string) *InternalServerException {
	return &InternalServerException{Message: message}
}

// 500 - Database
type DatabaseException struct{ Message string }

func (e *DatabaseException) Error() string { return e.Message }
func NewDatabaseException(message string) *DatabaseException {
	return &DatabaseException{Message: message}
}

// 500 - Service
type ServiceException struct{ Message string }

func (e *ServiceException) Error() string { return e.Message }
func NewServiceException(message string) *ServiceException {
	return &ServiceException{Message: message}
}

// ============================================================
// API RESPONSE STRUCTURE
// ============================================================

type ApiResponse struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func errorResponse(status int, message string, data interface{}) ApiResponse {
	return ApiResponse{
		Status:  status,
		Message: message,
		Data:    data,
	}
}

// ============================================================
// GLOBAL ERROR HANDLER (Echo)
// ============================================================

// GlobalExceptionHandler digunakan sebagai custom error handler di Echo
// Daftarkan via: e.HTTPErrorHandler = exception.GlobalExceptionHandler
func GlobalExceptionHandler(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}

	handleError(c, err)
}

// HandleError dapat dipanggil langsung dari handler/controller
func HandleError(c echo.Context, err error) {
	handleError(c, err)
}

func handleError(c echo.Context, err error) {
	var (
		// 400
		badReq       *BadRequestException
		invalidInput *InvalidInputException
		validation   *ValidationException

		// 401
		unauth       *UnauthenticationException
		invalidToken *InvalidTokenException
		unauthorized *UnauthorizedException

		// 403
		forbidden    *ForbiddenException
		accessDenied *AccessDeniedException

		// 404
		notFound *ResourceNotFoundException

		// 409
		conflict  *ConflictException
		duplicate *DuplicateResourceException

		// 429
		rateLimit *RateLimitException

		// 500
		internal *InternalServerException
		database *DatabaseException
		service  *ServiceException
	)

	switch {

	// ===== 400 BAD REQUEST =====
	case errors.As(err, &badReq):
		c.JSON(http.StatusBadRequest, errorResponse(http.StatusBadRequest, badReq.Message, nil))

	case errors.As(err, &invalidInput):
		c.JSON(http.StatusBadRequest, errorResponse(http.StatusBadRequest, invalidInput.Message, nil))

	case errors.As(err, &validation):
		c.JSON(http.StatusBadRequest, errorResponse(http.StatusBadRequest, validation.Message, nil))

	// ===== 401 UNAUTHORIZED =====
	case errors.As(err, &unauth):
		c.JSON(http.StatusUnauthorized, errorResponse(http.StatusUnauthorized, unauth.Message, nil))

	case errors.As(err, &invalidToken):
		c.JSON(http.StatusUnauthorized, errorResponse(http.StatusUnauthorized, invalidToken.Message, nil))

	case errors.As(err, &unauthorized):
		c.JSON(http.StatusUnauthorized, errorResponse(http.StatusUnauthorized, unauthorized.Message, nil))

	// ===== 403 FORBIDDEN =====
	case errors.As(err, &forbidden):
		c.JSON(http.StatusForbidden, errorResponse(http.StatusForbidden, forbidden.Message, nil))

	case errors.As(err, &accessDenied):
		c.JSON(http.StatusForbidden, errorResponse(http.StatusForbidden, accessDenied.Message, nil))

	// ===== 404 NOT FOUND =====
	case errors.As(err, &notFound):
		c.JSON(http.StatusNotFound, errorResponse(http.StatusNotFound, notFound.Message, nil))

	// ===== 409 CONFLICT =====
	case errors.As(err, &conflict):
		c.JSON(http.StatusConflict, errorResponse(http.StatusConflict, conflict.Message, nil))

	case errors.As(err, &duplicate):
		c.JSON(http.StatusConflict, errorResponse(http.StatusConflict, duplicate.Message, nil))

	// ===== 429 RATE LIMIT =====
	case errors.As(err, &rateLimit):
		c.JSON(http.StatusTooManyRequests, errorResponse(http.StatusTooManyRequests, rateLimit.Message, nil))

	// ===== 500 INTERNAL SERVER ERROR =====
	case errors.As(err, &internal):
		c.JSON(http.StatusInternalServerError, errorResponse(http.StatusInternalServerError, internal.Message, nil))

	case errors.As(err, &database):
		c.JSON(http.StatusInternalServerError, errorResponse(http.StatusInternalServerError, "Database operation failed. Please try again later.", nil))

	case errors.As(err, &service):
		c.JSON(http.StatusInternalServerError, errorResponse(http.StatusInternalServerError, service.Message, nil))

	// ===== HANDLE ECHO'S BUILT-IN HTTP ERRORS =====
	case errors.As(err, new(*echo.HTTPError)):
		he := err.(*echo.HTTPError)
		msg, ok := he.Message.(string)
		if !ok {
			msg = "An unexpected error occurred."
		}

		// Prettify unmarshal type error
		if strings.Contains(msg, "Unmarshal type error") {
			msg = "Format input JSON tidak valid. Pastikan tipe data sesuai."
		}

		c.JSON(he.Code, errorResponse(he.Code, msg, nil))

	// ===== FALLBACK =====
	default:
		c.JSON(http.StatusInternalServerError, errorResponse(http.StatusInternalServerError, "An unexpected error occurred. Please contact support.", nil))
	}
}
