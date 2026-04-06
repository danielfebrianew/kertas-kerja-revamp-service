package handler

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"kertas-kerja/internal/dto"
	"kertas-kerja/internal/exception"
	"kertas-kerja/internal/service"
)

type PohonKinerjaHandler struct {
	service *service.PohonKinerjaService
}

func NewPohonKinerjaHandler(service *service.PohonKinerjaService) *PohonKinerjaHandler {
	return &PohonKinerjaHandler{service: service}
}

// GetTreeById godoc
// @Summary      Get Tree by ID
// @Tags         1. Pohon Kinerja
// @Param        id   path      int  true  "Pohon Kinerja ID"
// @Success      200  {object}  dto.ApiResponse[dto.TreeResponse]
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /pohon-kinerja/{id} [get]
func (h *PohonKinerjaHandler) GetTreeById(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	data, err := h.service.GetTreeById(c.Request().Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Success(data, "Successfully loaded tree data by ID"))
}

// GetTematik godoc
// @Summary      Get All Tematik (Root Level) by Tahun
// @Tags         1. Pohon Kinerja
// @Param        tahun  path      int  true  "Tahun"
// @Success      200    {object}  dto.ApiResponse[dto.TematikWrapper]
// @Router       /pohon-kinerja/tematik/{tahun} [get]
func (h *PohonKinerjaHandler) GetTematik(c echo.Context) error {
	tahun, err := strconv.Atoi(c.Param("tahun"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Tahun tidak valid")
	}
	data, err := h.service.FindAllTematik(c.Request().Context(), tahun)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Success(data, "Successfully loaded all tematik data"))
}

// Create godoc
// @Summary      Create Pohon Kinerja
// @Tags         1. Pohon Kinerja
// @Accept       json
// @Produce      json
// @Param        body  body      dto.PohonKinerjaRequest  true  "Request body"
// @Success      201   {object}  dto.ApiResponse[dto.DetailResponse]
// @Failure      400   {object}  map[string]any
// @Router       /pohon-kinerja [post]
func (h *PohonKinerjaHandler) Create(c echo.Context) error {
	var req dto.PohonKinerjaRequest
	if err := c.Bind(&req); err != nil {
		return exception.NewBadRequestException(err.Error())
	}
	if err := c.Validate(&req); err != nil {
		return exception.NewValidationException(err.Error())
	}
	data, err := h.service.Create(c.Request().Context(), req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, dto.Created(data))
}

// Update godoc
// @Summary      Update Pohon Kinerja
// @Tags         1. Pohon Kinerja
// @Accept       json
// @Produce      json
// @Param        id    path      int                      true  "Pohon Kinerja ID"
// @Param        body  body      dto.PohonKinerjaRequest  true  "Request body"
// @Success      200   {object}  dto.ApiResponse[dto.DetailResponse]
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Router       /pohon-kinerja/{id} [put]
func (h *PohonKinerjaHandler) Update(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	var req dto.PohonKinerjaRequest
	if err := c.Bind(&req); err != nil {
		return exception.NewBadRequestException(err.Error())
	}
	if err := c.Validate(&req); err != nil {
		return exception.NewValidationException(err.Error())
	}
	data, err := h.service.Update(c.Request().Context(), id, req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Updated(data))
}

// Delete godoc
// @Summary      Delete Pohon Kinerja
// @Tags         1. Pohon Kinerja
// @Param        id   path      int  true  "Pohon Kinerja ID"
// @Success      200  {object}  dto.ApiResponse[any]
// @Failure      404  {object}  map[string]any
// @Router       /pohon-kinerja/{id} [delete]
func (h *PohonKinerjaHandler) Delete(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	if err := h.service.Delete(c.Request().Context(), id); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Deleted())
}

// GetOpdTree godoc
// @Summary      Get OPD Tree Hierarchy
// @Tags         1. Pohon Kinerja
// @Param        kodeOpd  path      string  true  "Kode OPD"
// @Param        tahun    path      int     true  "Tahun"
// @Success      200      {object}  dto.ApiResponse[dto.OpdTreeResponse]
// @Failure      404      {object}  map[string]any
// @Router       /pohon-kinerja/opd/{kodeOpd}/{tahun} [get]
func (h *PohonKinerjaHandler) GetOpdTree(c echo.Context) error {
	kodeOpd := c.Param("kodeOpd")
	tahun, err := strconv.Atoi(c.Param("tahun"))
	if err != nil {
		return exception.NewBadRequestException("Tahun tidak valid")
	}
	data, err := h.service.GetOpdTreeByKodeOpdAndTahun(c.Request().Context(), kodeOpd, tahun)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Success(data, "Successfully loaded OPD tree"))
}

// GetStrategicList godoc
// @Summary      Get OPD Strategic Roots (List View)
// @Tags         1. Pohon Kinerja
// @Param        kodeOpd  path      string  true  "Kode OPD"
// @Param        tahun    path      int     true  "Tahun"
// @Success      200      {object}  dto.ApiResponse[[]dto.TreeResponse]
// @Router       /pohon-kinerja/opd/{kodeOpd}/{tahun}/strategic [get]
func (h *PohonKinerjaHandler) GetStrategicList(c echo.Context) error {
	kodeOpd := c.Param("kodeOpd")
	tahun, err := strconv.Atoi(c.Param("tahun"))
	if err != nil {
		return exception.NewBadRequestException("Tahun tidak valid")
	}
	data, err := h.service.GetStrategicListByKodeOpdAndTahun(c.Request().Context(), kodeOpd, tahun)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Success(data, "Successfully loaded Strategic OPD list"))
}

// CountPohon godoc
// @Summary      Count Pohon Kinerja by OPD and Tahun
// @Tags         1. Pohon Kinerja
// @Param        kodeOpd  query     string  true  "Kode OPD"
// @Param        tahun    query     int     true  "Tahun"
// @Success      200      {object}  dto.ApiResponse[dto.CountPohonResponse]
// @Router       /pohon-kinerja/count [get]
func (h *PohonKinerjaHandler) CountPohon(c echo.Context) error {
	kodeOpd := c.QueryParam("kodeOpd")
	tahun, err := strconv.Atoi(c.QueryParam("tahun"))
	if err != nil {
		return exception.NewBadRequestException("Tahun tidak valid")
	}
	data, err := h.service.CountPohonByKodeOpdAndTahun(c.Request().Context(), kodeOpd, tahun)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Success(data, "Success"))
}

func parseID(c echo.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return 0, exception.NewBadRequestException("ID tidak valid")
	}
	return id, nil
}
