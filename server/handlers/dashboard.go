package handlers

import (
	"net/http"
	"trade-system/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type DashboardHandler struct {
	DB *gorm.DB
}

func NewDashboardHandler(db *gorm.DB) *DashboardHandler {
	return &DashboardHandler{DB: db}
}

func (h *DashboardHandler) GetStats(c *gin.Context) {
	var orderCount, customerCount, contractCount, pendingApproval int64
	var totalRevenue, totalAdvance float64

	h.DB.Model(&models.Order{}).Count(&orderCount)
	h.DB.Model(&models.Customer{}).Count(&customerCount)
	h.DB.Model(&models.ExportSalesContract{}).Where("status != ?", "archived").Count(&contractCount)
	h.DB.Model(&models.Approval{}).Where("status = ?", "pending").Count(&pendingApproval)
	h.DB.Model(&models.FinanceCollection{}).Where("status = ?", "collected").Select("COALESCE(SUM(amount), 0)").Scan(&totalRevenue)
	h.DB.Model(&models.AdvanceApplication{}).Where("status IN ?", []string{"approved", "disbursed"}).Select("COALESCE(SUM(amount), 0)").Scan(&totalAdvance)

	// Recent orders
	var recentOrders []models.Order
	h.DB.Order("created_at DESC").Limit(5).Find(&recentOrders)

	// Status distribution
	var statusStats []map[string]interface{}
	h.DB.Model(&models.Order{}).Select("status, count(*) as count").Group("status").Scan(&statusStats)

	// Monthly revenue
	var monthlyRevenue []map[string]interface{}
	h.DB.Model(&models.FinanceCollection{}).
		Select("DATE_FORMAT(collection_date, '%Y-%m') as month, COALESCE(SUM(amount), 0) as amount").
		Where("status = ?", "collected").
		Group("month").Order("month DESC").Limit(12).
		Scan(&monthlyRevenue)

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data": gin.H{
			"orderCount":      orderCount,
			"customerCount":   customerCount,
			"contractCount":   contractCount,
			"pendingApproval": pendingApproval,
			"totalRevenue":    totalRevenue,
			"totalAdvance":    totalAdvance,
			"recentOrders":    recentOrders,
			"statusStats":     statusStats,
			"monthlyRevenue":  monthlyRevenue,
		},
	})
}

func (h *DashboardHandler) GetManagementDashboard(c *gin.Context) {
	var totalOrders, completedOrders, executingOrders int64
	var totalRevenue, totalCost, totalProfit float64

	h.DB.Model(&models.Order{}).Count(&totalOrders)
	h.DB.Model(&models.Order{}).Where("status = ?", "Completed").Count(&completedOrders)
	h.DB.Model(&models.Order{}).Where("status IN ?", []string{"Executing", "InTransit", "Shipped"}).Count(&executingOrders)
	h.DB.Model(&models.FinanceCollection{}).Where("status = ?", "collected").Select("COALESCE(SUM(amount), 0)").Scan(&totalRevenue)
	h.DB.Model(&models.FinancePayment{}).Where("status = ?", "paid").Select("COALESCE(SUM(amount), 0)").Scan(&totalCost)
	totalProfit = totalRevenue - totalCost

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data": gin.H{
			"totalOrders":     totalOrders,
			"completedOrders": completedOrders,
			"executingOrders": executingOrders,
			"totalRevenue":    totalRevenue,
			"totalCost":       totalCost,
			"totalProfit":     totalProfit,
		},
	})
}

func (h *DashboardHandler) GetSalesDashboard(c *gin.Context) {
	var contractCount, pendingContracts int64
	var totalAmount float64

	h.DB.Model(&models.ExportSalesContract{}).Count(&contractCount)
	h.DB.Model(&models.ExportSalesContract{}).Where("status = ?", "pending_approval").Count(&pendingContracts)
	h.DB.Model(&models.ExportSalesContract{}).Where("status IN ?", []string{"approved", "executing"}).Select("COALESCE(SUM(total_amount), 0)").Scan(&totalAmount)

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data": gin.H{
			"contractCount":    contractCount,
			"pendingContracts": pendingContracts,
			"totalAmount":      totalAmount,
		},
	})
}

func (h *DashboardHandler) GetRiskDashboard(c *gin.Context) {
	var overdueAdvance, highRiskCount int64

	h.DB.Model(&models.AdvanceLedger{}).Where("status = ?", "overdue").Count(&overdueAdvance)
	h.DB.Model(&models.AdvanceApplication{}).Where("risk_level = ?", "high").Count(&highRiskCount)

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data": gin.H{
			"overdueAdvance": overdueAdvance,
			"highRiskCount":  highRiskCount,
		},
	})
}

func (h *DashboardHandler) GetFinanceDashboard(c *gin.Context) {
	var totalCollection, totalPayment, totalInvoice float64
	var pendingCollection, pendingPayment int64

	h.DB.Model(&models.FinanceCollection{}).Where("status = ?", "collected").Select("COALESCE(SUM(amount), 0)").Scan(&totalCollection)
	h.DB.Model(&models.FinancePayment{}).Where("status = ?", "paid").Select("COALESCE(SUM(amount), 0)").Scan(&totalPayment)
	h.DB.Model(&models.FinanceInvoice{}).Where("status = ?", "issued").Select("COALESCE(SUM(amount), 0)").Scan(&totalInvoice)
	h.DB.Model(&models.FinanceCollection{}).Where("status = ?", "pending").Count(&pendingCollection)
	h.DB.Model(&models.FinancePayment{}).Where("status = ?", "pending_payment").Count(&pendingPayment)

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data": gin.H{
			"totalCollection":   totalCollection,
			"totalPayment":      totalPayment,
			"totalInvoice":      totalInvoice,
			"pendingCollection": pendingCollection,
			"pendingPayment":    pendingPayment,
		},
	})
}
