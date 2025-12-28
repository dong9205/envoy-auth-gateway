package cmd

import (
	"fmt"
	"log"

	"envoy-backends/services/servicea"

	"github.com/spf13/cobra"
)

var serviceACmd = &cobra.Command{
	Use:   "service-a",
	Short: "启动 Legacy Auth Service (Service A)",
	Long:  "启动 Service A，提供 Legacy Token 认证和 Envoy 授权接口",
	Run: func(cmd *cobra.Command, args []string) {
		port, _ := cmd.Flags().GetInt("port")
		fmt.Printf("启动 Service A，端口: %d\n", port)
		if err := servicea.Start(port); err != nil {
			log.Fatalf("Service A 启动失败: %v", err)
		}
	},
}

func init() {
	serviceACmd.Flags().IntP("port", "p", 5000, "服务端口")
}

