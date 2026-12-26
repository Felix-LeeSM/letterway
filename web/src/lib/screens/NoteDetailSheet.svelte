<script lang="ts">
import { Bookmark, BookmarkCheck } from '@lucide/svelte';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { BottomSheet } from '#lib/components/ui/sheet/index.ts';
import { langAttr, type NoteEntry, noteKindBadge } from '#lib/domain/mail.ts';

interface Props {
	open: boolean;
	entry?: NoteEntry;
	personaNames: Record<string, string>;
	busy: boolean;
	error: string;
	fallbackFocus?: HTMLElement;
	onToggle: (note: NoteEntry) => void;
	onClose: () => void;
}

let { open, entry, personaNames, busy, error, fallbackFocus, onToggle, onClose }: Props = $props();

function labelOf(personaId: string): string {
	return personaNames[personaId] || '펜팔';
}
</script>

<BottomSheet
	{open}
	{busy}
	{fallbackFocus}
	title={entry ? `${labelOf(entry.persona)} · 표현 노트` : '표현 노트'}
	closeLabel="표현 노트 닫기"
	{onClose}
>
	{#snippet badge()}
		{#if entry}
			{@const meta = noteKindBadge(entry.kind)}
			<Badge tone={meta.tone} class="text-micro">{meta.label}</Badge>
		{/if}
	{/snippet}

	{#if entry}
		{@const note = entry}
		<div class="rounded-panel bg-tile p-3">
			<p class="text-micro font-bold text-ink-3">
				{note.kind === 'correction' ? '원문 · 내가 보낸 말' : '원문 · 상대가 쓴 표현'}
			</p>
			<p lang={langAttr(note.language)} class="pp-letter-font mt-1 text-body font-medium text-ink-1 [overflow-wrap:anywhere]">
				{note.original}
			</p>
		</div>

		{#if note.context && note.context !== note.original}
			<div class="rounded-panel border border-hairline bg-card p-3">
				<p class="text-micro font-bold text-ink-3">편지 원문 문맥</p>
				<p lang={langAttr(note.language)} class="pp-letter-font mt-1 text-caption leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
					{note.context}
				</p>
			</div>
		{/if}

		<div class="rounded-panel bg-accent-soft p-3">
			<div class="flex flex-wrap items-center justify-between gap-1">
				<p class="text-micro font-bold text-accent">
					{note.kind === 'correction' ? '지금 말투에 맞는 표현' : '비슷한 한국어 뜻'}
				</p>
				{#if note.tone}
					<span class="text-micro font-medium text-ink-2">{note.tone}</span>
				{/if}
			</div>
			<p lang={langAttr(note.language)} class="pp-letter-font mt-1 text-body font-bold text-ink-1 [overflow-wrap:anywhere]">
				{note.suggestion}
			</p>
			{#if note.alternative}
				<p lang={langAttr(note.language)} class="pp-letter-font mt-1.5 border-t border-hairline pt-1.5 text-caption text-ink-2 [overflow-wrap:anywhere]">
					조금 다른 버전: {note.alternative}
				</p>
			{/if}
		</div>

		<div class="rounded-panel border border-hairline bg-card p-3">
			<p class="text-micro font-bold text-ink-3">메모</p>
			<p class="mt-1 text-caption leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
				{note.explanation}
			</p>
		</div>
	{/if}

	{#if error}
		<p role="alert" class="rounded-tile bg-error-bg px-3 py-2 text-caption font-semibold text-error-ink">
			{error}
		</p>
	{/if}

	{#snippet actions()}
		{#if entry}
			{@const note = entry}
			<Button
				variant="secondary"
				class="min-h-11 rounded-tile border border-hairline px-4 text-sm text-ink-1 hover:bg-hairline"
				disabled={busy}
				onclick={onClose}
			>
				닫기
			</Button>
			<Button
				variant={note.saved ? 'secondary' : 'default'}
				class="min-h-11 min-w-0 flex-1 rounded-tile text-sm {note.saved ? 'text-ink-1 hover:bg-hairline' : ''}"
				aria-pressed={note.saved}
				disabled={busy}
				onclick={() => onToggle(note)}
			>
				{#if note.saved}
					<BookmarkCheck size={16} strokeWidth={2.2} aria-hidden="true" />
					<span>보관함에서 삭제</span>
				{:else}
					<Bookmark size={16} strokeWidth={2.2} aria-hidden="true" />
					<span>표현 저장</span>
				{/if}
			</Button>
		{/if}
	{/snippet}
</BottomSheet>
