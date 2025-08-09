package options

import (
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"
)

type Options struct {
	SlackWebhook string
	ModelName    string
	GoogleAPIKey string
	LogLines     int64
	KubeMode     bool
	KubeConfig   string
}

func NewOptions() *Options {
	return &Options{
		SlackWebhook: "",
		ModelName:    "gemini-2.5-flash",
		GoogleAPIKey: "",
		LogLines:     100,
		KubeMode:     false,
		KubeConfig:   "",
	}
}

func (o *Options) AddFlags(cmd *cobra.Command) {
	cmd.Flags().StringVarP(&o.SlackWebhook, "slack-webhook", "s", "", "Slack webhook URL")
	cmd.Flags().StringVarP(&o.ModelName, "model-name", "m", "gemini-2.5-flash", "Gemini model name")
	cmd.Flags().StringVarP(&o.GoogleAPIKey, "google-api-key", "g", "", "Google API key")
	cmd.Flags().Int64VarP(&o.LogLines, "log-lines", "l", 100, "Log lines")
	cmd.Flags().BoolVarP(&o.KubeMode, "kube-mode", "k", false, "Kube mode")
	cmd.Flags().StringVarP(&o.KubeConfig, "kube-config", "c", ".kube/config", "Kube config file")
}

func (o *Options) Validate() error {
	if o.SlackWebhook == "" {
		return fmt.Errorf("slack-webhook is required")
	}
	if o.GoogleAPIKey == "" {
		return fmt.Errorf("google-api-key is required")
	}
	return nil
}

func (o *Options) BindingFlags(cmd *cobra.Command) error {
	// Flag 값들을 바인딩 (flag가 설정된 경우에만)
	if cmd.Flags().Changed("slack-webhook") {
		o.SlackWebhook, _ = cmd.Flags().GetString("slack-webhook")
	}
	if cmd.Flags().Changed("google-api-key") {
		o.GoogleAPIKey, _ = cmd.Flags().GetString("google-api-key")
	}
	if cmd.Flags().Changed("model-name") {
		o.ModelName, _ = cmd.Flags().GetString("model-name")
	}
	if cmd.Flags().Changed("log-lines") {
		o.LogLines, _ = cmd.Flags().GetInt64("log-lines")
	}
	if cmd.Flags().Changed("kube-mode") {
		o.KubeMode, _ = cmd.Flags().GetBool("kube-mode")
	}
	return nil
}

func (o *Options) Complete() error {
	// Flag 값이 비어있을 때만 환경변수 사용
	if o.SlackWebhook == "" {
		o.SlackWebhook = os.Getenv("SLACK_WEBHOOK_URL")
	}
	if o.GoogleAPIKey == "" {
		o.GoogleAPIKey = os.Getenv("GOOGLE_API_KEY")
	}
	if o.ModelName == "" {
		o.ModelName = os.Getenv("MODEL_NAME")
	}
	if o.LogLines == 0 {
		if envLogLines := os.Getenv("LOG_LINES"); envLogLines != "" {
			if lines, err := strconv.ParseInt(envLogLines, 10, 64); err == nil {
				o.LogLines = lines
			}
		}
	}
	if os.Getenv("KUBECONFIG") != "" {
		o.KubeConfig = os.Getenv("KUBECONFIG")
	}

	return nil
}
