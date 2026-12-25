package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"daedro/templates"
)

// newKindCmd 为每种项目类型生成 <kind> 命令，其下挂 new <project>。
func newKindCmd(kind templates.Kind) *cobra.Command {
	cmd := &cobra.Command{
		Use:   kind.Name,
		Short: kind.Short,
	}
	cmd.AddCommand(newProjectCmd(kind))
	return cmd
}

func newProjectCmd(kind templates.Kind) *cobra.Command {
	var opts templates.Options
	cmd := &cobra.Command{
		Use:   "new <project>",
		Short: "Create a new " + kind.Name + " project from the built-in template",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.Project = args[0]
			path, err := templates.Create(kind.Name, opts)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "created %s project at %s\n", kind.Name, path)
			return nil
		},
	}
	cmd.Flags().StringVar(&opts.Module, "module", "", "Module name used by cmd/internal/bin (default: <project>)")
	cmd.Flags().StringVar(&opts.GoModule, "go-module", "", "Go module path (default: <project>)")
	cmd.Flags().StringVar(&opts.Dir, "dir", ".", "Parent directory of the new project")
	cmd.Flags().BoolVar(&opts.NoTidy, "no-tidy", false, "skip running go mod tidy after generation")
	return cmd
}
