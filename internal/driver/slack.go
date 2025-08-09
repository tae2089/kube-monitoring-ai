package driver

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type SlackDriver struct {
	webhookURL string
}

func NewSlackDriver(webhookURL string) *SlackDriver {
	if webhookURL == "" {
		panic("SLACK_WEBHOOK_URL is empty")
	}
	return &SlackDriver{webhookURL: webhookURL}
}

type slackBlockText struct {
	Type string `json:"type"` // "mrkdwn" or "plain_text"
	Text string `json:"text"`
}

type slackBlock struct {
	Type   string           `json:"type"`             // "section", "header", "divider"
	Text   *slackBlockText  `json:"text,omitempty"`   // for header/section
	Fields []slackBlockText `json:"fields,omitempty"` // for section fields
}

type slackPayload struct {
	Blocks []slackBlock `json:"blocks"`
}

// 공통 블록 구성: 제목 + 필드 + 구분선 + 마크다운 분석 본문
func (d *SlackDriver) SendPodAlertMarkdown(title, ns, pod, container, reason, analysisMD string) error {
	blocks := []slackBlock{
		{Type: "header", Text: &slackBlockText{Type: "plain_text", Text: title}},
		{
			Type: "section",
			Fields: []slackBlockText{
				{Type: "mrkdwn", Text: "*Namespace:*\n`" + ns + "`"},
				{Type: "mrkdwn", Text: "*Pod:*\n`" + pod + "`"},
				{Type: "mrkdwn", Text: "*Container:*\n`" + container + "`"},
				{Type: "mrkdwn", Text: "*Reason:*\n`" + reason + "`"},
			},
		},
		{Type: "divider"},
		{Type: "section", Text: &slackBlockText{Type: "mrkdwn", Text: analysisMD}},
	}
	payload := slackPayload{Blocks: blocks}
	body, _ := json.Marshal(payload)
	resp, err := http.Post(d.webhookURL, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("slack returned status %d", resp.StatusCode)
	}
	return nil
}

// 프로브 전용(이벤트 메시지 표시)
func (d *SlackDriver) SendProbeAlertMarkdown(title, ns, pod, container, eventMsg, analysisMD string) error {
	blocks := []slackBlock{
		{Type: "header", Text: &slackBlockText{Type: "plain_text", Text: title}},
		{
			Type: "section",
			Fields: []slackBlockText{
				{Type: "mrkdwn", Text: "*Namespace:*\n`" + ns + "`"},
				{Type: "mrkdwn", Text: "*Pod:*\n`" + pod + "`"},
				{Type: "mrkdwn", Text: "*Container:*\n`" + container + "`"},
				{Type: "mrkdwn", Text: "*Event:*\n" + "```" + eventMsg + "```"},
			},
		},
		{Type: "divider"},
		{Type: "section", Text: &slackBlockText{Type: "mrkdwn", Text: analysisMD}},
	}
	payload := slackPayload{Blocks: blocks}
	body, _ := json.Marshal(payload)
	resp, err := http.Post(d.webhookURL, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("slack returned status %d", resp.StatusCode)
	}
	return nil
}
