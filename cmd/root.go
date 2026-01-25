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
	"zephyr-theme-patcher/cmd/build"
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

var buildCmd = &cobra.Command{
	Use:   "build package.json",
	Short: "build theme into .zephrtheme file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return build.BuildTheme(args[0])
	},
}

var installCmd = &cobra.Command{
	Use:   "install .zephyrtheme",
	Short: "Instala el tema ejecutando el comando 'install' del package.json",
	Args: cobra.MaximumNArgs(1), // 0 o 1 argumento
	RunE: func(cmd *cobra.Command, args []string) error {
		var packagePath string
		if len(args) == 1 {
			packagePath = args[0]
		} else {
			// Por defecto: package.json en el directorio actual
			packagePath = "package.json"
		}
		return install.RunInstall(packagePath)
	},
}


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
	rootCmd.AddCommand(buildCmd)
}

func Execute(templatesFS embed.FS) {
    templates = templatesFS   // asigna
    if err := rootCmd.Execute(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}