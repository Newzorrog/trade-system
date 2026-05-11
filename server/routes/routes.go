package routes

import (
	"trade-system/config"
	"trade-system/handlers"
	"trade-system/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// Middleware
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.LoggerMiddleware())

	// Handlers
	authHandler := handlers.NewAuthHandler(db)
	dashboardHandler := handlers.NewDashboardHandler(db)
	crudHandler := handlers.NewCRUDHandler(db)

	// API group
	api := r.Group("/api")

	// Public routes
	api.POST("/auth/login", authHandler.Login)

	// Authenticated routes
	auth := api.Group("")
	auth.Use(middleware.AuthMiddleware())

	// Auth
	auth.POST("/auth/logout", authHandler.Logout)
	auth.GET("/auth/profile", authHandler.GetProfile)
	auth.PUT("/auth/password", authHandler.ChangePassword)

	// Dashboard
	auth.GET("/dashboard/stats", dashboardHandler.GetStats)
	auth.GET("/dashboard/management", dashboardHandler.GetManagementDashboard)
	auth.GET("/dashboard/sales", dashboardHandler.GetSalesDashboard)
	auth.GET("/dashboard/risk", dashboardHandler.GetRiskDashboard)
	auth.GET("/dashboard/finance", dashboardHandler.GetFinanceDashboard)

	// 客户管理
	auth.GET("/customers", crudHandler.ListCustomers)
	auth.GET("/customers/:id", crudHandler.GetCustomer)
	auth.POST("/customers", crudHandler.CreateCustomer)
	auth.PUT("/customers/:id", crudHandler.UpdateCustomer)
	auth.DELETE("/customers/:id", crudHandler.DeleteCustomer)

	// 海外客户
	auth.GET("/overseas-customers", crudHandler.ListOverseasCustomers)
	auth.GET("/overseas-customers/:id", crudHandler.GetOverseasCustomer)
	auth.POST("/overseas-customers", crudHandler.CreateOverseasCustomer)
	auth.PUT("/overseas-customers/:id", crudHandler.UpdateOverseasCustomer)
	auth.DELETE("/overseas-customers/:id", crudHandler.DeleteOverseasCustomer)

	// 供应商
	auth.GET("/suppliers", crudHandler.ListSuppliers)
	auth.GET("/suppliers/:id", crudHandler.GetSupplier)
	auth.POST("/suppliers", crudHandler.CreateSupplier)
	auth.PUT("/suppliers/:id", crudHandler.UpdateSupplier)
	auth.DELETE("/suppliers/:id", crudHandler.DeleteSupplier)

	// 工厂
	auth.GET("/factories", crudHandler.ListFactories)
	auth.GET("/factories/:id", crudHandler.GetFactory)
	auth.POST("/factories", crudHandler.CreateFactory)
	auth.PUT("/factories/:id", crudHandler.UpdateFactory)
	auth.DELETE("/factories/:id", crudHandler.DeleteFactory)

	// 代理
	auth.GET("/agencies", crudHandler.ListAgencies)
	auth.GET("/agencies/:id", crudHandler.GetAgency)
	auth.POST("/agencies", crudHandler.CreateAgency)
	auth.PUT("/agencies/:id", crudHandler.UpdateAgency)
	auth.DELETE("/agencies/:id", crudHandler.DeleteAgency)

	// 商户
	auth.GET("/merchants", crudHandler.ListMerchants)
	auth.GET("/merchants/:id", crudHandler.GetMerchant)
	auth.POST("/merchants", crudHandler.CreateMerchant)
	auth.PUT("/merchants/:id", crudHandler.UpdateMerchant)
	auth.DELETE("/merchants/:id", crudHandler.DeleteMerchant)

	// 产品
	auth.GET("/products", crudHandler.ListProducts)
	auth.GET("/products/:id", crudHandler.GetProduct)
	auth.POST("/products", crudHandler.CreateProduct)
	auth.PUT("/products/:id", crudHandler.UpdateProduct)
	auth.DELETE("/products/:id", crudHandler.DeleteProduct)

	// 出口销售合同
	auth.GET("/export-sales-contracts", crudHandler.ListExportSalesContracts)
	auth.GET("/export-sales-contracts/:id", crudHandler.GetExportSalesContract)
	auth.POST("/export-sales-contracts", crudHandler.CreateExportSalesContract)
	auth.PUT("/export-sales-contracts/:id", crudHandler.UpdateExportSalesContract)
	auth.DELETE("/export-sales-contracts/:id", crudHandler.DeleteExportSalesContract)
	auth.POST("/export-sales-contracts/:id/submit", crudHandler.SubmitExportSalesContract)
	auth.POST("/export-sales-contracts/:id/approve", crudHandler.ApproveExportSalesContract)
	auth.POST("/export-sales-contracts/:id/reject", crudHandler.RejectExportSalesContract)

	// 代理出口协议
	auth.GET("/agency-export-agreements", crudHandler.ListAgencyExportAgreements)
	auth.GET("/agency-export-agreements/:id", crudHandler.GetAgencyExportAgreement)
	auth.POST("/agency-export-agreements", crudHandler.CreateAgencyExportAgreement)
	auth.PUT("/agency-export-agreements/:id", crudHandler.UpdateAgencyExportAgreement)
	auth.DELETE("/agency-export-agreements/:id", crudHandler.DeleteAgencyExportAgreement)

	// 采购合同
	auth.GET("/purchase-contracts", crudHandler.ListPurchaseContracts)
	auth.GET("/purchase-contracts/:id", crudHandler.GetPurchaseContract)
	auth.POST("/purchase-contracts", crudHandler.CreatePurchaseContract)
	auth.PUT("/purchase-contracts/:id", crudHandler.UpdatePurchaseContract)
	auth.DELETE("/purchase-contracts/:id", crudHandler.DeletePurchaseContract)

	// 采购申请
	auth.GET("/purchase/applications", crudHandler.ListPurchaseApplications)
	auth.POST("/purchase/applications", crudHandler.CreatePurchaseApplication)
	auth.PUT("/purchase/applications/:id", crudHandler.UpdatePurchaseApplication)

	// 货代协议
	auth.GET("/freight-forwarder-agreements", crudHandler.ListFreightForwarderAgreements)
	auth.GET("/freight-forwarder-agreements/:id", crudHandler.GetFreightForwarderAgreement)
	auth.POST("/freight-forwarder-agreements", crudHandler.CreateFreightForwarderAgreement)
	auth.PUT("/freight-forwarder-agreements/:id", crudHandler.UpdateFreightForwarderAgreement)
	auth.DELETE("/freight-forwarder-agreements/:id", crudHandler.DeleteFreightForwarderAgreement)

	// 订单
	auth.GET("/orders", crudHandler.ListOrders)
	auth.GET("/orders/:id", crudHandler.GetOrder)
	auth.POST("/orders", crudHandler.CreateOrder)
	auth.PUT("/orders/:id", crudHandler.UpdateOrder)
	auth.DELETE("/orders/:id", crudHandler.DeleteOrder)

	// 财务 - 收款
	auth.GET("/finance/collections", crudHandler.ListCollections)
	auth.POST("/finance/collections", crudHandler.CreateCollection)
	auth.PUT("/finance/collections/:id", crudHandler.UpdateCollection)

	// 财务 - 付款
	auth.GET("/finance/payments", crudHandler.ListPayments)
	auth.POST("/finance/payments", crudHandler.CreatePayment)
	auth.PUT("/finance/payments/:id", crudHandler.UpdatePayment)

	// 财务 - 发票
	auth.GET("/finance/invoices", crudHandler.ListInvoices)
	auth.POST("/finance/invoices", crudHandler.CreateInvoice)
	auth.PUT("/finance/invoices/:id", crudHandler.UpdateInvoice)

	// 垫资管理
	auth.GET("/advances", crudHandler.ListAdvanceApplications)
	auth.POST("/advances", crudHandler.CreateAdvanceApplication)
	auth.PUT("/advances/:id", crudHandler.UpdateAdvanceApplication)
	auth.POST("/advances/:id/approve", crudHandler.ApproveAdvanceApplication)
	auth.GET("/advances/capital", crudHandler.ListAdvanceApplications)
	auth.GET("/advances/risk", crudHandler.ListAdvanceApplications)
	auth.GET("/advances/ledger", crudHandler.ListAdvanceLedger)

	// 结算管理
	auth.GET("/settlements", crudHandler.ListSettlements)
	auth.POST("/settlements", crudHandler.CreateSettlement)
	auth.PUT("/settlements/:id", crudHandler.UpdateSettlement)
	auth.GET("/settlements/:id/records", crudHandler.ListSettlementRecords)

	// 退税管理
	auth.GET("/tax-refund/declarations", crudHandler.ListTaxRefundDeclarations)
	auth.POST("/tax-refund/declarations", crudHandler.CreateTaxRefundDeclaration)
	auth.PUT("/tax-refund/declarations/:id", crudHandler.UpdateTaxRefundDeclaration)
	auth.GET("/tax-refund/subjects", crudHandler.ListTaxRefundSubjects)
	auth.POST("/tax-refund/subjects", crudHandler.CreateTaxRefundSubject)
	auth.PUT("/tax-refund/subjects/:id", crudHandler.UpdateTaxRefundSubject)

	// 物流 - 委托
	auth.GET("/logistics/entrustments", crudHandler.ListLogisticsEntrustments)
	auth.POST("/logistics/entrustments", crudHandler.CreateLogisticsEntrustment)
	auth.PUT("/logistics/entrustments/:id", crudHandler.UpdateLogisticsEntrustment)

	// 物流 - 订舱
	auth.GET("/logistics/bookings", crudHandler.ListLogisticsBookings)
	auth.POST("/logistics/bookings", crudHandler.CreateLogisticsBooking)
	auth.PUT("/logistics/bookings/:id", crudHandler.UpdateLogisticsBooking)

	// 物流 - 装箱单
	auth.GET("/logistics/packing-lists", crudHandler.ListPackingLists)
	auth.POST("/logistics/packing-lists", crudHandler.CreatePackingList)
	auth.PUT("/logistics/packing-lists/:id", crudHandler.UpdatePackingList)

	// 报关 - 委托
	auth.GET("/customs/entrustments", crudHandler.ListCustomsEntrustments)
	auth.POST("/customs/entrustments", crudHandler.CreateCustomsEntrustment)
	auth.PUT("/customs/entrustments/:id", crudHandler.UpdateCustomsEntrustment)

	// 报关 - 申报
	auth.GET("/customs/declarations", crudHandler.ListCustomsDeclarations)
	auth.POST("/customs/declarations", crudHandler.CreateCustomsDeclaration)
	auth.PUT("/customs/declarations/:id", crudHandler.UpdateCustomsDeclaration)

	// 系统管理 - 用户
	auth.GET("/users", crudHandler.ListUsers)
	auth.GET("/users/:id", crudHandler.GetUser)
	auth.POST("/users", crudHandler.CreateUser)
	auth.PUT("/users/:id", crudHandler.UpdateUser)
	auth.DELETE("/users/:id", crudHandler.DeleteUser)

	// 系统管理 - 角色
	auth.GET("/roles", crudHandler.ListRoles)
	auth.POST("/roles", crudHandler.CreateRole)
	auth.PUT("/roles/:id", crudHandler.UpdateRole)
	auth.DELETE("/roles/:id", crudHandler.DeleteRole)

	// 系统管理 - 审批
	auth.GET("/approvals", crudHandler.ListApprovals)
	auth.POST("/approvals", crudHandler.CreateApproval)
	auth.POST("/approvals/:id/approve", crudHandler.ApproveItem)
	auth.POST("/approvals/:id/reject", crudHandler.RejectApproval)

	// 系统管理 - 系统日志
	auth.GET("/system/logs", crudHandler.ListSystemLogs)

	// 系统管理 - 字典
	auth.GET("/dictionaries", crudHandler.ListDictionaries)
	auth.POST("/dictionaries", crudHandler.CreateDictionary)
	auth.PUT("/dictionaries/:id", crudHandler.UpdateDictionary)
	auth.DELETE("/dictionaries/:id", crudHandler.DeleteDictionary)

	// 系统管理 - 参数
	auth.GET("/parameters", crudHandler.ListParameters)
	auth.POST("/parameters", crudHandler.CreateParameter)
	auth.PUT("/parameters/:id", crudHandler.UpdateParameter)

	// 系统管理 - 模板
	auth.GET("/templates", crudHandler.ListTemplates)
	auth.POST("/templates", crudHandler.CreateTemplate)
	auth.PUT("/templates/:id", crudHandler.UpdateTemplate)
	auth.DELETE("/templates/:id", crudHandler.DeleteTemplate)

	// 系统管理 - 文档
	auth.GET("/documents", crudHandler.ListDocuments)
	auth.POST("/documents", crudHandler.CreateDocument)
	auth.DELETE("/documents/:id", crudHandler.DeleteDocument)

	// 信用记录
	auth.GET("/credit", crudHandler.ListCreditRecords)
	auth.POST("/credit", crudHandler.CreateCreditRecord)

	// 评价
	auth.GET("/evaluations", crudHandler.ListEvaluations)
	auth.POST("/evaluations", crudHandler.CreateEvaluation)

	// 跟进
	auth.GET("/followups", crudHandler.ListFollowups)
	auth.POST("/followups", crudHandler.CreateFollowup)

	return r
}
