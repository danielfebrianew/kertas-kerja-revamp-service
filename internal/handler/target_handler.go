package handler

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"kertas-kerja/internal/dto"
	"kertas-kerja/internal/exception"
	"kertas-kerja/internal/service"
)

type TargetHandler struct {
	service *service.TargetService
}

func NewTargetHandler(service *service.TargetService) *TargetHandler {
	return &TargetHandler{service: service}
}

// Delete godoc
// @Summary      Delete Target
// @Description  Deletes a target permanently
// @Tags         3. Target Kinerja
// @Param        id   path      int  true  "Target ID"
// @Success      200  {object}  dto.ApiResponse[any]
// @Failure      404  {object}  map[string]any
// @Router       /target/{id} [delete]
func (h *TargetHandler) Delete(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return exception.NewBadRequestException("ID tidak valid")
	}
	if err := h.service.Delete(c.Request().Context(), id); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Deleted())
}
