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
	"zephyr-theme-patcher/cmd/install"
	"zephyr-theme-patcher/cmd/apply"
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
	Use:   "install [ruta/al/tema.zephrtheme]",
	Short: "Instala un archivo .zephrtheme",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		srcPath := args[0]
		return install.InstallTheme(srcPath)
	},
}

var applyCmd = &cobra.Command{
	Use:   "apply [nombre-o-ruta-del-tema.zephrtheme]",
	Short: "Aplica un tema instalado (.zephrtheme)",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		themeArg := args[0]

		// Obtener el comando personalizado si el usuario lo pasó
		customCmd, _ := cmd.Flags().GetString("command")

		return apply.ApplyTheme(themeArg, customCmd)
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
	applyCmd.Flags().StringP("command", "c", "", "Comando personalizado para instalar/aplicar el tema (sobrescribe el del package.json)")

	rootCmd.AddCommand(infoCmd)
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(buildCmd)
	rootCmd.AddCommand(installCmd)
	rootCmd.AddCommand(applyCmd)
}

func Execute(templatesFS embed.FS) {
    templates = templatesFS   // asigna
    if err := rootCmd.Execute(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}