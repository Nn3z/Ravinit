package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"rav/internal/generator"
)

var (
	modulePath string
	goVersion  string
)

var newCmd = &cobra.Command{
	Use:   "new [project_name]",
	Short: "Create a new project",
	Long:  "Create a new project with fiber framework, postgreSQL, docker, and other dependencies",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectName := args[0]

		if modulePath == "" {
			modulePath = fmt.Sprintf("github.com/my-org/%s", projectName)
			fmt.Printf("Using default module path: %s\n", modulePath)
		}

		cfg := generator.Config{
			ProjectName: projectName,
			ModulePath:  modulePath,
			GoVersion:   goVersion,
		}

		fmt.Printf("Creating project %s in %s\n", projectName, modulePath)

		if err := generator.CreateProject(cfg); err != nil {
			os.RemoveAll(projectName)
			return fmt.Errorf("failed to create project: %w", err)
		}

		fmt.Println("✅ Project created successfully!")
		fmt.Printf("Run:\n  cd %s\n  go mod tidy\n  air\n", projectName)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(newCmd)

	newCmd.Flags().StringVarP(&modulePath, "module", "m", "", "Go module Path (e.g., github.com/user/project)")
	newCmd.Flags().StringVarP(&goVersion, "go", "g", "1.25.4", "Go version (e.g., 1.21)")
}
