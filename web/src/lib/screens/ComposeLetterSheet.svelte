<script lang="ts">
import { Image as ImageIcon, Send, X } from '@lucide/svelte';
import { onDestroy } from 'svelte';
import { Button } from '#lib/components/ui/button/index.ts';
import { FileTrigger } from '#lib/components/ui/file-trigger/index.ts';
import { Label } from '#lib/components/ui/label/index.ts';
import Photo from '#lib/components/ui/Photo.svelte';
import { BottomSheet } from '#lib/components/ui/sheet/index.ts';
import { Textarea } from '#lib/components/ui/textarea/index.ts';
import { langAttr } from '#lib/domain/mail.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

interface Props {
	open: boolean;
	id: string;
	name: string;
	accountId?: number;
	subtitle?: string;
	language?: string;
	loadDraft: (accountId: number, personaId: string) => string;
	saveDraft: (accountId: number, personaId: string, text: string) => boolean;
	resizeImage: (file: File) => Promise<Blob>;
	sendLetter: (
		accountId: number,
		personaId: string,
		text: string,
		blobs: Blob[]
	) => Promise<{ ok: boolean; error: string }>;
	onClose: () => void;
	onSent: () => Promise<void>;
	onDraftChange?: (saved: boolean) => void;
}

let {
	open,
	id,
	name,
	accountId = 0,
	subtitle = '',
	language = '',
	loadDraft,
	saveDraft,
	resizeImage,
	sendLetter,
	onClose,
	onSent,
	onDraftChange
}: Props = $props();

const textareaId = $props.id();

let text = $state('');
let loadedKey = $state('');
let draftSaved = $state(false);
let photos = $state<{ blob: Blob; src: string }[]>([]);
let error = $state('');
let busy = $state(false);
let count = $derived(Array.from(text).length);

$effect(() => {
	const nextKey = `${accountId}:${id}`;
	if (nextKey !== loadedKey) {
		loadedKey = nextKey;
		text = loadDraft(accountId, id);
		draftSaved = Boolean(text);
	}
});

function remove(src: string): void {
	URL.revokeObjectURL(src);
	photos = photos.filter((p) => p.src !== src);
}

function clear(): void {
	for (const p of photos) {
		URL.revokeObjectURL(p.src);
	}
	photos = [];
}

onDestroy(() => {
	clear();
});

function handleClose(): void {
	if (busy) {
		return;
	}
	error = '';
	onClose();
}

async function handleFiles(files: File[]): Promise<void> {
	if (files.length + photos.length > 2) {
		error = '사진은 두 장까지 첨부할 수 있어요.';
		return;
	}
	busy = true;
	error = '';
	try {
		for (const f of files) {
			const blob = await resizeImage(f);
			photos.push({ blob, src: URL.createObjectURL(blob) });
		}
	} catch {
		error = '사진을 열지 못했어요. 20MB 이하, 가로세로 비율 4대1 이내의 사진을 골라 주세요.';
	} finally {
		busy = false;
	}
}

async function send(): Promise<void> {
	if (busy || count > 2000 || (!text.trim() && !photos.length)) {
		return;
	}
	busy = true;
	error = '';
	try {
		const res = await sendLetter(
			accountId,
			id,
			text,
			photos.map((p) => p.blob)
		);
		if (!res.ok) {
			error = res.error;
			return;
		}
		clear();
		text = '';
		draftSaved = false;
		onDraftChange?.(false);
		onClose();
		toast.show(`${name}님에게 편지를 보냈어요`);
		await onSent();
	} finally {
		busy = false;
	}
}
</script>

<BottomSheet
	{open}
	{busy}
	title={`${name}님에게 편지 쓰기`}
	{subtitle}
	closeLabel="편지 쓰기 닫기"
	onClose={handleClose}
>
	<div class="grid gap-1.5">
		<Label for={textareaId} class="sr-only">편지 내용</Label>
		<Textarea
			id={textareaId}
			lang={langAttr(language)}
			rows={6}
			bind:value={text}
			oninput={(e) => {
				const saved = saveDraft(accountId, id, e.currentTarget.value);
				draftSaved = saved;
				onDraftChange?.(saved);
			}}
			disabled={busy}
			placeholder="오늘은 어떤 하루를 보냈나요?"
			class="pp-letter-font resize-none rounded-panel border-hairline bg-tile/55 px-3.5 py-3 text-sm leading-relaxed [overflow-wrap:anywhere]"
		/>
		<div class="flex flex-wrap items-center justify-between gap-2">
			<FileTrigger
				accept="image/*"
				multiple
				disabled={busy || photos.length >= 2}
				variant="ghost"
				size="sm"
				class="px-2.5 text-caption font-semibold text-ink-2"
				onFiles={handleFiles}
			>
				<ImageIcon size={15} strokeWidth={2} aria-hidden="true" />
				<span>사진 첨부 ({photos.length}/2)</span>
			</FileTrigger>
			<div class="flex flex-wrap items-center gap-2 text-micro tnum">
				{#if draftSaved}
					<span class="font-semibold text-accent">임시 저장됨</span>
				{/if}
				<span class={count > 2000 ? 'font-bold text-error-ink' : 'text-ink-3'}>
					{count} / 2,000자
				</span>
			</div>
		</div>
	</div>

	{#if photos.length > 0}
		<div class="flex flex-wrap gap-2.5">
			{#each photos as photo, i (photo.src)}
				<Button
					variant="unstyled"
					size="none"
					class="relative"
					aria-label={`${i + 1}번째 사진 삭제`}
					disabled={busy}
					onclick={() => remove(photo.src)}
				>
					<Photo {photo} class="size-20 rounded-tile border border-hairline" alt="" />
					<X
						size={18}
						class="absolute top-1 right-1 rounded-full bg-card p-0.5 text-ink-1 shadow-toast"
						aria-hidden="true"
					/>
				</Button>
			{/each}
		</div>
	{/if}

	{#if error}
		<p role="alert" class="rounded-tile bg-error-bg px-3 py-2 text-caption font-semibold text-error-ink">
			{error}
		</p>
	{/if}

	{#snippet actions()}
		<Button
			variant="secondary"
			class="min-h-11 rounded-tile border border-hairline px-4 text-sm text-ink-1 hover:bg-hairline"
			disabled={busy}
			onclick={handleClose}
		>
			닫기
		</Button>
		<Button
			class="min-h-11 min-w-0 flex-1 rounded-tile text-sm disabled:bg-tile disabled:text-ink-3 disabled:opacity-100"
			disabled={busy || count > 2000 || (!text.trim() && !photos.length)}
			onclick={send}
		>
			<Send size={15} strokeWidth={2.2} aria-hidden="true" />
			<span>{busy ? '처리 중…' : '편지 보내기'}</span>
		</Button>
	{/snippet}
</BottomSheet>
