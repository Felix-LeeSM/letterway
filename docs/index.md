# Agent Guide

* [docs Guide](AGENTS.md) - Routing rules for plans, architecture decisions, runbooks, and active or archived work notes in heyagent.

# Architecture

* [Agent Workflow](architecture/agent-workflow.md) - GitHub issue/PR workflow, label rules, the subagent review gate, OKF v0.3 document format, the path#anchor reference rule, and document size limits for heyagent.
* [Testing Principles](architecture/testing.md) - Contract-only test failures, assertion order, test doubles, determinism, expected values, readability, and the lint rules that enforce them in heyagent.
* [Backend Architecture](architecture/backend-architecture.md) - Four-layer unidirectional Go backend hierarchy, computation ownership, error-code and HTTP-status contracts, lock and lease fencing, world isolation, and automated enforcement.
* [Web Architecture](architecture/web-architecture.md) - Five-layer unidirectional frontend hierarchy, computation ownership rules, shadcn-svelte Cool Sage design system, and automated CI enforcement for heyagent web/.
* [heyagent 자연어 값 설계](architecture/persona-text.md) - 정적 캐릭터 YAML의 다국어 산문을 검증하는 NaturalText 타입과 런타임 일반 문자열 경계.

# Plan

* [heyagent CI/CD 계획](plans/heyagent/ci-cd.md) - 공개 저장소의 ARM64 이미지 검증과 발행, 비공개 운영 저장소의 K3s 배포 경계.

* [heyagent POC 계획](plans/heyagent.md) - 비동기 AI 펜팔 웹앱 heyagent의 확정 결정 요약과 하위 계획 문서(목표·범위·UI, 캐릭터·세계선·기억, 아키텍처·배달·예산, 마일스톤, 운영·장애 대응·완료 조건) 목차.
* [heyagent 목표·범위·확정 결정](plans/heyagent/goals-and-scope.md) - 비동기 펜팔 POC가 검증하는 문제, 포함·제외 범위, 화면·입력·표현 노트·프라이버시 영역별 확정 결정 표.
* [heyagent 캐릭터·세계선·기억 설계](plans/heyagent/persona-and-memory.md) - 16인(JP 8·EN 8) 로스터 배치, 2단계 공개 규칙, 공개 카탈로그 기반 공용 추천 반영, 관계 기억, 10K 단일 호출 컨텍스트·JSON 스키마.
* [heyagent 아키텍처·배달·예산 파이프라인](plans/heyagent/architecture.md) - Go 단일 바이너리 런타임과 패키지 경계, 저장할 데이터와 불변식, 작성·배달 시각 공식과 은닉 재시도 파이프라인, Gemini Flex 예산 원장·사진 프록시.
* [heyagent 운영 대시보드·월드 뷰 UI 설계](plans/heyagent/admin-and-world-ui.md) - 데스크톱 와이드 운영 대시보드(/admin)와 독립 월드 모델 화면(/admin/world, 펜팔들의 하루)의 분리 구조, 실효 가동 상태 배너, 16인×7일 타임라인·사건 밀도 보드, 프라이버시 격리 경계.
* [heyagent 마일스톤과 검증 기준](plans/heyagent/milestones.md) - M0 대표 6인 실험부터 M1 기반 전환, M2 인증·예산, M3 왕복·16인 확장·UI 전환, M4 운영·배포, M5 시안 정합성·리뷰 게이트 복구까지 PR 단위 작업과 verify 명령.
* [heyagent 운영·완료 조건·남은 확인 사항](plans/heyagent/ops-and-dod.md) - 배포·비용·기억 오염·데이터 장애별 대응 절차, POC 완료 판정 기준(DoD), 구현 중 실측으로 확정할 항목.
* [heyagent 월드 엔진](plans/heyagent-world.md) - 캐릭터가 현실의 사건을 접하고 선택한 결과가 일상과 편지에 남는 과정, 로컬 실험 범위와 검증 기준.
* [heyagent Character Template](plans/persona-template.md) - A reusable static YAML character sheet with two-tier disclosure (base and trusted), natural-language boundaries, three full sample letters, and a static photo catalog.
