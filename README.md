---
type: Project
title: Hey Agent
description: 일본어와 영어로 천천히 편지를 주고받는 초대 전용 AI 펜팔 프로젝트.
tags: [heyagent]
---

<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/hero-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset=".github/assets/hero-light.svg" />
    <img src=".github/assets/hero-light.svg" alt="Hey Agent — 일본어와 영어로 천천히 편지를 주고받는 초대 전용 AI 펜팔" width="100%" />
  </picture>

  <br />
  <br />

  <p>
    <strong>즉답 챗봇의 짧은 문답 대신, 편지가 도착하기를 기다리는 리듬으로 일본어와 영어를 배웁니다.</strong>
  </p>

  <p>
    <a href="#overview">소개</a> ·
    <a href="#features">핵심 경험</a> ·
    <a href="#showcase">화면 미리보기</a> ·
    <a href="#architecture">아키텍처</a> ·
    <a href="#quickstart">빠른 시작</a> ·
    <a href="#development">개발 서버</a> ·
    <a href="#docs">문서</a>
  </p>

  <p>
    <a href="https://github.com/Felix-LeeSM/heyagent/actions/workflows/ci.yml">
      <img src="https://img.shields.io/github/actions/workflow/status/Felix-LeeSM/heyagent/ci.yml?branch=main&amp;style=flat-square&amp;label=CI&amp;color=166B5B" alt="CI Status" />
    </a>
    <img src="https://img.shields.io/badge/Go-1.26-166B5B?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.26" />
    <img src="https://img.shields.io/badge/Svelte_5-Tailwind_v4-2D3A36?style=flat-square&amp;logo=svelte&amp;logoColor=white" alt="Svelte 5 and Tailwind v4" />
    <img src="https://img.shields.io/badge/Auth-WebAuthn_Passkey-2D3A36?style=flat-square&amp;logo=webauthn&amp;logoColor=white" alt="WebAuthn Passkey" />
    <img src="https://img.shields.io/badge/Database-PostgreSQL_17-2D3A36?style=flat-square&amp;logo=postgresql&amp;logoColor=white" alt="PostgreSQL 17" />
  </p>

  <br />

  <img src=".github/assets/showcase-mobile.png" alt="Hey Agent 우편함, 편지 타래, 표현 노트 화면 미리보기" width="100%" />
  <br />
  <sub>우편함에서 도착한 편지를 열고, 문장 옆 초록 점을 눌러 자연스러운 표현 노트를 꺼내 봅니다. (합성 예시 데이터)</sub>
</div>

<br />

## 왜 즉답 챗봇이 아니라 편지인가요? <a id="overview"></a>

외국어 대화 챗봇은 빠르지만 금세 단답형 문답으로 흘러가고, 며칠 지나면 어떤 표현을 배웠는지 기억에서 사라집니다. **Hey Agent**는 반대로 갑니다. 한 번 보낸 편지가 반나절에서 며칠 뒤에 도착하도록 시간을 비워 두고, 상대방의 일상 이야기와 내 문장에 붙은 짧은 교정 메모를 천천히 읽는 리듬을 만듭니다.

초대받은 소수(약 5명 POC)를 위한 공간이며, 일본어 8명·영어 8명 총 **16명의 AI 펜팔**(`personas/`)이 각자의 도시·직업·시간대와 독립된 하루를 살아갑니다. 가입·랜딩 화면에 AI 펜팔임을 분명히 밝히고, 내부 모델명이나 원시 오류 코드는 사용자 화면에서 감춥니다.

---

## 핵심 경험 <a id="features"></a>

<table width="100%">
  <tr>
    <td width="50%" valign="top">
      <strong>기다림이 있는 비동기 배달</strong><br />
      편지 저장, 예산 예약, 답장 생성, 배달 시각 공개를 별도 워커로 분리합니다. 같은 시간대에 여러 통을 보내도 묶어 읽어 맥락이 끊기지 않습니다.
    </td>
    <td width="50%" valign="top">
      <strong>스스로 하루를 사는 16인 세계선</strong><br />
      도쿄·교토·런던·포틀랜드의 펜팔 16명이 식사·통근·소소한 해프닝과 공개 작품 기록을 쌓아 갑니다. 월드 엔진은 비공개 사용자 테이블을 읽지 않습니다.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <strong>흐름을 깨지 않는 표현 노트</strong><br />
      답장 문장 옆 작은 점으로 표현 다듬기와 어감 노트를 조용히 끼워 둡니다. 마음에 드는 표현만 보관함에 저장해 다시 꺼내 봅니다.
    </td>
    <td width="50%" valign="top">
      <strong>비밀번호 없는 패스키 초대제</strong><br />
      1회용 초대·복구 링크(<code>#code=…</code>)와 WebAuthn 패스키만 사용합니다. 계정별 편지·노트·기억·첨부 사진은 엄격히 격리됩니다.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <strong>프라이버시 격리와 사진 인가 프록시</strong><br />
      첨부 사진은 EXIF를 제거해 비공개 버킷에 저장하고, 브라우저는 권한 검사 프록시(<code>/api/photos/{id}</code>)를 통해서만 바이트를 받습니다.
    </td>
    <td width="50%" valign="top">
      <strong>유료 예산 원장과 리스 펜싱</strong><br />
      모든 Gemini Flex 호출은 사전에 예산을 커밋한 뒤 실행하며, 워커 쓰기는 <code>lease_generation</code>으로 펜싱해 중복 공개를 막습니다.
    </td>
  </tr>
</table>

---

## 펜팔들의 하루 &amp; 운영 관측 <a id="showcase"></a>

데스크톱 와이드 화면에서는 편지·노트·기억 본문 없이도 **세계선 상태(`/admin/world`)**와 **비용·작업 감사(`/admin`)**를 분리해서 관찰하고 제어할 수 있습니다.

<table width="100%">
  <tr>
    <td width="50%" align="center" valign="top">
      <img src=".github/assets/showcase-world.png" alt="펜팔들의 하루 월드 뷰 화면" width="100%" />
      <br />
      <sub><strong>펜팔들의 하루 (<code>/admin/world</code>)</strong> · 일상 앵커와 7일 사건 타임라인</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <img src=".github/assets/showcase-admin.png" alt="운영 대시보드 화면" width="100%" />
      <br />
      <sub><strong>운영 대시보드 (<code>/admin</code>)</strong> · 월간 Flex 예산 원장과 사유별 호출 감사</sub>
    </td>
  </tr>
</table>

---

## 아키텍처 <a id="architecture"></a>

Go 단일 바이너리(`cmd/heyagent`)가 HTTP API와 임베딩된 SvelteKit 정적 빌드(`web/`)를 함께 제공하고, 답장·배달·월드 워커를 한 프로세스에서 실행합니다. 별도 프론트엔드 서버는 두지 않습니다.

```mermaid
flowchart LR
  Browser["Browser (SvelteKit SPA)"] --> Traefik["Traefik (TLS)"]
  Traefik --> Server["cmd/heyagent (ClusterIP :8080)"]
  Server --> Postgres["PostgreSQL 17 (State & Ledger)"]
  Server --> OCI["OCI Object Storage (Private Photos)"]
  Server --> Gemini["Gemini Flex API (Paid Only)"]
  Alloy["Alloy (Metrics & Logs)"] -->|"scrape /metrics & logs"| Server
```

<table width="100%">
  <tr>
    <td width="50%" valign="top">
      <strong>프론트엔드 5계층</strong> · <a href="docs/architecture/web-architecture.md#layers"><code>web-architecture.md</code></a>
      <ul>
        <li><code>domain/</code> — 순수 타입·필터·날짜·타임라인 계산</li>
        <li><code>platform/</code> · <code>ui/</code> — 도메인별 <code>apiClient</code>, 패스키, <code>cn</code>·모션 유틸</li>
        <li><code>components/ui/</code> — Cool Sage <code>shadcn-svelte</code> 프리미티브</li>
        <li><code>state/</code> — Svelte 5 Runes 상태 컨트롤러</li>
        <li><code>screens/</code> · <code>routes/</code> — 단일 책임 화면과 라우트 진입점</li>
      </ul>
    </td>
    <td width="50%" valign="top">
      <strong>백엔드 4계층</strong> · <a href="docs/architecture/backend-architecture.md"><code>backend-architecture.md</code></a>
      <ul>
        <li><code>L0 Pure Core</code> — <code>internal/{auth,budget,letters,memory,persona,photos,world}</code></li>
        <li><code>L1 Stores &amp; Adapters</code> — <code>internal/db</code>, <code>internal/*/store</code>, <code>internal/genai/gemini</code>, <code>internal/photos/objectstore</code></li>
        <li><code>L2 Transport</code> — <code>internal/httpapi</code> (SQL·<code>Pool</code> 직접 접근 차단)</li>
        <li><code>L3 Root</code> — <code>cmd/heyagent</code> 서버·워커 배선 및 <code>cmd/doclint</code></li>
      </ul>
    </td>
  </tr>
</table>

```text
heyagent/
├── cmd/                # heyagent 서버·워커 CLI, doclint OKF 검증기
├── internal/           # Go pure-core 도메인, store, 외부 클라이언트, httpapi
├── personas/           # 일본어 8명·영어 8명 정적 캐릭터 YAML 시트
├── web/                # SvelteKit 정적 프론트엔드와 Cool Sage 디자인 시스템
├── scripts/ci/         # 로컬·CI 공용 검증 스크립트(web-arch, docs, go, browser)
├── tests/              # Playwright 레이아웃·시각 회귀 검증
└── docs/               # 아키텍처, 테스트 원칙, POC 계획·운영 문서
```

<details>
<summary><strong>7가지 핵심 엔지니어링 불변식과 근거 문서 펼치기</strong></summary>

<br />

| 불변식 | 규칙 | 근거 |
| --- | --- | --- |
| 프라이버시 | 로그·메트릭·오류 응답·저장소에 이름, 핸들, 초대·복구 코드, 편지, 노트, 기억, 사진 키, 이미지를 남기지 않음 | [프라이버시 경계](docs/plans/heyagent/goals-and-scope.md#privacy-boundaries) |
| AI 정체성 고지 | 가입·랜딩 화면에 AI 펜팔임을 명시하고, 일반 화면에는 모델명·저장소 세부·원시 오류 코드를 노출하지 않음 | [제품·UI 경계](docs/plans/heyagent.md#product-ui) |
| 유료 호출 예산 | 모든 답장·월드 호출은 유료 Gemini Flex만 사용하며 호출 전에 예산 예약을 커밋함 | [예산 원장](docs/plans/heyagent/architecture.md#budget-and-cost) |
| 리스 펜싱 | 워커 쓰기는 `lease_generation`으로 펜싱하고 답장·노트·기억은 배달 시점에 원자적으로 공개함 | [재시도와 복구](docs/plans/heyagent/architecture.md#retry-and-recovery) |
| 비공개 사진 인가 | 브라우저는 공개·presigned URL이 아닌 인가 검사 프록시 엔드포인트로만 사진 바이트를 받음 | [사진 프록시](docs/plans/heyagent/architecture.md#photo-proxy) |
| 관리자·월드 격리 | 관리자 화면은 편지·노트·기억·첨부 사진 본문을 제외하고, 월드 엔진은 비공개 테이블을 읽지 않음 | [운영 대시보드 설계](docs/plans/heyagent/admin-and-world-ui.md#admin-and-world-ui) |
| 배포 경계 | `heyagent` Service는 `ClusterIP` `:8080` 내부 노출을 유지하고, 클러스터 매니페스트·시크릿은 비공개 운영 저장소에서 관리함 | [CI/CD 계획](docs/plans/heyagent/ci-cd.md#rollout) |

</details>

---

## 빠른 시작 &amp; 로컬 검증 <a id="quickstart"></a>

Docker, Python 3, `jq`, `mise`만 있으면 임시 PostgreSQL과 합성 데이터로 전체 파이프라인을 검증할 수 있습니다. 외부 API 키는 필요 없습니다.

```bash
mise install
mise exec -- scripts/ci/all.sh
```

웹 빌드를 만든 뒤 브라우저 레이아웃 검사와 가상 패스키 스모크 테스트를 실행합니다. Python Playwright와 Chromium이 필요하며, 로컬 Chrome은 `PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH`로 지정할 수 있습니다. `5173`과 `8080` 포트가 비어 있어야 합니다.

```bash
python3 tests/browser_layout_test.py
mise exec -- scripts/ci/passkey-smoke.sh
```

두 번째 명령은 임시 DB와 가상 인증기로 두 계정의 가입, 복구 기기 등록, 편지 발신과 계정 격리를 확인한 뒤 임시 DB를 삭제합니다. 실제 답장 품질이나 운영 로그 수집은 이 검사에 포함되지 않습니다.

---

## 로컬 개발 서버 <a id="development"></a>

1. 별도의 개발용 PostgreSQL을 준비하고 API 터미널에만 `HEYAGENT_DATABASE_URL`과 `HEYAGENT_LOCAL_AUTH=1`을 설정한 뒤 스키마를 적용합니다.

```bash
mise exec -- go run ./cmd/heyagent migrate
```

2. 첫 관리자 등록에는 [인증 서버 안내](docs/plans/heyagent/goals-and-scope.md#goals)에 따라 임시로 `HEYAGENT_BOOTSTRAP_CODE`를 설정하고 부트스트랩을 한 번 실행한 뒤 환경에서 코드를 지웁니다.

```bash
mise exec -- go run ./cmd/heyagent bootstrap
```

3. 별도 터미널에서 API 서버(`:8080`)와 개발 UI(`http://localhost:5173`)를 실행합니다. 가입 링크는 주소 끝에 `#code=…`를 붙이며, 코드를 이슈나 로그에 남기지 않습니다.

```bash
mise run api
mise run web
```

> [!NOTE]
> 새 DB에서는 유료 호출이 정지된 상태로 시작합니다. 기본 설정으로 텍스트 편지를 저장할 수 있으며, 사진 첨부는 비공개 객체 저장소 구성이, 자동 답장은 유료 프로젝트 설정·모델 단가 검증·관리자 예산 승인이 필요합니다([배포 전 검증](docs/plans/heyagent/ci-cd.md#checks)). 실제 사진 제작·운영 검증 과제는 [출시 전 확인 사항](docs/plans/heyagent/ops-and-dod.md#open-questions)에서 관리하며, 이 저장소에서 이미지를 발행해도 서비스가 자동 배포되지는 않습니다.

---

## 문서 &amp; Agent-First 설계 <a id="docs"></a>

이 저장소는 사람과 AI 에이전트가 같은 규칙을 읽고 검증하도록 설계했습니다. 모든 변경은 [이슈별 worktree와 독립 리뷰](docs/architecture/agent-workflow.md#worktrees)를 거쳐 PR로 병합되며, `cmd/doclint`(OKF v0.3), 디렉터리별 `AGENTS.md`, `scripts/ci/web-arch.sh`, `.golangci.yml`이 경계 규칙을 자동 검사합니다.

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
