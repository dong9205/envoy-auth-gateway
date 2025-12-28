package jwtservice

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("your-secret-key-change-in-production")

type Claims struct {
	Company string `json:"company"`
	Region  string `json:"region"`
	jwt.RegisteredClaims
}

// Start 启动 JWT Service
func Start(port int) error {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// POST /login - 生成 JWT Token
	r.POST("/login", handleLogin)

	// GET /data - 业务接口
	r.GET("/data", handleData)

	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("JWT Service 监听地址: %s\n", addr)
	return r.Run(addr)
}

// handleLogin 处理登录请求
func handleLogin(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求"})
		return
	}

	// 不进行实际校验，直接生成 JWT
	company := "example-company"
	region := "cn"
	if len(req.Username)%2 == 0 {
		region = "us"
	}

	// 创建 Claims
	claims := Claims{
		Company: company,
		Region:  region,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "https://auth.example.com",
			Audience:  []string{"my-service"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	// 生成 Token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成 Token 失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":   tokenString,
		"company": company,
		"region":  region,
	})
}

// handleData 处理业务数据请求
func handleData(c *gin.Context) {
	// 从请求头获取 JWT Token
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "缺少 Authorization 头"})
		return
	}

	// 移除 "Bearer " 前缀
	tokenString := authHeader
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		tokenString = authHeader[7:]
	}

	// 解析 Token
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("意外的签名方法: %v", token.Header["alg"])
		}
		return jwtSecret, nil
	})

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "无效的 Token"})
		return
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		c.JSON(http.StatusOK, gin.H{
			"service": "JWT Auth Service",
			"company": claims.Company,
			"region":  claims.Region,
		})
	} else {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "无效的 Token"})
	}
}

