package servicea

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

type TokenInfo struct {
	Company string `json:"company"`
	Region  string `json:"region"`
}

var (
	tokenMap = make(map[string]TokenInfo)
	mu       sync.RWMutex
)

// Start 启动 Service A
func Start(port int) error {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	// 当请求其他接口时，打印内容和所有请求的Header
	r.Use(func(c *gin.Context) {
		fmt.Printf("收到请求: %s %s\n", c.Request.Method, c.FullPath())
		fmt.Println("请求 Headers:")
		for k, v := range c.Request.Header {
			fmt.Printf("%s: %v\n", k, v)
		}
		c.Next()
	})
	// POST /login - 生成 Legacy Token
	r.POST("/login", handleLogin)

	// GET /data - 业务接口
	r.GET("/data", handleData)

	// GET /auth - Envoy 授权接口
	r.GET("/auth", handleAuth)
	// 如果请求的路径不存在，则调用 handleAuth
	r.NoRoute(handleAuth)
	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("Service A 监听地址: %s\n", addr)
	return r.Run(addr)
}

// handleLogin 处理登录请求
func handleLogin(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求"})
		return
	}

	// 生成随机 Token
	token := generateToken()

	// 随机生成 company 和 region（实际应用中应该从数据库或配置获取）
	company := "example-company"
	region := "cn"
	if len(req.Username)%2 == 0 {
		region = "us"
	}

	// 存储 Token 映射
	mu.Lock()
	tokenMap[token] = TokenInfo{
		Company: company,
		Region:  region,
	}
	mu.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"token":   token,
		"company": company,
		"region":  region,
	})
}

// handleAuth 处理 Envoy 授权请求
func handleAuth(c *gin.Context) {
	// 从 Authorization 头读取 Token
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.Status(http.StatusUnauthorized)
		return
	}

	// 移除 "Bearer " 前缀（如果有）
	token := authHeader
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		token = authHeader[7:]
	}

	// 验证 Token
	mu.RLock()
	info, exists := tokenMap[token]
	mu.RUnlock()

	if !exists {
		fmt.Println("Token 不存在")
		c.Status(http.StatusUnauthorized)
		return
	}

	// 设置响应头
	c.Header("x-region", info.Region)
	c.Header("x-company", info.Company)
	c.Status(http.StatusOK)
}

// handleData 处理业务数据请求
func handleData(c *gin.Context) {
	// 从请求头获取 region（由 Envoy 或客户端设置）
	region := c.GetHeader("x-region")
	if region == "" {
		region = "unknown"
	}

	company := c.GetHeader("x-company")
	if company == "" {
		company = "unknown"
	}

	c.JSON(http.StatusOK, gin.H{
		"service": "Service A (Legacy Auth Service)",
		"region":  region,
		"company": company,
	})
}

// generateToken 生成随机 Token
func generateToken() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
