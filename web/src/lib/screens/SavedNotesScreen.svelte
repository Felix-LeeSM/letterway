<script lang="ts">
import { Bell, Bookmark, Trash2 } from '@lucide/svelte';
import { onMount } from 'svelte';
import { ActionBar } from '#lib/components/ui/action-bar/index.ts';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import { langAttr, langCodeBadge, type NoteEntry, noteKindBadge } from '#lib/domain/mail.ts';
import NoteDetailSheet from '#lib/screens/NoteDetailSheet.svelte';
import { createNotesState } from '#lib/state/notes.svelte.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

interface Props {
	personaNames?: Record<string, string>;
	unreadNotices?: number;
	onOpenAlerts?: () => void;
}

let { personaNames = {}, unreadNotices = 0, onOpenAlerts }: Props = $props();

const notes = createNotesState({
	notify: (message) => toast.show(message)
});

let sheetOpen = $state(false);
let heading = $state<HTMLHeadingElement>();

function labelOf(personaId: string): string {
	return personaNames[personaId] || '펜팔';
}

onMount(() => {
	void notes.loadSaved();
});

function openDetail(note: NoteEntry): void {
	notes.error = '';
	notes.entry = note;
	sheetOpen = true;
}

function closeSheet(): void {
	if (notes.busy) {
		return;
	}
	sheetOpen = false;
	notes.error = '';
}
</script>

<div class="flex min-h-0 flex-1 flex-col bg-canvas">
	<ActionBar class="min-h-13 bg-card py-1.5">
		<h2 bind:this={heading} tabindex="-1" class="truncate text-lg font-bold tracking-tight text-ink-1">표현 노트</h2>
		<div class="flex shrink-0 items-center gap-1">
			<span class="text-micro font-semibold text-ink-3 tnum">{notes.saved.length}개</span>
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

	<div class="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)] content-start gap-2.5 overflow-y-auto px-3 pt-3 pb-4">
		{#if notes.error && !sheetOpen}
			<p role="alert" class="rounded-tile bg-error-bg px-3 py-2 text-caption font-semibold text-error-ink">
				{notes.error}
			</p>
		{/if}

		{#if notes.saved.length === 0}
			<Card variant="bordered" class="flex flex-col items-center px-4 py-12 text-center">
				<Bookmark size={24} strokeWidth={1.8} class="text-ink-3" aria-hidden="true" />
				<p class="mt-2 text-sm font-bold text-ink-1">아직 저장한 표현이 없어요</p>
				<p class="mt-1 text-caption text-ink-3">편지 속 문장 앞의 점을 눌러 기억할 표현을 저장해 보세요.</p>
			</Card>
		{:else}
			{#each notes.saved as note (note.id)}
				{@const meta = noteKindBadge(note.kind)}
				<article class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-2 rounded-[1.25rem] border border-hairline bg-card p-3.5 text-card-foreground">
					<div class="flex items-start justify-between gap-2">
						<div class="flex min-w-0 flex-wrap items-center gap-1.5">
							<Badge tone={meta.tone}>{meta.label}</Badge>
							<span class="text-micro font-semibold text-ink-3">
								{labelOf(note.persona)}{langCodeBadge(note.language) ? ` · ${langCodeBadge(note.language)}` : ''}
							</span>
						</div>
						<Button
							variant="ghost"
							size="icon"
							class="-mt-2 -mr-2"
							aria-label={`${note.original} 표현 노트에서 제거`}
							disabled={notes.busy}
							onclick={() => void notes.removeSaved(note)}
						>
							<Trash2 size={15} strokeWidth={2} aria-hidden="true" />
						</Button>
					</div>

					<Button
						variant="unstyled"
						size="none"
						class="grid w-full min-w-0 gap-2 rounded-tile text-left transition-opacity hover:opacity-85"
						onclick={() => openDetail(note)}
					>
						<div class="grid gap-0.5 rounded-tile bg-tile/80 px-2.5 py-2">
							<span class="text-micro font-bold text-ink-3">원문</span>
							<p lang={langAttr(note.language)} class="pp-letter-font text-caption font-medium text-ink-1 [overflow-wrap:anywhere]">
								{note.original}
							</p>
						</div>

						<div class="grid gap-0.5 px-0.5">
							<span class="text-micro font-bold text-accent">
								{note.kind === 'correction' ? '다듬은 표현' : '한국어 뜻'}
							</span>
							<p lang={langAttr(note.language)} class="pp-letter-font text-body font-bold text-ink-1 [overflow-wrap:anywhere]">
								{note.suggestion}
							</p>
						</div>

						{#if note.context && note.context !== note.original}
							<div class="grid gap-0.5 border-t border-hairline px-0.5 pt-2">
								<span class="text-micro font-bold text-ink-3">편지 원문 문맥</span>
								<p lang={langAttr(note.language)} class="pp-letter-font line-clamp-2 text-micro leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
									{note.context}
								</p>
							</div>
						{/if}
					</Button>
				</article>
			{/each}
		{/if}
	</div>
</div>

<NoteDetailSheet
	open={sheetOpen}
	entry={notes.entry}
	{personaNames}
	busy={notes.busy}
	error={notes.error}
	fallbackFocus={heading}
	onToggle={(note) => void notes.toggle(note, true)}
	onClose={closeSheet}
/>
