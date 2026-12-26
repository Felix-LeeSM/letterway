<script lang="ts">
import { ChevronLeft, Info, Mail } from '@lucide/svelte';
import { onDestroy, onMount, tick } from 'svelte';
import { fly } from 'svelte/transition';
import { ActionBar } from '#lib/components/ui/action-bar/index.ts';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import ModalDialog from '#lib/components/ui/ModalDialog.svelte';
import Photo from '#lib/components/ui/Photo.svelte';
import {
	formatDayLabel,
	formatShortDateTime,
	joinSentenceSpace,
	langAttr
} from '#lib/domain/mail.ts';
import ComposeLetterSheet from '#lib/screens/ComposeLetterSheet.svelte';
import NoteDetailSheet from '#lib/screens/NoteDetailSheet.svelte';
import { createNotesState } from '#lib/state/notes.svelte.ts';
import { createThreadState } from '#lib/state/thread.svelte.ts';
import { motionDuration } from '#lib/ui/motion.ts';
import { toast } from '#lib/ui/toast.svelte.ts';
import { followFrame } from '#lib/ui/topLayerFrame.ts';

interface Props {
	id: string;
	name: string;
	zone: string;
	accountId?: number;
	city?: string;
	distance?: number;
	pace?: string;
	language?: string;
	close: () => void;
	onOpenProfile?: () => void;
	onDraftChange?: () => void;
}

let {
	id,
	name,
	zone,
	accountId = 0,
	city = '',
	distance = 0,
	pace = '',
	language = '',
	close,
	onOpenProfile,
	onDraftChange
}: Props = $props();

const ctrl = createThreadState();
const noteState = createNotesState({
	notify: (message) => toast.show(message)
});

let selectedNoteId = $state<string>();
let noteSheetOpen = $state(false);
let viewing = $state('');
let writing = $state(false);
let infoOpen = $state(false);
let infoBtn = $state<HTMLButtonElement | null>(null);
let popoverCard = $state<HTMLDivElement>();
let tappedTimeId = $state<string | null>(null);
let hoveredTimeId = $state<string | null>(null);
let focusedTimeId = $state<string | null>(null);
let timeHideTimer: ReturnType<typeof setTimeout> | null = null;
let scrollEl = $state<HTMLDivElement>();

$effect(() => {
	ctrl.syncDraft(accountId, id);
});

$effect(() => {
	if (selectedNoteId) {
		noteSheetOpen = true;
		void noteState.loadTarget(selectedNoteId);
	} else {
		noteSheetOpen = false;
	}
});

function presentPopover(el: HTMLDivElement): () => void {
	const stopFollowing = followFrame(el);
	el.showPopover();
	return stopFollowing;
}

const metaLine = $derived(ctrl.metaLine(city, distance, zone));
const paceText = $derived(ctrl.paceText(pace));

function isFinePointer(): boolean {
	return (
		typeof window !== 'undefined' && window.matchMedia('(hover: hover) and (pointer: fine)').matches
	);
}

function handleTimeClick(letterId: string): void {
	if (isFinePointer()) {
		return;
	}
	if (timeHideTimer) {
		clearTimeout(timeHideTimer);
		timeHideTimer = null;
	}
	if (tappedTimeId === letterId) {
		tappedTimeId = null;
		return;
	}
	tappedTimeId = letterId;
	timeHideTimer = setTimeout(() => {
		if (tappedTimeId === letterId) {
			tappedTimeId = null;
		}
		timeHideTimer = null;
	}, 2800);
}

async function reload(): Promise<void> {
	const ok = await ctrl.load(id);
	if (ok) {
		await tick();
		if (scrollEl) {
			scrollEl.scrollTop = scrollEl.scrollHeight;
		}
	}
}

onMount(() => {
	void reload();
});

onDestroy(() => {
	ctrl.cancelPending();
	if (timeHideTimer) {
		clearTimeout(timeHideTimer);
	}
});
</script>

<svelte:window
	onkeydown={(e) => {
		if (infoOpen && e.key === 'Escape') {
			e.stopPropagation();
			infoOpen = false;
		}
	}}
	onpointerdown={(e) => {
		if (
			infoOpen &&
			!(
				e.target instanceof Node &&
				(infoBtn?.contains(e.target) || popoverCard?.contains(e.target))
			)
		) {
			infoOpen = false;
		}
	}}
/>

<div class="flex min-h-0 flex-1 flex-col bg-canvas">
	<ActionBar class="relative min-h-14 justify-start gap-1.5 bg-card px-2 py-1.5">
		<Button variant="ghost" size="icon" aria-label="돌아가기" onclick={close}>
			<ChevronLeft size={22} strokeWidth={2.2} aria-hidden="true" />
		</Button>

		<Button
			variant="unstyled"
			size="none"
			class="flex min-w-0 flex-1 items-center gap-2.5 rounded-tile px-1 py-1 text-left transition-colors hover:bg-tile"
			onclick={() => onOpenProfile?.()}
			disabled={!onOpenProfile}
		>
			<Photo
				photo={{ src: `/api/avatars/${id}` }}
				fallback={name}
				alt=""
				class="size-9 shrink-0 rounded-full"
			/>
			<div class="grid min-w-0 flex-1">
				<span class="truncate text-body font-bold text-ink-1" title={name}>{name}</span>
				<span class="truncate text-micro text-ink-3 tnum" title={metaLine || zone}>
					{metaLine || zone}
				</span>
			</div>
		</Button>

		<Button
			bind:ref={infoBtn}
			variant="ghost"
			size="icon"
			aria-label="답장 리듬 안내"
			aria-expanded={infoOpen}
			onblur={() => {
				infoOpen = false;
			}}
			onclick={() => {
				infoOpen = !infoOpen;
			}}
		>
			<Info size={19} strokeWidth={2} aria-hidden="true" />
		</Button>

		{#if infoOpen}
			<div popover="manual" class="popover-layer" {@attach presentPopover}>
				<div class="popover-layer-area">
					<div
						bind:this={popoverCard}
						role="tooltip"
						in:fly={{ y: -6, duration: motionDuration(160), opacity: 0 }}
						out:fly={{ y: -6, duration: motionDuration(130), opacity: 0 }}
						class="pointer-events-auto mt-14 mr-2 ml-auto w-52 rounded-panel border border-hairline bg-card px-3 py-2.5 text-micro leading-relaxed text-ink-2 shadow-toast"
					>
						<div class="flex items-center gap-1.5 font-bold text-ink-1">
							<span class="size-2 shrink-0 rounded-full {ctrl.isWaiting ? 'bg-pending' : 'bg-accent'}" aria-hidden="true"></span>
							<span>{ctrl.isWaiting ? '답장 기다리는 중' : '편지 도착'}</span>
						</div>
						<p class="mt-0.5 break-keep">{paceText}</p>
					</div>
				</div>
			</div>
		{/if}
	</ActionBar>

	<div
		bind:this={scrollEl}
		class="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)] content-start gap-3 overflow-x-hidden overflow-y-auto px-3 pt-3 pb-4"
	>
		{#if ctrl.error}
			<p role="alert" class="rounded-tile bg-error-bg px-3 py-2 text-caption font-semibold text-error-ink">
				{ctrl.error}
			</p>
		{/if}

		{#if ctrl.thread}
			{#each ctrl.thread.letters as letter, idx (letter.id)}
				{@const isMe = letter.from === 'user'}
				{@const currentDay = formatDayLabel(letter.sent)}
				{@const prevDay = idx > 0 ? formatDayLabel(ctrl.thread.letters[idx - 1].sent) : ''}
				{@const showingLocal =
					tappedTimeId === letter.id ||
					hoveredTimeId === letter.id ||
					focusedTimeId === letter.id}
				{@const defaultTimeLabel = formatShortDateTime(letter.sent)}
				{@const lang = langAttr(language)}
				{#if currentDay && currentDay !== prevDay}
					<div class="flex items-center justify-center pt-1">
						<Badge tone="neutral" class="px-3 text-micro font-semibold text-ink-3 tnum">{currentDay}</Badge>
					</div>
				{/if}

				<article
					class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-2 rounded-[1.25rem] border p-3.5 {isMe
						? 'ml-3 border-accent/20 bg-accent-soft/65'
						: 'border-hairline border-l-[3px] border-l-accent bg-card'}"
				>
					<div class="flex min-w-0 flex-wrap items-center justify-between gap-2 border-b border-hairline/80 pb-2">
						<div class="flex min-w-0 items-center gap-2">
							{#if !isMe}
								<Photo
									photo={{ src: `/api/avatars/${id}` }}
									fallback={name}
									alt=""
									class="size-6 shrink-0 rounded-full"
								/>
							{/if}
							<strong class="truncate text-caption font-bold text-ink-1">
								{isMe ? '내가 보낸 편지' : `${name}의 편지`}
							</strong>
						</div>

						{#if isMe}
							<Badge tone={letter.read ? 'ok' : 'neutral'} class="text-micro tnum">
								{#if !letter.read}
									<span class="size-1.5 rounded-full bg-pending" aria-hidden="true"></span>
								{/if}
								<span>{letter.read ? '읽음' : '보냄'}</span>
							</Badge>
						{:else if !letter.read}
							<Badge tone="accent" class="text-micro tnum">새 편지</Badge>
						{/if}
					</div>

					<div class="grid min-w-0 gap-2.5">
						{#each letter.body as paragraph, i}
							<p lang={lang} class="pp-letter-font text-sm leading-7 text-ink-1 [overflow-wrap:anywhere]">
								{#each paragraph as sentence, j}{@const marks = letter.notes.filter((n) => n.paragraph === i + 1 && n.sentence === j + 1)}{@const space = j < paragraph.length - 1 ? joinSentenceSpace(sentence, language) : ''}{#if marks.length > 0}{#each marks as mark (mark.id)}<Button
											variant="unstyled"
											size="none"
											class="relative {j > 0 ? 'ml-0.5 ' : ''}mr-1 inline-flex items-center justify-center rounded-full align-middle after:absolute after:-inset-2 hover:bg-tile/80"
											aria-label={mark.kind === 'nuance' ? '어감 노트' : '표현 노트'}
											onclick={() => {
												selectedNoteId = mark.id;
											}}
										><span
											class="inline-block size-1.5 -translate-y-0.5 rounded-full {mark.kind === 'nuance'
												? 'bg-info-ink'
												: 'bg-accent'}"
											aria-hidden="true"
										></span></Button>{/each}{sentence}{space}{:else}{sentence}{space}{/if}{/each}
							</p>
						{/each}
					</div>

					{#if letter.photos.length === 1}
						{@const photo = letter.photos[0]}
						<figure class="my-1 overflow-hidden rounded-panel border border-hairline bg-tile/40">
							<Button
								variant="unstyled"
								size="none"
								class="block w-full overflow-hidden"
								aria-label="첨부 사진 크게 보기"
								onclick={() => {
									viewing = photo;
								}}
							>
								<Photo
									photo={{ src: `/api/photos/${photo}?size=thumb` }}
									alt="편지에 첨부된 사진"
									class="aspect-4/3 w-full"
								/>
							</Button>
							{#if !isMe && city}
								<figcaption class="px-2.5 py-2 text-micro font-medium text-ink-3 tnum">
									{city}에서 보낸 사진
								</figcaption>
							{/if}
						</figure>
					{:else if letter.photos.length > 1}
						<div class="grid grid-cols-2 gap-2">
							{#each letter.photos as photo (photo)}
								<Button
									variant="unstyled"
									size="none"
									class="overflow-hidden rounded-tile border border-hairline"
									aria-label="첨부 사진 크게 보기"
									onclick={() => {
										viewing = photo;
									}}
								>
									<Photo
										photo={{ src: `/api/photos/${photo}?size=thumb` }}
										alt="편지에 첨부된 사진"
										class="aspect-4/3 w-full rounded-tile"
									/>
								</Button>
							{/each}
						</div>
					{/if}

					{#if defaultTimeLabel}
						<div class="flex justify-end">
							<Button
								variant="unstyled"
								size="none"
								class="rounded-full px-1.5 py-0.5 text-micro font-medium transition-colors tnum {showingLocal
									? 'bg-accent-soft text-accent'
									: 'text-ink-3 hover:bg-tile hover:text-ink-2'}"
								aria-label={showingLocal
									? ctrl.partnerLocalLabel(letter.sent, zone, city)
									: `${defaultTimeLabel} — ${city || '상대'} 현지 시각 보기`}
								onmouseenter={() => {
									if (isFinePointer()) {
										hoveredTimeId = letter.id;
									}
								}}
								onmouseleave={() => {
									if (hoveredTimeId === letter.id) {
										hoveredTimeId = null;
									}
								}}
								onclick={() => handleTimeClick(letter.id)}
								onfocus={() => {
									focusedTimeId = letter.id;
								}}
								onblur={() => {
									if (focusedTimeId === letter.id) {
										focusedTimeId = null;
									}
								}}
							>
								{showingLocal ? ctrl.partnerLocalLabel(letter.sent, zone, city) : defaultTimeLabel}
							</Button>
						</div>
					{/if}
				</article>
			{:else}
				<p class="rounded-panel border border-hairline bg-card px-4 py-10 text-center text-sm text-ink-2">
					첫 편지에 오늘의 작은 장면을 담아 보세요.
				</p>
			{/each}

			{#if ctrl.thread.state !== 'empty' && ctrl.thread.state !== 'delivered'}
				<p class="rounded-panel bg-accent-soft p-3.5 text-caption font-semibold text-accent">
					{ctrl.thread.state === 'delayed'
						? '답장이 평소보다 조금 늦어지고 있어요.'
						: ctrl.thread.due
							? `${formatShortDateTime(ctrl.thread.due)} 도착 예정`
							: '편지를 전달하고 있어요.'}
				</p>
			{/if}
		{/if}
	</div>

	<div
		role="group"
		aria-label="편지함 하단 작업"
		class="shrink-0 border-t border-hairline bg-card px-3 pt-2.5 pb-[calc(12px+env(safe-area-inset-bottom))]"
	>
		{#if ctrl.hasDraft}
			<p class="mb-1.5 text-center text-micro font-semibold text-accent">
				작성 중이던 초안이 저장되어 있어요
			</p>
		{/if}
		<Button
			class="min-h-11 w-full rounded-tile text-caption"
			onclick={() => {
				ctrl.error = '';
				writing = true;
			}}
		>
			<Mail size={16} strokeWidth={2.2} aria-hidden="true" />
			<span>편지 쓰기</span>
		</Button>
	</div>
</div>

<ComposeLetterSheet
	open={writing}
	{id}
	{name}
	{accountId}
	subtitle={metaLine}
	{language}
	loadDraft={ctrl.loadDraft}
	saveDraft={ctrl.saveDraft}
	resizeImage={ctrl.resizeImage}
	sendLetter={ctrl.sendLetter}
	onDraftChange={() => {
		onDraftChange?.();
	}}
	onClose={() => {
		writing = false;
	}}
	onSent={reload}
/>

<ModalDialog
	open={!!viewing}
	label="첨부 사진"
	placement="center"
	onClose={() => {
		viewing = '';
	}}
>
	<div class="grid max-h-[90dvh] w-full max-w-lg min-w-0 grid-cols-[minmax(0,1fr)] gap-3 overflow-auto rounded-panel bg-card p-3">
		{#if viewing}
			<Photo
				photo={{ src: `/api/photos/${viewing}?size=full` }}
				alt="첨부 사진"
				class="h-[65dvh] w-full rounded-tile object-contain!"
			/>
		{/if}
		<Button variant="ghost" class="min-h-11 w-full text-accent" onclick={() => { viewing = ''; }}>
			닫기
		</Button>
	</div>
</ModalDialog>

<NoteDetailSheet
	open={noteSheetOpen}
	entry={noteState.entry}
	personaNames={{ [id]: name }}
	busy={noteState.busy}
	error={noteState.error}
	onToggle={(note) => void noteState.toggle(note, false)}
	onClose={() => {
		if (!noteState.busy) {
			selectedNoteId = undefined;
			noteSheetOpen = false;
		}
	}}
/>
