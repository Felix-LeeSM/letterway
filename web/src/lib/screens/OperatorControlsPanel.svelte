<script lang="ts">
import { untrack } from 'svelte';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import { Checkbox } from '#lib/components/ui/checkbox/index.ts';
import { Input } from '#lib/components/ui/input/index.ts';
import { Label } from '#lib/components/ui/label/index.ts';
import { NativeSelect } from '#lib/components/ui/native-select/index.ts';
import { Textarea } from '#lib/components/ui/textarea/index.ts';
import type { AdminReport } from '#lib/domain/operator.ts';

interface Props {
	data: AdminReport;
	busy: boolean;
	onIssueInvite: () => Promise<{ code?: string; error?: string }>;
	onIssueRecovery: (user: string) => Promise<{ code?: string; error?: string }>;
	onSaveSettings: (settings: {
		limit: number;
		models: string[];
		paused: boolean;
	}) => Promise<{ error?: string }>;
	onRetryJob: (jobId: string) => Promise<{ error?: string }>;
	onAbandonJob: (jobId: string) => Promise<{ error?: string }>;
	onOpenWorld?: () => void;
}

let {
	data,
	busy,
	onIssueInvite,
	onIssueRecovery,
	onSaveSettings,
	onRetryJob,
	onAbandonJob,
	onOpenWorld
}: Props = $props();

const uid = $props.id();
const limitId = `${uid}-limit`;
const modelId = `${uid}-model`;
const pauseId = `${uid}-pause`;

let limit = $state(untrack(() => data.limit / 1_000_000));
let model = $state(untrack(() => data.models[0] ?? ''));
let paused = $state(untrack(() => data.paused));
let user = $state('');
let link = $state('');
let error = $state('');

async function runCodeAction(fn: () => Promise<{ code?: string; error?: string }>): Promise<void> {
	link = '';
	error = '';
	const res = await fn();
	if (res.code) {
		link = `${location.origin}/#code=${res.code}`;
	}
	if (res.error) {
		error = res.error;
	}
}

async function runMutation(fn: () => Promise<{ error?: string }>): Promise<void> {
	link = '';
	error = '';
	const res = await fn();
	if (res.error) {
		error = res.error;
	}
}
</script>

<Card variant="bordered" class="gap-4 rounded-panel p-4 sm:p-5">
	<div class="flex flex-wrap items-center justify-between gap-2 border-b border-hairline pb-3">
		<h2 class="text-base font-bold text-ink-1">운영 설정</h2>
		{#if onOpenWorld}
			<Button variant="ghost" size="text" class="text-accent hover:underline" onclick={onOpenWorld}>
				월드 제어 열기
			</Button>
		{/if}
	</div>

	<fieldset disabled={busy} class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-4">
		<div class="grid min-w-0 gap-2.5">
			<h3 class="text-caption font-bold text-ink-2">일회용 링크</h3>
			<Button class="min-h-11 w-full rounded-tile text-sm" onclick={() => void runCodeAction(onIssueInvite)}>
				초대 발급 · 24시간
			</Button>
			<NativeSelect
				aria-label="복구할 계정"
				class="min-h-10 bg-tile text-sm"
				bind:value={user}
				onchange={() => {
					link = '';
				}}
			>
				<option value="">복구할 계정 선택</option>
				{#each data.users as u (u.id)}
					<option value={u.id}>{u.name || ''} #{u.id}</option>
				{/each}
			</NativeSelect>
			<Button
				class="min-h-11 w-full rounded-tile text-sm"
				disabled={!user}
				onclick={() => void runCodeAction(() => onIssueRecovery(user))}
			>
				복구 링크 발급 · 15분
			</Button>
			{#if link}
				<div class="grid gap-2 rounded-tile bg-confirm-bg p-3 text-caption text-confirm-ink">
					<p>본인 확인 후 받는 사람에게만 전달하세요. 다시 조회할 수 없어요.</p>
					<Textarea class="p-2 text-xs" aria-label="발급한 링크" rows={2} readonly value={link} />
					<Button variant="outline" size="sm" class="rounded-tile" onclick={() => { link = ''; }}>
						링크 지우기
					</Button>
				</div>
			{/if}
		</div>

		<form
			class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-3 border-t border-hairline pt-4"
			onsubmit={(e) => {
				e.preventDefault();
				void runMutation(() =>
					onSaveSettings({
						limit: Math.round(limit * 1_000_000),
						models: model.trim() ? [model.trim()] : [],
						paused
					})
				);
			}}
		>
			<h3 class="text-caption font-bold text-ink-2">예산 · 호출 제어</h3>
			<div class="grid gap-1">
				<Label for={limitId} class="font-semibold">월 한도 (USD)</Label>
				<Input
					id={limitId}
					class="min-h-10 bg-tile text-sm"
					type="number"
					min="0"
					max="1000000"
					step="0.000001"
					required
					bind:value={limit}
				/>
			</div>
			<div class="grid gap-1">
				<Label for={modelId} class="font-semibold">서버에 설정한 모델 ID</Label>
				<Input id={modelId} class="min-h-10 bg-tile text-sm" required={!paused} bind:value={model} />
			</div>
			<Label for={pauseId} class="min-h-10 cursor-pointer gap-2 text-sm font-semibold">
				<Checkbox id={pauseId} bind:checked={paused} />
				<span>유료 호출 중지</span>
			</Label>
			<Button type="submit" class="min-h-11 w-full rounded-tile text-sm">예산 설정 저장</Button>
		</form>

		<div class="grid min-w-0 gap-2 border-t border-hairline pt-4">
			<h3 class="text-caption font-bold text-ink-2">보류 중인 답장</h3>
			{#each data.queue.filter((j) => j.status === 'failed_hold' || j.status === 'budget_hold') as j (j.id)}
				<div class="flex flex-wrap items-center justify-between gap-2 rounded-tile bg-tile p-2.5 text-caption">
					<strong class="min-w-0 truncate text-ink-1">#{j.id} · {j.persona}</strong>
					<div class="flex shrink-0 items-center gap-1.5">
						<Button
							size="sm"
							class="rounded-tile px-2.5 text-micro"
							onclick={() => void runMutation(() => onRetryJob(j.id))}
						>
							재시도
						</Button>
						<Button
							variant="destructive"
							size="sm"
							class="rounded-tile px-2.5 text-micro"
							onclick={() => {
								if (window.confirm('이번 묶음의 답장을 포기하고 다음 편지로 넘어갈까요?')) {
									void runMutation(() => onAbandonJob(j.id));
								}
							}}
						>
							포기
						</Button>
					</div>
				</div>
			{:else}
				<p class="rounded-tile bg-tile px-3 py-2.5 text-caption text-ink-3">보류된 답장이 없어요.</p>
			{/each}
		</div>
	</fieldset>

	{#if error}
		<p role="alert" class="rounded-tile bg-error-bg px-3 py-2 text-caption font-semibold text-error-ink">
			{error}
		</p>
	{/if}
</Card>
