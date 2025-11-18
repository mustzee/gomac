# GoMac 🚀

**Mac M2 실리콘 전용 생산성 자동화 도구**

GoMac은 Mac M2 실리콘의 성능을 최대한 활용하도록 설계된 Go 기반 CLI 도구입니다. Google 서비스와 최신 AI를 통합하여 일상 업무를 자동화합니다.

## 빠른 시작

```bash
# 1. 빌드 및 설치
make build && make install

# 2. 설정
gomac config init

# 3. Google 인증
gomac config auth-google

# 4. 사용 시작!
gomac auto daily-briefing
```

## 핵심 기능

### 🎯 일일 생산성 자동화
- 매일 아침 일정 + 이메일 요약
- AI가 분석한 일정 최적화 제안
- 중요 이메일 자동 분류

### 🤖 AI 어시스턴트
- 이메일 자동 작성 및 답장
- 문서 요약 및 분석
- 회의 내용 정리

### 📅 스마트 스케줄링
- 최적의 미팅 시간 자동 추천
- 일정 충돌 방지
- 여유 시간 자동 찾기

## 주요 명령어

```bash
# 일일 브리핑
gomac auto daily-briefing

# 이메일 다이제스트
gomac auto email-digest --hours 24

# 스마트 스케줄링
gomac auto smart-schedule --task "보고서 작성" --duration 60

# 일정 조회
gomac google calendar list

# 이메일 검색
gomac google gmail list --query "is:unread"

# AI 요약
gomac ai summarize --file document.txt
```

## 자동 실행 설정

매일 아침 자동으로 브리핑 받기:

```bash
./scripts/install-launchd.sh
```

## 설정 가이드

### Google API 설정

1. [Google Cloud Console](https://console.cloud.google.com/) 접속
2. Calendar, Gmail, Drive API 활성화
3. OAuth 인증 정보 생성
4. `credentials.json`을 `~/.gomac/`에 저장

### AI API 설정

```bash
# Claude (추천)
gomac config set --key claude-api-key --value YOUR_KEY

# 또는 OpenAI
gomac config set --key openai-api-key --value YOUR_KEY
```

## 실전 활용 예시

### 아침 루틴
```bash
gomac auto daily-briefing
```
→ 오늘 일정, 읽지 않은 이메일, AI 분석 한 번에!

### 주간 이메일 정리
```bash
gomac auto email-digest --hours 168
```
→ 한 주간의 이메일을 AI가 주제별로 정리

### 미팅 시간 찾기
```bash
gomac auto smart-schedule --task "1:1 미팅" --duration 30
```
→ AI가 최적의 시간대 추천

## 시스템 요구사항

- Mac M2 (Apple Silicon)
- macOS 12.0+
- Go 1.22+

## Mac M2 최적화

- ARM64 네이티브 컴파일
- 저전력 고성능 설계
- macOS 시스템 통합

## 도움말

```bash
# 전체 명령어 보기
gomac --help

# 서브 명령어 도움말
gomac google --help
gomac ai --help
gomac auto --help
```

## 문제 해결

### Google 인증 오류
```bash
# 토큰 재생성
rm ~/.gomac/token.json
gomac config auth-google
```

### API 키 확인
```bash
gomac config show
```

## 라이선스

MIT License

---

**Mac M2 Silicon을 위해 특별히 제작되었습니다** 🚀
