package regional

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Start 启动区域后端服务
func Start(port int, regionName string) error {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// GET /api/info - 返回区域信息
	r.GET("/api/info", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": fmt.Sprintf("Welcome to %s backend", regionName),
			"region":  regionName,
		})
	})

	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("区域后端监听地址: %s, 区域: %s\n", addr, regionName)
	return r.Run(addr)
}

