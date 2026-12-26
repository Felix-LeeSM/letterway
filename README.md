---
type: Project
title: Hey Agent
description: 일본어와 영어로 천천히 편지를 주고받는 초대 전용 AI 펜팔 프로젝트.
tags: [heyagent]
---

# Hey Agent

**일본어·영어 비동기 AI 펜팔 앱** (`heyagent.makana.cc`) · 초대 전용(약 5명 POC)

“오늘은 어땠어?” 일본어나 영어로 AI 펜팔에게 말을 건네면 시간이 지나 편지로 답장이 옵니다. 대화를 이어 가며 자연스러운 표현을 배웁니다.

> **Go 단일 바이너리 (`cmd/heyagent`)** · **SvelteKit 정적 빌드 (`web/`)** · **PostgreSQL** · **OCI Object Storage** · **Gemini Flex**

[개요](#overview) · [아키텍처](#architecture) · [핵심 불변식](#principles) · [저장소 구조](#layout) · [로컬 검증](#verification) · [개발 서버](#development) · [문서 목차](#docs)

---

## 프로젝트 개요 <a id="overview"></a>

초대·복구 링크와 패스키(Passkey), 일본어·영어 펜팔 16명(JP 8 · EN 8), 우편함, 비공개 사진 첨부와 표현 노트, 프로필·알림, 관리자 비용 감사와 작업 제어를 구현했습니다. 답장 생성과 배달은 HTTP 요청과 분리된 별도 워커로 처리하며, 새 DB에서는 유료 호출이 정지된 상태로 시작합니다.

| 영역 | 구성 |
| --- | --- |
| 인증 | 1회용 초대·복구 링크(`#code=…`)와 WebAuthn 패스키 |
| 펜팔 로스터 | 일본어 8명 · 영어 8명 정적 YAML 캐릭터 시트 (`personas/`) |
| 비동기 편지 | 작성 → 예산 예약 → 답장 생성 → 배달 시각 공개를 별도 워커로 분리 |
| 학습 보조 | 편지 내 표현 노트, 사용자 프로필·알림, 비공개 사진 첨부(권한 확인 프록시) |
| 운영 화면 | 데스크톱 관리자 대시보드(`/admin`)와 독립 월드 뷰(`/admin/world`) |

실제 사진 제작, 유료 모델 비교, 운영 환경 검증은 [출시 전 확인 사항](docs/plans/heyagent/ops-and-dod.md#open-questions)에 따라 진행합니다. 이 공개 저장소에서 컨테이너 이미지를 발행해도 서비스는 자동 배포되지 않습니다.

---

## 아키텍처 <a id="architecture"></a>

Go 단일 바이너리(`cmd/heyagent`)가 HTTP API와 정적 SvelteKit 빌드를 함께 제공하고, 답장·배달·월드 워커를 실행합니다. 별도 프론트엔드 서버는 두지 않습니다.

```mermaid
flowchart LR
  Browser["Browser (SvelteKit SPA)"] --> Traefik["Traefik (TLS)"]
  Traefik --> Server["cmd/heyagent (ClusterIP :8080)"]
  Server --> Postgres["PostgreSQL (State & Ledger)"]
  Server --> OCI["OCI Object Storage (Private Photos)"]
  Server --> Gemini["Gemini Flex API (Paid Only)"]
  Alloy["Alloy (Metrics & Logs)"] -->|"scrape /metrics & logs"| Server
```

### 프론트엔드 5계층 (`web/`)

단방향 의존성 규칙과 `shadcn-svelte` Cool Sage 디자인 토큰을 [프론트엔드 아키텍처 문서](docs/architecture/web-architecture.md#layers)에 정의합니다.

| 계층 | 경로 | 역할 |
| --- | --- | --- |
| L0 Pure Domain | `web/src/lib/domain/` | 순수 타입·필터·날짜·타임라인 계산 (I/O 및 프레임워크 비의존) |
| L1 Platform & UI Util | `web/src/lib/platform/`, `web/src/lib/ui/` | HTTP·도메인별 `apiClient`, 패스키, 초안 저장소, 이미지 리사이즈, `cn`·모션·토스트 유틸리티 |
| L2 UI Primitives | `web/src/lib/components/ui/` | 도메인 비의존 `shadcn-svelte` 프리미티브와 Cool Sage 시맨틱 토큰 |
| L3 State | `web/src/lib/state/` | Svelte 5 Runes 상태 컨트롤러와 플랫폼 경계 호출 조정 |
| L4 Screens & Routes | `web/src/lib/screens/`, `web/src/routes/` | 단일 책임 화면 구성과 SvelteKit 라우트 진입점 |

### 백엔드 패키지 경계 (`internal/`)

순수 도메인 로직(`pure-core`)과 DB·외부 API·HTTP 경계(`shell`)를 패키지 단위로 분리합니다. 자세한 지도와 데이터 흐름은 [백엔드 아키텍처](docs/architecture/backend-architecture.md), [아키텍처·배달·예산 문서](docs/plans/heyagent/architecture.md#package-map), [내부 패키지 안내](internal/AGENTS.md)를 참고하세요.

| 구분 | 패키지 | 책임 |
| --- | --- | --- |
| Pure Core | `internal/{auth,budget,letters,memory,persona,photos,world}` | 토큰 정책, 예산 산식, 편지·기억 검증, 캐릭터 시트, 월드 슬롯 계산 |
| Data & Storage | `internal/db`, `internal/*/store`, `internal/photos/objectstore` | 스키마 마이그레이션, 트랜잭션, `app_settings` 잠금, 비공개 객체 저장소 |
| External AI | `internal/genai/gemini` | 예산 예약이 완료된 요청에만 호출하는 제한된 Gemini Flex 클라이언트 |
| Transport | `internal/httpapi` | HTTP 라우트, 세션 쿠키, Origin 검사, 권한 확인 사진 프록시 |
| Entrypoint | `cmd/heyagent`, `cmd/doclint` | 서버·워커·마이그레이션·부트스트랩 CLI와 OKF 문서 린터 |

---

## 핵심 불변식 <a id="principles"></a>

| 불변식 | 규칙 | 근거 문서 |
| --- | --- | --- |
| 프라이버시 | 로그·메트릭·오류 응답·저장소에 이름, 핸들, 초대·복구 코드, 편지, 노트, 기억, 사진 키, 이미지를 남기지 않음 | [프라이버시 경계](docs/plans/heyagent/goals-and-scope.md#privacy-boundaries) |
| AI 정체성 고지 | 가입·랜딩 화면에 AI 펜팔임을 명시하고, 일반 화면에는 모델명·저장소 세부·원시 오류 코드를 노출하지 않음 | [제품·UI 경계](docs/plans/heyagent.md#product-ui) |
| 유료 호출 예산 | 모든 답장·월드 호출은 유료 Gemini Flex만 사용하며 호출 전에 예산 예약을 커밋함 | [예산 원장](docs/plans/heyagent/architecture.md#budget-and-cost) |
| 리스 펜싱 | 워커 쓰기는 `lease_generation`으로 펜싱하고 답장·노트·기억은 배달 시점에 원자적으로 공개함 | [재시도와 복구](docs/plans/heyagent/architecture.md#retry-and-recovery) |
| 비공개 사진 인가 | 브라우저는 공개·presigned URL이 아닌 인가 검사 프록시 엔드포인트로만 사진 바이트를 받음 | [사진 프록시](docs/plans/heyagent/architecture.md#photo-proxy) |
| 관리자·월드 격리 | 관리자 화면은 편지·노트·기억·첨부 사진 본문을 제외하고, 월드 엔진은 비공개 테이블을 읽지 않음 | [운영 대시보드 설계](docs/plans/heyagent/admin-and-world-ui.md#admin-and-world-ui) |
| 배포 경계 | `heyagent` Service는 `ClusterIP` `:8080` 내부 노출을 유지하고, 클러스터 매니페스트·시크릿은 비공개 운영 저장소에서 관리함 | [CI/CD 계획](docs/plans/heyagent/ci-cd.md#rollout) |

---

## 저장소 구조 <a id="layout"></a>

```text
heyagent/
├── cmd/
│   ├── heyagent/           # Go 서버·워커·마이그레이션·부트스트랩 CLI
│   └── doclint/            # OKF v0.3 문서·앵커·크기 검증기
├── internal/               # Go pure-core 도메인, store, 외부 클라이언트, httpapi
├── personas/               # 일본어 8명·영어 8명 정적 캐릭터 YAML 시트
├── web/                    # SvelteKit 정적 프론트엔드 및 shadcn-svelte 프리미티브
├── scripts/ci/             # 로컬·CI 공용 검증 스크립트
├── tests/                  # Playwright 브라우저 레이아웃·시각 검증
└── docs/                   # 아키텍처, 테스트 원칙, POC 계획·운영 문서
```

---

## 로컬 검증 <a id="verification"></a>

Docker, Python 3, `jq`, `mise`를 준비합니다. 아래 검사는 임시 PostgreSQL과 합성 데이터로 실행되며 외부 API 키가 필요 없습니다.

```bash
mise install
mise exec -- scripts/ci/all.sh
```

브라우저 검사는 위 명령으로 웹 빌드를 만든 뒤 실행합니다. Python Playwright와 Chromium이 필요하며, 로컬 Chrome을 쓰려면 `PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH`에 실행 파일의 절대 경로를 지정합니다. `5173`과 `8080` 포트가 비어 있어야 합니다.

```bash
python3 tests/browser_layout_test.py
mise exec -- scripts/ci/passkey-smoke.sh
```

두 번째 명령은 임시 DB와 가상 인증기를 사용해 두 계정의 가입, 복구 기기 등록, 발신과 계정 격리를 확인합니다. 종료하면 임시 DB가 삭제됩니다. 실제 답장 품질이나 운영 로그 수집은 이 검사에 포함되지 않습니다.

---

## 개발 서버 <a id="development"></a>

1. 별도의 개발용 PostgreSQL을 준비하고 API 터미널에만 `HEYAGENT_DATABASE_URL`과 `HEYAGENT_LOCAL_AUTH=1`을 설정합니다. `mise exec -- go run ./cmd/heyagent migrate`로 스키마를 적용합니다.
2. 첫 관리자 등록에는 [인증 서버 안내](docs/plans/heyagent/goals-and-scope.md#goals)에 따라 임시로 `HEYAGENT_BOOTSTRAP_CODE`를 설정하고 `mise exec -- go run ./cmd/heyagent bootstrap`을 한 번 실행합니다. 실행 후 환경에서 코드를 지웁니다.
3. `mise run api`와 `mise run web`을 별도 터미널에서 실행합니다. 개발 UI는 `http://localhost:5173`을 사용합니다. 가입 링크는 주소 끝에 `#code=…`를 붙입니다. 코드를 이슈나 로그에 남기지 마세요.
4. 기본 설정에서는 텍스트 편지를 저장할 수 있습니다. 사진은 비공개 객체 저장소 구성이 필요하며 자동 답장에는 유료 프로젝트 설정, 모델 단가 검증과 관리자 예산 승인이 필요합니다. [배포 전 검증](docs/plans/heyagent/ci-cd.md#checks)을 참고하세요.

---

## 문서 목차 <a id="docs"></a>

모든 변경은 [이슈별 worktree와 독립 리뷰](docs/architecture/agent-workflow.md#worktrees)를 거쳐 PR로 병합합니다.

| 문서 | 내용 |
| --- | --- |
| [전체 문서 목차](index.md) | 저장소 가이드와 하위 문서 진입점 |
| [에이전트 가이드](AGENTS.md) | 디렉터리 원칙, 프라이버시·비용 규칙, 개발 기준 |
| [POC 계획](docs/plans/heyagent.md) | 확정 결정 요약과 하위 계획 목차 |
| [프론트엔드 아키텍처](docs/architecture/web-architecture.md) | 5계층 단방향 구조, 계산 소유권, 디자인 시스템 |
| [백엔드 아키텍처](docs/architecture/backend-architecture.md) | Go 4계층 위계, 트랜잭션·리스 펜싱, 오류·프라이버시 격리 |
| [테스트 원칙](docs/architecture/testing.md) | 계약 기반 테스트, 격리, 결정론, 린트 강제 |
| [워크플로·리뷰 게이트](docs/architecture/agent-workflow.md) | 이슈/PR 라벨, OKF 형식, `path#anchor` 규칙 |
| [운영·완료 조건](docs/plans/heyagent/ops-and-dod.md) | 장애 대응, DoD, 릴리스 이미지 대조 |
