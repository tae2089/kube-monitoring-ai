package driver

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// Gemini
var (
	modelName    = os.Getenv("MODEL_NAME")
	googleAPIKey = os.Getenv("GOOGLE_API_KEY")
)

type AIDriver struct {
	client *genai.Client
	model  *genai.GenerativeModel
}

func NewAIDriver(modelName, googleAPIKey string) *AIDriver {
	if googleAPIKey == "" {
		panic("GOOGLE_API_KEY is empty")
	}
	if modelName == "" {
		panic("MODEL_NAME is empty")
	}
	client, err := genai.NewClient(context.Background(), option.WithAPIKey(googleAPIKey))
	if err != nil {
		panic(err)
	}

	model := client.GenerativeModel(modelName)

	return &AIDriver{
		client: client,
		model:  model,
	}
}

func (a *AIDriver) AnalyzeiLogWithGemin(ctx context.Context, logText, ns, pod, container, reason string, statusCode int32) (string, error) {

	prompt := fmt.Sprintf(`다음은 Kubernetes Pod의 장애 로그입니다.
컨텍스트:
- Namespace: %s
- Pod: %s
- Container: %s
- Reason: %s
- Status Code: %d

요구사항:
1) 실패 원인 요약 (네트워크/핸들러/타임아웃/초기 지연 등)
2) 즉시 시도할 해결책 1~3개 (probe 파라미터나 앱 핸들러 개선 등 구체적으로)
3) 재발 방지 체크리스트 (예: 프로브 파라미터 변경, 앱 핸들러 개선, replica 증가 등)
4) 응답은 반드시 Slack mrkdwn 형식으로 반환하며 40000자 미만으로 작성한다.

**응답 형식 (Slack mrkdwn):**
- 제목,소제목은 *bold* 형식 사용
- bold 처리 시, **<text>** 형식 사용이 아닌 *<text>* 형식 사용
- 리스트는 • 기호 사용
- 코드는 마크다운 코드 블록 사용
- 간결하고 읽기 쉽게 구성
--- LOG (tail) ---
%s
`, ns, pod, container, reason, statusCode, logText)

	resp, err := a.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", err
	}
	return a.extractGenaiText(resp)
}

func (a *AIDriver) AnalyzeEventWithGemini(ctx context.Context, reason, ns, pod, container, eventMsg string) (string, error) {
	prompt := fmt.Sprintf(`다음은 Kubernetes Pod의 장애 로그입니다.
	컨텍스트:
	- Namespace: %s
	- Pod: %s
	- Container: %s
	- Reason: %s

	요구사항:
	1) 실패 원인 요약 (네트워크/핸들러/타임아웃/초기 지연 등)
	2) 즉시 시도할 해결책 1~3개 (probe 파라미터나 앱 핸들러 개선 등 구체적으로)
	3) 재발 방지 체크리스트 (예: 프로브 파라미터 변경, 앱 핸들러 개선, replica 증가 등)
	4) 응답은 반드시 Slack mrkdwn 형식으로 반환하며 40000자 미만으로 작성한다.

	**응답 형식 (Slack mrkdwn):**
	- 제목,소제목은 *bold* 형식 사용
	- bold 처리 시, **<text>** 형식 사용이 아닌 *<text>* 형식 사용
	- 리스트는 • 기호 사용, 다만 숫자로 번호 매길때는 • 기호 사용하지 않기
	- 코드는 마크다운 코드 블록 사용
	- 간결하고 읽기 쉽게 구성
	--- Event ---
	%s
	`, ns, pod, container, reason, eventMsg)
	resp, err := a.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", err
	}
	return a.extractGenaiText(resp)
}

func (a *AIDriver) extractGenaiText(resp *genai.GenerateContentResponse) (string, error) {
	if resp == nil || len(resp.Candidates) == 0 || resp.Candidates[0] == nil || resp.Candidates[0].Content == nil {
		return "", fmt.Errorf("empty response from Gemini")
	}
	var out strings.Builder
	for _, part := range resp.Candidates[0].Content.Parts {
		if t, ok := part.(genai.Text); ok {
			out.WriteString(string(t))
		}
	}
	return out.String(), nil
}
