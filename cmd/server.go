package cmd

import (
	"fmt"
	"os"

	"go-template-shrl/internal/app"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var envOpt string

func init() {
	rootCmd.AddCommand(serverCmd)

	rootCmd.PersistentFlags().StringVar(&envOpt, "env", "", "load <env>.env instead of .env")
}

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "starting api server",
	PreRun: func(cmd *cobra.Command, args []string) {
		initConfig()
	},
	Run: func(cmd *cobra.Command, args []string) {
		appCtx, cleanup, err := app.InitializeAppContext()
		if err != nil {
			fmt.Fprintln(os.Stderr, "startup failed:", err)
			os.Exit(1)
		}
		err = app.RunServer(appCtx)
		cleanup()
		if err != nil {
			os.Exit(1)
		}
	},
}

func initConfig() {
	cfgFile := ".env"
	if envOpt != "" {
		cfgFile = envOpt + ".env"
	}

	viper.SetConfigFile(cfgFile)
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		fmt.Fprintln(os.Stderr, "No config file found, using environment variables")
	} else {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}
}
