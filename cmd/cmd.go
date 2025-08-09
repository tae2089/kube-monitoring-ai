package cmd

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/tae2089/kube-monitoring-ai/cmd/options"
	manager "github.com/tae2089/kube-monitoring-ai/internal"
	"github.com/tae2089/kube-monitoring-ai/internal/server"
)

func NewRootCmd() *cobra.Command {
	opts := options.NewOptions()
	var rootCmd = &cobra.Command{
		Use:   "kube-monitoring-ai",
		Short: "Kube Monitoring AI",
		Long:  "Kube Monitoring AI",
		RunE: func(cmd *cobra.Command, args []string) error {

			if err := opts.BindingFlags(cmd); err != nil {
				return err
			}
			if err := opts.Complete(); err != nil {
				return err
			}
			if err := opts.Validate(); err != nil {
				return err
			}

			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
			ctx, cancel := context.WithCancel(context.Background())
			m := manager.NewManager(opts.KubeConfig, opts.SlackWebhook, opts.ModelName, opts.GoogleAPIKey, opts.KubeMode)
			go m.RunPodInformer(ctx)
			srv := server.New()
			go func() {
				<-sigCh
				cancel()
				_ = srv.Shutdown(ctx)
			}()
			<-ctx.Done()
			return nil
		},
	}
	opts.AddFlags(rootCmd)
	return rootCmd
}
