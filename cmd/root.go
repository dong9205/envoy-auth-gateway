package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "envoy-backends",
	Short: "Envoy Backends - 多服务后端系统",
	Long:  "Envoy Backends 是一个包含 Legacy Auth Service、JWT Service 和 Regional Backends 的多服务系统",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "执行命令时出错: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(serviceACmd)
	rootCmd.AddCommand(jwtServiceCmd)
	rootCmd.AddCommand(regionalBackendCmd)
}

