# 后端补完任务

## 上下文
项目路径: c:/Users/newzo/CodeBuddy/20260509103916/server/
已完成: sql/init.sql, go.mod, config/config.go, middleware/(auth.go,cors.go,logger.go), models/models.go, handlers/(auth.go,crud.go,dashboard.go)

## 你的任务
创建以下文件完成Go后端:

### 1. server/routes/routes.go
注册所有API路由，使用Gin框架。参考接口规范API_SPEC.md。
路由结构:
```
api := r.Group("/api")
// 公开路由
api.POST("/auth/login", authHandler.Login)
// 需要认证
auth := api.Group("").Use(middleware.AuthMiddleware())
auth.POST("/auth/logout", authHandler.Logout)
auth.GET("/auth/profile", authHandler.GetProfile)
auth.PUT("/auth/password", authHandler.ChangePassword)
auth.GET("/dashboard/stats", dashboardHandler.GetStats)
... 所有其他CRUD路由
```

### 2. server/main.go
```go
package main

import (
    "trade-system/config"
    "trade-system/middleware"
    "trade-system/models"
    "trade-system/routes"
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
    "log"
)

func main() {
    config.Init()
    db, err := gorm.Open(mysql.Open(config.AppConfig.DSN()), &gorm.Config{})
    if err != nil {
        log.Fatal("数据库连接失败:", err)
    }
    // 自动迁移（只创建不存在的表，不修改已有表）
    db.AutoMigrate(&models.User{}, &models.Role{}, &models.Customer{}, ...)
    
    r := routes.SetupRouter(db, config.AppConfig)
    r.Use(middleware.CORSMiddleware())
    r.Use(middleware.LoggerMiddleware())
    log.Println("服务启动在 :8080")
    r.Run(":8080")
}
```

请创建完整的routes.go和main.go文件，确保所有路由都注册。同时创建 go.sum 文件（可以为空，go mod tidy会生成）。
