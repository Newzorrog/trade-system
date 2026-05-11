package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"trade-system/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Generic CRUD Handler
type CRUDHandler struct {
	DB *gorm.DB
}

func NewCRUDHandler(db *gorm.DB) *CRUDHandler {
	return &CRUDHandler{DB: db}
}

// Paginated response
type PaginatedResponse struct {
	List  interface{} `json:"list"`
	Total int64       `json:"total"`
	Page  int         `json:"page"`
	Size  int         `json:"size"`
}

func getPageParams(c *gin.Context) (page, size int) {
	page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ = strconv.Atoi(c.DefaultQuery("size", "20"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	return
}

func (h *CRUDHandler) List(model interface{}, c *gin.Context, conditions ...func(*gorm.DB) *gorm.DB) {
	page, size := getPageParams(c)
	var total int64

	query := h.DB.Model(model)
	for _, cond := range conditions {
		query = cond(query)
	}

	// Search
	if keyword := c.Query("keyword"); keyword != "" {
		query = query.Where("name LIKE ? OR code LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if typeFilter := c.Query("type"); typeFilter != "" {
		query = query.Where("type = ?", typeFilter)
	}

	query.Count(&total)
	offset := (page - 1) * size
	query.Offset(offset).Limit(size).Order("id DESC").Find(model)

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data": PaginatedResponse{
			List:  model,
			Total: total,
			Page:  page,
			Size:  size,
		},
	})
}

func (h *CRUDHandler) Get(model interface{}, c *gin.Context) {
	id := c.Param("id")
	if err := h.DB.First(model, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在", "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": model})
}

func (h *CRUDHandler) Create(model interface{}, c *gin.Context) {
	if err := c.ShouldBindJSON(model); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误: " + err.Error(), "data": nil})
		return
	}
	autoGenerateCode(h.DB, model)
	fixEmptyJSONFields(model)
	if err := h.DB.Create(model).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "创建失败: " + err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "创建成功", "data": model})
}

func (h *CRUDHandler) Update(model interface{}, c *gin.Context) {
	id := c.Param("id")
	if err := h.DB.First(model, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在", "data": nil})
		return
	}
	if err := c.ShouldBindJSON(model); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误", "data": nil})
		return
	}
	fixEmptyJSONFields(model)
	h.DB.Save(model)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功", "data": model})
}

// autoGenerateCode sets Code field if empty, using table prefix + count
func autoGenerateCode(db *gorm.DB, model interface{}) {
	v := reflect.ValueOf(model)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return
	}
	codeField := v.FieldByName("Code")
	if !codeField.IsValid() || codeField.Kind() != reflect.String || codeField.String() != "" {
		return
	}
	// Derive prefix from table name
	stmt := &gorm.Statement{DB: db}
	stmt.Parse(model)
	tableName := stmt.Table
	prefixMap := map[string]string{
		"customers":                "CUS",
		"overseas_customers":       "OCU",
		"suppliers":                "SUP",
		"factories":                "FAC",
		"agencies":                 "AGE",
		"merchant_management":      "MER",
		"products":                 "PRD",
		"freight_forwarder_agreements": "FFA",
	}
	prefix, ok := prefixMap[tableName]
	if !ok {
		prefix = strings.ToUpper(tableName[:3])
	}
	var count int64
	db.Model(model).Count(&count)
	codeField.SetString(fmt.Sprintf("%s%03d", prefix, count+1))
}

// fixEmptyJSONFields sets empty string fields with gorm type:json to "[]"
func fixEmptyJSONFields(model interface{}) {
	v := reflect.ValueOf(model)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return
	}
	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		if field.Kind() == reflect.String && field.String() == "" {
			gormTag := t.Field(i).Tag.Get("gorm")
			if strings.Contains(gormTag, "type:json") {
				field.SetString("[]")
			}
		}
	}
}

func (h *CRUDHandler) Delete(model interface{}, c *gin.Context) {
	id := c.Param("id")
	if err := h.DB.First(model, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在", "data": nil})
		return
	}
	h.DB.Delete(model)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "删除成功", "data": nil})
}

// Specific handlers for each model

// Customers
func (h *CRUDHandler) ListCustomers(c *gin.Context) {
	var list []models.Customer
	page, size := getPageParams(c)
	var total int64

	query := h.DB.Model(&models.Customer{})
	if keyword := c.Query("keyword"); keyword != "" {
		query = query.Where("name LIKE ? OR code LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if typeFilter := c.Query("type"); typeFilter != "" {
		query = query.Where("type = ?", typeFilter)
	}
	if creditLevel := c.Query("credit_level"); creditLevel != "" {
		// Map frontend credit_level to DB credit_rating
		ratingMap := map[string]string{"excellent": "A", "good": "B", "normal": "C", "warning": "D", "danger": "E"}
		if rating, ok := ratingMap[creditLevel]; ok {
			query = query.Where("credit_rating = ?", rating)
		}
	}

	query.Count(&total)
	query.Offset((page - 1) * size).Limit(size).Order("id DESC").Find(&list)

	// Fill virtual fields
	for i := range list {
		fillCustomerVirtualFields(&list[i])
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data": PaginatedResponse{
			List:  list,
			Total: total,
			Page:  page,
			Size:  size,
		},
	})
}

func (h *CRUDHandler) GetCustomer(c *gin.Context) {
	var item models.Customer
	id := c.Param("id")
	if err := h.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在", "data": nil})
		return
	}
	fillCustomerVirtualFields(&item)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": item})
}

func fillCustomerVirtualFields(c *models.Customer) {
	c.CreditLevel = mapCreditRatingToLevel(c.CreditRating)
	c.ContactPerson, c.ContactPhone, c.Email = parseFirstContact(c.Contacts)
}

// mapCreditRatingToLevel converts A/B/C/D/E to excellent/good/normal/warning/danger
func mapCreditRatingToLevel(rating string) string {
	switch rating {
	case "A":
		return "excellent"
	case "B":
		return "good"
	case "C":
		return "normal"
	case "D":
		return "warning"
	case "E":
		return "danger"
	default:
		return rating
	}
}

// parseFirstContact extracts the first contact's name, phone, email from contacts JSON
func parseFirstContact(contactsJSON string) (name, phone, email string) {
	if contactsJSON == "" || contactsJSON == "[]" {
		return "", "", ""
	}
	var contacts []map[string]interface{}
	if err := json.Unmarshal([]byte(contactsJSON), &contacts); err != nil || len(contacts) == 0 {
		return "", "", ""
	}
	first := contacts[0]
	if v, ok := first["name"].(string); ok {
		name = v
	}
	if v, ok := first["phone"].(string); ok {
		phone = v
	}
	if v, ok := first["email"].(string); ok {
		email = v
	}
	return
}

func (h *CRUDHandler) CreateCustomer(c *gin.Context) {
	var req struct {
		Code         string `json:"code"`
		Name         string `json:"name"`
		Type         string `json:"type"`
		Country      string `json:"country"`
		CreditLevel  string `json:"credit_level"`
		Status       string `json:"status"`
		ContactPerson string `json:"contact_person"`
		ContactPhone  string `json:"contact_phone"`
		Email        string `json:"email"`
		Address      string `json:"address"`
		Remark       string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误: " + err.Error(), "data": nil})
		return
	}

	// Auto-generate code if empty
	code := req.Code
	if code == "" {
		var count int64
		h.DB.Model(&models.Customer{}).Count(&count)
		code = fmt.Sprintf("CUS%03d", count+1)
	}

	// Map credit_level -> credit_rating
	creditRating := req.CreditLevel
	if creditRating == "excellent" {
		creditRating = "A"
	} else if creditRating == "good" {
		creditRating = "B"
	} else if creditRating == "normal" {
		creditRating = "C"
	} else if creditRating == "warning" {
		creditRating = "D"
	} else if creditRating == "danger" {
		creditRating = "E"
	}

	// Build contacts JSON from contact fields
	contacts := "[]"
	if req.ContactPerson != "" || req.ContactPhone != "" {
		contactMap := map[string]string{
			"name":  req.ContactPerson,
			"phone": req.ContactPhone,
			"email": req.Email,
		}
		if b, err := json.Marshal([]map[string]string{contactMap}); err == nil {
			contacts = string(b)
		}
	}

	item := models.Customer{
		Code:         code,
		Name:         req.Name,
		Type:         req.Type,
		Country:      req.Country,
		Address:      req.Address,
		Contacts:     contacts,
		CreditRating: creditRating,
		Status:       req.Status,
	}

	if err := h.DB.Create(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "创建失败: " + err.Error(), "data": nil})
		return
	}
	fillCustomerVirtualFields(&item)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "创建成功", "data": item})
}

func (h *CRUDHandler) UpdateCustomer(c *gin.Context) {
	id := c.Param("id")
	var item models.Customer
	if err := h.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在", "data": nil})
		return
	}

	var req struct {
		Code          string `json:"code"`
		Name          string `json:"name"`
		Type          string `json:"type"`
		Country       string `json:"country"`
		CreditLevel   string `json:"credit_level"`
		Status        string `json:"status"`
		ContactPerson string `json:"contact_person"`
		ContactPhone  string `json:"contact_phone"`
		Email         string `json:"email"`
		Address       string `json:"address"`
		Remark        string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误", "data": nil})
		return
	}

	// Map credit_level -> credit_rating
	creditRating := req.CreditLevel
	if creditRating == "excellent" {
		creditRating = "A"
	} else if creditRating == "good" {
		creditRating = "B"
	} else if creditRating == "normal" {
		creditRating = "C"
	} else if creditRating == "warning" {
		creditRating = "D"
	} else if creditRating == "danger" {
		creditRating = "E"
	}

	// Build contacts JSON
	contacts := "[]"
	if req.ContactPerson != "" || req.ContactPhone != "" {
		contactMap := map[string]string{
			"name":  req.ContactPerson,
			"phone": req.ContactPhone,
			"email": req.Email,
		}
		if b, err := json.Marshal([]map[string]string{contactMap}); err == nil {
			contacts = string(b)
		}
	}

	if req.Code != "" {
		item.Code = req.Code
	}
	if req.Name != "" {
		item.Name = req.Name
	}
	item.Type = req.Type
	item.Country = req.Country
	item.Address = req.Address
	item.Contacts = contacts
	item.CreditRating = creditRating
	item.Status = req.Status

	h.DB.Save(&item)
	fillCustomerVirtualFields(&item)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功", "data": item})
}

func (h *CRUDHandler) DeleteCustomer(c *gin.Context) {
	var item models.Customer
	h.Delete(&item, c)
}

// Overseas Customers
func (h *CRUDHandler) ListOverseasCustomers(c *gin.Context) {
	var list []models.OverseasCustomer
	page, size := getPageParams(c)
	var total int64

	query := h.DB.Model(&models.OverseasCustomer{})
	if keyword := c.Query("keyword"); keyword != "" {
		query = query.Where("name LIKE ? OR code LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if creditLevel := c.Query("credit_level"); creditLevel != "" {
		ratingMap := map[string]string{"excellent": "A", "good": "B", "normal": "C", "warning": "D", "danger": "E"}
		if rating, ok := ratingMap[creditLevel]; ok {
			query = query.Where("credit_rating = ?", rating)
		}
	}
	if region := c.Query("region"); region != "" {
		// Region stored in contacts JSON - skip for now, would need JSON query
	}

	query.Count(&total)
	query.Offset((page - 1) * size).Limit(size).Order("id DESC").Find(&list)

	for i := range list {
		fillOverseasCustomerVirtualFields(&list[i])
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data": PaginatedResponse{
			List:  list,
			Total: total,
			Page:  page,
			Size:  size,
		},
	})
}

func (h *CRUDHandler) GetOverseasCustomer(c *gin.Context) {
	var item models.OverseasCustomer
	id := c.Param("id")
	if err := h.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在", "data": nil})
		return
	}
	fillOverseasCustomerVirtualFields(&item)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": item})
}

func (h *CRUDHandler) CreateOverseasCustomer(c *gin.Context) {
	var req struct {
		Code          string `json:"code"`
		Name          string `json:"name"`
		EnglishName   string `json:"english_name"`
		Country       string `json:"country"`
		Region        string `json:"region"`
		CreditLevel   string `json:"credit_level"`
		Status        string `json:"status"`
		ContactPerson string `json:"contact_person"`
		ContactPhone  string `json:"contact_phone"`
		Email         string `json:"email"`
		Address       string `json:"address"`
		Remark        string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误: " + err.Error(), "data": nil})
		return
	}

	code := req.Code
	if code == "" {
		var count int64
		h.DB.Model(&models.OverseasCustomer{}).Count(&count)
		code = fmt.Sprintf("OCU%03d", count+1)
	}

	creditRating := mapCreditLevelToRating(req.CreditLevel)

	contacts := "[]"
	if req.ContactPerson != "" || req.ContactPhone != "" {
		contactMap := map[string]string{
			"name":  req.ContactPerson,
			"phone": req.ContactPhone,
			"email": req.Email,
		}
		if b, err := json.Marshal([]map[string]string{contactMap}); err == nil {
			contacts = string(b)
		}
	}

	item := models.OverseasCustomer{
		Code:         code,
		Name:         req.Name,
		Country:      req.Country,
		Address:      req.Address,
		Contacts:     contacts,
		CreditRating: creditRating,
		Status:       req.Status,
	}

	if err := h.DB.Create(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "创建失败: " + err.Error(), "data": nil})
		return
	}
	fillOverseasCustomerVirtualFields(&item)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "创建成功", "data": item})
}

func (h *CRUDHandler) UpdateOverseasCustomer(c *gin.Context) {
	id := c.Param("id")
	var item models.OverseasCustomer
	if err := h.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在", "data": nil})
		return
	}

	var req struct {
		Code          string `json:"code"`
		Name          string `json:"name"`
		EnglishName   string `json:"english_name"`
		Country       string `json:"country"`
		Region        string `json:"region"`
		CreditLevel   string `json:"credit_level"`
		Status        string `json:"status"`
		ContactPerson string `json:"contact_person"`
		ContactPhone  string `json:"contact_phone"`
		Email         string `json:"email"`
		Address       string `json:"address"`
		Remark        string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误", "data": nil})
		return
	}

	if req.Code != "" {
		item.Code = req.Code
	}
	if req.Name != "" {
		item.Name = req.Name
	}
	item.Country = req.Country
	item.Address = req.Address
	item.CreditRating = mapCreditLevelToRating(req.CreditLevel)
	item.Status = req.Status

	contacts := "[]"
	if req.ContactPerson != "" || req.ContactPhone != "" {
		contactMap := map[string]string{
			"name":  req.ContactPerson,
			"phone": req.ContactPhone,
			"email": req.Email,
		}
		if b, err := json.Marshal([]map[string]string{contactMap}); err == nil {
			contacts = string(b)
		}
	}
	item.Contacts = contacts

	h.DB.Save(&item)
	fillOverseasCustomerVirtualFields(&item)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功", "data": item})
}

func (h *CRUDHandler) DeleteOverseasCustomer(c *gin.Context) {
	var item models.OverseasCustomer
	h.Delete(&item, c)
}

func fillOverseasCustomerVirtualFields(c *models.OverseasCustomer) {
	c.CreditLevel = mapCreditRatingToLevel(c.CreditRating)
	c.ContactPerson, c.ContactPhone, c.Email = parseFirstContact(c.Contacts)
}

// mapCreditLevelToRating converts excellent/good/normal/warning/danger to A/B/C/D/E
func mapCreditLevelToRating(level string) string {
	switch level {
	case "excellent":
		return "A"
	case "good":
		return "B"
	case "normal":
		return "C"
	case "warning":
		return "D"
	case "danger":
		return "E"
	default:
		return level
	}
}

// Suppliers
func (h *CRUDHandler) ListSuppliers(c *gin.Context) {
	var list []models.Supplier
	h.List(&list, c)
}

func (h *CRUDHandler) GetSupplier(c *gin.Context) {
	var item models.Supplier
	h.Get(&item, c)
}

func (h *CRUDHandler) CreateSupplier(c *gin.Context) {
	var item models.Supplier
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateSupplier(c *gin.Context) {
	var item models.Supplier
	h.Update(&item, c)
}

func (h *CRUDHandler) DeleteSupplier(c *gin.Context) {
	var item models.Supplier
	h.Delete(&item, c)
}

// Factories
func (h *CRUDHandler) ListFactories(c *gin.Context) {
	var list []models.Factory
	h.List(&list, c)
}

func (h *CRUDHandler) GetFactory(c *gin.Context) {
	var item models.Factory
	h.Get(&item, c)
}

func (h *CRUDHandler) CreateFactory(c *gin.Context) {
	var item models.Factory
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateFactory(c *gin.Context) {
	var item models.Factory
	h.Update(&item, c)
}

func (h *CRUDHandler) DeleteFactory(c *gin.Context) {
	var item models.Factory
	h.Delete(&item, c)
}

// Agencies
func (h *CRUDHandler) ListAgencies(c *gin.Context) {
	var list []models.Agency
	h.List(&list, c)
}

func (h *CRUDHandler) GetAgency(c *gin.Context) {
	var item models.Agency
	h.Get(&item, c)
}

func (h *CRUDHandler) CreateAgency(c *gin.Context) {
	var item models.Agency
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateAgency(c *gin.Context) {
	var item models.Agency
	h.Update(&item, c)
}

func (h *CRUDHandler) DeleteAgency(c *gin.Context) {
	var item models.Agency
	h.Delete(&item, c)
}

// Merchants
func (h *CRUDHandler) ListMerchants(c *gin.Context) {
	var list []models.Merchant
	h.List(&list, c)
}

func (h *CRUDHandler) GetMerchant(c *gin.Context) {
	var item models.Merchant
	h.Get(&item, c)
}

func (h *CRUDHandler) CreateMerchant(c *gin.Context) {
	var item models.Merchant
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateMerchant(c *gin.Context) {
	var item models.Merchant
	h.Update(&item, c)
}

func (h *CRUDHandler) DeleteMerchant(c *gin.Context) {
	var item models.Merchant
	h.Delete(&item, c)
}

// Products
func (h *CRUDHandler) ListProducts(c *gin.Context) {
	var list []models.Product
	h.List(&list, c)
}

func (h *CRUDHandler) GetProduct(c *gin.Context) {
	var item models.Product
	h.Get(&item, c)
}

func (h *CRUDHandler) CreateProduct(c *gin.Context) {
	var item models.Product
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateProduct(c *gin.Context) {
	var item models.Product
	h.Update(&item, c)
}

func (h *CRUDHandler) DeleteProduct(c *gin.Context) {
	var item models.Product
	h.Delete(&item, c)
}

// Export Sales Contracts
func (h *CRUDHandler) ListExportSalesContracts(c *gin.Context) {
	var list []models.ExportSalesContract
	h.List(&list, c)
}

func (h *CRUDHandler) GetExportSalesContract(c *gin.Context) {
	var item models.ExportSalesContract
	h.Get(&item, c)
}

func (h *CRUDHandler) CreateExportSalesContract(c *gin.Context) {
	var item models.ExportSalesContract
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateExportSalesContract(c *gin.Context) {
	var item models.ExportSalesContract
	h.Update(&item, c)
}

func (h *CRUDHandler) DeleteExportSalesContract(c *gin.Context) {
	var item models.ExportSalesContract
	h.Delete(&item, c)
}

func (h *CRUDHandler) SubmitExportSalesContract(c *gin.Context) {
	var item models.ExportSalesContract
	if err := h.DB.First(&item, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在", "data": nil})
		return
	}
	h.DB.Model(&item).Update("status", "pending_approval")
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "已提交审批", "data": item})
}

func (h *CRUDHandler) ApproveExportSalesContract(c *gin.Context) {
	var item models.ExportSalesContract
	if err := h.DB.First(&item, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在", "data": nil})
		return
	}
	username, _ := c.Get("username")
	h.DB.Model(&item).Updates(map[string]interface{}{"status": "approved", "approved_by": username, "approved_at": gorm.Expr("NOW()")})
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "审批通过", "data": item})
}

func (h *CRUDHandler) RejectExportSalesContract(c *gin.Context) {
	var item models.ExportSalesContract
	if err := h.DB.First(&item, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在", "data": nil})
		return
	}
	h.DB.Model(&item).Update("status", "draft")
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "已驳回", "data": item})
}

// Agency Export Agreements
func (h *CRUDHandler) ListAgencyExportAgreements(c *gin.Context) {
	var list []models.AgencyExportAgreement
	h.List(&list, c)
}

func (h *CRUDHandler) GetAgencyExportAgreement(c *gin.Context) {
	var item models.AgencyExportAgreement
	h.Get(&item, c)
}

func (h *CRUDHandler) CreateAgencyExportAgreement(c *gin.Context) {
	var item models.AgencyExportAgreement
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateAgencyExportAgreement(c *gin.Context) {
	var item models.AgencyExportAgreement
	h.Update(&item, c)
}

func (h *CRUDHandler) DeleteAgencyExportAgreement(c *gin.Context) {
	var item models.AgencyExportAgreement
	h.Delete(&item, c)
}

// Purchase Contracts
func (h *CRUDHandler) ListPurchaseContracts(c *gin.Context) {
	var list []models.PurchaseContract
	h.List(&list, c)
}

func (h *CRUDHandler) GetPurchaseContract(c *gin.Context) {
	var item models.PurchaseContract
	h.Get(&item, c)
}

func (h *CRUDHandler) CreatePurchaseContract(c *gin.Context) {
	var item models.PurchaseContract
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdatePurchaseContract(c *gin.Context) {
	var item models.PurchaseContract
	h.Update(&item, c)
}

func (h *CRUDHandler) DeletePurchaseContract(c *gin.Context) {
	var item models.PurchaseContract
	h.Delete(&item, c)
}

// Purchase Applications
func (h *CRUDHandler) ListPurchaseApplications(c *gin.Context) {
	var list []models.PurchaseApplication
	h.List(&list, c)
}

func (h *CRUDHandler) CreatePurchaseApplication(c *gin.Context) {
	var item models.PurchaseApplication
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误: " + err.Error(), "data": nil})
		return
	}
	if item.ApplicationNo == "" {
		var count int64
		h.DB.Model(&models.PurchaseApplication{}).Count(&count)
		item.ApplicationNo = fmt.Sprintf("PA%05d", count+1)
	}
	if err := h.DB.Create(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "创建失败: " + err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "创建成功", "data": item})
}

func (h *CRUDHandler) UpdatePurchaseApplication(c *gin.Context) {
	var item models.PurchaseApplication
	h.Update(&item, c)
}

// Freight Forwarder Agreements
func (h *CRUDHandler) ListFreightForwarderAgreements(c *gin.Context) {
	var list []models.FreightForwarderAgreement
	h.List(&list, c)
}

func (h *CRUDHandler) GetFreightForwarderAgreement(c *gin.Context) {
	var item models.FreightForwarderAgreement
	h.Get(&item, c)
}

func (h *CRUDHandler) CreateFreightForwarderAgreement(c *gin.Context) {
	var item models.FreightForwarderAgreement
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateFreightForwarderAgreement(c *gin.Context) {
	var item models.FreightForwarderAgreement
	h.Update(&item, c)
}

func (h *CRUDHandler) DeleteFreightForwarderAgreement(c *gin.Context) {
	var item models.FreightForwarderAgreement
	h.Delete(&item, c)
}

// Orders
func (h *CRUDHandler) ListOrders(c *gin.Context) {
	var list []models.Order
	h.List(&list, c)
}

func (h *CRUDHandler) GetOrder(c *gin.Context) {
	var item models.Order
	h.Get(&item, c)
}

func (h *CRUDHandler) CreateOrder(c *gin.Context) {
	var item models.Order
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateOrder(c *gin.Context) {
	var item models.Order
	h.Update(&item, c)
}

func (h *CRUDHandler) DeleteOrder(c *gin.Context) {
	var item models.Order
	h.Delete(&item, c)
}

// Finance Collections
func (h *CRUDHandler) ListCollections(c *gin.Context) {
	var list []models.FinanceCollection
	h.List(&list, c)
}

func (h *CRUDHandler) CreateCollection(c *gin.Context) {
	var item models.FinanceCollection
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateCollection(c *gin.Context) {
	var item models.FinanceCollection
	h.Update(&item, c)
}

// Finance Payments
func (h *CRUDHandler) ListPayments(c *gin.Context) {
	var list []models.FinancePayment
	h.List(&list, c)
}

func (h *CRUDHandler) CreatePayment(c *gin.Context) {
	var item models.FinancePayment
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdatePayment(c *gin.Context) {
	var item models.FinancePayment
	h.Update(&item, c)
}

// Finance Invoices
func (h *CRUDHandler) ListInvoices(c *gin.Context) {
	var list []models.FinanceInvoice
	h.List(&list, c)
}

func (h *CRUDHandler) CreateInvoice(c *gin.Context) {
	var item models.FinanceInvoice
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateInvoice(c *gin.Context) {
	var item models.FinanceInvoice
	h.Update(&item, c)
}

// Advance Applications
func (h *CRUDHandler) ListAdvanceApplications(c *gin.Context) {
	var list []models.AdvanceApplication
	h.List(&list, c)
}

func (h *CRUDHandler) CreateAdvanceApplication(c *gin.Context) {
	var item models.AdvanceApplication
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateAdvanceApplication(c *gin.Context) {
	var item models.AdvanceApplication
	h.Update(&item, c)
}

func (h *CRUDHandler) ApproveAdvanceApplication(c *gin.Context) {
	var item models.AdvanceApplication
	if err := h.DB.First(&item, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在", "data": nil})
		return
	}
	username, _ := c.Get("username")
	h.DB.Model(&item).Updates(map[string]interface{}{"status": "approved", "approver": username, "approved_at": gorm.Expr("NOW()")})
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "审批通过", "data": item})
}

// Advance Ledger
func (h *CRUDHandler) ListAdvanceLedger(c *gin.Context) {
	var list []models.AdvanceLedger
	h.List(&list, c)
}

// Settlements
func (h *CRUDHandler) ListSettlements(c *gin.Context) {
	var list []models.Settlement
	h.List(&list, c)
}

func (h *CRUDHandler) CreateSettlement(c *gin.Context) {
	var item models.Settlement
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateSettlement(c *gin.Context) {
	var item models.Settlement
	h.Update(&item, c)
}

// Settlement Records
func (h *CRUDHandler) ListSettlementRecords(c *gin.Context) {
	var list []models.SettlementRecord
	h.DB.Where("settlement_id = ?", c.Param("id")).Find(&list)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": list})
}

// Tax Refund Declarations
func (h *CRUDHandler) ListTaxRefundDeclarations(c *gin.Context) {
	var list []models.TaxRefundDeclaration
	h.List(&list, c)
}

func (h *CRUDHandler) CreateTaxRefundDeclaration(c *gin.Context) {
	var item models.TaxRefundDeclaration
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateTaxRefundDeclaration(c *gin.Context) {
	var item models.TaxRefundDeclaration
	h.Update(&item, c)
}

// Tax Refund Subjects
func (h *CRUDHandler) ListTaxRefundSubjects(c *gin.Context) {
	var list []models.TaxRefundSubject
	h.List(&list, c)
}

func (h *CRUDHandler) CreateTaxRefundSubject(c *gin.Context) {
	var item models.TaxRefundSubject
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateTaxRefundSubject(c *gin.Context) {
	var item models.TaxRefundSubject
	h.Update(&item, c)
}

// Logistics Entrustments
func (h *CRUDHandler) ListLogisticsEntrustments(c *gin.Context) {
	var list []models.LogisticsEntrustment
	h.List(&list, c)
}

func (h *CRUDHandler) CreateLogisticsEntrustment(c *gin.Context) {
	var item models.LogisticsEntrustment
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateLogisticsEntrustment(c *gin.Context) {
	var item models.LogisticsEntrustment
	h.Update(&item, c)
}

// Logistics Bookings
func (h *CRUDHandler) ListLogisticsBookings(c *gin.Context) {
	var list []models.LogisticsBooking
	h.List(&list, c)
}

func (h *CRUDHandler) CreateLogisticsBooking(c *gin.Context) {
	var item models.LogisticsBooking
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateLogisticsBooking(c *gin.Context) {
	var item models.LogisticsBooking
	h.Update(&item, c)
}

// Packing Lists
func (h *CRUDHandler) ListPackingLists(c *gin.Context) {
	var list []models.PackingList
	h.List(&list, c)
}

func (h *CRUDHandler) CreatePackingList(c *gin.Context) {
	var item models.PackingList
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdatePackingList(c *gin.Context) {
	var item models.PackingList
	h.Update(&item, c)
}

// Customs Entrustments
func (h *CRUDHandler) ListCustomsEntrustments(c *gin.Context) {
	var list []models.CustomsEntrustment
	h.List(&list, c)
}

func (h *CRUDHandler) CreateCustomsEntrustment(c *gin.Context) {
	var item models.CustomsEntrustment
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateCustomsEntrustment(c *gin.Context) {
	var item models.CustomsEntrustment
	h.Update(&item, c)
}

// Customs Declarations
func (h *CRUDHandler) ListCustomsDeclarations(c *gin.Context) {
	var list []models.CustomsDeclaration
	h.List(&list, c)
}

func (h *CRUDHandler) CreateCustomsDeclaration(c *gin.Context) {
	var item models.CustomsDeclaration
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateCustomsDeclaration(c *gin.Context) {
	var item models.CustomsDeclaration
	h.Update(&item, c)
}

// Users
func (h *CRUDHandler) ListUsers(c *gin.Context) {
	var list []models.User
	h.List(&list, c)
}

func (h *CRUDHandler) GetUser(c *gin.Context) {
	var item models.User
	h.Get(&item, c)
}

func (h *CRUDHandler) CreateUser(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required,min=6"`
		Name     string `json:"name" binding:"required"`
		Role     string `json:"role" binding:"required"`
		Phone    string `json:"phone"`
		Email    string `json:"email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误", "data": nil})
		return
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	user := models.User{
		Username:     req.Username,
		PasswordHash: string(hash),
		Name:         req.Name,
		Role:         req.Role,
		Phone:        req.Phone,
		Email:        req.Email,
		Status:       "active",
	}
	if err := h.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "创建用户失败", "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "创建成功", "data": user})
}

func (h *CRUDHandler) UpdateUser(c *gin.Context) {
	var user models.User
	if err := h.DB.First(&user, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "用户不存在", "data": nil})
		return
	}
	var req map[string]interface{}
	c.ShouldBindJSON(&req)
	delete(req, "password_hash")
	h.DB.Model(&user).Updates(req)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功", "data": user})
}

func (h *CRUDHandler) DeleteUser(c *gin.Context) {
	var user models.User
	h.Delete(&user, c)
}

// Roles
func (h *CRUDHandler) ListRoles(c *gin.Context) {
	var list []models.Role
	h.DB.Find(&list)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": list})
}

func (h *CRUDHandler) CreateRole(c *gin.Context) {
	var item models.Role
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateRole(c *gin.Context) {
	var item models.Role
	h.Update(&item, c)
}

func (h *CRUDHandler) DeleteRole(c *gin.Context) {
	var item models.Role
	h.Delete(&item, c)
}

// Dictionaries
func (h *CRUDHandler) ListDictionaries(c *gin.Context) {
	var list []models.Dictionary
	query := h.DB.Model(&list)
	if dictType := c.Query("type"); dictType != "" {
		query = query.Where("type = ?", dictType)
	}
	query.Order("type, sort").Find(&list)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": list})
}

func (h *CRUDHandler) CreateDictionary(c *gin.Context) {
	var item models.Dictionary
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateDictionary(c *gin.Context) {
	var item models.Dictionary
	h.Update(&item, c)
}

func (h *CRUDHandler) DeleteDictionary(c *gin.Context) {
	var item models.Dictionary
	h.Delete(&item, c)
}

// System Logs
func (h *CRUDHandler) ListSystemLogs(c *gin.Context) {
	var list []models.SystemLog
	page, size := getPageParams(c)
	var total int64
	query := h.DB.Model(&list)
	if module := c.Query("module"); module != "" {
		query = query.Where("module = ?", module)
	}
	if username := c.Query("username"); username != "" {
		query = query.Where("username LIKE ?", "%"+username+"%")
	}
	query.Count(&total)
	query.Offset((page - 1) * size).Limit(size).Order("id DESC").Find(&list)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": PaginatedResponse{List: list, Total: total, Page: page, Size: size}})
}

// Approvals
func (h *CRUDHandler) ListApprovals(c *gin.Context) {
	var list []models.Approval
	h.List(&list, c)
}

func (h *CRUDHandler) CreateApproval(c *gin.Context) {
	var item models.Approval
	h.Create(&item, c)
}

func (h *CRUDHandler) ApproveItem(c *gin.Context) {
	var item models.Approval
	if err := h.DB.First(&item, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在", "data": nil})
		return
	}
	h.DB.Model(&item).Updates(map[string]interface{}{"status": "approved", "result": "审批通过"})
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "审批通过", "data": item})
}

func (h *CRUDHandler) RejectApproval(c *gin.Context) {
	var item models.Approval
	if err := h.DB.First(&item, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在", "data": nil})
		return
	}
	var req map[string]string
	c.ShouldBindJSON(&req)
	h.DB.Model(&item).Updates(map[string]interface{}{"status": "rejected", "result": req["reason"]})
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "已驳回", "data": item})
}

// Credit Records
func (h *CRUDHandler) ListCreditRecords(c *gin.Context) {
	var list []models.CreditRecord
	h.List(&list, c)
}

func (h *CRUDHandler) CreateCreditRecord(c *gin.Context) {
	var item models.CreditRecord
	h.Create(&item, c)
}

// Evaluations
func (h *CRUDHandler) ListEvaluations(c *gin.Context) {
	var list []models.Evaluation
	h.List(&list, c)
}

func (h *CRUDHandler) CreateEvaluation(c *gin.Context) {
	var item models.Evaluation
	h.Create(&item, c)
}

// Followups
func (h *CRUDHandler) ListFollowups(c *gin.Context) {
	var list []models.Followup
	h.List(&list, c)
}

func (h *CRUDHandler) CreateFollowup(c *gin.Context) {
	var item models.Followup
	h.Create(&item, c)
}

// Documents
func (h *CRUDHandler) ListDocuments(c *gin.Context) {
	var list []models.Document
	h.List(&list, c)
}

func (h *CRUDHandler) CreateDocument(c *gin.Context) {
	var item models.Document
	h.Create(&item, c)
}

func (h *CRUDHandler) DeleteDocument(c *gin.Context) {
	var item models.Document
	h.Delete(&item, c)
}

// Parameters
func (h *CRUDHandler) ListParameters(c *gin.Context) {
	var list []models.Parameter
	h.DB.Find(&list)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": list})
}

func (h *CRUDHandler) CreateParameter(c *gin.Context) {
	var item models.Parameter
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateParameter(c *gin.Context) {
	var item models.Parameter
	h.Update(&item, c)
}

// Templates
func (h *CRUDHandler) ListTemplates(c *gin.Context) {
	var list []models.Template
	h.List(&list, c)
}

func (h *CRUDHandler) CreateTemplate(c *gin.Context) {
	var item models.Template
	h.Create(&item, c)
}

func (h *CRUDHandler) UpdateTemplate(c *gin.Context) {
	var item models.Template
	h.Update(&item, c)
}

func (h *CRUDHandler) DeleteTemplate(c *gin.Context) {
	var item models.Template
	h.Delete(&item, c)
}
