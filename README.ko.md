<div align="center">

[🇨🇳 中文](README.md) | [🇬🇧 English](README.en.md) | [🇷🇺 Русский](README.ru.md) | [🇯🇵 日本語](README.ja.md) | **🇰🇷 한국어**

<img src="screenshots/ko/pojun-dashboard.png" width="720" alt="Pojun — 콘솔"/>

# Pojun — AI 기반 자율 침투 테스트 플랫폼

**한 줄의 목표부터 제출 가능한 취약성 보고서까지**

[![Release](https://img.shields.io/github/v/release/chu0119/Pojun?label=버전&color=red)](https://github.com/chu0119/Pojun/releases)
[![CI](https://img.shields.io/github.com/chu0119/Pojun/actions/workflows/ci.yml/badge.svg)](https://github.com/chu0119/Pojun/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-AGPL--3.0-blue)](LICENSE)
![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white)
![Platform](https://img.shields.io/badge/platform-Linux%20%7C%20macOS%20%7C%20Docker-lightgrey)
![Docker](https://img.shields.io/badge/Docker-ghcr.io-2496ED?logo=docker&logoColor=white)

**Go 모놀리식 백엔드** · **Next.js 임베디드 프론트엔드** · **PostgreSQL** · **멀티 에이전트 자율 실행** · **전체 에비던스 트레일**

</div>

---

## Pojun이란?

Pojun은 **AI 기반 자율 침투 테스트 플랫폼**으로, 목표 분해부터 익스플로잇, 제출 가능한 보고서까지 전체 라이프사이클을 관리합니다 — 승인된 범위 내에서, 완전한 증거와 함께, 정직한 종료 상태로.

| | 일반적인 접근 | Pojun |
|---|---|---|
| 작업 완료 | 모델 자가 평가 / 라운드 예산 소진 | 목표 + 수용 기준 + `goal_met` 게이트; 미달성 목표는 "미완료"로 기록 |
| 취약성 확인 | 스캐너 출력이 보고서로 바로 | 에비던스 등급 + 기계적 검증 + 대조적 자가 점검; critical/high는 재현 가능해야 함 |
| 보고 | 발견 항목을 Markdown에 연결 | Word 수준의 결과물: 목표 달성, 트래픽 에비던스, 재테스트 기록, 수정 로드맵 |
| 장기 작업 | 컨텍스트 초과 → 망각 | Index / Summary / Raw 3계층 컨텍스트 + 압축 + 가치 와치독 |
| 범위 제어 | 프롬프트에 "범위 외 금지" | 작업 범위 + 쓰기 되돌림 가드 + 네이티브 HTTP 하드 제약 |
| 출구 | 트래픽이 실제 어디로 나가는지 불명 | 작업별 출구 영수증: 역할, 캡처, 프록시 풀, UA |
| 비용 | 단일 채널이 제한까지 소진 | 멀티 채널 로테이션 + 서킷 브레이커 + 역할 라우팅 |

실 환경 검증 (Kali 배포, 실제 승인된 계약): 12개 작업, 56,000+ 도구 호출, **295개 확인된 취약성** (심각 28 / 높음 140), 2,752개 자산 노드 — 완전 무인.

---

## 빠른 시작

**Linux (Debian / Ubuntu / RHEL / Kali, root, 완전 자동화 대화형 설치):**

```bash
curl -fsSL https://github.com/chu0119/Pojun/releases/latest/download/install.sh | sudo bash
```

**macOS 13+ (Apple Silicon / Intel, 한 줄 명령, sudo 불필요):**

```bash
curl -fsSL https://github.com/chu0119/Pojun/releases/latest/download/install.sh | bash
```

**Windows / Docker (도구 체인이 이미지 내부, 호스트 제로 설치):**

```bash
git clone --depth 1 https://github.com/chu0119/Pojun.git pojun && cd pojun
cp .env.example .env
docker compose up -d
# → http://127.0.0.1:8787
```

**설치 후 (3분 설정):**

1. `http://127.0.0.1:8787` 열기 → 관리자 비밀번호 설정 (8자 이상)
2. "모델"에서 LLM 채널 구성 (≥2 채널 + 로테이션 권장)
3. "호스트 환경"에서 필요한 도구 설치
4. 새 작업을 생성하고 한 줄 목표 입력

---

## 인터페이스

> 모든 스크린샷은 `NEXT_PUBLIC_MOCK=1` **합성 데모 데이터**를 사용합니다.

| 대시보드 | 작업 목록 |
| :---: | :---: |
| ![Dashboard](screenshots/ko/pojun-dashboard.png) | ![Tasks](screenshots/ko/pojun-tasks.png) |

| 탐지 결과 | 설정 |
| :---: | :---: |
| ![Findings](screenshots/ko/pojun-findings.png) | ![Settings](screenshots/ko/pojun-settings.png) |

| 트래픽 | 로그 |
| :---: | :---: |
| ![Traffic](screenshots/ko/pojun-traffic.png) | ![Logs](screenshots/ko/pojun-logs.png) |

---

## 주요 기능

| # | 기능 | 요약 |
|---|---|---|
| 1 | 멀티 에이전트 자율 실행 | Planner가 인텐트 발행, worker가 CAS로 획득, main agent가 대화 관리 |
| 2 | 목표 게이트 | 각 목표에 검증 가능한 기준; 미달성 목표는 종료 차단 |
| 3 | 듀얼 그래프 아키텍처 | 전역 자산 그래프 × 작업별 탐색 그래프, 앵커로 연결 |
| 4 | 에비던스 등급 및 결정론적 회귀 | L1–L4 에비던스, 4-클래스 트래픽 바인딩, 재생 가능한 회귀 사양 |
| 5 | 컨텍스트 경제 | Index ≤3KB / Summary ≤12KB / Raw 온디맨드 |
| 6 | 비용 및 모델 거버넌스 | 멀티 채널 로테이션, 서킷 브레이커, 롤 라우팅, 예산 게이트 |
| 7 | 범위 및 출구 | 프로그램 프로파일 + 네이티브 HTTP 제약 + 작업별 출구 영수증 |
| 8 | 취약성 인텔리전스 | NVD/KEV/GHSA/PoC 타임 스트림, 심각 30분 고속 레인 |
| 9 | Red team 및 포스트 익스플로잇 | 콜백 리스너, 네이티브 C2 + Payload Lab, 92 도구 |
| 10 | 품질 엔지니어링 | 20 평가 시나리오, A/B 비교, OpenTelemetry, 활동 재생 |
| 11 | 전달 | Word / Markdown / 취약성별 docx |
| 12 | 멀티 어택 서페이스 | 미니프로그램, APK, 소스 코드, AI/LLM, 클라우드/K8s, AD, 무선 |
| 13 | 출구 인프라 | 프록시 풀, Clash 구독, SSH 피벗, C2 (3형태) |
| 14 | 스케줄링 레질리언스 | 피크밸리 자동 일시중지, 크래시 복구, 타임아웃 재시작 |
| 15 | i18n | 중국어, 영어, 러시아어, 일본어, 한국어; 설치 시 선택, 업데이트 후에도 유지 |

---

## 아키텍처

**Go 모놀리식 백엔드** (`cmd/pojun`): HTTP 서버 + 엔진 스케줄러 + MITM 프록시 + 도구 실행.
**Next.js 프론트엔드** (`web/`): 정적 내보내기, `go:embed`로 임베드.
**PostgreSQL**: 유일한 영속 저장소; 듀얼 그래프 (자산 × 탐색).

---

## 보안 및 컴플라이언스

**이 도구는 개인 학습, 코드 연구, 로컬 기술 검증만을 위한 것입니다.**
온라인 시스템이나 웹사이트를 테스트하는 데 사용해서는 안 됩니다. 허용: 소스 코드 읽기,
격리된 로컬 환경에서의 검증. 금지: 온라인 시스템에 대한 스캔/조사/익스플로잇(승인 여부와
무관), 실제 침투 계약, 프로덕션 사용, 무단 접근, 데이터 도난.

사용자는 관할 지역의 모든 관련 법률 및 규정을 준수해야 합니다.
**이 도구의 사용으로 발생하는 모든 법적 책임은 전적으로 사용자에게 있습니다.**

---

## 라이선스

**AGPL-3.0** — 파생 저작물(네트워크 서비스 포함)은 동일하게 오픈소스화되어야 합니다.
전체 조건은 [LICENSE](LICENSE)를 참조하세요.

---

<div align="center">

**Pojun** — 방어선의 균열을 찾고, 그것을 증명하십시오.

</div>
