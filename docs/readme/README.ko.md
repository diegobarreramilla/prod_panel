# ProdPanel

[Español](../../README.md) · [English](README.en.md) · [Português](README.pt.md) · [中文](README.zh.md) · [हिन्दी](README.hi.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · **한국어**

개발자로서의 활동을 바탕화면 위에. 작업 시간, 커밋, 풀 리퀘스트, 최근 저장소를
보여 주는 Linux와 Windows용 차분한 패널입니다.

<p>
  <img src="../img/dark.png" width="760" alt="어두운 테마와 예시 데이터가 있는 타일 패널">
</p>
<p>
  <img src="../img/settings.png" width="760" alt="미리 보기가 있는 설정 창">
</p>

- **가벼움:** 두 프로세스를 합쳐 약 45 MB, 쉬는 동안 CPU 사용량은 거의 0.
- **최신 상태:** 로컬 작업은 즉시, GitHub는 2분마다 반영.
- **비공개:** 작업 시간은 내 컴퓨터에, 토큰은 시스템 키링에 저장.
- **내 마음대로:** 모양, 테마, 색, 크기, 섹션을 즉시 미리 보며 조정.
- **내 언어로:** 스페인어, 영어, 포르투갈어, 중국어, 힌디어, 프랑스어, 독일어, 러시아어, 일본어, 한국어.

## 설치

| 시스템 | 패키지 |
|---|---|
| Debian 13, Ubuntu 26.04 및 파생 배포판 | `.deb` |
| Fedora | `.rpm` |
| 그 밖의 모든 Linux | AppImage: 실행 권한을 주고 열기 |
| Windows 10 및 11 | `ProdPanel-Setup.exe` |
| Arch 및 파생 배포판 | 소스에서, 아래 참고 |

정식 버전이 나오기 전까지는 GitHub의 Actions 탭 “Artifacts”에서 패키지를
내려받거나 `make deb`, `make rpm`, `make appimage`로 만들 수 있습니다(Docker 필요).
패키지로 설치하면 로그인할 때 패널이 자동으로 열리며, 설정 → 시스템에서 끌 수 있습니다.

### 소스에서 (Arch, CachyOS, EndeavourOS…)

```sh
sudo pacman -S --needed go cmake gcc qt6-declarative qt6-wayland layer-shell-qt kwindowsystem
make install
systemctl --user daemon-reload
systemctl --user enable --now prodpanel prodpanel-ui
~/.local/bin/prodpanel login      # GitHub 연결
```

업데이트: `make install && systemctl --user restart prodpanel prodpanel-ui`

가짜 데이터로 먼저 보기: `make demo`. 제거: `make uninstall`

### GitHub 연결

패널의 알림을 클릭하거나 `prodpanel login`을 실행하면 코드가 표시됩니다.
github.com/login/device에서 입력하면 끝이며, 토큰을 만들 필요가 없습니다. 기본적으로
공개 활동용 `read:user`만 요청합니다. 비공개 저장소(설정 → 추적 또는
`prodpanel login --private`)에 대해 GitHub는 `repo`만 제공하는데, 이 권한은
**쓰기도 허용합니다**. ProdPanel은 절대 쓰지 않습니다. `gh`로 이미 로그인했다면 아무것도
필요 없으며, `prodpanel login --token`은 직접 만든 토큰을 받습니다.

### 보는 법

각 타일은 한 가지만 보여 주고, 포인터를 올리면 자세한 내용이 나타납니다:

- **작업 시간:** 링은 하루 목표입니다.
- **수치:** 최대 네 개까지 고를 수 있습니다.
- **기여:** GitHub 기여 달력.
- **할 일:** 내가 처리해야 할 것을 급한 순서로: CI가 깨진 내 PR, 나를 기다리는
  리뷰, 아직 푸시하지 않은 작업, 나머지 내 PR.
- **저장소:** 가장 최근 것.
- **할 일:** 우선순위와 마감 순으로 정리됩니다. 원을 누르면 줄이 그어지고,
  더블 클릭으로 편집하며, 휠로 나머지를 보고, 제목으로 오늘·이번 주·이번 달을 거릅니다.
  터미널에서도: `prodpanel task add "은행에 전화" -p high -d tomorrow`.

거의 모든 항목을 클릭 한 번으로 브라우저에서 열 수 있습니다.

### 설정

패널을 오른쪽 클릭하거나, 포인터를 올리면 나타나는 아이콘을 누르거나,
애플리케이션 메뉴에서 “ProdPanel”을 찾으세요.

## 데스크톱 환경

| | 상태 |
|---|---|
| KDE Plasma 6 (Wayland) | 테스트됨 |
| Hyprland, Sway, Niri, X11 | 동작할 것으로 예상; 테스트 안 됨 |
| GNOME (Wayland) | 일반 창: 배경에 고정할 수 없음 |
| macOS, Windows | 계획 중: [남은 작업](../DISTRIBUCION.md#windows-y-macos) |

## 작업 시간 측정 방식

추정치입니다. 저장소에서 파일을 저장한 것, git 사용, VS Code 활동을 셉니다.
10분 미만 간격의 신호는 하나의 작업 구간으로 묶이고, 그보다 긴 휴식은 더하지
않으며, 두 프로젝트를 동시에 작업해도 두 번 세지 않습니다. 아무것도 바꾸지 않고
코드만 읽으면 기록되지 않을 수 있고, 저장소에 쓰는 프로그램은 시간을 더할 수 있습니다.

## 더 보기

나머지 문서는 스페인어로 되어 있습니다.

[설정](../CONFIGURACION.md) · [아키텍처](../ARQUITECTURA.md) · [언어와 타일 추가](../EXTENDER.md) · [계획과 단계](../PLAN.md) · [배포](../DISTRIBUCION.md) · [설치 계획](../PLAN_INSTALACION.md) · [연동](../INTEGRACIONES.md) · [브랜치와 PR](../CONTRIBUIR.md) · MIT 라이선스
