# Kube Monitoring AI

Kubernetes Pod 모니터링 및 AI 기반 장애 분석 도구입니다. Pod의 pending/failed 상태를 실시간으로 감지하고, Gemini AI를 활용해 장애 원인 분석 및 해결 방안을 Slack으로 전송합니다.

## 🚀 주요 기능

- **실시간 Pod 모니터링**: Kubernetes Pod의 pending/failed 상태 실시간 감지
- **AI 기반 분석**: Google Gemini AI를 활용한 장애 원인 분석
- **Slack 알림**: 분석 결과를 Slack으로 자동 전송
- **중복 방지**: 5분 dedupe window로 중복 알림 방지
- **다양한 모드**: 클러스터 내부/외부 실행 모드 지원

## 📋 지원하는 장애 유형

### Pod Pending

- `ImagePullBackOff`: 이미지 다운로드 실패
- `CrashLoopBackOff`: 컨테이너 재시작 실패
- `RunContainerError`: 컨테이너 실행 실패
- `CreateContainerConfigError`: 컨테이너 설정 실패
- `CreateContainerError`: 컨테이너 생성 실패

### Pod Failed

- Exit Code 1: 애플리케이션 로그 분석
- 기타 Exit Code: Kubernetes 이벤트 분석

## 🛠️ 설치 및 실행

### 1. 빌드

```bash
go build -o kube-monitoring-ai .
```

### 2. 환경변수 설정

```bash
export SLACK_WEBHOOK_URL="https://hooks.slack.com/services/YOUR/WEBHOOK/URL"
export GOOGLE_API_KEY="your-google-api-key"
export MODEL_NAME="gemini-2.5-flash"  # 선택사항, 기본값
export LOG_LINES="100"                # 선택사항, 기본값
```

### 3. 실행

#### 로컬 실행 (kubeconfig 사용)

```bash
./kube-monitoring-ai --slack-webhook="https://hooks.slack.com/xxx" --google-api-key="your-key"
```

#### 클러스터 내부 실행

```bash
./kube-monitoring-ai --slack-webhook="https://hooks.slack.com/xxx" --google-api-key="your-key" --kube-mode
```

## 🔧 명령행 옵션

| 옵션               | 단축 | 기본값             | 설명                     |
| ------------------ | ---- | ------------------ | ------------------------ |
| `--slack-webhook`  | `-s` | -                  | Slack webhook URL (필수) |
| `--google-api-key` | `-g` | -                  | Google API Key (필수)    |
| `--model-name`     | `-m` | `gemini-2.5-flash` | Gemini 모델명            |
| `--log-lines`      | `-l` | `100`              | 분석할 로그 라인 수      |
| `--kube-mode`      | `-k` | `false`            | 클러스터 내부 실행 모드  |
| `--kube-config`    | `-c` | `.kube/config`     | kubeconfig 파일 경로     |

## 🐳 Docker 실행

```bash
docker build -t kube-monitoring-ai .
docker run -e SLACK_WEBHOOK_URL="your-webhook" \
           -e GOOGLE_API_KEY="your-key" \
           -v ~/.kube:/root/.kube \
           kube-monitoring-ai
```

## 📊 Slack 알림 예시

### Pod Pending 알림

```
Pod Pending
Namespace: default
Pod: my-app-xyz123
Container: app
Reason: ImagePullBackOff

*장애 원인*
• 이미지 레지스트리 인증 실패
• 이미지 태그가 존재하지 않음

*해결 방안*
• kubectl get events -n default
• 이미지 태그 확인
• 레지스트리 인증 정보 점검
```

### Pod Failed 알림

```
Pod Failed
Namespace: default
Pod: my-app-xyz123
Container: app
Event: [이벤트 메시지]

*장애 원인*
• 애플리케이션 시작 실패
• 데이터베이스 연결 타임아웃

*해결 방안*
• 로그 확인: kubectl logs pod/my-app-xyz123
• 환경변수 점검
• 데이터베이스 연결 상태 확인
```

### 실제 예시

<img src="./example.png" title="Github_Logo"/>

## 🏗️ 아키텍처

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Kubernetes    │    │  Kube Driver    │    │   AI Driver     │
│   Informer      │───▶│   (Monitor)     │───▶│   (Gemini)      │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │                        │
                                ▼                        ▼
                       ┌─────────────────┐    ┌─────────────────┐
                       │  Slack Driver   │    │   Analysis      │
                       │   (Alert)       │◀───│   Results       │
                       └─────────────────┘    └─────────────────┘
```

## 🔍 모니터링 대상

### Pod 상태 감지

- **Pending**: 컨테이너가 시작되지 못하는 상태
- **Failed**: 컨테이너가 비정상 종료된 상태

### 중복 방지

- 5분 dedupe window로 동일한 장애의 중복 알림 방지
- Pod 삭제 시 dedupe 맵에서 자동 정리

## 🚨 장애 분석 프로세스

1. **Pod 상태 변경 감지**
2. **로그/이벤트 수집**
3. **Gemini AI 분석**
4. **Slack 알림 전송**

## 📝 개발 환경

- **Go**: 1.24.5+
- **Kubernetes**: 1.20+
- **Gemini API**: Google AI Studio API Key 필요

## 🤝 기여하기

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 라이선스

이 프로젝트는 MIT 라이선스 하에 배포됩니다.

## 🆘 문제 해결

### 일반적인 문제

1. **kubeconfig 인증 실패**

   ```bash
   kubectl cluster-info  # 클러스터 연결 확인
   ```

2. **Slack webhook 오류**

   - Webhook URL 형식 확인
   - Slack 앱 권한 확인

3. **Gemini API 오류**
   - API Key 유효성 확인
   - 할당량 확인

### 로그 확인

```bash
# 애플리케이션 로그
kubectl logs -f deployment/kube-monitoring-ai

# Pod 이벤트
kubectl get events --sort-by='.lastTimestamp'
```
