# macOS 전용 기능 가이드

GoMac은 Mac M2 실리콘과 macOS에 최적화된 다양한 기능을 제공합니다.

## 노치(Notch) 영역 활용

macOS에서 노치 영역은 시스템이 직접 제어하므로 앱이 점유할 수 없습니다. 하지만 GoMac은 **노치 주변 영역**을 효과적으로 활용합니다:

### 1. 메뉴바 위젯 (노치 옆)

메뉴바는 노치 바로 옆에 위치하여, GoMac 아이콘이 노치 근처에 표시됩니다.

```bash
# SwiftBar 설치
brew install swiftbar

# 메뉴바 플러그인 설치
./scripts/install-menubar.sh
```

**기능:**
- 🚀 GoMac 아이콘이 메뉴바에 표시
- 실시간 읽지 않은 이메일 수
- 오늘 예정된 이벤트 수
- 드롭다운 메뉴에서 모든 기능 접근

### 2. 배너 알림 (노치 아래 우측 상단)

macOS의 배너 알림은 화면 우측 상단(노치 바로 아래)에 표시됩니다.

```bash
# 기본 알림
gomac macos notify --title "GoMac" --message "작업 완료!"

# 배너 알림 (terminal-notifier가 설치된 경우 더 풍부한 기능)
gomac macos banner --title "일일 브리핑" --message "5개 이벤트, 3개 이메일"
```

**알림 종류:**
- 일일 브리핑 완료 알림
- 작업 완료 알림
- 리마인더 알림
- 에러 알림

### 3. 사운드와 함께하는 알림

```bash
# 다양한 시스템 사운드
gomac macos notify \
  --title "중요 알림" \
  --message "미팅이 10분 후 시작됩니다" \
  --sound "Ping"
```

**지원 사운드:**
- `Ping` - 기본 알림음
- `Glass` - 작업 완료
- `Hero` - 성공
- `Basso` - 경고/에러
- `Funk`, `Pop`, `Submarine` 등

## 네이티브 다이얼로그

macOS 네이티브 다이얼로그를 사용하여 사용자 입력을 받습니다.

### 확인 다이얼로그

```bash
gomac macos dialog \
  --title "확인" \
  --message "정말 삭제하시겠습니까?" \
  --type confirm
```

### 입력 다이얼로그

```bash
gomac macos dialog \
  --title "작업 추가" \
  --message "작업 이름을 입력하세요" \
  --type input \
  --default "새 작업"
```

### 경고 다이얼로그

```bash
gomac macos dialog \
  --title "경고" \
  --message "이 작업은 되돌릴 수 없습니다" \
  --type alert
```

## 자동화와 통합

### LaunchAgent로 예약 작업

매일 정해진 시간에 GoMac이 자동으로 실행됩니다:

```bash
./scripts/install-launchd.sh
```

설정 후:
- 매일 오전 8시 자동 브리핑
- macOS 알림으로 결과 전송
- 백그라운드 실행

### 메뉴바에서 빠른 실행

메뉴바 아이콘 클릭 → 원하는 작업 선택:
- 일일 브리핑
- 이메일 다이제스트
- 캘린더 조회
- Gmail 확인
- Drive 파일 보기

## terminal-notifier로 고급 알림

더 풍부한 알림 기능을 위해 terminal-notifier를 설치할 수 있습니다:

```bash
brew install terminal-notifier
```

설치 후 자동으로 감지되어 다음 기능이 추가됩니다:
- 알림 그룹화
- 액션 버튼
- 클릭 동작 설정
- 더 많은 커스터마이징

## Shortcuts와 통합

macOS Shortcuts 앱과 통합하여 Siri로 실행할 수 있습니다:

1. Shortcuts 앱 열기
2. 새로운 Shortcut 만들기
3. "Run Shell Script" 추가
4. 스크립트 입력:
   ```bash
   /usr/local/bin/gomac auto daily-briefing
   ```
5. Siri 명령 설정: "GoMac 브리핑"

이제 "Hey Siri, GoMac 브리핑"으로 실행 가능!

## Automator 워크플로우

Automator를 사용하여 더 복잡한 워크플로우를 만들 수 있습니다:

1. Automator 앱 열기
2. "Quick Action" 선택
3. "Run Shell Script" 추가
4. GoMac 명령어 입력
5. 저장 후 Finder 또는 다른 앱에서 실행

## 성능 최적화 팁

### Mac M2 실리콘 활용

GoMac은 ARM64 네이티브로 컴파일되어:
- 빠른 실행 속도
- 낮은 메모리 사용
- 긴 배터리 수명

### 백그라운드 실행

```bash
# 백그라운드에서 조용히 실행
gomac auto daily-briefing > /dev/null 2>&1 &
```

### 로그 관리

모든 자동화 작업은 로그를 저장합니다:
- 위치: `~/.gomac/logs/`
- 일일 로그 파일 자동 생성
- 오류 추적 가능

## 문제 해결

### 알림이 표시되지 않을 때

1. 시스템 환경설정 → 알림 → Terminal 확인
2. 알림 허용 확인
3. terminal-notifier 설치 확인

### 메뉴바 아이콘이 보이지 않을 때

1. SwiftBar/BitBar 실행 확인
2. 플러그인 폴더 확인: `~/Library/Application Support/SwiftBar/`
3. SwiftBar에서 "Refresh All" 클릭

### 권한 문제

```bash
# 스크립트 실행 권한 부여
chmod +x ~/.gomac/scripts/*.sh

# 플러그인 실행 권한
chmod +x ~/Library/Application\ Support/SwiftBar/gomac.5m.sh
```

## 추가 리소스

- SwiftBar: https://github.com/swiftbar/SwiftBar
- terminal-notifier: https://github.com/julienXX/terminal-notifier
- macOS Shortcuts: https://support.apple.com/guide/shortcuts-mac/
