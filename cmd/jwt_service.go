package cmd

import (
	"fmt"
	"log"

	"envoy-backends/services/jwtservice"

	"github.com/spf13/cobra"
)

var jwtServiceCmd = &cobra.Command{
	Use:   "jwt-service",
	Short: "启动 JWT Auth Service",
	Long:  "启动 JWT Service，提供 JWT Token 生成和验证",
	Run: func(cmd *cobra.Command, args []string) {
		port, _ := cmd.Flags().GetInt("port")
		fmt.Printf("启动 JWT Service，端口: %d\n", port)
		if err := jwtservice.Start(port); err != nil {
			log.Fatalf("JWT Service 启动失败: %v", err)
		}
	},
}

func init() {
	jwtServiceCmd.Flags().IntP("port", "p", 5001, "服务端口")
}

