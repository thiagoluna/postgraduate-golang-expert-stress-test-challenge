package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/thiagoluna/postgraduate-golang-expert-stress-test-challenge/internal/loadtest"
)

type RunEFunc func(cmd *cobra.Command, args []string) error

var rootCmd = &cobra.Command{
	Use:          "stresstest",
	Short:        "Realiza testes de carga em um serviço web",
	Long:         `Realiza N requisições HTTP GET para a URL informada, com o nível de concorrência definido, e exibe um relatório ao final.`,
	Example:      "stresstest --url=http://google.com --requests=1000 --concurrency=10",
	SilenceUsage: true,
	RunE:         runStressTest(),
}

func runStressTest() RunEFunc {
	return func(cmd *cobra.Command, args []string) error {
		url, _ := cmd.Flags().GetString("url")
		requests, _ := cmd.Flags().GetInt("requests")
		concurrency, _ := cmd.Flags().GetInt("concurrency")

		if requests <= 0 {
			return errors.New("--requests deve ser maior que zero")
		}
		if concurrency <= 0 {
			return errors.New("--concurrency deve ser maior que zero")
		}

		fmt.Printf("Iniciando teste: %s | requests=%d | concurrency=%d\n", url, requests, concurrency)
		report := loadtest.Run(url, requests, concurrency)
		report.Print(os.Stdout)
		return nil
	}
}

// Execute é chamado pelo main.main().
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringP("url", "u", "", "URL do serviço a ser testado")
	rootCmd.Flags().IntP("requests", "r", 0, "Número total de requisições")
	rootCmd.Flags().IntP("concurrency", "c", 1, "Número de chamadas simultâneas")
	rootCmd.MarkFlagRequired("url")
	rootCmd.MarkFlagRequired("requests")
}
