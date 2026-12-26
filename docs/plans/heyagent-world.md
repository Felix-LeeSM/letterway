---
type: Plan
title: heyagent 월드 엔진
description: 캐릭터가 현실의 사건을 접하고 선택한 결과가 일상과 편지에 남는 과정, 로컬 실험 범위와 검증 기준.
tags: [plan, heyagent, simulation]
status: draft
---

# heyagent 월드 엔진

[캐릭터·세계선·기억 설계](heyagent/persona-and-memory.md#shared-world)의 시뮬레이션 상세 문서다. 사용자가 한동안 편지를 쓰지 않아도 캐릭터의 삶은 이어지며, 사용자는 그 캐릭터가 들려주기로 한 일부만 답장으로 접한다. **제약과 시간·사건 밀도는 코드가 잡고, 실제 생활 에피소드의 디테일과 한 줄 근황은 주 2회 백그라운드 월드 LLM이 생성**해 대본 고갈과 설정 붕괴를 함께 막는다.

## 현재 로컬 시안과 확장 목표 <a id="prototype"></a>

개발용 화면 `/prototype/penpal/world`에는 같은 달력을 쓰는 일본어 펜팔 4명(`하루카·아오이·나츠·린`)과 영어 펜팔 2명(`Sam·Mia`)이 구현되어 있다. 7일·30일·365일씩 시간을 진행하고 한 명의 답장을 기다리면서 다른 사람에게 편지를 쓸 수 있다. 이 디렉터리는 로컬 Git 제외 경로(`.git/info/exclude`)에 있으므로 저장소 전환([M1](heyagent/milestones.md#m1)) 전에 보존한다.

- 현재 시안은 정적 배열(`photo`·`cooking`)에서 해마다 목표 하나를 고르는 순수 규칙 프로토타입이며, 편지를 보낼 때만 로컬 추론 서버의 Qwen3.5-9B(`qwen35-9b`)에 한 번 요청한다.
- 정식 구현에서는 순수 정적 배열의 대본 고갈 한계를 넘기 위해 **주기적 하이브리드 월드 틱(코드 씨앗 + 주 2회 백그라운드 LLM + 14일 무접속 휴면 정지)**으로 확장한다. [M0](heyagent/milestones.md#m0)에서 UI 시안 기준 대표 6인(`haruka`, `ren`, `kenji`, `sam`, `claire`, `noah`)으로 연속 월드 틱과 단일 호출 답장 JSON을 먼저 검증한 뒤, [M3](heyagent/milestones.md#m3) 오픈 전에 이 시안의 고유 인물(`aoi`, `natsu`, `rin`)을 포함한 **[16인(`JP 8 : EN 8`) 풀](heyagent/persona-and-memory.md#persona-roster)**로 확장한다.

## 한 사건이 편지에 이르기까지 <a id="layers"></a>

| 범위 | 보관하는 사실 | 예시 |
| --- | --- | --- |
| 현실·카탈로그(코드 씨앗) | 현지 계절·요일, 변화 밀도 주사위, 공개 카탈로그(`work_id`) 작품·행사 일정 | 12월 말 평일 저녁, 이번 주말 동네 사진전 개최, 밀도=`goal_progress_or_hiccup`. |
| 개인의 삶(공용 월드 틱) | 월드 LLM이 갱신한 공용 에피소드·일상 단서(`persona_world_state`)와 관람 기록(`persona_events`) | 암실 인화지를 고르다 주문을 하루 놓쳤고, 주말에는 추천받은 영화를 봤다. |
| 펜팔 관계(격리) | 사용자 발신 원문, 둘 사이의 약속(`open_loops`), 공유한 농담(`shared_moments`) | 인화 결과를 묻던 사용자 A에게 흔들린 사진 일화를 전하거나 약속한 영화 후기를 보낸다. |

같은 도시에 사는 두 캐릭터에게 동일한 공개 행사가 씨앗으로 주어질 수 있으나 캐릭터끼리 서로 알거나 사적인 사건이 엮이지는 않는다. 같은 캐릭터와 편지를 쓰는 여러 사용자는 그 캐릭터의 확정된 공용 삶을 공유하며, [공개 카탈로그 추천과 사생활 격리 규칙](heyagent/persona-and-memory.md#catalog-recommendations)을 따른다.

## 코드가 쥐는 씨앗과 월드 LLM이 쓰는 전개 <a id="scenarios"></a>

무제약 자유 일기 생성의 두 가지 고질병(몇 주 만에 퇴사·이사하는 **막장 설정 붕괴**와 매번 “비 보며 차 마심”만 나오는 **무한 평온 루프**)을 막기 위해 코드와 LLM의 책임을 아래처럼 나눈다.

| 구성 요소 | 순수 코드(`internal/world`)가 결정하는 입력 | 월드 LLM(`world_tick`)이 생성하는 공용 출력 |
| --- | --- | --- |
| 불변 정체성 경계 | 직업, 거주 도시, 가족 구성, 고정 주변 인물 3~5명 명단(변경 금지 검사) | 불변 경계 안에서 자연스럽게 이어지는 주변 인물 안부와 직장·동네 소묘 |
| 변화 밀도 주사위 | `routine_variation 60%` / `goal_progress_or_hiccup 25%` / `social_or_local_happening 15%` (동일 패턴 과밀 방지) | 주사위 등급에 맞춘 이번 3~4일간의 생활 에피소드 1건(`episode_summary`) |
| 장기 목표·계절 흐름 | 캐릭터 현지 날짜·계절·요일, 현재 진행 중인 취미·목표 경과 일수 | 목표 진행 메모(`active_goal_note`)와 `펜팔 찾기` 카드용 한 줄 근황(`current_status`, 25자 이내) |
| 공용 문화·일상 단서 | 해당 구간의 공개 행사 및 정산 완료된 추천 관람(`persona_events`) | 사용자 A·B 누가 물어도 일관되게 답할 식사·통근길·소품 단서(`daily_anchors`)와 사진 태그(`photo_tag?`) |

정적 캐릭터 시트의 다국어 문구만 [NaturalText](../architecture/persona-text.md#natural-text)로 검증하며, 월드 틱의 런타임 JSON 출력과 DB 저장 값은 일반 UTF-8 문자열을 사용한다.

## 누구에게 무엇이 중요한가 <a id="interests"></a>

캐릭터마다 출생지·거주 도시·직업·근무 시간대·소비 기준·고정 주변 인물(3~5명)과 함께 무엇에 열광하고 무엇에 무관심한지를 분명히 가른다. 모든 캐릭터가 영화나 유행 음악을 좋아할 필요는 없으며, 전체 16명의 관심사·비관심사 배치는 [16인 캐릭터 풀 배치표](heyagent/persona-and-memory.md#persona-roster)를 기준으로 삼는다.

## 주기·고정 위상 분산·휴면·공백 복귀 규칙 <a id="advance"></a>

`internal/world/store`는 캐릭터 행을 잠근 뒤 만기 관람을 정산하고 공개 ID와 상태만 조회한다. 미완료 일정은 최대 3건이며 관람 시각 이전의 스냅샷에는 관람 결과가 없다. 틱은 예산과 점유 세대를 함께 확정하고 완료 시 동일 세대와 버전을 확인한다.

`internal/world/store/seed.go#SeedWorld`는 검증된 16인 시트의 고정 순서대로 누락 행만 추가한다. `internal/world/schedule.go#NextSlot`의 기준 시각은 Unix epoch다. 실제 작업 점유와 활동 저장은 워커와 인증 계층이 담당한다.

1. **고정 위상 분산 갱신**: 활성 운영 중에는 캐릭터 16명마다 84시간(3.5일) 주기를 유지하되, `next_tick_at`을 `now + 84h`가 아니라 **고정 기준 시각(epoch) + 캐릭터 고정 오프셋(`idx × 5.25시간`) 모듈로 84시간**으로 계산한다. 덕분에 휴면 복귀나 재시도가 발생해도 16인의 스케줄이 한 시각으로 몰리지 않는다. 만기가 되면 캐릭터 행 락(`SELECT ... FOR UPDATE`) 안에서 만기 관람 예약을 먼저 정산한 뒤 `purpose='world_tick'` 예산을 예약해 Gemini Flex를 1회 호출한다(월 ~130회, 월 ~\$0.25).
2. **실패 백오프와 이월 시 `pending_catchup` 해제**: 일시 오류나 JSON 검증 실패 시 최대 3회 백오프 재시도(`10분 → 30분 → 2시간`, `status = 'retrying'` 동안 `next_attempt_at <= now` 전 재실행 금지)하고, 3회 재시도가 모두 실패하면 직전 `persona_world_state`를 보존한 채 `status = 'error'`·`pending_catchup = false`·`attempt_count = 0`으로 정리하고 다음 정규 84시간 슬롯(`next_slot(now, idx)`)으로 이월해 무한 과금 루프를 차단한다.
3. **Day 0 대기(`awaiting_first_login`), 14일 무접속 휴면(`>=`), 캐릭터별 `pending_catchup` 복귀**: 최초 배포 후 첫 로그인 전(`last_user_active_at IS NULL`)에는 `world_scheduler_state = 'awaiting_first_login'`으로 두고, 첫 인증 활동 시 단일 트랜잭션에서 `active`로 전환하면서 16인 전원의 `next_tick_at = next_slot(now, idx)`를 재기준화(`pending_catchup = false` 유지)해 첫 로그인이 배포 후 84시간 뒤에 일어나도 동시 틱 폭주나 공백 0일 `catchup_once`를 오발하지 않게 한다. 활성 운영 중 `now - last_user_active_at >= 14일`이면 `paused_idle`로 일시정지한다. 활동 갱신 전에 직전 활동과의 간격을 검사한다. 휴면 경계를 폴링하지 못해도 336시간 이상이면 휴면 복귀로 처리한다. 활동이 재개되면 단일 트랜잭션에서 `world_scheduler_state = 'active'`로 되돌리면서 16인 전원의 `persona_world_state.pending_catchup = true`를 설정한다. 복귀 시 수동 정지는 보존하고 이전 재시도 횟수·다음 시각·점유를 초기화하며 점유 세대는 증가시킨다. 정규 틱도 한 주기 이상 밀리면 점유 시 `pending_catchup=true`를 저장해 재시도까지 요약 모드를 유지한다. 편지가 온 캐릭터는 수동 일시정지(`status = 'paused'`)·예산 보호·백오프 대기(`retrying`) 상태가 아닐 때만 `reply_worker` 진입 전 선행 `catchup_once`를 최대 1회 시도하고(실패·일시정지·예산 보호 시 직전 `persona_world_state`로 답장 생성을 계속 진행), 나머지 캐릭터는 `world_tick_worker`가 동시성 1로 순차 `catchup_once`를 수행한 뒤 성공 또는 3회 재시도 이월 시 자기 행의 `pending_catchup = false`를 내려 16인 모두 누락·중복·무한 루프 없이 복귀한다.
4. **사생활 무오염 격리**: 월드 틱 워커는 사용자 편지(`letters`), 사용자 첨부 사진(`letter_photos`), 사용자 프로필, 관계 기억 테이블에 접근하지 않는다.

### 고정 위상 분산·다중 캐릭터 휴면 복귀 최소 예제 <a id="life-example"></a>

아래 Python 예제는 ① Day 0 `awaiting_first_login`에서 즉시(2시간째) 또는 지연(90시간·180시간째) 첫 로그인 시 16인 `next_tick_at`을 `next_slot(now, idx)`로 재기준화해 `catchup_once` 오발·동시 폭주 모두 없음, ② 정확히 14일(`336시간`) 도달 시 `paused_idle` 전환 및 짧은·긴 휴면 복귀 시 다중 캐릭터 `pending_catchup` 1회 실행과 고정 위상(`idx * 5.25h mod 84h`) 보존, ③ 수동 `paused` 캐릭터 차단, ④ `catchup_once` 실패 시 백오프 대기(`retrying`)와 3회 재시도 소진 후 `pending_catchup = False` 이월(무한 루프 차단)을 검증한다.

```python
import math
from dataclasses import dataclass

TICK_HOURS = 84.0
IDLE_LIMIT_HOURS = 14 * 24.0
BACKOFF_HOURS = (10 / 60.0, 30 / 60.0, 2.0)

@dataclass
class PersonaTickState:
    next_tick_h: float
    status: str = "ok"  # ok | retrying | error | paused
    pending_catchup: bool = False
    attempt_count: int = 0
    next_attempt_h: float | None = None

def next_slot(after_h, persona_idx):
    offset = persona_idx * (TICK_HOURS / 16.0)  # 5.25h 간격 고정 분산
    k = math.floor((after_h - offset) / TICK_HOURS) + 1
    return offset + k * TICK_HOURS

def sync_scheduler(now_h, last_active_h, scheduler_state, personas, *, activity=False):
    if activity:
        if last_active_h is not None and now_h - last_active_h >= IDLE_LIMIT_HOURS:
            scheduler_state = "paused_idle"
        last_active_h = now_h
    if last_active_h is None:
        return "awaiting_first_login"
    if now_h - last_active_h >= IDLE_LIMIT_HOURS:
        return "paused_idle"
    if scheduler_state == "awaiting_first_login":
        for idx, p in personas.items():
            p.next_tick_h = next_slot(now_h, idx)  # 지연 첫 로그인 시 동시 폭주 방지
            p.pending_catchup = False
        return "active"
    if scheduler_state == "paused_idle":
        for p in personas.values():
            p.pending_catchup = True
            if p.status != "paused":
                p.status = "ok"
            p.attempt_count = 0
            p.next_attempt_h = None
        return "active"
    return scheduler_state

def next_persona_tick(now_h, persona_idx, p, scheduler_state):
    if scheduler_state != "active" or p.status == "paused":
        return None
    if p.status == "retrying":
        if p.next_attempt_h is None or now_h < p.next_attempt_h:
            return None
        return "catchup_once" if p.pending_catchup else "regular_tick"
    if p.pending_catchup:
        return "catchup_once"
    if now_h < p.next_tick_h:
        return None
    return "catchup_once" if now_h - p.next_tick_h >= TICK_HOURS else "regular_tick"

def claim_tick(now_h, idx, p, scheduler_state):
    mode = next_persona_tick(now_h, idx, p, scheduler_state)
    if mode == "catchup_once":
        p.pending_catchup = True
    return mode

def finish_tick(now_h, persona_idx, p, succeeded):
    if succeeded:
        p.status = "ok"
        p.pending_catchup = False
        p.attempt_count = 0
        p.next_attempt_h = None
        p.next_tick_h = next_slot(now_h, persona_idx)
        return
    if p.attempt_count < len(BACKOFF_HOURS):
        delay_h = BACKOFF_HOURS[p.attempt_count]
        p.attempt_count += 1
        p.status = "retrying"
        p.next_attempt_h = now_h + delay_h
        return
    # 3회 백오프 재시도 모두 실패: 다음 84h 슬롯 이월 및 pending_catchup 해제
    p.status = "error"
    p.pending_catchup = False
    p.attempt_count = 0
    p.next_attempt_h = None
    p.next_tick_h = next_slot(now_h, persona_idx)

# 1) Day 0 시딩 → 지연 첫 로그인(90h, 180h)에서도 16인 동시 폭주·오발 없음
for first_login_h in (2.0, 90.0, 180.0):
    personas = {i: PersonaTickState(next_slot(0.0, i)) for i in range(16)}
    state = sync_scheduler(1.0, None, "awaiting_first_login", personas)
    assert state == "awaiting_first_login"
    state = sync_scheduler(first_login_h, None, state, personas, activity=True)
    assert state == "active"
    assert all(next_persona_tick(first_login_h, i, personas[i], state) is None for i in range(16))
    assert all(math.isclose((personas[i].next_tick_h - i * 5.25) % TICK_HOURS, 0.0) for i in range(16))

# 2) 정확히 14일(336h) 경계 휴면 진입, 짧은 휴면 복귀 시 다중 캐릭터 1회 실행 및 paused 차단
personas = {i: PersonaTickState(next_slot(335.0, i)) for i in (0, 1, 2)}
personas[2].status = "paused"
state = sync_scheduler(2.0 + IDLE_LIMIT_HOURS, 2.0, "active", personas)
assert state == "paused_idle"
state = sync_scheduler(339.0, 2.0, state, personas, activity=True)
assert state == "active"
assert next_persona_tick(339.0, 2, personas[2], state) is None  # 수동 paused 차단
assert next_persona_tick(339.0, 0, personas[0], state) == "catchup_once"
finish_tick(339.0, 0, personas[0], succeeded=True)
assert next_persona_tick(339.0, 0, personas[0], state) is None

# 3) catchup_once 연속 실패 → 3회 백오프 대기 준수 → 소진 시 pending_catchup 해제·이월
t = 339.0
assert next_persona_tick(t, 1, personas[1], state) == "catchup_once"
for delay_h in BACKOFF_HOURS:
    finish_tick(t, 1, personas[1], succeeded=False)
    assert personas[1].status == "retrying" and personas[1].pending_catchup is True
    assert next_persona_tick(t + delay_h / 2.0, 1, personas[1], state) is None  # 백오프 전 차단
    t += delay_h
    assert next_persona_tick(t, 1, personas[1], state) == "catchup_once"
finish_tick(t, 1, personas[1], succeeded=False)  # 3번째 재시도도 실패 → 이월
assert personas[1].status == "error" and personas[1].pending_catchup is False
assert next_persona_tick(t, 1, personas[1], state) is None  # 무한 재시도 없음

# 4) 45일 시점 장기 휴면 복귀 시 고정 오프셋(3 * 5.25 = 15.75h) 위상 보존
personas = {3: PersonaTickState(next_slot(0.0, 3))}
calls = []
last_active_h = 0.0
state = "active"
for hour in range(0, 45 * 24, 6):
    state = sync_scheduler(float(hour), last_active_h, state, personas)
    mode = claim_tick(float(hour), 3, personas[3], state)
    if mode:
        calls.append((hour, mode))
        finish_tick(float(hour), 3, personas[3], succeeded=True)
assert len(calls) == 4 and state == "paused_idle"

state = sync_scheduler(45 * 24.0, last_active_h, state, personas, activity=True)
last_active_h = 45 * 24.0
assert next_persona_tick(last_active_h, 3, personas[3], state) == "catchup_once"
finish_tick(last_active_h, 3, personas[3], succeeded=True)
assert math.isclose((personas[3].next_tick_h - 3 * 5.25) % TICK_HOURS, 0.0)

# 5) 휴면 경계 폴링 누락과 복귀 전 재시도 소진
ps = {i: PersonaTickState(next_slot(335, i)) for i in range(16)}
ps[0] = PersonaTickState(335, "retrying", False, 3, 337.5)
ps[1].status = "paused"
state = sync_scheduler(337, 0, "active", ps, activity=True)
assert all(p.pending_catchup for p in ps.values())
assert claim_tick(337, 1, ps[1], state) is None
assert claim_tick(337, 0, ps[0], state) == "catchup_once"
finish_tick(337, 0, ps[0], False)
assert ps[0].status == "retrying" and ps[0].attempt_count == 1

# 6) 장기 지연으로 선택한 모드는 실패 후에도 유지
p = PersonaTickState(84)
assert claim_tick(170, 0, p, "active") == "catchup_once"
finish_tick(170, 0, p, False)
assert claim_tick(171, 0, p, "active") == "catchup_once"
```

## 일상을 필요할 때 묘사하기 <a id="daily"></a>

매 끼니마다 LLM을 부르지 않고, 주 2회 월드 틱이 갱신해 둔 `daily_anchors`(최근 3~4일간의 대표 식사·간식·통근길 풍경·작은 습관 단서)를 답장 프롬프트의 공용 스냅샷에 포함한다. 덕분에 같은 구간에 A와 B가 각각 점심이나 출근길 안부를 물어도 서로 모순 없는 일관된 디테일이 나오고, 깊은 속내를 꺼낼지는 관계의 `tone_stage`와 [2단계 공개·경계 지침](heyagent/persona-and-memory.md#persona-sheet)이 제어한다.

## 현실 정보와 문화 경험 <a id="reality"></a>

- POC에서는 현지 날짜·요일·계절과 사전 준비한 공개 작품·행사 카탈로그(`work_catalog`)를 사용한다. 아직 공개되지 않은 작품이나 완료 근거(`persona_events`)가 없는 관람·독서·참석을 경험담으로 지어내지 않는다.
- 같은 지역 축제라도 사진 애호가는 촬영 장소를 찾고, 인파를 피하는 캐릭터는 우회로를 택하며, 무관심한 캐릭터는 언급조차 하지 않도록 캐릭터 관심사·비관심사를 씨앗과 함께 전달한다.
- 외부 현실 정보 자동 수집은 후속 검토 대상이다. 추후 도입하더라도 지역·기간별 공개 자료만 단방향 캐시해 로컬에서 필터링하며 사용자 편지나 추천인 정보를 외부 조회에 절대 전송하지 않는다.

## 사진을 주고받는 경우 (OCI 버킷 · Nano Banana 전원 제작 · 사용자 첨부) <a id="images"></a>

POC의 사진은 두 갈래로 구성하며 모두 **OCI Object Storage(`heyagent-photos`, `ap-osaka-1`)**에 저장하고 [3종 권한 백엔드 사진 프록시](heyagent/architecture.md#photo-proxy)로만 전달한다.

1. **캐릭터 아바타 및 일상 스냅샷 (`image-generator` / Nano Banana 전원 새로 제작)**: 기존 시안 6인을 포함한 16인 전원 프로필 아바타(16장)와 캐릭터별 일상 스냅샷(각 2장 = 32장, 얼굴 비노출 1인칭 폰카)을 에이전트가 제작 단계에서 새로 생성해 OCI 버킷에 동기화한다. 실제 펜팔 사이트(GlobalPenfriends) 일반 사용자 사진처럼 **평범한 얼굴·표정**, **페르소나를 반영한 다양한 일상 배경과 구도(방 벽 전면 셀카·식당 테이블·지하철 승강장·산책길 옆모습 등)**, **과도하지 않은 해상도(아바타 `400×400px` JPEG, 일상 스냅샷 긴 변 `800px` 이하 JPEG)**로 맞춰 AI 화보 티를 없앤다. 월드 틱의 `photo_tag`(allowlist 검증)와 맞는 답장에서 아직 그 사용자에게 보낸 적 없는 사진만 `photo_cadence`에 따라 최대 1장 동봉한다.
2. **사용자 편지 사진 첨부**: 사용자가 편지를 쓸 때 사진 `0~2장`을 첨부할 수 있다(브라우저 `1000px` 리사이즈 → 서버 EXIF/GPS 제거·재인코딩·`400px` 썸네일 생성 → OCI 버킷 저장). 첨부 사진은 답장 생성 시 Gemini Flex 멀티모달 비전 입력으로 함께 전달해 캐릭터가 사진 내용에 자연스럽게 반응하며, 타 사용자·Admin·`world_tick`에는 절대 노출하지 않는다.

운영 서버가 캐릭터 답장마다 실시간으로 이미지 생성 API를 호출하는 동적 첨부는 POC 이후 별도 예산 원장 분리 조건 아래서만 재검토한다.

## 검증할 장면 <a id="checks"></a>

- 연속 12회(약 6주 분량) 하이브리드 월드 틱을 실행했을 때 직업·거주지·주변 인물 같은 불변 전기가 붕괴하지 않고, 동시에 매 틱이 똑같은 차·날씨 묘사로 수렴하지 않는지 확인한다.
- 14일 무접속 이후 백그라운드 월드 틱 호출이 0회로 멈추고, 45일 뒤 복귀 시 1회 요약 틱만으로 공백이 자연스럽게 이어지는지 확인한다.
- 사용자 A·B가 같은 구간에 점심이나 근황을 물었을 때 공용 상태(`daily_anchors`, `current_status`)는 일치하고 A와 나눈 사적인 농담·추천인 정보는 B에게 넘어가지 않는지 확인한다.
- 같은 공개 축제 씨앗에 대해 참여, 회피, 통근 혼잡만 경험, 무관심 반응이 캐릭터 성향대로 갈리는지 확인한다.

## 설계 참고 <a id="references"></a>

[80억 분의 1](https://1in8b.life/ko/)에서 시기별 관심과 선택의 불확실성을, [Neighborly](https://neighborly.readthedocs.io/en/latest/life_events.html)에서 사건의 선행 조건과 전이를 참고한다. [FAtiMA](https://github.com/GAIPS/FAtiMA-Toolkit)와 [Ensemble](https://github.com/ensemble-engine/ensemble)은 사건 해석과 관계별 행동 단계 설계 시 참고하며 외부 엔진이나 [인생 생성 API](https://1in8b.life/ko/api/)는 연동하지 않는다.
