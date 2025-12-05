package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "miku-cli",
	Short: "初音ミクの楽曲を検索・管理するCLIツール",
}

func Execute() {
	cobra.CheckErr(rootCmd.Execute())
}
