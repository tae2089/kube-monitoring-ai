package driver

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"strings"
	"sync"
	"time"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/cache"
)

type KubeDriver struct {
	client       *kubernetes.Clientset
	dedupeMap    sync.Map
	dedupeWindow time.Duration
}

func NewKubeDriver(client *kubernetes.Clientset) *KubeDriver {
	return &KubeDriver{
		client:       client,
		dedupeWindow: 10 * time.Minute, // 10분 동안 중복 방지
	}
}

func (k *KubeDriver) GetEventsByPod(pod *v1.Pod) string {
	//컨테이너 pending이어서 event 내용들을 다 가져와서 반환해주기
	events, err := k.client.CoreV1().Events(pod.Namespace).List(context.Background(), metav1.ListOptions{
		FieldSelector: fmt.Sprintf("involvedObject.name=%s,involvedObject.namespace=%s", pod.Name, pod.Namespace),
	})
	if err != nil {
		return ""
	}
	var buf strings.Builder
	for _, event := range events.Items {
		buf.WriteString(fmt.Sprintf("%s: %s\n", event.Type, event.Message))
	}
	return buf.String()
}

func (k *KubeDriver) RunPodInformer(ctx context.Context, onPodPending func(pod *v1.Pod, container *v1.ContainerStatus) error, onPodFailed func(pod *v1.Pod, container *v1.ContainerStatus) error) {
	factory := informers.NewSharedInformerFactory(k.client, 0)
	factory.Core().V1().Pods().Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc: func(obj interface{}) {},
		UpdateFunc: func(oldObj, newObj interface{}) {
			if pod, ok := newObj.(*v1.Pod); ok {
				switch pod.Status.Phase {
				case v1.PodPending:
					for _, cs := range pod.Status.ContainerStatuses {
						if k.isErrorReason(cs.State.Waiting.Reason) {
							key := fmt.Sprintf("pending:%s:%s:%s:%s", pod.Namespace, pod.Name, cs.Name, cs.State.Waiting.Reason)
							if k.shouldLog(key) {
								err := onPodPending(pod, &cs)
								if err != nil {
									log.Println("informer - pod pending func error", err)
									break
								}
								log.Println("pending pod error", pod.Namespace, pod.Name, cs.Name, cs.State.Waiting.Reason)
							}
							break
						}
					}
				case v1.PodRunning, v1.PodFailed:
					for _, cs := range pod.Status.ContainerStatuses {
						if cs.State.Terminated != nil && cs.State.Terminated.ExitCode != 0 {
							key := fmt.Sprintf("failed:%s:%s:%s", pod.Namespace, pod.Name, cs.Name)
							if k.shouldLog(key) {
								err := onPodFailed(pod, &cs)
								if err != nil {
									log.Println("informer - pod failed func error", err)
									break
								}
								log.Println("informer - pod failed error", pod.Namespace, pod.Name, cs.Name)
							}
						}
					}
				}
			}
		},
		DeleteFunc: func(obj interface{}) {
			if pod, ok := obj.(*v1.Pod); ok {
				// sync.Map 에서 삭제
				k.dedupeMap.Delete(fmt.Sprintf("pending:%s:%s:%s:%s", pod.Namespace, pod.Name, pod.Name, pod.Status.Reason))
				k.dedupeMap.Delete(fmt.Sprintf("failed:%s:%s:%s", pod.Namespace, pod.Name, pod.Status.Reason))
			}
		},
	})
	factory.Start(ctx.Done())
	factory.WaitForCacheSync(ctx.Done())

	select {}
}

func (k *KubeDriver) shouldLog(key string) bool {
	now := time.Now()
	if lastTime, exists := k.dedupeMap.Load(key); exists {
		if lastTime.(time.Time).Add(k.dedupeWindow).After(now) {
			return false // 아직 dedupe window 내에 있음
		}
	}
	k.dedupeMap.Store(key, now)
	return true
}

func (k *KubeDriver) isErrorReason(reason string) bool {
	reason = strings.ToLower(reason)
	candidates := []string{
		"crashloopbackoff",           // 컨테이너가 계속 죽고 재시작되는 상황
		"imagepullbackoff",           // 이미지 다운로드 실패
		"runcontainererror",          // 컨테이너 실행 실패
		"createcontainerconfigerror", // 컨테이너 설정 실패
		"createcontainererror",       // 컨테이너 생성 실패
	}
	for _, c := range candidates {
		if strings.Contains(reason, c) {
			return true
		}
	}
	return false
}

func (k *KubeDriver) GetPodLogs(ctx context.Context, pod *v1.Pod, container string, tailLines int64) (string, error) {
	opts := &v1.PodLogOptions{
		Container: container,
		TailLines: &tailLines,
	}
	req := k.client.CoreV1().Pods(pod.Namespace).GetLogs(pod.Name, opts)
	stream, err := req.Stream(ctx)
	if err != nil {
		return "", err
	}
	defer stream.Close()

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, stream); err != nil {
		return "", err
	}
	return buf.String(), nil
}
