package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"vinfast_go/internal/models"
	"vinfast_go/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

type LeadHandler struct {
	service *services.LeadService
}
type PaginatedLeadsResponse struct {
	Leads      []*models.Lead `json:"leads"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
	Total      int            `json:"total"`
	TotalPages int            `json:"total_pages"`
}

func NewLeadHandler(service *services.LeadService) *LeadHandler {
	return &LeadHandler{service: service}
}
func (h *LeadHandler) CreateLead(c *gin.Context) {
	var lead models.Lead
	if err := c.ShouldBindJSON(&lead); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	fmt.Printf("Lead: %+v\n", lead)
	if err := h.service.CreateLead(&lead); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, lead)
}
func (h *LeadHandler) GetAllLeads(c *gin.Context) {
	keyword := c.Query("q")
	if keyword != "" {
		leads, err := h.service.SearchLeads(keyword)
		if err != nil {
			c.JSON(
				http.StatusInternalServerError,
				gin.H{"error": err.Error()},
			)
			return
		}
		c.JSON(http.StatusOK, leads)
		return
	}
	leads, err := h.service.GetAllLeads()
	if err != nil {
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"error": err.Error()},
		)
		return
	}
	c.JSON(http.StatusOK, leads)
}
func (h *LeadHandler) GetLeadByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid id",
		})
		return
	}
	lead, err := h.service.GetLeadByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "lead not found",
		})
		return
	}
	c.JSON(http.StatusOK, lead)
}
func (h *LeadHandler) DeleteLeadByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid id",
		})
		return
	}
	err = h.service.DeleteLeadByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "lead not found",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "lead deleted successfully",
	})
}
func (h *LeadHandler) UpdateLead(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid id",
		})
		return
	}
	var lead models.Lead
	if err := c.ShouldBindJSON(&lead); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	lead.ID = id
	if err := h.service.UpdateLead(&lead); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "lead not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "lead updated",
	})
}
func (h *LeadHandler) GetLeadsPaginated(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	keyword := c.Query("q")
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	leads, total, err := h.service.GetLeadsPaginated(page, limit, keyword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	c.JSON(http.StatusOK, PaginatedLeadsResponse{
		Leads:      leads,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	})
}
func (h *LeadHandler) GetDashboardStats(
	c *gin.Context,
) {
	data, err :=
		h.service.GetDashboardStats()
	if err != nil {
		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error": err.Error(),
			},
		)
		return
	}
	c.JSON(
		http.StatusOK,
		data,
	)
}
func (h *LeadHandler) ExportExcel(
	c *gin.Context,
) {
	leads, err :=
		h.service.GetAllLeadsForExport()
	if err != nil {
		c.JSON(
			500,
			gin.H{
				"error": err.Error(),
			},
		)
		return
	}
	file := excelize.NewFile()
	sheet := "Leads"
	file.SetSheetName(
		"Sheet1",
		sheet,
	)
	file.SetCellValue(
		sheet,
		"A1",
		"ID",
	)
	file.SetCellValue(
		sheet,
		"B1",
		"Họ tên",
	)
	file.SetCellValue(
		sheet,
		"C1",
		"SĐT",
	)
	file.SetCellValue(
		sheet,
		"D1",
		"Email",
	)
	file.SetCellValue(
		sheet,
		"E1",
		"Mẫu xe",
	)
	file.SetCellValue(
		sheet,
		"F1",
		"Ngày tạo",
	)
	for i, lead := range leads {
		row :=
			strconv.Itoa(i + 2)
		file.SetCellValue(
			sheet,
			"A"+row,
			lead.ID,
		)
		file.SetCellValue(
			sheet,
			"B"+row,
			lead.FullName,
		)
		file.SetCellValue(
			sheet,
			"C"+row,
			lead.Phone,
		)
		file.SetCellValue(
			sheet,
			"D"+row,
			lead.Email,
		)
		file.SetCellValue(
			sheet,
			"E"+row,
			lead.CarModel,
		)
		file.SetCellValue(
			sheet,
			"F"+row,
			lead.CreatedAt.Format(
				"02/01/2006 15:04",
			),
		)
	}
	c.Header(
		"Content-Type",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	)
	c.Header(
		"Content-Disposition",
		`attachment; filename="leads.xlsx"`,
	)
	c.Header(
		"File-Name",
		"leads.xlsx",
	)
	_ = file.Write(c.Writer)
}
