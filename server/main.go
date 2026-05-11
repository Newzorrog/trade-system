package main

import (
	"log"
	"trade-system/config"
	"trade-system/models"
	"trade-system/routes"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	config.Init()

	dsn := config.AppConfig.DBUser + ":" + config.AppConfig.DBPassword +
		"@tcp(" + config.AppConfig.DBHost + ":" + config.AppConfig.DBPort + ")/" +
		config.AppConfig.DBName + "?charset=utf8mb4&parseTime=True&loc=Local"

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("数据库连接失败:", err)
	}
	log.Println("数据库连接成功")

	db.AutoMigrate(
		&models.User{}, &models.Role{}, &models.Customer{}, &models.OverseasCustomer{},
		&models.Supplier{}, &models.Factory{}, &models.Agency{}, &models.Merchant{},
		&models.Product{}, &models.ExportSalesContract{}, &models.AgencyExportAgreement{},
		&models.PurchaseContract{}, &models.PurchaseApplication{}, &models.FreightForwarderAgreement{}, &models.Order{},
		&models.OrderTracking{}, &models.OrderException{}, &models.FinanceCollection{},
		&models.FinancePayment{}, &models.FinanceInvoice{}, &models.AdvanceApplication{},
		&models.AdvanceLedger{}, &models.Settlement{}, &models.SettlementRecord{},
		&models.TaxRefundSubject{}, &models.TaxRefundDeclaration{},
		&models.LogisticsEntrustment{}, &models.LogisticsBooking{}, &models.PackingList{},
		&models.LogisticsTracking{}, &models.CustomsEntrustment{}, &models.CustomsDeclaration{},
		&models.SystemLog{}, &models.Dictionary{}, &models.Document{}, &models.Parameter{},
		&models.Template{}, &models.Approval{}, &models.CreditRecord{},
		&models.Evaluation{}, &models.Followup{},
	)

	r := routes.SetupRouter(db, config.AppConfig)
	log.Printf("服务启动在 :%s", config.AppConfig.ServerPort)
	if err := r.Run(":" + config.AppConfig.ServerPort); err != nil {
		log.Fatal("服务启动失败:", err)
	}
}
