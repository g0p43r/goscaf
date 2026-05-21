package cli

import (
	"fmt"
	"os"

	"github.com/g0p43r/goscaf/internal/scaffold"
	"github.com/spf13/cobra"
)

func NewRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "goscaf",
		Short:         "Generate Go service scaffolds",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	cmd.AddCommand(newCommand())
	cmd.AddCommand(addCommand())

	return cmd
}

func newCommand() *cobra.Command {
	var template string
	var layout string
	var features string
	var force bool

	cmd := &cobra.Command{
		Use:   "new <project-name>",
		Short: "Create a new Go project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectName := args[0]
			wd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get working directory: %w", err)
			}

			if err := scaffold.NewProject(scaffold.ProjectOptions{
				Name:     projectName,
				Template: template,
				Layout:   layout,
				Features: features,
				Force:    force,
				RootDir:  wd,
			}); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "created project %s\n", projectName)
			return nil
		},
	}

	cmd.Flags().StringVar(&template, "template", scaffold.TemplateREST, "project template: rest")
	cmd.Flags().StringVar(&layout, "layout", scaffold.LayoutClean, "project layout: clean")
	cmd.Flags().StringVar(&features, "with", scaffold.DefaultFeatures, "comma-separated features: docker,taskfile,makefile,ci")
	cmd.Flags().BoolVar(&force, "force", false, "overwrite existing files")

	return cmd
}

func addCommand() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:   "add <handler|service|repository> <name>",
		Short: "Add a component to the current project",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			wd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get working directory: %w", err)
			}

			if err := scaffold.AddComponent(scaffold.ComponentOptions{
				Kind:    args[0],
				Name:    args[1],
				RootDir: wd,
				Force:   force,
			}); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "created %s %s\n", args[0], args[1])
			return nil
		},
	}

	cmd.Flags().BoolVar(&force, "force", false, "overwrite existing files")

	return cmd
}
