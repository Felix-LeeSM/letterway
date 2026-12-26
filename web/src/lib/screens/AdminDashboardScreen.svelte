<script lang="ts">
import { ArrowRight, Globe2 } from '@lucide/svelte';
import { onMount } from 'svelte';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import { NativeSelect } from '#lib/components/ui/native-select/index.ts';
import {
	formatDateTime,
	formatUsd,
	runtimeToneToBadge,
	stageOf,
	summarizeCalls
} from '#lib/domain/operator.ts';
import OperatorControlsPanel from '#lib/screens/OperatorControlsPanel.svelte';
import OperatorHeader from '#lib/screens/OperatorHeader.svelte';
import { createOperatorState } from '#lib/state/operator.svelte.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

interface Props {
	onBack: () => void;
	onNavigate: (view: 'dashboard' | 'world') => void;
	onLogout: () => void;
}

let { onBack, onNavigate, onLogout }: Props = $props();

const ctrl = createOperatorState({
	notify: (message) => toast.show(message)
});

const maxDaily = $derived(Math.max(1, ...ctrl.dailyCounts.map((d) => d.count)));

const bannerToneClasses = {
	ok: 'border-ok-ink/25 bg-ok-bg text-ok-ink',
	danger: 'border-error-ink/25 bg-error-bg text-error-ink',
	warn: 'border-confirm-ink/25 bg-confirm-bg text-confirm-ink',
	info: 'border-info-ink/25 bg-info-bg text-info-ink'
} as const;

onMount(() => {
	void ctrl.reload();
	const timer = setInterval(() => {
		ctrl.elapsed += 1000;
	}, 1000);
	return () => clearInterval(timer);
});
</script>

<div class="min-h-dvh bg-canvas text-ink-1 [overflow-wrap:anywhere]">
	<OperatorHeader
		active="dashboard"
		title="운영 대시보드"
		busy={ctrl.busy}
		{onBack}
		{onNavigate}
		onReload={() => void ctrl.reload()}
		{onLogout}
	/>

	<main class="mx-auto grid max-w-6xl grid-cols-[minmax(0,1fr)] gap-5 px-4 py-6 sm:px-6">
		{#if ctrl.error}
			<p role="alert" class="rounded-panel border border-error-ink/25 bg-error-bg px-4 py-3 text-sm font-semibold text-error-ink">
				{ctrl.error}
			</p>
		{/if}

		{#if ctrl.report && ctrl.runtime}
			{@const data = ctrl.report}
			{@const runtime = ctrl.runtime}
			{@const tone = runtimeToneToBadge(runtime.tone)}
			<section class="grid gap-4 rounded-panel border p-4 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-center sm:p-5 {bannerToneClasses[tone as keyof typeof bannerToneClasses] ?? bannerToneClasses.info}">
				<div class="grid min-w-0 gap-1">
					<div class="flex flex-wrap items-center gap-2">
						<Badge tone="outline" class="border-transparent bg-card/85 px-2.5 text-micro text-ink-1">
							{runtime.badge}
						</Badge>
						<span class="text-micro font-semibold opacity-90 tnum">
							DB scheduler: {data.scheduler} · D-{runtime.idleDaysLeft}
						</span>
					</div>
					<h2 class="text-lg font-bold text-ink-1">{runtime.headline}</h2>
					<p class="text-caption leading-relaxed text-ink-2">{runtime.detail}</p>
				</div>
				<Button
					variant="outline"
					class="min-h-11 rounded-tile border-transparent bg-card px-4 text-caption text-accent hover:bg-tile"
					onclick={() => onNavigate('world')}
				>
					<Globe2 size={16} aria-hidden="true" />
					<span>펜팔들의 하루 열기</span>
					<ArrowRight size={15} aria-hidden="true" />
				</Button>
			</section>

			<div class="grid grid-cols-[minmax(0,1fr)] items-start gap-5 lg:grid-cols-12">
				<div class="grid min-w-0 gap-5 lg:col-span-8">
					<Card variant="bordered" class="gap-4 rounded-panel p-4 sm:p-5">
						<div class="flex flex-wrap items-baseline justify-between gap-2">
							<h2 class="text-caption font-bold text-ink-2">이번 달 예산 · UTC</h2>
							<span class="text-micro font-semibold text-ink-3 tnum">잔여 {formatUsd(ctrl.gauge.remaining, 4)}</span>
						</div>

						<div class="flex flex-wrap items-baseline gap-2 tnum">
							<strong class="text-2xl font-bold tracking-tight text-ink-1">{formatUsd(ctrl.gauge.spent)}</strong>
							<span class="text-sm font-medium text-ink-3">/ {formatUsd(data.limit)}</span>
						</div>

						<div
							class="flex h-3 w-full overflow-hidden rounded-full bg-tile"
							role="img"
							aria-label="월 예산 {formatUsd(data.limit)} 중 {formatUsd(ctrl.gauge.spent)} 사용, {formatUsd(ctrl.gauge.held)} 예약"
						>
							<span class="h-full w-(--w) bg-accent" style="--w: {ctrl.gauge.spentPct}%"></span>
							<span class="h-full w-(--w) bg-pending" style="--w: {ctrl.gauge.heldPct}%"></span>
						</div>

						<div class="flex flex-wrap items-center justify-between gap-2 text-micro text-ink-3 tnum">
							<span class="inline-flex items-center gap-1.5">
								<span class="size-2 rounded-full bg-accent" aria-hidden="true"></span>
								<span>사용 {ctrl.gauge.spentPct}%</span>
							</span>
							<span class="inline-flex items-center gap-1.5">
								<span class="size-2 rounded-full bg-pending" aria-hidden="true"></span>
								<span>예약·미확정 {formatUsd(ctrl.gauge.held)}</span>
							</span>
							<span class="font-bold text-ink-2">
								{data.paused ? '호출 중지' : data.workerEnabled ? '호출 허용' : '워커 꺼짐'}
							</span>
						</div>
					</Card>

					<section class="grid grid-cols-2 gap-3 sm:grid-cols-4">
						<Card variant="bordered" class="gap-1 rounded-panel p-3.5">
							<p class="text-micro font-bold text-ink-3">월 호출 수</p>
							<p class="text-lg font-bold text-ink-1 tnum">{ctrl.monthCalls.length.toLocaleString('en-US')}회</p>
						</Card>
						<Card variant="bordered" class="gap-1 rounded-panel p-3.5">
							<p class="text-micro font-bold text-ink-3">예약·미확정</p>
							<p class="text-lg font-bold text-ink-1 tnum">{formatUsd(ctrl.gauge.held, 4)}</p>
						</Card>
						<Card variant="bordered" class="gap-1 rounded-panel p-3.5">
							<p class="text-micro font-bold text-ink-3">활성 월드</p>
							<p class="text-lg font-bold text-ink-1 tnum">
								{ctrl.activePersonas}<span class="text-sm font-medium text-ink-3"> / {data.people.length}</span>
							</p>
						</Card>
						<Card variant="bordered" class="gap-1 rounded-panel p-3.5">
							<p class="text-micro font-bold text-ink-3">답장 작업 큐</p>
							<p class="text-lg font-bold text-ink-1 tnum">{data.queue.length}건</p>
						</Card>
					</section>

					<Card variant="bordered" class="gap-3 rounded-panel p-4 sm:p-5">
						<div class="flex items-center justify-between gap-2">
							<h2 class="text-base font-bold text-ink-1">최근 7일 호출 수</h2>
							<span class="text-micro text-ink-3 tnum">최대 {maxDaily}건</span>
						</div>
						<div class="grid h-36 grid-cols-7 items-end gap-2 pt-2">
							{#each ctrl.dailyCounts as d (d.day)}
								<div class="flex h-full min-w-0 flex-col items-center justify-end gap-1.5">
									<span class="text-micro font-semibold text-ink-3 tnum">{d.count}</span>
									<div class="flex h-20 w-full items-end justify-center">
										<span
											role="img"
											class="h-(--h) w-full max-w-8 rounded-t-sm {d.count > 0 ? 'bg-accent/85' : 'bg-tile'}"
											style="--h: {d.heightPct}%"
											aria-label="{d.day} {d.count}건"
										></span>
									</div>
									<span class="text-micro font-bold text-ink-2 tnum">{d.day.slice(5)}</span>
								</div>
							{/each}
						</div>
					</Card>

					<div class="grid grid-cols-[minmax(0,1fr)] gap-5 md:grid-cols-2">
						<Card variant="bordered" class="gap-2.5 rounded-panel p-4">
							<h2 class="text-base font-bold text-ink-1">목적 · 사용자별 비용</h2>
							{#each ['reply', 'world_tick'] as purpose (purpose)}
								<div class="grid gap-0.5 rounded-tile bg-tile p-3 text-caption">
									<strong class="text-ink-1">{purpose === 'reply' ? '답장 생성' : '공용 월드 틱'}</strong>
									<span class="text-ink-2 tnum">{summarizeCalls(ctrl.monthCalls.filter((c) => c.purpose === purpose))}</span>
								</div>
							{/each}
							{#each data.users as u (u.id)}
								<div class="grid gap-0.5 rounded-tile border border-hairline bg-card p-3 text-caption">
									<p class="font-bold text-ink-1 [overflow-wrap:anywhere]">{u.name || `사용자 #${u.id}`}</p>
									<p class="text-ink-2 tnum">{summarizeCalls(ctrl.monthCalls.filter((c) => c.user === u.id))}</p>
								</div>
							{:else}
								<p class="text-caption text-ink-3">등록된 사용자가 없어요.</p>
							{/each}
						</Card>

						<Card variant="bordered" class="gap-2.5 rounded-panel p-4">
							<div class="flex items-center justify-between gap-2">
								<h2 class="text-base font-bold text-ink-1">답장 작업 큐</h2>
								<span class="text-micro font-bold text-ink-3 tnum">{data.queue.length}건</span>
							</div>
							{#each data.queue as job (job.id)}
								<div class="grid gap-1 rounded-tile bg-tile p-3 text-caption">
									<div class="flex flex-wrap items-center justify-between gap-1">
										<strong class="text-ink-1">#{job.id} · {job.persona} · 사용자 #{job.user}</strong>
										<Badge tone="outline" class="text-micro">{job.status}</Badge>
									</div>
									<p class="text-micro text-ink-2 tnum">
										시도 {job.attempt}회 · {job.error || '오류 없음'} · 배달 {formatDateTime(job.due)}
									</p>
								</div>
							{:else}
								<p class="rounded-tile bg-tile px-3 py-6 text-center text-caption text-ink-3">
									대기 중인 답장 작업이 없어요.
								</p>
							{/each}
						</Card>
					</div>

					<Card variant="bordered" class="gap-3 rounded-panel p-4 sm:p-5">
						<div class="flex flex-wrap items-center justify-between gap-2">
							<h2 class="text-base font-bold text-ink-1">호출 감사 · {ctrl.filteredCalls.length}건</h2>
							<span class="text-micro text-ink-3">본문·사진·기억 원문 미포함</span>
						</div>

						<div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
							<NativeSelect aria-label="사용자" class="min-h-10 bg-tile text-caption font-semibold" bind:value={ctrl.filters.user}>
								<option value="">사용자 전체</option>
								{#each data.users as u (u.id)}
									<option value={u.id}>{u.name || u.id}</option>
								{/each}
							</NativeSelect>
							<NativeSelect aria-label="펜팔" class="min-h-10 bg-tile text-caption font-semibold" bind:value={ctrl.filters.persona}>
								<option value="">펜팔 전체</option>
								{#each data.people as p (p.id)}
									<option value={p.id}>{p.name || p.id}</option>
								{/each}
							</NativeSelect>
							<NativeSelect aria-label="사유" class="min-h-10 bg-tile text-caption font-semibold" bind:value={ctrl.filters.reason}>
								<option value="">사유 전체</option>
								{#each [...new Set(ctrl.calls.map((c) => c.reason))] as v (v)}
									<option value={v}>{v}</option>
								{/each}
							</NativeSelect>
							<NativeSelect aria-label="상태" class="min-h-10 bg-tile text-caption font-semibold" bind:value={ctrl.filters.status}>
								<option value="">상태 전체</option>
								{#each [...new Set(ctrl.calls.map((c) => c.status))] as v (v)}
									<option value={v}>{v}</option>
								{/each}
							</NativeSelect>
						</div>

						<div class="grid gap-2">
							{#each ctrl.filteredCalls as c (c.id)}
								<div class="grid gap-1 rounded-tile bg-tile px-3 py-2.5 text-caption">
									<div class="flex flex-wrap items-center justify-between gap-2">
										<div class="flex min-w-0 flex-wrap items-center gap-1.5">
											<strong class="text-ink-1">{c.reason}</strong>
											<Badge tone="outline" class="text-micro">{c.persona}</Badge>
											<Badge tone="outline" class="text-micro">{c.status}</Badge>
										</div>
										<span class="font-bold text-ink-1 tnum">{formatUsd(c.cost ?? 0)}</span>
									</div>
									<p class="text-micro text-ink-2 [overflow-wrap:anywhere] tnum">
										{formatDateTime(c.time)} · {c.user ? [c.name, c.handle ? `@${c.handle}` : '', `#${c.user}`].filter(Boolean).join(' ') : '공용 · 유저 무관'}
										· {c.model} · {c.error || '—'} · 작업 {c.ref} · 시도 {c.attempt}
									</p>
									<p class="text-micro text-ink-3 tnum">
										{c.catchup ? '공백 요약 · ' : ''}편지 {c.letters}통 · 사진 {c.photos ?? 0}장
										· 입력 {c.input ?? 0} · 출력 {c.output ?? 0} · 사고 {c.thinking ?? 0} · {c.latency ?? 0}ms
									</p>
								</div>
							{:else}
								<p class="rounded-tile bg-tile px-3 py-6 text-center text-caption text-ink-3">
									조건에 맞는 호출 기록이 없어요.
								</p>
							{/each}
						</div>
					</Card>
				</div>

				<aside class="grid min-w-0 gap-5 lg:col-span-4">
					{#key data}
						<OperatorControlsPanel
							{data}
							busy={ctrl.actionBusy}
							onIssueInvite={() => ctrl.issueInvite()}
							onIssueRecovery={(user) => ctrl.issueRecovery(user)}
							onSaveSettings={(settings) => ctrl.saveSettings(settings)}
							onRetryJob={(jobId) => ctrl.retryJob(jobId)}
							onAbandonJob={(jobId) => ctrl.abandonJob(jobId)}
							onOpenWorld={() => onNavigate('world')}
						/>
					{/key}

					<Card variant="bordered" class="gap-2.5 rounded-panel p-4">
						<div class="flex items-center justify-between gap-2">
							<h2 class="text-base font-bold text-ink-1">월드 상태 요약</h2>
							<Button variant="ghost" size="text" class="text-accent hover:underline" onclick={() => onNavigate('world')}>
								전체 보기
							</Button>
						</div>
						<p class="text-caption text-ink-2">
							16인 캐릭터 타임라인·일상 장면·에피소드는 전용 화면에서 확인하고 제어할 수 있어요.
						</p>
						<div class="flex flex-wrap gap-1.5">
							{#each ['정지', '실행 중', '재시도', '오류', '대기', '예정'] as label (label)}
								{@const count = data.people.filter((p) => stageOf(p, ctrl.now) === label).length}
								{#if count > 0}
									<Badge tone="neutral" class="px-2.5 py-1 text-micro tnum">{label} {count}</Badge>
								{/if}
							{/each}
						</div>
					</Card>
				</aside>
			</div>
		{:else if !ctrl.error}
			<p class="py-16 text-center text-caption text-ink-3">운영 현황을 불러오는 중…</p>
		{/if}
	</main>
</div>
