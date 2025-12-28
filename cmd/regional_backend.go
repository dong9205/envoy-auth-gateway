package cmd

import (
	"fmt"
	"log"

	"envoy-backends/services/regional"

	"github.com/spf13/cobra"
)

var regionalBackendCmd = &cobra.Command{
	Use:   "regional-backend",
	Short: "启动区域后端服务",
	Long:  "启动区域后端服务，可以指定端口和区域名称",
	Run: func(cmd *cobra.Command, args []string) {
		port, _ := cmd.Flags().GetInt("port")
		region, _ := cmd.Flags().GetString("region")
		fmt.Printf("启动区域后端，端口: %d, 区域: %s\n", port, region)
		if err := regional.Start(port, region); err != nil {
			log.Fatalf("区域后端启动失败: %v", err)
		}
	},
}

func init() {
	regionalBackendCmd.Flags().IntP("port", "p", 8080, "服务端口")
	regionalBackendCmd.Flags().StringP("region", "r", "default", "区域名称")
}

