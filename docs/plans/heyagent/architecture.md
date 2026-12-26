---
type: Plan
title: heyagent 아키텍처·배달·예산 파이프라인
description: Go 단일 바이너리 런타임과 패키지 경계, 저장할 데이터와 불변식, 작성·배달 시각 공식과 은닉 재시도 파이프라인, Gemini Flex 예산 원장·사진 프록시.
tags: [plan, heyagent, architecture, delivery, budget]
status: draft
---

# 아키텍처·배달·예산 파이프라인 <a id="architecture"></a>

```text
브라우저 (SvelteKit 정적 SPA, web/build)
   │  같은 오리진 https://heyagent.makana.cc/api/*
   ▼
공유 Traefik :80/:443 → heyagent ClusterIP
   ▼
app :8080 (Go 단일 바이너리 cmd/heyagent)
   ├─ HTTP API (인증·우편함·펜팔 풀·편지·표현 노트·프로필·알림·Admin·사진 프록시)
   ├─ reply worker × 2 (만기 작업 점유 → 관람 정산 → 예산 예약 → Gemini Flex → 예약 배달 저장)
   ├─ world tick worker (주 2회 캐릭터별 코드 씨앗 → 예산 예약 → Gemini Flex 공용 일상·한 줄 근황 갱신, 14일 무접속 휴면)
   ├─ delivery scheduler (deliver_at 도래 작업 원자적 공개·기억 반영·알림 생성)
   └─ /metrics (컨테이너 내부 전용)
공유 PostgreSQL 17 :5432 (포트 비공개, 전용 논리 DB heyagent 및 전용 역할)
alloy ── push ──► Flick Loki / vmsingle
OCI Object Storage (ap-osaka-1): heyagent-photos(캐릭터 정적 사진·사용자 첨부 사진)
```

## Go 패키지 경계 (`pure-core` / `shell`) <a id="package-map"></a>

[internal 가이드](../../../internal/AGENTS.md#pure-core)와 [백엔드 아키텍처](../../architecture/backend-architecture.md#layers)의 4계층(`L0`~`L3`) 규칙(`.golangci.yml` `depguard`·`forbidigo`, `internal/world/store/isolation_test.go#TestWorldSQLIsolation`)을 유지한다.

| 패키지 | 책임 | 구분 |
| --- | --- | --- |
| `internal/auth` | 세션 만료, 초대·복구 코드 소비 조건, 프로필 필드 검증(`Profile.Valid`), 마지막 인증 수단 보호, Admin 권한 판정 | L0 core |
| `internal/persona` | 정적 캐릭터 YAML(`NaturalText`) 스키마 검증, `author_notes` 제거, `tone_stage`별 공개 필터링 | L0 core |
| `internal/world` | 현지 달력·계절·변화 밀도(`DensityForSlot`), 14일 무접속(`>=`) 휴면·캐릭터별 `pending_catchup` 복귀 판정, 월드 틱 응답 검증(`Scene.Valid`), 일시정지 전이(`AdminPauseTransition`), `scheduled_write_at`/`actual_written_at`/`deliver_at` 산식, `E_WORLD*` 오류 코드 | L0 core |
| `internal/memory` | `facts` 출처 순번 비교, `open_loops` 전이, `shared_moments` 3통 휴지기(`Visible`), `tone_stage` 상한 검증 | L0 core |
| `internal/letters` | 2,000자/6,000자·사진 2장/4장 입력·병합 검증(`CanMerge`), 문장 번호 분할, 12K 컨텍스트 조립, 응답 JSON 부분 실패 격리, 진행 상태(`JobProgress`), 실패 백오프(`DecideFailure`), Admin 전이(`AdminJobTransition`), `E_CONTEXT_OVERFLOW`/`E_GENERATION`/`E_DELIVERY` | L0 core |
| `internal/budget` | 모델 단가표, 호출 목적(`reply`·`world_tick`)별 최대 토큰 사전 예약액·정산액 산술, 월 한도 `budget_hold` 판정, 설정 검증(`ValidateSettings`), `E_BUDGET`/`E_TIMEOUT` | L0 core |
| `internal/photos` | 사용자 업로드 사진 크기·비율 검사·EXIF 제거 JPEG 재인코딩(`1000px`+`400px`), 48종 정적 사진 카탈로그 검증(`ValidateCatalog`), 프로필·캐릭터 첨부·사용자 첨부 3종 권한 및 `ETag` 판정 | L0 core |
| `internal/auth/store`, `internal/budget/store`, `internal/letters/store`, `internal/world/store` | 각 도메인의 Postgres 트랜잭션, `SELECT ... FOR UPDATE SKIP LOCKED`, 자문 락, `lease_generation` 펜싱, 워커 실행(`world/store.SeedWorld`, `letters/store.ResumeBudgetHolds`) | L1 shell |
| `internal/genai/gemini` | 답장 생성(멀티모달 비전 포함)과 월드 틱이 공유하는 `*http.Client` 재사용, 예산 예약 확인 후 Gemini Flex 호출 및 실패 시 `status='failed'`·오류 코드 기록 | L1 shell |
| `internal/photos/objectstore` | OCI Object Storage(`heyagent-photos`) S3 호환 읽기·쓰기·삭제 대기열 클라이언트 및 `Store` 래퍼 | L1 shell |
| `internal/db` | `pgxpool` 연결 관리 및 `pg_advisory_xact_lock` 기반 내장 SQL 마이그레이션 러너(도메인 임포트 금지) | L1 shell |
| `internal/httpapi` | 라우팅, JSON/멀티모달 디코딩·인코딩, 세션·CSRF(`Origin`) 미들웨어, `pgx`/`db` 직접 접근 없는 안전한 오류·상태 코드(`401`/`403`/`404`/`409`/`503`) 매핑 | L2 shell |
| `cmd/heyagent`, `cmd/doclint` | 환경 변수·시각·시그널 조립 및 워커 기동, OKF/참조 린터 | L3 root |

## 저장할 데이터와 핵심 불변식 <a id="data-model"></a>

스키마 원본은 `internal/db`의 번호순 SQL이다. 애플리케이션별로 분리한 DB와 역할을 사용한다. 전용 마이그레이션 연결의 `HEYAGENT_DATABASE_URL`을 설정하고 `heyagent migrate`를 실행한다. HTTP 기동은 DB를 변경하지 않는다. 연결 실패나 이력 불일치 시 명령은 상세 접속 정보 없이 실패한다.

- 한 트랜잭션에서 자문 잠금을 잡은 뒤 `schema_migrations`의 파일명과 SHA-256을 비교한다. 기존 파일은 고정하고 직전 앱과 호환되는 SQL만 끝에 추가한다.
- `reply_jobs.input_letter_ids`는 `reply_job_inputs` 행으로 저장하고 `letters.seq` 순서로 읽는다. 입력 편지는 한 작업에만 배정한다. 최초 읽음 전 묶음에서 빠진 편지는 해당 입력 행을 삭제해 대기로 돌린다. `letters.reply_job_id`는 캐릭터 답장에서만 사용한다. 스레드 잠금 아래 순번을 할당하며 DB는 스레드별 중복을 거부한다. 복합 외래 키로 입력·사실의 작성자와 스레드를 검증한다. 카탈로그 ID는 텍스트이고 첨부 ID는 별도로 발급하는 UUID다.
- `scripts/ci/go.sh`는 `HEYAGENT_TEST_DSN`이 없으면 로컬 Docker에 임시 PostgreSQL 17을 띄우고 종료 시 제거한다. 직접 `go test -race -count=1 ./internal/db/...`를 실행할 때는 스키마 생성 권한이 있는 폐기 가능한 테스트 DB의 `HEYAGENT_TEST_DSN`만 사용한다. 테스트마다 별도 스키마를 생성·삭제한다.

- **계정·인증**: `users`(`is_admin` 포함), `user_profiles`(표시 이름, 핸들, 도시, 소개, 관심사 배열, 일본어·영어 숙련도 `1..3`), `passkey_credentials`, `invite_codes`·`recovery_codes`(원문 미저장·SHA-256 해시만 저장, `expires_at`, `used_at`, `used_by`), `sessions`(SHA-256 토큰 해시, `expires_at`, `authenticated_at`), `user_favourites`(`user_id`, `persona_id`).
- **캐릭터·공용 세계선**: 캐릭터 시트와 공개 카탈로그(`work_catalog`), 사진 카탈로그(`photo_catalog`)는 버전이 찍힌 정적 YAML/시드 데이터로 로드하며 정적 이미지는 배포 시 `scripts/sync-persona-photos.sh`로 `heyagent-photos` 버킷에 멱등 동기화한다. 런타임 DB에는 `persona_world_state`(`persona_id` PK, `local_date`, `current_status`, `active_goal_note`, `daily_anchors` JSONB, `status`: `ok`·`retrying`·`error`·`paused`, `pending_catchup` BOOLEAN DEFAULT `false`, `attempt_count`, `next_tick_at`, `next_attempt_at?`, `lease_until?`, `lease_generation` 단조 증가 정수, `last_error_code?`, `version` 단조 증가 정수), `persona_episodes`(`persona_id`, `seq`, `occurred_on`, `density_kind`, `summary`, `photo_tag?`), `persona_schedules`(예약된 관람·일정, `scheduled_at`, `status`: `scheduled`·`completed`·`missed`), `persona_events`(`persona_id`, `event_id`, `schedule_id?` UNIQUE, `occurred_at`, `kind`, `work_id`, `reaction_id`, `prompted_by_recommendation`)를 저장한다.
- **스레드·편지·첨부 사진·표현 노트**: `threads`(UNIQUE(`user_id`, `persona_id`), 마지막 활동·미열람 집계), `letters`(`thread_id`, `seq` 단조 증가 순번, `sender`: `user`·`persona`, `paragraphs` 2차원 문단·문장 JSONB와 원문, `sent_at`, `scheduled_write_at?`, `actual_written_at?`, `deliver_at`, `delivered_at?`, `read_at?`, `reply_job_id?`), `letter_photos`(`id` UUID PK, `letter_id`, `catalog_photo_id?`, `source`: `user_upload`·`persona_catalog`, `object_key`, `thumb_object_key?`, `width`, `height`, `created_at`), `object_deletions`(`object_key` PK, `retry_count`, `next_attempt_at`, `created_at`, `upload_id`, `expires_at` — 업로드 전 등록하는 삭제 대기열), `letter_notes`(`letter_id`, `kind`: `correction`·`nuance`, `paragraph_index`, `sentence_index`, `original_text`, `suggestion`, `alt_suggestion?`, `tone_label?`, `explanation`, `visible_at`), `saved_notes`(`user_id`, `letter_note_id` UNIQUE).
- **관계 기억**: `relationship_facts`(PK(`user_id`, `persona_id`, `fact_key`), `value`, `status`: `active`·`archived`, `source_letter_seq`, `source_letter_id`, `last_referenced_at`), `relationship_open_loops`, `relationship_shared_moments`(`cooldown_until_reply_seq` 포함), `relationship_state`(`tone_stage`, `delivered_reply_count`, `first_letter_at`, `sent_photo_ids`).
- **작업 큐·LLM 호출 감사 원장·알림**: `reply_jobs`(`thread_id`, `status`: `queued`·`generating`·`scheduled`·`budget_hold`·`failed_hold`·`delivered`·`abandoned`, `input_letter_ids`, `scheduled_write_at`, `actual_written_at?`, `deliver_at`, `attempt_count`, `lease_until?`, `lease_generation` 단조 증가 정수, `next_attempt_at`, `draft_payload?`, `last_error_code?`), `ai_budget_ledger`(`call_id` PK, `purpose`: `reply`·`world_tick`, `trigger_reason`: `user_letter_reply`·`user_letter_reply_retry`·`world_tick_regular`·`world_tick_catchup`·`world_tick_manual`, `trigger_meta` JSONB[예: `input_letter_count`, `photo_count`, `density_kind`, `gap_days`], `persona_id?`, `involved_user_id?`[유저 관여 시 `users.id` FK, 공용 틱은 `NULL`], `ref_id`[작업 ID 또는 월드 틱 ID], `attempt_no`, `model`, `tier`, `reserved_micros`, `settled_micros?`, `input_tokens?`, `output_tokens?`, `thinking_tokens?`, `status`: `reserved`·`settled`·`released`·`failed`, `error_code?`, `started_at`, `finished_at?`, `latency_ms?`), `app_settings`(월 예산 한도, 허용 모델, `ai_calls_paused`, `world_scheduler_state`: `awaiting_first_login`·`active`·`paused_idle`, `last_user_active_at`), `notifications`.

### 데이터 불변식

1. **관계당 미완료 답장 작업 1개 (교착 해소 분리)**: 부분 유니크 인덱스 `UNIQUE (thread_id) WHERE status IN ('queued', 'generating', 'scheduled', 'budget_hold', 'failed_hold')`로 동시 중복 작업을 차단한다. `delivered`와 운영자 포기 종결 상태 `abandoned`는 인덱스에서 제외되어 스레드가 영구 교착되지 않는다. `budget_hold`는 [가용 예산 재평가](#budget-and-cost) 시 조건을 충족하면 자동으로 `queued`로 복귀하고 `failed_hold`는 Admin 수동 재시도·포기 전까지 유지한다.
2. **배달 전 비가시성**: 캐릭터 답장(`sender = 'persona'`), 답장에 연결된 두 표현 노트(`correction`·`nuance`), 캐릭터 첨부 사진(`source = 'persona_catalog'`), `memory_patch` 변경분은 `reply_jobs`가 `delivered`로 전이되기 전까지 일반 사용자 조회 API와 후속 프롬프트에 노출되지 않는다.
3. **공용 세계선 격리**: 공용 테이블에 사용자·편지·답장 작업 ID를 두지 않는다. 월드 워커는 사용자 테이블을 조회하지 않는다. 관람 정산·예약·틱 저장은 캐릭터 행을 `FOR UPDATE`로 잠그고 변경 시 `version`을 증가시킨다. 틱 저장 시 세대와 입력 버전을 재검사한다. 버전만 바뀌면 기존 결과를 버리고 재시도 한도 안에서 새 입력으로 재생성한다. 사건은 `(persona_id, work_id, kind)`와 `schedule_id`별로 유일하고 미완료 관람 일정은 캐릭터·작품당 하나다.
4. **출처 순번 단조 갱신**: `relationship_facts` 갱신 시 새 `source_letter_seq >= 기존 source_letter_seq`이고 해당 편지가 같은 `(user_id, persona_id)`의 `sender = 'user'` 편지일 때만 덮어쓴다.
5. **Day 0과 휴면**: 누락된 `initial_world_state`를 멱등 시딩한다. [최초 로그인·휴면·복귀 규칙](../heyagent-world.md#advance)을 적용하고 활동 시각과 스케줄러 상태, 캐릭터 16행을 한 트랜잭션에서 갱신한다. 수동 정지는 유지한다. 마이그레이션은 `pg_advisory_xact_lock` 아래 순방향으로 적용한다.

## 작성·배달 시각 공식과 작업 상태 전이 <a id="delivery-pipeline"></a>

### 1. `scheduled_write_at` · `actual_written_at` · `deliver_at` 순수 계산식

사용자가 `sent_at`에 편지를 보내면(대기 중인 `queued` 작업이 없을 때) 아래 공식으로 목표 시각을 계산한다.

- **최초 예정 작성 시각 (`scheduled_write_at`)과 실제 작성 시각 (`actual_written_at`)**: 최초 편지 수신 시 `scheduled_write_at = sent_at + base_tempo_delay(템포 범위 지터, 현지 수면 `00:00~07:30` 및 `schedule_profile` 근무 시간대 회피)`를 산정한다. 실제 생성에 착수(또는 보류·재시도 후 재개)할 때는 **`actual_written_at = now()`**를 고정해 그 시각 기준으로 만기 관람 정산과 공용 월드 상태를 조회하고, 답장 표시 작성 일시에도 `actual_written_at`을 기록해 재시도 답장에 미래 사건이 섞이지 않게 한다.
- `internal/world/schedule.go#Schedule`은 캐릭터 현지 시각과 0~1000의 지터를 받아 템포별 3~24시간, 12~24시간, 24~72시간, 주말형 12~36시간 뒤부터 가능한 첫 분을 찾는다. 평일 사무직 09~18시, 저녁 근무 16~22시, 재택 평일 11~15시, 주말 판매 10~19시를 피한다. 주말형은 토·일에만 작성한다.
- **배달 완료 시각 (`deliver_at`)**: 최초 생성 시 `scheduled_write_at + transit_delay(distance_km)`(`clamp(1시간, round(distance_km / 2000)시간, 6시간)`)로 잡고, 지연·재시도 후 생성 착수 시 `deliver_at = max(기존 deliver_at, actual_written_at + transit_delay(distance_km))`로 재계산한다.
- **우편함 도착 안내 라벨**: `actual_written_at` 전에는 발신 편지 카드에 `전달 중`만 표시하고, 워커가 작성을 마쳐 `scheduled` 상태가 되면 우편함에 `{도시}에서 오는 중 · {상대적 도착 시간대(오늘 저녁 / 내일 오전 등)}`을 표시한다.

### 2. 발신 순서 보존 병합과 상태 전이

```text
사용자 편지 전송
  ├─ 최초 읽음 전 queued 작업 있고(now < scheduled_write_at) 미처리 편지가 없으며 합산 <= 6,000자 AND 사진 <= 4장 ──► 기존 queued 작업에 합산
  └─ 그 외 ──► 미완료 작업 없으면 reply_jobs(queued, scheduled_write_at, deliver_at) 생성, 있으면 reply_job_inputs에 배정하지 않고 대기
                              │  (now >= scheduled_write_at, lease_generation += 1)
                              ▼
                          generating  ◄── 작성 시각 확정 → 공용 관람 정산·스냅샷 → 12K 검사 → 묶음·예약·읽음 원자적 확정 → Gemini Flex 호출
                              │
                   ┌──────────┴──────────┐
             생성·검증 성공          일시 오류 / 타임아웃 / 한도 부족
                   ▼                     ▼
               scheduled           queued(백오프) / budget_hold / failed_hold
         (초안·노트·패치 비공개 보관, 공용 추천 확정)
                   │  (now >= deliver_at)
                   ▼
               delivered  ◄── 단일 트랜잭션: 답장·표현 노트 공개 + memory_patch 반영 + 새 편지 알림 생성
                              (대기 중인 후속 미처리 편지를 시간순으로 첫 초과 편지 직전까지 묶어 다음 queued 작업 편성)
```

- **발신 순서 역전 금지**: `queued` 작업 추가 병합 시 이전 사용자 편지 중 `reply_job_inputs`에 행이 없는 편지가 존재하면 새 편지를 기존 `queued` 작업에 끼워 넣지 않는다. `delivered`(또는 `abandoned`) 후 후속 편지를 새 `queued` 작업으로 묶을 때도 시간순(`seq ASC`)으로 누적하다가 `6,000자` 또는 `사진 4장`을 **처음 초과하는 편지에서 즉시 묶음을 닫고(`break`)**, 초과 편지와 그 이후 편지는 다음 작업으로 넘긴다(예: 사진 `2·1·2·1장` 4통 → 첫 묶음 `1·2번`, 다음 묶음 `3·4번`).
- **최초 읽음과 묶음 고정**: 모든 워커 쓰기는 같은 트랜잭션에서 `reply_jobs`를 잠그고 `status='generating'`과 점유 세대를 확인한다. 최초 호출 직전 [12K 검사](persona-and-memory.md#context-and-prompt)로 선택한 앞부분만 남기고 나머지 편지 연결을 해제한다. 입력 ID 확정, 사진 수에 따른 비용 예약, 확정 편지에만 `read_at = actual_written_at` 기록을 함께 커밋한다. 예약 불가 시 묶음 변경과 읽음 기록 없이 보류한다. 호출 후 오류나 점유 만료에도 최초 읽음은 유지한다. 한 번 읽은 묶음은 병합·분할하지 않고 재시도 때마다 새 예산을 예약한다. 선택 입력을 모두 줄여도 한도를 초과하면 읽음 유지 상태로 `failed_hold`에 둔다.
- **공용 추천의 확정**: [추천 계약](persona-and-memory.md#catalog-recommendations)에 따라 캐릭터 행, 답장 작업 순서로 잠그고 세대를 검증한다. 작성 성공 시 초안 저장·`scheduled` 전이와 공용 추천을 한 번에 커밋한다. 배달 시에는 추천을 재처리하지 않는다.
- **답장 전 선행 `catchup_once`의 일시정지·예산 존중**: `pending_catchup = true`인 캐릭터에 편지가 도착해 `reply_worker`가 진입할 때, 선행 `catchup_once`는 해당 캐릭터가 `status != 'paused'`·`status != 'retrying'`이고 월드 틱 예산 예약이 가능할 때만 최대 1회 시도한다. 수동 `paused`·예산 보호·백오프 대기 중이거나 1회 시도가 실패·락 경합하면 직전 확정 `persona_world_state`로 답장 생성을 계속 진행해 답장 교착을 막고, 남은 틱 재시도·이월은 `world_tick_worker`가 담당한다.

`internal/letters/store`는 작업별로 입력과 관계 기억을 조회하고 미열람 묶음과 예산 재개에 같은 선별 함수를 사용한다. 최초 전송 직전에만 읽음을 기록하고 초안 공개와 기억 반영은 배달로 미룬다.

### 3. `lease_generation` 펜싱, 은닉 백그라운드 재시도와 복구 <a id="retry-and-recovery"></a>
`internal/letters/store/deliver.go#Deliver`는 도착한 초안을 스레드와 함께 잠근다. 본문·사진·표현 노트·관계 기억·알림과 후속 편성은 같은 커밋에서 공개한다.

- **세대 번호(`lease_generation`) 펜싱과 멱등 저장**: 워커는 작업 점유 시 `lease_until = now() + 3분`과 함께 **`lease_generation = lease_generation + 1`**을 획득한다. `draft_payload` 저장, `scheduled` 전이, 실패 백오프(`queued`/`budget_hold`/`failed_hold`) 등 **모든 작업 상태 UPDATE는 `WHERE id = $1 AND status = 'generating' AND lease_generation = $2` 조건을 강제**해, lease 만료 뒤 이전 워커의 뒤늦은 응답·오류가 새 워커의 결과를 덮어쓰지 못하게 차단한다(월드 틱 워커도 `persona_world_state.lease_generation`으로 동일 펜싱 적용). 점유 만료 복구 시 이미 `draft_payload`가 있으면 모델을 재호출하지 않고 `scheduled`로 전이하며, 만료된 구 세대 워커가 이미 외부 LLM 호출을 마친 경우에도 비용 원장(`ai_budget_ledger`)은 `call_id` 단위로 독립 정산해 실제 과금이 누락되지 않게 한다.
- **지수 백오프와 상태 분리**: 네트워크·5xx·`429` 등 일시 오류 시 사용자에게 오류를 노출하지 않고 `5분 → 30분 → 2시간 → 2시간` 간격으로 새 예산을 예약해 백그라운드 재시도한다. 재시도 착수 시 `actual_written_at = now()`와 `deliver_at`을 재계산해 미래 사건 혼입을 막는다. 월 예산 부족 시에는 `budget_hold`(가용 예산 회복 시 자동 `queued` 복귀), 연속 5회 오류나 단일 편지 12K 초과(`E_CONTEXT_OVERFLOW`) 시에는 **`failed_hold`**로 전환해 Admin 화면에 오류 코드를 띄우고(운영자가 수동 재시도 또는 `abandoned` 포기로 해소) 사용자 화면에는 “답장이 평소보다 조금 늦어지고 있어요”만 표시한다.

## 예산 원장·비용 산식 및 OCI 이미지 프록시 <a id="budget-and-cost"></a>

유료 프로젝트의 `GEMINI_API_KEY`는 영문자, 숫자, 밑줄, 하이픈과 마침표를 허용한다. 공백이나 줄바꿈이 있으면 예산 예약 전에 거부한다. 키는 `x-goog-api-key` 헤더로만 전달한다.


`internal/budget/store/ledger.go#Reserve`는 UTC 월별 원장을 기준으로 허용 모델의 단가를 적용한다. 가격은 백만 토큰당 마이크로달러 정수로 설정한다. 전송 여부가 불명확하면 최대액으로 정산한다. 실측액이 예약액을 넘으면 실제 비용을 기록하고 호출을 일시 정지한다.

- **유료 Flex 전용과 사전 원자적 예약**: 무상 티어로 사용자 데이터를 보내지 않는다. `app_settings`에 등록된 허용 모델만 호출할 수 있으며, 호출 직전 단일 DB 트랜잭션에서 `확정 정산액 합계 + 미정산 예약액 합계 + 이번 호출 최대 예약액 <= 월 예산 한도`를 검사하고 `ai_budget_ledger(status='reserved')` 행을 삽입한다.
  - 답장 호출(`purpose='reply'`) 최대 예약액: `ceil((12,000 + 2,048 × 첨부사진수) × 단가_input + 2,048 × 단가_output + 사고토큰상한 × 단가_thinking)` (작업당 첨부 사진 최대 4장)
  - 공용 월드 틱(`purpose='world_tick'`) 최대 예약액: `ceil(4,000 × 단가_input + 800 × 단가_output + 사고토큰상한 × 단가_thinking)` (16인 × 주 2회 ≈ 월 ~130회, 월 예상 비용 ~\$0.25)
  - 응답 수신 시 실제 `usageMetadata` 토큰으로 `settled_micros`를 기록(`status='settled'`)한다. 요청 전송 전 실패만 `released`로 해제하고, 타임아웃 등 과금 여부가 불명확한 고아 호출은 최대 예약액 그대로 보수적 정산해 예산 초과를 막는다.
  - 월 예산 판정·예약·보류 전이·정산·해제는 같은 `app_settings` 행을 잠가 직렬화한다. 잠금 순서는 설정 → 캐릭터 → 작업 → 편지로 통일한다. 월 한도 0 또는 `ai_calls_paused=true`이면 둘 다 멈춘다. 그 외 답장은 해당 최대 예약액을 충당하면 실행한다. 월드 틱은 예약 후에도 허용 답장 모델 중 가장 비싼 사진 4장 답장 1회분이 남을 때만 실행한다. 예산 대기 중에는 오류 횟수를 올리지 않는다.
  - **가용 예산 재평가**: `settled`·`released` 커밋, 월초, 한도·모델 변경, 호출 정지 해제 직후 및 매분 누락 보완 검사에서 멈춘 월드와 `budget_hold`를 오래된 순으로 재평가한다. 정지 중에는 깨우지 않는다. 미열람 묶음은 최초 호출과 동일하게 12K 선별을 다시 실행해 선택된 사진 수로 계산한다. 이미 읽은 묶음은 확정 ID와 사진 수를 그대로 쓴다. 입력 자체가 한도를 넘으면 `failed_hold`로 분리한다. 예약 가능한 작업은 가용액 안에서 `queued`로 전환한다. 실제 호출 직전에 같은 잠금으로 한도를 다시 검사한다. `failed_hold`는 자동 재개하지 않는다.
  - 월드 입력은 시스템 지침·스키마까지 합산해 4,000토큰을 강제한다. 선택적 과거 에피소드와 오래된 사건부터 제거한다. 필수 정보만으로 초과하면 호출·예약 없이 `E_CONTEXT_OVERFLOW`로 기록하고 다음 슬롯으로 이월한다. 답장과 월드 모두 출력·사고 한도를 요청에도 적용하고 상한을 보장하지 못하는 모델은 허용하지 않는다.
  - Flex HTTP 구현은 모델별 단가와 사고 상한을 미리 승인한 유료 키만 사용한다. 텍스트 UTF-8 바이트 수를 보수적인 상한으로 사용하고 리디렉션과 자동 티어 전환을 금지한다. 응답이 불확실하면 본문을 폐기하고 최대액으로 정산한다.
- **OCI Object Storage 사진 파이프라인 및 인증·권한 프록시 (`GET /api/photos/{id}?size=thumb|full`)** <a id="photo-proxy"></a>:
  - 모든 캐릭터 정적 이미지(`heyagent-photos/personas/...`)와 사용자 첨부 사진(`heyagent-photos/users/...`)은 `ap-osaka-1` OCI 버킷에 불변 객체 키로 저장한다. 버킷 공개 URL이나 Presigned URL을 발급하지 않고 반드시 백엔드 엔드포인트가 권한을 검사해 바이트를 중계한다.
  - **사용자 사진**: 브라우저가 방향 보정 후 긴 변 1,000px 이하 JPEG(q0.8)를 전송한다. 서버는 JPEG 4 MiB 이하, 긴 변 1,000px 이하, 가로세로 장단비 4:1 이하를 확인하고 재인코딩으로 EXIF/GPS를 제거하고 원본과 긴 변 400px 이하 썸네일을 만든다. PUT 전에 각 불변 키를 `object_deletions`에 별도 커밋한다. 업로드 유효시간은 15분이며 PUT 제한시간은 잔여 시간 이내다. 편지 저장 시 해당 행 전부를 잠가 만료 전임을 검사하고 편지·첨부 생성과 삭제 대기 해제를 한 트랜잭션으로 처리한다. 만료·누락 시 커밋을 거부한다. 워커는 만료되고 참조 없는 키만 삭제하고 실패 시 지수 백오프한다. 지연 PUT은 매일 24시간 이상 된 사용자 객체와 활성 업로드·첨부 양쪽을 대조해 재수거한다. DB 상태 불명 시 삭제하지 않는다.
  - `internal/photos/objectstore/upload.go#Upload`은 원본과 썸네일에 같은 업로드 ID를 부여한다. 반환된 업로드는 동일 요청 안에서만 사용하며 편지 트랜잭션에서 두 행을 모두 확인한다.
  - **식별자**: 첨부마다 새 `letter_photos.id`를 발급한다. 정적 사진만 `catalog_photo_id`로 카탈로그를 참조한다. `sent_photo_ids`에는 카탈로그 ID를 기록한다. 프록시 경로는 `/api/photos/{id}`의 첨부 UUID와 `/api/avatars/{persona_id}`를 분리한다. 인가 후에만 조건부 요청을 처리한다.
  - **3종 열람 권한 규칙**: ① 캐릭터 프로필 아바타는 로그인 세션(및 랜딩 미리보기 허용 목록) 확인, ② 캐릭터 첨부 정적 일상 사진(`persona_catalog`)은 요청 사용자가 해당 사진이 첨부돼 배달 완료(`delivered_at IS NOT NULL`)된 편지를 보유했는지 확인, ③ 사용자 첨부 사진(`user_upload`)은 해당 스레드 소유자(`user_id`) 본인인지 확인(Admin 포함 타 사용자 열람 차단).
  - 객체 키가 불변이므로 `Cache-Control: private, no-cache`와 강한 `ETag`를 내려 `304 Not Modified`로 OCI GET 호출을 아끼고, 로그아웃 응답에는 `Clear-Site-Data: "cache"`를 포함한다.

`internal/httpapi/mail.go`는 세션 소유자의 우편함, 상대 탐색, 즐겨찾기와 편지 읽기·쓰기를 제공한다. 첫 편지는 프로필을 채우기 전에도 허용하며 비어 있는 프로필은 없는 값으로 전달한다.

`cmd/heyagent/penpals.go#penpals`는 DB가 설정되면 16인 초기 상태와 우편함을 연결한다. 유료 프로젝트의 키, 검증된 모델 한 개와 백만 토큰당 마이크로달러 단가표가 필요하다. `HEYAGENT_PAID_FLEX=1`일 때만 생성 워커를 기동한다. `HEYAGENT_MODEL`은 `HEYAGENT_RATES_JSON`의 키이며 각 항목은 `Input`, `Output`, `Thinking`, `Cap` 정수 필드와 선택적 `Level` 문자열 필드(`minimal`/`low`/`medium`/`high`/`xhigh`)로 구성한다. `Cap`은 사고 토큰 상한이고, Gemini 4 계열처럼 `Level`을 지정하면 `Thinking == Output`을 검증한 뒤 `thinkingConfig.thinkingLevel`과 합산 `maxOutputTokens = output + Cap`을 전송·검증한다(`Level` 생략 시 기존 `thinkingBudget`). DB의 모델 허용 목록·예산·정지 설정도 별도로 검사한다. 정적 자산 동기화 출력은 `HEYAGENT_CATALOG_JSON`에 주입한다. 미설정 시 캐릭터 사진을 제안하지 않는다.

## Admin 관측·감사·수동 제어 (`Admin` · `WorldView`) <a id="admin-observability"></a>

Admin 화면은 데스크톱 와이드 운영 대시보드(`/admin`)와 독립 월드 모델 화면(`/admin/world`, `펜팔들의 하루`)으로 분리한다. 두 화면과 `/api/admin/*` 엔드포인트는 **편지·노트·관계 기억 본문과 사용자 첨부 사진, 추천인 신원을 제외**한 채 아래 기능만 제공한다. 화면 구성, 실효 가동 상태 배너(`workerEnabled`/`paused`/예산/휴면), 16인×7일 타임라인과 `daily_anchors` 표현 규칙은 [운영 대시보드·월드 뷰 UI 설계](admin-and-world-ui.md)에서 관리한다.

1. **예산·사용자별 비용과 답장 작업 큐 (`/admin`)**: UTC 월 예산 스택 게이지, `답장 생성(reply)` vs `공용 월드 틱(world_tick)` 분리 집계, 최근 7일 호출 막대 차트, 사용자별 누적 비용, 답장 작업 상태 목록.
2. **LLM 호출 감사 로그 (`GET /api/admin/llm-calls`)**: `ai_budget_ledger` 기반의 사유·관여 사용자·캐릭터·모델·오류 코드·토큰·비용·지연 시간과 사용자·펜팔·사유·상태 4종 필터.
3. **월드 관측 (`GET /api/admin/world-status`, `/admin/world`)**: `workerEnabled`를 포함한 실효 가동 상태, `D-14` 휴면 게이지, 16인×7일 타임라인·사건 밀도 보드, 캐릭터별 공개 메타·장기 목표·`daily_anchors`·`persona_episodes`·공개 `persona_events`.
4. **수동 제어 API**: ① 초대(24시간)·복구(15분) 링크 발급(`POST /api/admin/invites`, `POST /api/admin/recovery-codes`), ② 월 예산(USD)·허용 모델·`ai_calls_paused` 변경(`PATCH /api/admin/settings`), ③ 보류 답장 재시도·포기(`POST /api/admin/reply-jobs/{id}/retry`, `POST /api/admin/reply-jobs/{id}/abandon`), ④ 캐릭터 월드 틱 수동 1회 실행·일시정지 토글(`POST /api/admin/world/{persona_id}/tick`, `PATCH /api/admin/world/{persona_id}/pause`).

사용자 화면의 동작은 [우편함에서 프로필까지](goals-and-scope.md#mail-screens)를 따른다.
