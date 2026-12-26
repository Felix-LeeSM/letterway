<script lang="ts">
import {
	Bell,
	Bookmark,
	ChevronRight,
	ExternalLink,
	Globe2,
	LogOut,
	MapPin,
	Pencil,
	ShieldCheck
} from '@lucide/svelte';
import { onMount } from 'svelte';
import { ActionBar } from '#lib/components/ui/action-bar/index.ts';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import Photo from '#lib/components/ui/Photo.svelte';
import { proficiencyLabel } from '#lib/domain/mail.ts';
import ProfileEditScreen from '#lib/screens/ProfileEditScreen.svelte';
import { createProfileState } from '#lib/state/profile.svelte.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

interface Props {
	admin?: boolean;
	unreadNotices?: number;
	onOpenAlerts?: () => void;
	onOpenNotes?: () => void;
	onOpenAdmin?: () => void;
	onOpenWorld?: () => void;
	onOpenLanding?: () => void;
	onEditingChange?: (editing: boolean) => void;
	onLogout?: () => void;
}

let {
	admin = false,
	unreadNotices = 0,
	onOpenAlerts,
	onOpenNotes,
	onOpenAdmin,
	onOpenWorld,
	onOpenLanding,
	onEditingChange,
	onLogout
}: Props = $props();

const ctrl = createProfileState({
	notify: (message) => toast.show(message)
});

$effect(() => {
	onEditingChange?.(ctrl.view === 'edit');
});

onMount(() => {
	void ctrl.load();
});
</script>

{#if ctrl.view === 'edit'}
	<ProfileEditScreen
		bind:profile={ctrl.profile}
		busy={ctrl.busy}
		message={ctrl.message}
		onCancel={() => void ctrl.load()}
		onSave={(pending) => ctrl.save(pending)}
		onMessage={(msg) => {
			ctrl.message = msg;
		}}
	/>
{:else}
	<div class="flex min-h-0 flex-1 flex-col bg-canvas">
		<ActionBar class="min-h-13 bg-card py-1.5">
			<h1 class="truncate text-body font-bold text-ink-1">내 프로필</h1>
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
		</ActionBar>

		<div class="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto px-3 pt-3 pb-4">
			{#if ctrl.message}
				<p role="alert" class="rounded-tile bg-error-bg px-3 py-2 text-caption font-semibold text-error-ink">
					{ctrl.message}
				</p>
			{/if}

			{#if ctrl.view === 'loading'}
				<p class="py-10 text-center text-caption text-ink-3">불러오는 중…</p>
			{:else if ctrl.view === 'failed'}
				<Button variant="outline" class="min-h-11 w-full rounded-tile text-sm" onclick={() => void ctrl.load()}>
					다시 불러오기
				</Button>
			{:else}
				<div class="flex shrink-0 flex-col gap-2.5">
					<Card variant="bordered" class="gap-3 rounded-panel p-3.5">
						<div class="flex min-w-0 items-center gap-3.5">
							<Photo
								photo={{ src: '' }}
								fallback={ctrl.profile.display_name || '나'}
								alt=""
								class="size-16 shrink-0 rounded-full border border-hairline"
							/>
							<div class="grid min-w-0 flex-1 gap-1">
								{#if ctrl.profile.handle}
									<div class="flex min-w-0 flex-wrap items-baseline gap-1.5">
										<strong class="truncate text-lg font-bold text-ink-1" title={ctrl.profile.display_name}>
											{ctrl.profile.display_name}
										</strong>
										<span class="truncate text-caption text-ink-3" title={`@${ctrl.profile.handle}`}>
											@{ctrl.profile.handle}
										</span>
									</div>
									{#if ctrl.profile.city}
										<p class="text-caption text-ink-2 [overflow-wrap:anywhere]">{ctrl.profile.city}</p>
									{/if}
								{:else}
									<p class="text-sm leading-relaxed text-ink-2">
										관심사와 언어 수준을 알려 주세요. 펜팔이 답장을 쓸 때 참고해요.
									</p>
								{/if}
							</div>
						</div>
					</Card>

					{#if ctrl.profile.bio}
						<Card variant="bordered" class="gap-1.5 rounded-panel p-3.5">
							<h2 class="text-caption font-bold text-ink-1">자기소개</h2>
							<p class="whitespace-pre-wrap text-sm leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
								{ctrl.profile.bio}
							</p>
						</Card>
					{/if}

					<Card variant="bordered" class="gap-2 rounded-panel p-3.5">
						<h2 class="text-caption font-bold text-ink-1">언어</h2>
						<div class="flex flex-wrap gap-1.5">
							{#each [['일본어', ctrl.profile.japanese_level], ['영어', ctrl.profile.english_level]] as [langLabel, lvl]}
								{@const levelNum = Number(lvl)}
								{@const levelLabel = proficiencyLabel(levelNum)}
								<Badge tone="neutral" class="gap-1.5 px-2.5 py-1 text-caption font-normal">
									<span class="font-bold text-ink-1">{langLabel}</span>
									<span class="inline-flex items-center gap-0.5" aria-hidden="true">
										{#each [1, 2, 3] as dot (dot)}
											<span class="size-1.5 rounded-full {dot <= levelNum ? 'bg-accent' : 'bg-ink-3/30'}"></span>
										{/each}
									</span>
									<span class="text-micro text-ink-3">{levelLabel}</span>
									<span class="sr-only">3단계 중 {levelNum}단계 ({levelLabel})</span>
								</Badge>
							{/each}
						</div>
					</Card>

					{#if ctrl.profile.interests.length > 0}
						<Card variant="bordered" class="gap-2 rounded-panel p-3.5">
							<h2 class="text-caption font-bold text-ink-1">관심사</h2>
							<div class="flex flex-wrap gap-1.5">
								{#each ctrl.profile.interests as tag, i (`${tag}-${i}`)}
									<Badge tone="neutral" class="px-2.5 py-1 text-caption font-semibold">{tag}</Badge>
								{/each}
							</div>
						</Card>
					{/if}

					<Card variant="bordered" class="gap-0 overflow-hidden rounded-panel p-0">
						<div class="grid gap-1.5 p-3.5">
							<div class="grid gap-1.5 rounded-tile bg-tile px-3 py-2.5">
								<p class="flex items-center justify-center gap-1.5 text-micro font-semibold text-ink-2 tnum">
									<MapPin size={12} strokeWidth={2.2} class="shrink-0 text-accent" aria-hidden="true" />
									<span>{ctrl.profile.city || '서울'} 기준</span>
								</p>
							</div>
						</div>
						<div class="pp-airmail-edge w-full" aria-hidden="true"></div>
					</Card>
				</div>

				<nav aria-label="내 계정 메뉴" class="shrink-0 overflow-hidden rounded-panel border border-hairline bg-card">
					{#if onOpenAlerts}
						<Button
							variant="unstyled"
							size="none"
							class="flex min-h-12 w-full items-center justify-between gap-3 px-3.5 py-2.5 text-left transition-colors hover:bg-tile"
							onclick={onOpenAlerts}
						>
							<span class="flex min-w-0 items-center gap-2.5 text-sm font-semibold text-ink-1">
								<Bell size={16} strokeWidth={2} class="shrink-0 text-ink-2" aria-hidden="true" />
								<span class="truncate">알림</span>
							</span>
							<span class="flex shrink-0 items-center gap-1.5">
								{#if unreadNotices > 0}
									<Badge tone="accent" class="bg-accent text-micro text-on-accent tnum">{unreadNotices}</Badge>
								{/if}
								<ChevronRight size={16} strokeWidth={2} class="text-ink-3" aria-hidden="true" />
							</span>
						</Button>
					{/if}

					{#if onOpenNotes}
						<Button
							variant="unstyled"
							size="none"
							class="flex min-h-12 w-full items-center justify-between gap-3 border-t border-hairline px-3.5 py-2.5 text-left transition-colors hover:bg-tile"
							onclick={onOpenNotes}
						>
							<span class="flex min-w-0 items-center gap-2.5 text-sm font-semibold text-ink-1">
								<Bookmark size={16} strokeWidth={2} class="shrink-0 text-ink-2" aria-hidden="true" />
								<span class="truncate">표현 노트</span>
							</span>
							<ChevronRight size={16} strokeWidth={2} class="shrink-0 text-ink-3" aria-hidden="true" />
						</Button>
					{/if}

					{#if admin && onOpenAdmin}
						<Button
							variant="unstyled"
							size="none"
							class="flex min-h-12 w-full items-center justify-between gap-3 border-t border-hairline px-3.5 py-2.5 text-left transition-colors hover:bg-tile"
							onclick={onOpenAdmin}
						>
							<span class="flex min-w-0 items-center gap-2.5 text-sm font-semibold text-ink-1">
								<ShieldCheck size={16} strokeWidth={2} class="shrink-0 text-ink-2" aria-hidden="true" />
								<span class="truncate">운영 현황</span>
							</span>
							<span class="flex shrink-0 items-center gap-1.5">
								<Badge tone="neutral" class="text-micro">운영자 전용</Badge>
								<ChevronRight size={16} strokeWidth={2} class="text-ink-3" aria-hidden="true" />
							</span>
						</Button>
					{/if}

					{#if admin && onOpenWorld}
						<Button
							variant="unstyled"
							size="none"
							class="flex min-h-12 w-full items-center justify-between gap-3 border-t border-hairline px-3.5 py-2.5 text-left transition-colors hover:bg-tile"
							onclick={onOpenWorld}
						>
							<span class="flex min-w-0 items-center gap-2.5 text-sm font-semibold text-ink-1">
								<Globe2 size={16} strokeWidth={2} class="shrink-0 text-ink-2" aria-hidden="true" />
								<span class="truncate">펜팔들의 하루</span>
							</span>
							<span class="flex shrink-0 items-center gap-1.5">
								<Badge tone="neutral" class="text-micro">운영자 전용</Badge>
								<ChevronRight size={16} strokeWidth={2} class="text-ink-3" aria-hidden="true" />
							</span>
						</Button>
					{/if}

					{#if onOpenLanding}
						<Button
							variant="unstyled"
							size="none"
							class="flex min-h-12 w-full items-center justify-between gap-3 border-t border-hairline px-3.5 py-2.5 text-left transition-colors hover:bg-tile"
							onclick={onOpenLanding}
						>
							<span class="flex min-w-0 items-center gap-2.5 text-sm font-semibold text-ink-1">
								<ExternalLink size={16} strokeWidth={2} class="shrink-0 text-ink-2" aria-hidden="true" />
								<span class="truncate">랜딩 화면 보기</span>
							</span>
							<ChevronRight size={16} strokeWidth={2} class="shrink-0 text-ink-3" aria-hidden="true" />
						</Button>
					{/if}

					{#if onLogout}
						<Button
							variant="unstyled"
							size="none"
							class="flex min-h-12 w-full items-center justify-between gap-3 border-t border-hairline px-3.5 py-2.5 text-left transition-colors hover:bg-tile"
							onclick={onLogout}
						>
							<span class="flex min-w-0 items-center gap-2.5 text-sm font-semibold text-confirm-ink">
								<LogOut size={16} strokeWidth={2} class="shrink-0" aria-hidden="true" />
								<span class="truncate">로그아웃</span>
							</span>
							<ChevronRight size={16} strokeWidth={2} class="shrink-0 text-ink-3" aria-hidden="true" />
						</Button>
					{/if}
				</nav>
			{/if}
		</div>

		{#if ctrl.view === 'show'}
			<div
				role="group"
				aria-label="내 프로필 하단 작업"
				class="flex shrink-0 items-center gap-2 border-t border-hairline bg-card px-3 pt-2.5 pb-2.5"
			>
				<Button
					class="min-h-11 w-full rounded-tile text-sm"
					onclick={() => {
						ctrl.view = 'edit';
						ctrl.message = '';
					}}
				>
					<Pencil size={15} strokeWidth={2.2} aria-hidden="true" />
					<span>프로필 수정</span>
				</Button>
			</div>
		{/if}
	</div>
{/if}
