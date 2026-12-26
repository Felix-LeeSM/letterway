<script lang="ts">
import { Bell, LayoutGrid, List, SlidersHorizontal, X } from '@lucide/svelte';
import { fly } from 'svelte/transition';
import { ActionBar } from '#lib/components/ui/action-bar/index.ts';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import ModalDialog from '#lib/components/ui/ModalDialog.svelte';
import Photo from '#lib/components/ui/Photo.svelte';
import { ALL_TRAITS, filterPoolPeople, formatLocalTime, type Penpal } from '#lib/domain/mail.ts';
import { motionDuration } from '#lib/ui/motion.ts';

interface Props {
	people: Penpal[];
	activeChatIds: Set<string>;
	clockIso: string;
	unreadNotices?: number;
	onOpenAlerts?: () => void;
	onSelect: (person: Penpal) => void;
}

let {
	people,
	activeChatIds,
	clockIso,
	unreadNotices = 0,
	onOpenAlerts,
	onSelect
}: Props = $props();

const sheetTitleId = $props.id();

let language = $state<'all' | 'ja' | 'en'>('all');
let selectedTraits = $state<string[]>([]);
let layout = $state<'list' | 'grid'>('list');
let filtersOpen = $state(false);

const filtered = $derived(filterPoolPeople(people, language, selectedTraits));

function toggleTrait(trait: string): void {
	if (selectedTraits.includes(trait)) {
		selectedTraits = selectedTraits.filter((item) => item !== trait);
	} else {
		selectedTraits = [...selectedTraits, trait];
	}
}

const langOptions = [
	{ id: 'all', label: '전체' },
	{ id: 'ja', label: '일본어' },
	{ id: 'en', label: '영어' }
] as const;
</script>

<div class="flex min-h-0 flex-1 flex-col overflow-hidden bg-canvas">
	<ActionBar class="min-h-13 bg-card py-1.5">
		<h1 class="truncate text-lg font-bold tracking-tight text-ink-1">펜팔 찾기</h1>
		<div class="flex shrink-0 items-center gap-1.5">
			<span class="text-micro font-semibold text-ink-3 tnum">{filtered.length}명</span>
			<div class="inline-flex shrink-0 rounded-full border border-hairline bg-tile/60 p-0.5" role="group" aria-label="목록 보기 방식">
				<Button
					variant="unstyled"
					size="none"
					class="inline-flex min-h-7 min-w-7 items-center justify-center rounded-full px-1.5 text-xs font-bold transition-colors {layout === 'list'
						? 'bg-day-active-bg text-day-active-fg'
						: 'text-ink-3 hover:text-ink-1'}"
					aria-label="리스트 보기"
					aria-pressed={layout === 'list'}
					onclick={() => {
						layout = 'list';
					}}
				>
					<List size={14} strokeWidth={2.2} aria-hidden="true" />
				</Button>
				<Button
					variant="unstyled"
					size="none"
					class="inline-flex min-h-7 min-w-7 items-center justify-center rounded-full px-1.5 text-xs font-bold transition-colors {layout === 'grid'
						? 'bg-day-active-bg text-day-active-fg'
						: 'text-ink-3 hover:text-ink-1'}"
					aria-label="2열 보기"
					aria-pressed={layout === 'grid'}
					onclick={() => {
						layout = 'grid';
					}}
				>
					<LayoutGrid size={14} strokeWidth={2.2} aria-hidden="true" />
				</Button>
			</div>
			{#if onOpenAlerts}
				<Button
					variant="ghost"
					size="icon"
					class="relative -mr-2"
					aria-label={unreadNotices > 0 ? `알림 (읽지 않음 ${unreadNotices}건)` : '알림'}
					onclick={onOpenAlerts}
				>
					<Bell size={19} strokeWidth={2} aria-hidden="true" />
					{#if unreadNotices > 0}
						<span class="absolute top-2.5 right-2.5 size-2 rounded-full bg-accent ring-2 ring-card" aria-hidden="true"></span>
					{/if}
				</Button>
			{/if}
		</div>
	</ActionBar>

	<div class="min-h-0 flex-1 overflow-y-auto">
		<div class="flex flex-wrap items-center justify-between gap-1.5 border-b border-hairline bg-card px-3 py-2">
			<div class="flex min-w-0 flex-wrap items-center gap-1" role="group" aria-label="언어 필터">
				{#each langOptions as option (option.id)}
					<Button
						variant="unstyled"
						size="none"
						class="min-h-9 rounded-full px-3 text-xs font-bold whitespace-nowrap transition-colors {language === option.id
							? 'bg-day-active-bg text-day-active-fg'
							: 'bg-tile text-ink-2 hover:text-ink-1'}"
						aria-pressed={language === option.id}
						onclick={() => {
							language = option.id;
						}}
					>
						{option.label}
					</Button>
				{/each}
			</div>

			<Button
				variant="unstyled"
				size="none"
				class="inline-flex min-h-9 items-center gap-1 rounded-full border px-3 text-xs font-bold whitespace-nowrap transition-colors {selectedTraits.length > 0
					? 'border-accent bg-accent-soft text-accent'
					: 'border-hairline bg-card text-ink-1 hover:bg-tile'}"
				aria-expanded={filtersOpen}
				aria-label={selectedTraits.length > 0 ? `성향 선택 (${selectedTraits.length}개 적용됨)` : '성향 선택'}
				onclick={() => {
					filtersOpen = true;
				}}
			>
				<SlidersHorizontal size={13} strokeWidth={2.2} aria-hidden="true" />
				<span>{selectedTraits.length > 0 ? `성향 선택 ${selectedTraits.length}` : '성향 선택'}</span>
			</Button>
		</div>

		<div class="px-3 pt-3 pb-4">
			{#if filtered.length === 0}
				<Card variant="bordered" class="px-4 py-10 text-center">
					<p class="text-sm font-bold text-ink-1">조건에 맞는 펜팔이 없어요.</p>
					<p class="text-caption text-ink-3">언어를 바꾸거나 성향 필터를 풀어 보세요.</p>
					<Button
						variant="soft"
						size="mini"
						class="mx-auto mt-1"
						onclick={() => {
							language = 'all';
							selectedTraits = [];
						}}
					>
						필터 초기화
					</Button>
				</Card>
			{:else if layout === 'list'}
				<div class="grid grid-cols-[minmax(0,1fr)] gap-2.5">
					{#each filtered as person (person.id)}
						{@const isActive = activeChatIds.has(person.id)}
						{@const time = formatLocalTime(person.zone, clockIso)}
						<Button
							variant="unstyled"
							size="none"
							class="flex w-full min-w-0 items-start gap-3 rounded-[1.25rem] border border-hairline bg-card p-3 text-left transition-colors hover:bg-tile"
							onclick={() => onSelect(person)}
						>
							<Photo
								photo={{ src: `/api/avatars/${person.id}` }}
								fallback={person.name}
								alt=""
								class="size-16 shrink-0 rounded-panel border border-hairline"
							/>
							<div class="grid min-w-0 flex-1 gap-1">
								<div class="flex min-w-0 flex-wrap items-center justify-between gap-x-2 gap-y-0.5">
									<div class="flex min-w-0 flex-wrap items-center gap-1.5">
										<span class="min-w-0 text-body font-bold text-ink-1 [overflow-wrap:anywhere]">{person.name}</span>
										<Badge tone={isActive ? 'accent' : 'neutral'}>
											{isActive ? '편지 교환 중' : '새 펜팔'}
										</Badge>
									</div>
									{#if time}
										<span class="shrink-0 text-micro text-ink-3 tnum">{time}</span>
									{/if}
								</div>

								<p class="text-micro text-ink-3 [overflow-wrap:anywhere] tnum">
									{person.city}{person.distance ? ` · ${person.distance.toLocaleString()}km` : ''}{person.pace ? ` · ${person.pace}` : ''}
								</p>

								<p class="line-clamp-1 text-caption text-ink-2 [overflow-wrap:anywhere]">
									{person.status}
								</p>

								<div class="flex flex-wrap items-center gap-1 pt-0.5">
									{#each person.traits.slice(0, 2) as trait (trait)}
										<Badge tone="neutral" class="text-micro font-semibold">{trait}</Badge>
									{/each}
									{#if person.traits.length > 2}
										<span class="text-micro font-semibold text-ink-3 tnum">+{person.traits.length - 2}</span>
									{/if}
								</div>
							</div>
						</Button>
					{/each}
				</div>
			{:else}
				<div class="grid grid-cols-2 gap-2.5">
					{#each filtered as person (person.id)}
						{@const isActive = activeChatIds.has(person.id)}
						{@const time = formatLocalTime(person.zone, clockIso)}
						<Button
							variant="unstyled"
							size="none"
							class="flex min-w-0 flex-col gap-0 overflow-hidden rounded-[1.25rem] border border-hairline bg-card p-0 text-left transition-opacity hover:opacity-92"
							onclick={() => onSelect(person)}
						>
							<div class="relative w-full">
								<Photo
									photo={{ src: `/api/avatars/${person.id}` }}
									fallback={person.name}
									alt=""
									class="aspect-square w-full"
								/>
								<Badge tone="neutral" class="absolute bottom-2 left-2 bg-ink-1/75 text-micro text-card">
									{isActive ? '편지 교환 중' : '새 펜팔'}
								</Badge>
							</div>
							<div class="grid min-w-0 flex-1 content-start gap-1 p-2.5">
								<div class="flex min-w-0 items-center justify-between gap-1">
									<span class="truncate text-sm font-bold text-ink-1" title={person.name}>{person.name}</span>
									{#if time}
										<span class="shrink-0 text-micro text-ink-3 tnum">{time}</span>
									{/if}
								</div>
								<p class="truncate text-micro text-ink-3 tnum" title={`${person.city}${person.distance ? ` · ${person.distance.toLocaleString()}km` : ''}`}>
									{person.city}{person.distance ? ` · ${person.distance.toLocaleString()}km` : ''}
								</p>
								<div class="flex flex-wrap items-center gap-1 pt-0.5">
									{#each person.traits.slice(0, 2) as trait (trait)}
										<Badge tone="neutral" class="px-1.5 text-micro font-semibold">{trait}</Badge>
									{/each}
									{#if person.traits.length > 2}
										<span class="text-micro font-semibold text-ink-3 tnum">+{person.traits.length - 2}</span>
									{/if}
								</div>
							</div>
						</Button>
					{/each}
				</div>
			{/if}
		</div>
	</div>

	<ModalDialog
		open={filtersOpen}
		label="성향 선택"
		labelledBy={sheetTitleId}
		placement="bottom"
		onClose={() => {
			filtersOpen = false;
		}}
	>
		<div
			class="flex max-h-[70%] w-full min-w-0 flex-col overflow-hidden rounded-t-sheet bg-card"
			role="presentation"
			in:fly={{ y: 120, duration: motionDuration(220), opacity: 1 }}
			out:fly={{ y: 120, duration: motionDuration(170), opacity: 0.4 }}
		>
			<div class="shrink-0 border-b border-hairline px-4 pt-3 pb-2.5">
				<div class="mx-auto mb-2 h-1 w-9 rounded-full bg-hairline" aria-hidden="true"></div>
				<div class="flex items-center justify-between gap-2">
					<h2 id={sheetTitleId} class="text-title font-bold text-ink-1">성향 선택</h2>
					<Button
						variant="ghost"
						size="icon"
						class="-mr-2"
						aria-label="성향 선택 닫기"
						onclick={() => {
							filtersOpen = false;
						}}
					>
						<X size={18} strokeWidth={2.2} aria-hidden="true" />
					</Button>
				</div>
			</div>

			<div class="grid min-h-0 flex-1 content-start gap-3 overflow-y-auto px-4 py-4">
				<div class="flex flex-wrap gap-2" role="group" aria-label="성향 다중 선택">
					{#each ALL_TRAITS as trait (trait)}
						{@const active = selectedTraits.includes(trait)}
						<Button
							variant="unstyled"
							size="none"
							class="min-h-11 rounded-full border px-4 text-sm font-bold transition-colors {active
								? 'border-accent bg-accent-soft text-accent'
								: 'border-hairline bg-tile text-ink-2 hover:text-ink-1'}"
							aria-pressed={active}
							onclick={() => toggleTrait(trait)}
						>
							{trait}
						</Button>
					{/each}
				</div>
			</div>

			<div class="flex shrink-0 items-center gap-2 border-t border-hairline bg-card px-4 pt-2.5 pb-[calc(14px+env(safe-area-inset-bottom))]">
				<Button
					variant="secondary"
					class="min-h-11 rounded-tile border border-hairline px-4 text-sm text-ink-1 hover:bg-hairline"
					onclick={() => {
						selectedTraits = [];
					}}
				>
					전체
				</Button>
				<Button
					class="min-h-11 min-w-0 flex-1 rounded-tile text-sm"
					onclick={() => {
						filtersOpen = false;
					}}
				>
					적용 ({filtered.length}명)
				</Button>
			</div>
		</div>
	</ModalDialog>
</div>
