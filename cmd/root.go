// ravinit/cmd/root.go
package cmd

import (
	"github.com/spf13/cobra"
)

// rootCmd representa el comando raíz 'ravinit'
var rootCmd = &cobra.Command{
	Use:   "ravinit",
	Short: "Go backend project generator",
	Long:  `ravinit is a CLI tool to scaffold new Go backend applications.`,
}

// Execute es llamado por main.main().
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Aquí es donde registraremos los subcomandos
	// (El 'new.go' que haremos ahora se registrará solo)
}
