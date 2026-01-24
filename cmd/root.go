package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"embed"
	"log"

	"github.com/spf13/viper"
	"github.com/spf13/cobra"
	"zephyr-theme-patcher/cmd/initProject"
	"zephyr-theme-patcher/lib/pathutils"
)

var (
	config          *viper.Viper
	templates 		embed.FS
)

var rootCmd = &cobra.Command{
		Use: "zephyr-theme-patcher",
		Short: "zephyr-theme-patcher is a tool for generate custom .zephrtheme files for install configurations and themes",
		Long: "zephyr-theme-patcher is a tool for generate custom .zephrtheme files for install configurations and themes in your zephyrOS distros",
}
	
var infoCmd = &cobra.Command{
		Use: "info",
		Short: "Just a way to test if the program is installed (print debug info too)",
		Run: func(cmd *cobra.Command, args []string) {
				fmt.Println("hewooo :3")
		},
}

var initCmd = &cobra.Command{
		Use: "init",
		Short: "initialize a zephyr-theme project on the actual directory",
		RunE: func(cmd *cobra.Command, args []string) error {
				return initProject.Init(templates)
		},
}

/*
var decryptCmd = &cobra.Command{
	Use:   "decrypt [filename] [code]",
	Short: "Decrypt a file using the 6 digit code",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		filename := args[0]
		code := args[1]
		return decrypt.Decrypt(filename, code)
	},
}
*/

func init() {
	binDir, _ := pathutils.GetBinaryDir()

	/* viper config */
	config = viper.New()
	config.SetConfigName("config")
	config.SetConfigType("toml")
	config.AddConfigPath(".")
	config.AddConfigPath(filepath.Join(binDir))

	if err := config.ReadInConfig(); err != nil {
		log.Printf("No se pudo leer config.toml → usando valores por defecto: %v", err)
	}

	/* Flag Config */

	rootCmd.AddCommand(infoCmd)
	rootCmd.AddCommand(initCmd)
}

func Execute(templatesFS embed.FS) {
    templates = templatesFS   // asigna
    if err := rootCmd.Execute(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}