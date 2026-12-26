<script lang="ts">
import { Check, ChevronLeft, X } from '@lucide/svelte';
import { ActionBar } from '#lib/components/ui/action-bar/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import { Input } from '#lib/components/ui/input/index.ts';
import { Label } from '#lib/components/ui/label/index.ts';
import { NativeSelect } from '#lib/components/ui/native-select/index.ts';
import { Textarea } from '#lib/components/ui/textarea/index.ts';
import {
	PRESET_INTERESTS,
	PROFICIENCY_LEVELS,
	type ProfileData,
	proficiencyLabel
} from '#lib/domain/mail.ts';

interface Props {
	profile: ProfileData;
	busy: boolean;
	message: string;
	onCancel: () => void;
	onSave: (pendingInterest: string) => Promise<{ ok: boolean; consumed: boolean }>;
	onMessage: (msg: string) => void;
}

let { profile = $bindable(), busy, message, onCancel, onSave, onMessage }: Props = $props();

const uid = $props.id();
const formId = `${uid}-form`;
const nameId = `${uid}-name`;
const handleId = `${uid}-handle`;
const cityId = `${uid}-city`;
const bioId = `${uid}-bio`;
const interestId = `${uid}-interest`;
const jaId = `${uid}-ja`;
const enId = `${uid}-en`;

let interest = $state('');

function togglePresetInterest(opt: string): void {
	if (profile.interests.includes(opt)) {
		profile.interests = profile.interests.filter((item) => item !== opt);
		return;
	}
	if (profile.interests.length >= 20) {
		onMessage('관심사는 각각 40자까지, 총 20개까지 넣을 수 있어요.');
		return;
	}
	onMessage('');
	profile.interests = [...profile.interests, opt];
}

async function handleSubmit(event: SubmitEvent): Promise<void> {
	event.preventDefault();
	const result = await onSave(interest);
	if (result.consumed) {
		interest = '';
	}
}
</script>

<div class="flex min-h-0 flex-1 flex-col bg-canvas">
	<ActionBar class="min-h-13 justify-start gap-1 bg-card px-2 py-1.5">
		<Button variant="ghost" size="icon" aria-label="내 프로필로" onclick={onCancel}>
			<ChevronLeft size={22} strokeWidth={2.2} aria-hidden="true" />
		</Button>
		<h1 class="truncate text-body font-bold text-ink-1">프로필 수정</h1>
	</ActionBar>

	<form
		id={formId}
		onsubmit={handleSubmit}
		class="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)] content-start gap-3 overflow-y-auto px-3 pt-3 pb-4"
	>
		{#if message}
			<p role="alert" class="rounded-panel border border-error-ink/25 bg-error-bg px-3.5 py-2.5 text-caption font-semibold text-error-ink">
				{message}
			</p>
		{/if}

		<fieldset disabled={busy} class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-3 border-0 p-0">
			<Card variant="bordered" class="gap-3 rounded-panel p-3.5">
				<h2 class="text-caption font-bold text-ink-2">기본 정보</h2>

				<div class="grid grid-cols-1 gap-2.5 min-[360px]:grid-cols-2">
					<div class="grid gap-1">
						<Label for={nameId}>이름</Label>
						<Input id={nameId} required maxlength={64} bind:value={profile.display_name} class="min-h-10 bg-tile/55 text-sm" />
					</div>
					<div class="grid gap-1">
						<Label for={handleId}>아이디</Label>
						<Input
							id={handleId}
							required
							pattern="[A-Za-z0-9_]+"
							maxlength={32}
							bind:value={profile.handle}
							class="min-h-10 bg-tile/55 text-sm"
						/>
					</div>
				</div>

				<div class="grid gap-1">
					<Label for={cityId}>사는 도시</Label>
					<Input id={cityId} maxlength={100} bind:value={profile.city} class="min-h-10 bg-tile/55 text-sm" />
				</div>
			</Card>

			<Card variant="bordered" class="gap-2 rounded-panel p-3.5">
				<Label for={bioId}>소개</Label>
				<Textarea
					id={bioId}
					rows={4}
					maxlength={1000}
					bind:value={profile.bio}
					class="resize-none bg-tile/55 text-sm leading-relaxed [overflow-wrap:anywhere]"
				/>
			</Card>

			<Card variant="bordered" class="gap-2.5 rounded-panel p-3.5">
				<h2 class="text-caption font-bold text-ink-1">언어 숙련도</h2>
				<div class="grid gap-2.5">
					{#each [{ key: 'japanese_level' as const, label: '일본어', inputId: jaId }, { key: 'english_level' as const, label: '영어', inputId: enId }] as lang (lang.key)}
						{@const levelNum = Number(profile[lang.key])}
						<div class="grid gap-2 rounded-tile bg-tile px-3 py-2.5">
							<div class="flex flex-wrap items-center justify-between gap-2">
								<div class="flex min-w-0 items-center gap-2">
									<Label for={lang.inputId}>{lang.label} 수준</Label>
									<span class="text-micro font-medium text-ink-3">{proficiencyLabel(levelNum)}</span>
								</div>
								<div class="flex items-center gap-1" role="group" aria-label={`${lang.label} 숙련도 선택`}>
									{#each [1, 2, 3] as dot (dot)}
										<Button
											variant="unstyled"
											size="none"
											class="flex size-9 items-center justify-center rounded-full transition-colors hover:bg-card"
											aria-label={`${lang.label} 숙련도 ${dot}단계 (${PROFICIENCY_LEVELS[dot - 1]})`}
											aria-pressed={levelNum === dot}
											onclick={() => {
												profile[lang.key] = dot;
											}}
										>
											<span class="size-3 rounded-full {dot <= levelNum ? 'bg-accent' : 'bg-ink-3/30'}" aria-hidden="true"></span>
										</Button>
									{/each}
								</div>
							</div>
							<NativeSelect id={lang.inputId} bind:value={profile[lang.key]} class="min-h-9 py-1.5 text-caption font-semibold">
								{#each PROFICIENCY_LEVELS as title, i (title)}
									<option value={i + 1}>{title}</option>
								{/each}
							</NativeSelect>
						</div>
					{/each}
				</div>
			</Card>

			<Card variant="bordered" class="gap-2.5 rounded-panel p-3.5">
				<h2 class="text-caption font-bold text-ink-1">관심사</h2>
				<div class="flex flex-wrap gap-1.5" role="group" aria-label="관심사 추천">
					{#each PRESET_INTERESTS as opt (opt)}
						{@const active = profile.interests.includes(opt)}
						<Button
							variant="unstyled"
							size="none"
							class="min-h-8 rounded-full border px-3 text-caption font-semibold transition-colors {active
								? 'border-accent bg-accent-soft text-accent'
								: 'border-hairline bg-tile/60 text-ink-2 hover:bg-tile'}"
							aria-pressed={active}
							onclick={() => togglePresetInterest(opt)}
						>
							{opt}
						</Button>
					{/each}
				</div>

				<div class="grid min-w-0 gap-2 border-t border-hairline pt-2.5">
					<Label for={interestId} class="sr-only">관심사</Label>
					<div class="flex min-w-0 flex-wrap items-stretch gap-2">
						<Input
							id={interestId}
							placeholder="직접 입력해 추가해 주세요"
							bind:value={interest}
							disabled={profile.interests.length >= 20}
							class="min-h-10 flex-1 bg-tile/55 text-sm"
						/>
						<Button
							variant="secondary"
							class="min-h-10 rounded-tile border border-hairline px-3 text-caption text-accent hover:bg-hairline"
							disabled={!interest.trim() || profile.interests.length >= 20}
							onclick={() => {
								profile.interests.push(interest.trim());
								interest = '';
							}}
						>
							관심사 추가
						</Button>
					</div>

					{#if profile.interests.length > 0}
						<div class="flex flex-wrap gap-1.5">
							{#each profile.interests as tag, i (`${tag}-${i}`)}
								<Button
									variant="secondary"
									size="sm"
									class="rounded-full text-caption font-semibold text-ink-1 hover:bg-hairline"
									onclick={() => {
										profile.interests.splice(i, 1);
									}}
								>
									<span>{tag} 삭제</span>
									<X size={13} aria-hidden="true" />
								</Button>
							{/each}
						</div>
					{/if}
				</div>
			</Card>
		</fieldset>
	</form>

	<div
		role="group"
		aria-label="프로필 수정 하단 작업"
		class="flex shrink-0 items-center gap-2 border-t border-hairline bg-card px-3 pt-2.5 pb-[calc(12px+env(safe-area-inset-bottom))]"
	>
		<Button type="submit" form={formId} disabled={busy} class="min-h-11 min-w-0 flex-1 rounded-tile text-sm">
			<Check size={16} strokeWidth={2.4} aria-hidden="true" />
			<span>저장하기</span>
		</Button>
	</div>
</div>
