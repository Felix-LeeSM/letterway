<script lang="ts">
import { BellOff, CheckCheck, ChevronLeft, Clock, Mail } from '@lucide/svelte';
import { onMount } from 'svelte';
import { ActionBar } from '#lib/components/ui/action-bar/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import { formatShortDateTime, type NoticeItem } from '#lib/domain/mail.ts';
import { createNotificationsState } from '#lib/state/notifications.svelte.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

interface Props {
	personaNames?: Record<string, string>;
	onBack: () => void;
	onOpenThread?: (personaId: string) => void;
	onChange?: (unread: number) => void;
}

let { personaNames = {}, onBack, onOpenThread, onChange }: Props = $props();

const ctrl = createNotificationsState({
	notify: (message) => toast.show(message)
});

onMount(() => {
	void ctrl.load(onChange);
});

async function selectItem(item: NoticeItem): Promise<void> {
	if (ctrl.busy) {
		return;
	}
	await ctrl.markRead(item, onChange);
	if (item.persona && onOpenThread) {
		onOpenThread(item.persona);
	}
}
</script>

<div class="flex min-h-0 flex-1 flex-col overflow-hidden bg-canvas">
	<ActionBar class="min-h-13 bg-card px-2 py-1.5">
		<div class="flex min-w-0 items-center gap-1">
			<Button variant="ghost" size="icon" aria-label="이전 화면으로" onclick={onBack}>
				<ChevronLeft size={22} strokeWidth={2.2} aria-hidden="true" />
			</Button>
			<h1 class="truncate text-body font-bold text-ink-1">알림</h1>
		</div>
		<span class="mr-2 shrink-0 text-micro font-semibold text-ink-3 tnum">
			{ctrl.unreadCount > 0 ? `읽지 않음 ${ctrl.unreadCount}건` : `전체 ${ctrl.items.length}건`}
		</span>
	</ActionBar>

	<div class="min-h-0 flex-1 overflow-y-auto">
		<div class="flex items-center gap-1.5 border-b border-hairline bg-card px-3 py-2" role="group" aria-label="알림 필터">
			<Button
				variant="unstyled"
				size="none"
				class="min-h-8 rounded-full px-3 text-xs font-bold whitespace-nowrap transition-colors {ctrl.filter === 'all'
					? 'bg-day-active-bg text-day-active-fg'
					: 'bg-tile text-ink-2 hover:text-ink-1'}"
				aria-pressed={ctrl.filter === 'all'}
				onclick={() => {
					ctrl.filter = 'all';
				}}
			>
				전체 <span class="tnum">{ctrl.items.length}</span>
			</Button>
			<Button
				variant="unstyled"
				size="none"
				class="min-h-8 rounded-full px-3 text-xs font-bold whitespace-nowrap transition-colors {ctrl.filter === 'unread'
					? 'bg-day-active-bg text-day-active-fg'
					: 'bg-tile text-ink-2 hover:text-ink-1'}"
				aria-pressed={ctrl.filter === 'unread'}
				onclick={() => {
					ctrl.filter = 'unread';
				}}
			>
				읽지 않음 <span class="tnum">{ctrl.unreadCount}</span>
			</Button>
		</div>

		<div class="grid grid-cols-[minmax(0,1fr)] content-start gap-2 px-3 pt-3 pb-4">
			{#if ctrl.error}
				<p role="alert" class="rounded-tile bg-error-bg px-3 py-2 text-caption text-error-ink">{ctrl.error}</p>
			{/if}
			{#if ctrl.loading}
				<p class="py-10 text-center text-caption text-ink-3">불러오는 중…</p>
			{:else if !ctrl.error && ctrl.visibleItems.length === 0}
				<Card variant="bordered" class="flex flex-col items-center rounded-panel px-4 py-12 text-center">
					<BellOff size={24} strokeWidth={1.8} class="text-ink-3" aria-hidden="true" />
					<p class="mt-2 text-sm font-bold text-ink-1">
						{ctrl.filter === 'unread' ? '읽지 않은 알림이 없어요' : '아직 알림이 없어요'}
					</p>
					<p class="mt-1 text-caption text-ink-3">
						새 답장이 도착하거나 조금 늦어지면 여기에 모아 둘게요.
					</p>
				</Card>
			{:else}
				{#each ctrl.visibleItems as item (item.id)}
					{@const delivered = item.kind === 'delivered'}
					<Button
						variant="unstyled"
						size="none"
						class="flex w-full min-w-0 items-start gap-3 rounded-panel border p-3.5 text-left transition-colors {item.read
							? 'border-hairline bg-card hover:bg-tile'
							: 'border-accent/25 bg-card hover:bg-tile/70'}"
						disabled={ctrl.busy}
						onclick={() => void selectItem(item)}
					>
						<span
							class="relative flex size-9 shrink-0 items-center justify-center rounded-full {delivered
								? 'bg-ok-bg text-ok-ink'
								: 'bg-info-bg text-info-ink'}"
							aria-hidden="true"
						>
							{#if delivered}
								<Mail size={16} strokeWidth={2.1} aria-hidden="true" />
							{:else}
								<Clock size={16} strokeWidth={2.1} aria-hidden="true" />
							{/if}
							{#if !item.read}
								<span class="absolute -top-0.5 -right-0.5 size-2.5 rounded-full border-2 border-card bg-accent"></span>
							{/if}
						</span>
						<div class="grid min-w-0 flex-1 gap-0.5">
							<div class="flex min-w-0 items-start justify-between gap-2">
								<p class="min-w-0 text-caption leading-snug text-ink-1 [overflow-wrap:anywhere] {item.read ? 'font-semibold' : 'font-bold'}">
									{item.persona ? `${personaNames[item.persona] ?? item.persona}님의 ` : ''}{delivered ? '답장이 도착했어요' : '답장이 평소보다 조금 늦어지고 있어요'}
								</p>
								<span class="shrink-0 text-micro text-ink-3 tnum">{formatShortDateTime(item.created)}</span>
							</div>
							<p class="text-caption text-ink-2">{item.read ? '읽음' : '새 알림'}</p>
						</div>
					</Button>
				{/each}
			{/if}
		</div>
	</div>

	<div
		role="group"
		aria-label="알림 하단 작업"
		class="flex shrink-0 items-center gap-2 border-t border-hairline bg-card px-3 pt-2.5 pb-[calc(12px+env(safe-area-inset-bottom))]"
	>
		<Button
			class="min-h-11 w-full rounded-tile text-sm disabled:bg-tile disabled:text-ink-3 disabled:opacity-100"
			disabled={ctrl.busy || ctrl.unreadCount === 0}
			onclick={() => void ctrl.markAllRead(onChange)}
		>
			<CheckCheck size={15} strokeWidth={2.2} aria-hidden="true" />
			<span>모두 읽음</span>
		</Button>
	</div>
</div>
