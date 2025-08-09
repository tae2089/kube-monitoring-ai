package manager

import (
	"context"
	"log"
	"os"
	"path/filepath"

	"github.com/tae2089/kube-monitoring-ai/internal/driver"
	v1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type Manager struct {
	kubeDriver  *driver.KubeDriver
	slackDriver *driver.SlackDriver
	aiDriver    *driver.AIDriver
}

func NewManager(kubeConfigPath, slackWebhook, modelName, googleAPIKey string, kubeMode bool) *Manager {
	var k8sClientset *kubernetes.Clientset
	if kubeMode {
		cfg, err := rest.InClusterConfig()
		if err != nil {
			log.Fatalf("failed to get in-cluster config: %v", err)
		}
		k8sClientset, err = kubernetes.NewForConfig(cfg)
		if err != nil {
			log.Fatalf("failed to create clientset: %v", err)
		}
	} else {
		kubeConfig := filepath.Join(homeDir(), kubeConfigPath)
		config, err := clientcmd.BuildConfigFromFlags("", kubeConfig)
		if err != nil {
			panic(err.Error())
		}
		k8sClientset, err = kubernetes.NewForConfig(config)
		if err != nil {
			log.Fatalf("failed to create clientset: %v", err)
		}
	}
	return &Manager{
		kubeDriver:  driver.NewKubeDriver(k8sClientset),
		slackDriver: driver.NewSlackDriver(slackWebhook),
		aiDriver:    driver.NewAIDriver(modelName, googleAPIKey),
	}
}

func (m *Manager) RunPodInformer(ctx context.Context) {
	m.kubeDriver.RunPodInformer(ctx, func(pod *v1.Pod, container *v1.ContainerStatus) error {
		reason := m.kubeDriver.GetEventsByPod(pod)
		analysis, err := m.aiDriver.AnalyzeEventWithGemini(ctx, reason, pod.Namespace, pod.Name, container.Name, container.State.Waiting.Reason)
		if err != nil {
			log.Printf("failed to analyze pod pending: %v", err)
			return err
		}
		err = m.slackDriver.SendPodAlertMarkdown(
			"Pod Pending",
			pod.Namespace,
			pod.Name,
			container.Name,
			container.State.Waiting.Reason,
			analysis,
		)
		if err != nil {
			log.Printf("failed to send pod pending alert: %v", err)
			return err
		}
		return nil
	}, func(pod *v1.Pod, container *v1.ContainerStatus) error {
		// exit code 1 일때는 log 분석
		logs, err := m.kubeDriver.GetPodLogs(ctx, pod, container.Name, 100)
		reason := m.kubeDriver.GetEventsByPod(pod)
		logs += "--kubernetes pod events--\n" + reason
		if err != nil {
			log.Printf("failed to get pod logs: %v", err)
			return err
		}
		analysis, err := m.aiDriver.AnalyzeiLogWithGemin(ctx, logs, pod.Namespace, pod.Name, container.Name, container.State.Terminated.Reason, container.State.Terminated.ExitCode)
		if err != nil {
			log.Printf("failed to analyze pod failed: %v", err)
			return err
		}
		err = m.slackDriver.SendPodAlertMarkdown(
			"Pod Failed",
			pod.Namespace,
			pod.Name,
			container.Name,
			container.State.Terminated.Reason,
			analysis,
		)
		if err != nil {
			log.Printf("failed to send pod failed alert: %v", err)
			return err
		}
		return nil
	})
}

func homeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		panic("could not determine home directory")
	}
	return home
}
