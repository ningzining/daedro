// Package cli 定义 daedro 的命令行接口。
package cli

import (
	"github.com/spf13/cobra"

	"daedro/templates"
)

// NewRootCmd 构建 daedro 根命令。
func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "daedro",
		Short:         "Generate standard Go project skeletons",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	for _, kind := range templates.Kinds() {
		root.AddCommand(newKindCmd(kind))
	}
	return root
}
