package handler

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"kertas-kerja/internal/dto"
	"kertas-kerja/internal/exception"
	"kertas-kerja/internal/service"
)

type IndikatorHandler struct {
	service *service.IndikatorService
}

func NewIndikatorHandler(service *service.IndikatorService) *IndikatorHandler {
	return &IndikatorHandler{service: service}
}

// Delete godoc
// @Summary      Delete Indicator
// @Description  Deletes an indicator permanently
// @Tags         2. Indikator Kinerja
// @Param        id   path      int  true  "Indikator ID"
// @Success      200  {object}  dto.ApiResponse[any]
// @Failure      404  {object}  map[string]any
// @Router       /indikator/{id} [delete]
func (h *IndikatorHandler) Delete(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return exception.NewBadRequestException("ID tidak valid")
	}
	if err := h.service.Delete(c.Request().Context(), id); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Deleted())
}
