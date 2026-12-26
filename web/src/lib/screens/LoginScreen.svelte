<script lang="ts">
import { ChevronLeft, Fingerprint, KeyRound, Mail, Shield } from '@lucide/svelte';
import { ActionBar } from '#lib/components/ui/action-bar/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import { Input } from '#lib/components/ui/input/index.ts';
import { Label } from '#lib/components/ui/label/index.ts';
import { Separator } from '#lib/components/ui/separator/index.ts';

interface Props {
	code: string;
	recovery: boolean;
	ready: boolean;
	pending: boolean;
	error: string;
	onBack: () => void;
	onPasskey: () => void;
	onPreviewCode: (code: string) => Promise<string>;
	onClearCode: () => void;
}

let {
	code,
	recovery,
	ready,
	pending,
	error,
	onBack,
	onPasskey,
	onPreviewCode,
	onClearCode
}: Props = $props();

const uid = $props.id();
const inviteInputId = `${uid}-invite`;
const recoveryInputId = `${uid}-recovery`;

let inviteCode = $state('');
let inviteError = $state('');
let showRecovery = $state(false);
let recoveryCode = $state('');
let recoveryError = $state('');

async function handleInviteSubmit(event: SubmitEvent): Promise<void> {
	event.preventDefault();
	const trimmed = inviteCode.trim();
	if (!trimmed) {
		inviteError = '초대 코드를 입력해 주세요.';
		return;
	}
	inviteError = '';
	const err = await onPreviewCode(trimmed);
	if (err) {
		inviteError = err;
	} else {
		inviteCode = '';
	}
}

async function handleRecoverySubmit(event: SubmitEvent): Promise<void> {
	event.preventDefault();
	const trimmed = recoveryCode.trim();
	if (!trimmed) {
		recoveryError = '복구 코드를 입력해 주세요.';
		return;
	}
	recoveryError = '';
	const err = await onPreviewCode(trimmed);
	if (err) {
		recoveryError = err;
	} else {
		recoveryCode = '';
	}
}
</script>

<div class="flex min-h-0 flex-1 flex-col bg-canvas">
	<ActionBar class="min-h-13 justify-start gap-1.5 bg-card px-2 py-1.5">
		<Button variant="ghost" size="icon" aria-label="랜딩 화면으로" onclick={onBack}>
			<ChevronLeft size={22} strokeWidth={2.2} aria-hidden="true" />
		</Button>
		<span class="pp-serif text-sm font-bold text-ink-2">heyagent</span>
	</ActionBar>

	<div class="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)] content-start gap-4 overflow-y-auto px-4 pt-6 pb-8">
		{#if error}
			<p role="alert" class="rounded-tile bg-error-bg p-3 text-caption font-semibold text-error-ink">
				{error}
			</p>
		{/if}

		<section class="grid gap-2 px-1">
			<span class="flex size-11 items-center justify-center rounded-panel bg-accent-soft text-accent" aria-hidden="true">
				<Mail size={20} strokeWidth={2.1} aria-hidden="true" />
			</span>
			<h1 class="mt-1 text-2xl font-bold tracking-tight text-ink-1">
				{code ? (recovery ? '새 기기로 이어가세요' : '초대장이 도착했어요') : '로그인'}
			</h1>
			<p class="text-sm leading-relaxed text-ink-2">
				{code ? '패스키를 등록하면 바로 우편함이 열려요.' : '패스키나 초대 코드로 우편함을 열어요.'}
			</p>
		</section>

		{#if code}
			<Card variant="bordered" class="rounded-panel p-4 text-sm leading-relaxed text-ink-2">
				대화 상대는 AI예요. 운영자는 저장된 편지와 사진을 볼 수 있어요. 장애가 나면 계정과 편지, 사진이 사라질 수 있어요.
			</Card>

			<Card variant="bordered" class="gap-2.5 rounded-panel p-4">
				<Button class="min-h-12 w-full rounded-tile text-body" disabled={!ready || pending} onclick={onPasskey}>
					<KeyRound size={18} strokeWidth={2.1} aria-hidden="true" />
					<span>{pending ? '확인 중…' : recovery ? '이 기기에 패스키 추가' : '패스키로 가입하기'}</span>
				</Button>
				<Button variant="outline" class="min-h-10 w-full rounded-tile text-caption text-ink-2" disabled={pending} onclick={onClearCode}>
					다른 코드 입력
				</Button>
			</Card>
		{:else}
			<Card variant="bordered" class="gap-3 rounded-panel p-4">
				<Button class="min-h-12 w-full rounded-tile text-body" disabled={!ready || pending} onclick={onPasskey}>
					<Fingerprint size={18} strokeWidth={2.1} aria-hidden="true" />
					<span>{pending ? '확인 중…' : '패스키로 로그인'}</span>
				</Button>

				<div class="flex items-center gap-2.5 text-micro font-semibold text-ink-3">
					<Separator class="flex-1" />
					<span>또는</span>
					<Separator class="flex-1" />
				</div>

				<form class="grid gap-2" onsubmit={handleInviteSubmit} novalidate>
					<Label for={inviteInputId}>초대 코드로 시작</Label>
					<div class="flex min-w-0 items-stretch gap-2">
						<Input
							id={inviteInputId}
							bind:value={inviteCode}
							placeholder="초대 코드 입력"
							autocomplete="one-time-code"
							class="flex-1 bg-tile/60 text-sm"
						/>
						<Button type="submit" variant="secondary" class="min-h-11 rounded-tile border border-hairline px-3.5 text-caption text-ink-1" disabled={pending}>
							<KeyRound size={14} strokeWidth={2.2} aria-hidden="true" />
							<span>입장</span>
						</Button>
					</div>
					{#if inviteError}
						<p role="alert" class="text-micro font-semibold text-error-ink">{inviteError}</p>
					{/if}
				</form>

				<div class="border-t border-hairline pt-2.5">
					<Button
						variant="ghost"
						class="min-h-10 w-full rounded-tile text-caption"
						aria-expanded={showRecovery}
						onclick={() => {
							showRecovery = !showRecovery;
							recoveryError = '';
						}}
					>
						<Shield size={14} strokeWidth={2} aria-hidden="true" />
						<span>{showRecovery ? '복구 코드 입력 닫기' : '새 기기 · 복구 코드로 로그인'}</span>
					</Button>

					{#if showRecovery}
						<form class="mt-2 grid gap-2" onsubmit={handleRecoverySubmit} novalidate>
							<Label for={recoveryInputId} class="text-micro text-ink-2">1회용 복구 코드</Label>
							<div class="flex min-w-0 items-stretch gap-2">
								<Input
									id={recoveryInputId}
									bind:value={recoveryCode}
									placeholder="복구 코드 입력"
									autocomplete="one-time-code"
									class="flex-1 bg-tile/60 text-sm"
								/>
								<Button type="submit" variant="secondary" class="min-h-11 rounded-tile border border-hairline px-3.5 text-caption text-ink-1" disabled={pending}>
									확인
								</Button>
							</div>
							{#if recoveryError}
								<p role="alert" class="text-micro font-semibold text-error-ink">{recoveryError}</p>
							{/if}
						</form>
					{/if}
				</div>
			</Card>

			<p class="px-1 text-center text-micro leading-relaxed text-ink-3">
				동기화 패스키는 같은 계정 기기끼리 공유되며, 다른 기기에서는 복구 코드로 들어가 패스키를 추가 등록할 수 있어요.
			</p>
		{/if}
	</div>
</div>
