# GoMac 🚀

**Mac M2 실리콘 환경에 최적화된 Go 기반 생산성 자동화 도구**

GoMac은 Mac M2 실리콘에서 최고의 성능을 발휘하도록 설계된 생산성 자동화 CLI 도구입니다. Google 서비스(Calendar, Gmail, Drive)와 AI API(Claude, OpenAI)를 통합하여 일상적인 업무를 자동화합니다.

## ✨ 주요 기능

### 🤖 AI 통합
- **Claude, OpenAI, Gemini Pro 지원**: 최신 AI 모델을 활용한 자동화
- **스마트 요약**: 문서, 이메일 자동 요약
- **이메일 어시스턴트**: AI 기반 이메일 작성 및 답장
- **일정 분석**: AI가 분석한 일정 최적화 제안

### 📅 Google 서비스 연동
- **Google Calendar**: 일정 조회, 생성, 스마트 스케줄링
- **Gmail**: 이메일 조회, 검색, AI 기반 다이제스트
- **Google Drive**: 파일 관리, 문서 자동 처리

### ⚡ 자동화 워크플로우
- **일일 브리핑**: 매일 아침 일정과 이메일 요약
- **이메일 다이제스트**: AI가 정리한 이메일 요약
- **스마트 스케줄링**: 최적의 시간대 자동 추천
- **문서 처리**: Drive 문서 자동 분석 및 요약

### 🍎 Mac M2 최적화
- ARM64 네이티브 빌드
- 최적화된 메모리 사용
- macOS 시스템 통합 (LaunchAgent, Notifications)
- **메뉴바 위젯**: 노치 근처 메뉴바에 GoMac 통합
- **네이티브 알림**: 화면 우측 상단 배너 알림
- **다이얼로그**: macOS 네이티브 다이얼로그 지원

## 📦 설치

### 필수 요구사항
- Mac M2 (Apple Silicon)
- Go 1.22 이상
- macOS 12.0 이상

### 빌드 및 설치

```bash
# 저장소 클론
git clone https://github.com/mustzee/gomac.git
cd gomac

# 의존성 다운로드
make deps

# Mac M2용 빌드
make build

# 시스템에 설치
make install
```

## 🔧 설정

### 1. Google OAuth 설정

1. [Google Cloud Console](https://console.cloud.google.com/)에 접속
2. 새 프로젝트 생성 또는 기존 프로젝트 선택
3. 다음 API 활성화:
   - Google Calendar API
   - Gmail API
   - Google Drive API
4. OAuth 2.0 인증 정보 생성
5. `credentials.json` 다운로드하여 `~/.gomac/` 디렉토리에 저장

### 2. AI API 키 설정

```bash
# 설정 초기화
gomac config init

# Claude API 키 설정
gomac config set --key claude-api-key --value sk-ant-your-key

# OpenAI API 키 설정
gomac config set --key openai-api-key --value sk-your-key

# 기본 AI 제공자 설정
gomac config set --key default-ai-provider --value claude
```

### 3. Google 인증

```bash
gomac config auth-google
```

브라우저가 열리면 Google 계정으로 로그인하고 권한을 승인합니다.

## 🚀 사용법

### Google Calendar

```bash
# 다가오는 일정 조회
gomac google calendar list

# 일정 생성
gomac google calendar create \
  --summary "팀 미팅" \
  --start "2024-01-15T14:00:00+09:00" \
  --end "2024-01-15T15:00:00+09:00" \
  --description "주간 팀 미팅"
```

### Gmail

```bash
# 최근 메일 조회
gomac google gmail list --max 10

# 읽지 않은 메일 검색
gomac google gmail list --query "is:unread" --max 5

# 특정 발신자 메일 검색
gomac google gmail list --query "from:example@gmail.com"
```

### Google Drive

```bash
# 파일 목록 조회
gomac google drive list --max 10

# 파일 검색
gomac google drive search --query "보고서"
```

### AI 기능

```bash
# 텍스트 요약
gomac ai summarize --input "긴 텍스트..."

# 파일 요약
gomac ai summarize --file document.txt

# 콘텐츠 생성
gomac ai generate --prompt "블로그 포스트 아이디어 10개"

# 이메일 초안 작성
gomac ai email-assist --action draft \
  --subject "프로젝트 업데이트" \
  --context "주간 진행 상황 공유"

# 이메일 답장 작성
gomac ai email-assist --action reply \
  --original "원본 이메일 내용" \
  --tone professional
```

### 자동화 워크플로우

```bash
# 일일 브리핑 (macOS 알림 포함)
gomac auto daily-briefing

# 이메일 다이제스트 (지난 24시간)
gomac auto email-digest --hours 24

# 스마트 스케줄링
gomac auto smart-schedule --task "보고서 작성" --duration 120

# 문서 처리
gomac auto process-docs --query "2024 분기"
```

### macOS 통합 기능

```bash
# 알림 보내기
gomac macos notify --title "작업 완료" --message "보고서가 완성되었습니다!"

# 배너 알림 (노치 근처 우측 상단)
gomac macos banner --title "GoMac" --message "일일 브리핑 준비 완료"

# 다이얼로그 표시
gomac macos dialog --title "확인" --message "계속하시겠습니까?" --type confirm

# 입력 다이얼로그
gomac macos dialog --title "입력" --message "작업 이름을 입력하세요" --type input

# 메뉴바 플러그인 생성
gomac macos menubar-plugin
```

## 🤖 자동화 스크립트

### LaunchAgent로 매일 자동 실행

```bash
# LaunchAgent 설치 (매일 오전 8시 자동 실행)
./scripts/install-launchd.sh

# 메뉴바 위젯 설치 (SwiftBar/BitBar 필요)
./scripts/install-menubar.sh

# 알림 시스템 설정
./scripts/setup-notifications.sh
```

### 수동 스크립트 실행

```bash
# 일일 브리핑
./scripts/daily-briefing.sh

# 이메일 다이제스트
./scripts/email-digest.sh 24
```

## 🎯 메뉴바 통합 (노치 근처 활용)

GoMac은 **메뉴바 위젯**으로 맥 노치 바로 옆에 표시됩니다!

### 설치 방법

1. **SwiftBar 설치** (권장):
```bash
brew install swiftbar
```

2. **GoMac 메뉴바 플러그인 설치**:
```bash
./scripts/install-menubar.sh
```

3. 메뉴바에서 🚀 GoMac 아이콘 클릭!

### 메뉴바 기능
- 실시간 읽지 않은 이메일 수
- 오늘 일정 개수
- 원클릭 자동화 실행
- AI 기능 바로 접근
- Google 서비스 빠른 조회

배너 알림은 **노치 바로 아래 우측 상단**에 표시되어 시선을 끕니다!

## 📊 사용 예제

### 아침 루틴 자동화

```bash
#!/bin/bash
# morning-routine.sh

echo "=== 아침 루틴 시작 ==="

# 1. 일일 브리핑
gomac auto daily-briefing

# 2. 읽지 않은 중요 메일 확인
gomac google gmail list --query "is:unread is:important" --max 5

# 3. 오늘 일정
gomac google calendar list --max 10

echo "=== 아침 루틴 완료 ==="
```

### 주간 리포트 자동화

```bash
#!/bin/bash
# weekly-report.sh

# 지난 주 이메일 다이제스트
gomac auto email-digest --hours 168

# 지난 주 문서 처리
gomac auto process-docs --query "주간 보고"
```

## 🛠 개발

### 프로젝트 구조

```
gomac/
├── cmd/
│   └── gomac/          # 메인 엔트리포인트
├── internal/
│   ├── ai/             # AI 클라이언트 (Claude, OpenAI)
│   ├── automation/     # 자동화 워크플로우
│   ├── cli/            # CLI 커맨드
│   ├── config/         # 설정 관리
│   └── google/         # Google API 클라이언트
├── scripts/            # 자동화 스크립트
├── Makefile           # 빌드 설정
└── go.mod             # Go 모듈
```

### 빌드 명령어

```bash
# 개발 모드 실행
make run

# 테스트
make test

# 빌드
make build

# 클린
make clean

# 의존성 업데이트
make deps
```

## 🔐 보안

- API 키와 인증 토큰은 `~/.gomac/` 디렉토리에 안전하게 저장됩니다
- 모든 설정 파일은 `0600` 권한으로 생성됩니다
- Google OAuth는 표준 OAuth 2.0 플로우를 사용합니다
- `.gitignore`에 민감한 파일들이 포함되어 있습니다

## 📝 라이선스

MIT License

## 🤝 기여

기여를 환영합니다! Pull Request를 자유롭게 제출해주세요.

## 📧 문의

문제가 발생하거나 제안사항이 있으시면 Issue를 생성해주세요.

## 🙏 감사의 말

- [Anthropic](https://anthropic.com) - Claude API
- [OpenAI](https://openai.com) - OpenAI API
- [Google](https://developers.google.com) - Google APIs
- [Cobra](https://github.com/spf13/cobra) - CLI 프레임워크

---

**Made with ❤️ for Mac M2 Silicon**
