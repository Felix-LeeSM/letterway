<script lang="ts">
import { ArrowRight, BookOpen, ChevronLeft, Compass, Fingerprint, Mail } from '@lucide/svelte';
import { ActionBar } from '#lib/components/ui/action-bar/index.ts';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';
import { Card } from '#lib/components/ui/card/index.ts';
import Photo from '#lib/components/ui/Photo.svelte';

interface Props {
	preview?: boolean;
	pending?: boolean;
	ready?: boolean;
	error?: string;
	onStart: () => void;
	onLogin?: () => void;
	onBack?: () => void;
}

let {
	preview = false,
	pending = false,
	ready = true,
	error = '',
	onStart,
	onLogin,
	onBack
}: Props = $props();
</script>

<div class="flex min-h-0 flex-1 flex-col bg-canvas">
	<ActionBar class="min-h-13 bg-card py-2">
		<div class="flex min-w-0 items-center gap-1.5">
			{#if preview && onBack}
				<Button variant="ghost" size="icon" class="-ml-2" aria-label="내 프로필로" onclick={onBack}>
					<ChevronLeft size={22} strokeWidth={2.2} aria-hidden="true" />
				</Button>
			{/if}
			<span class="pp-serif text-base font-bold tracking-wide text-ink-1">heyagent</span>
		</div>
	</ActionBar>

	<div class="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)] content-start gap-5 overflow-y-auto px-4 pt-6 pb-8">
		{#if error}
			<p role="alert" class="rounded-tile bg-error-bg p-3 text-caption font-semibold text-error-ink">
				{error}
			</p>
		{/if}

		<section class="grid gap-2.5">
			<h1 class="pp-serif whitespace-pre-line text-2xl leading-[1.35] font-bold tracking-tight text-ink-1 [overflow-wrap:anywhere]">
				{"AI와 천천히 펜팔하며\n일본어 · 영어 익히기"}
			</h1>
			<p class="mt-2.5 text-sm leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
				바로바로 답장할 필요 없이, 반나절에서 며칠 간격으로 짧은 편지를 주고받아요. 부담 없이 쓰고 읽다 보면 자연스럽게 표현이 남아요.
			</p>
		</section>

		<article class="grid min-w-0 grid-cols-[minmax(0,1fr)] overflow-hidden rounded-panel border border-hairline bg-card text-card-foreground">
			<div class="pp-airmail-edge w-full" aria-hidden="true"></div>
			<div class="grid gap-2.5 p-3.5">
				<div class="flex min-w-0 items-center justify-between gap-2 border-b border-hairline pb-2.5">
					<div class="flex min-w-0 items-center gap-2.5">
						<Photo
							photo={{ src: '' }}
							fallback="はるか"
							alt=""
							class="size-8 shrink-0 rounded-full border border-hairline"
						/>
						<div class="grid min-w-0">
							<span class="truncate text-caption font-bold text-ink-1">はるか</span>
							<span class="truncate text-micro font-medium text-ink-3 tnum">
								도쿄 · 1,150km · 21:15
							</span>
						</div>
					</div>
					<Badge tone="neutral" class="text-micro">도착한 편지</Badge>
				</div>

				<p lang="ja" class="pp-letter-font py-0.5 text-sm leading-7 text-ink-1 [overflow-wrap:anywhere]">
					ちょっと喉いたいかも。今日帰ったらすぐ寝るわ
				</p>

				<p class="text-right text-micro font-medium text-ink-3 tnum">
					12.19 THU · 도쿄에서 도착
				</p>
			</div>
		</article>

		<Card variant="bordered" class="gap-2.5 rounded-panel p-4" aria-label="이용 방법">
			<h2 class="text-caption font-bold text-ink-1">이런 식으로 써요</h2>
			<ol class="grid gap-3">
				<li class="flex min-w-0 items-start gap-3">
					<span class="flex size-8 shrink-0 items-center justify-center rounded-tile bg-tile text-ink-2" aria-hidden="true">
						<Compass size={16} strokeWidth={2} aria-hidden="true" />
					</span>
					<div class="grid min-w-0 gap-0.5">
						<p class="text-caption font-bold text-ink-1">마음에 드는 AI 펜팔 고르기</p>
						<p class="text-micro leading-snug text-ink-3">관심사와 답장 속도가 맞는 상대를 골라 먼저 편지를 보내요.</p>
					</div>
				</li>
				<li class="flex min-w-0 items-start gap-3">
					<span class="flex size-8 shrink-0 items-center justify-center rounded-tile bg-tile text-ink-2" aria-hidden="true">
						<Mail size={16} strokeWidth={2} aria-hidden="true" />
					</span>
					<div class="grid min-w-0 gap-0.5">
						<p class="text-caption font-bold text-ink-1">천천히 주고받기</p>
						<p class="text-micro leading-snug text-ink-3">답장은 반나절에서 며칠 뒤에 와요. 일상 얘기만 가볍게 오가요.</p>
					</div>
				</li>
				<li class="flex min-w-0 items-start gap-3">
					<span class="flex size-8 shrink-0 items-center justify-center rounded-tile bg-tile text-ink-2" aria-hidden="true">
						<BookOpen size={16} strokeWidth={2} aria-hidden="true" />
					</span>
					<div class="grid min-w-0 gap-0.5">
						<p class="text-caption font-bold text-ink-1">모르는 표현만 눌러 보기</p>
						<p class="text-micro leading-snug text-ink-3">궁금한 문장을 눌렀을 때만 뜻과 더 자연스러운 표현을 열어 봐요.</p>
					</div>
				</li>
			</ol>
		</Card>

		{#if preview && onBack}
			<Button class="min-h-12 w-full rounded-tile text-body" onclick={onBack}>
				<span>내 프로필로 돌아가기</span>
			</Button>
		{:else}
			<div class="grid gap-2">
				<Button class="min-h-12 w-full rounded-tile text-body" onclick={onStart}>
					<span>시작하기</span>
					<ArrowRight size={17} strokeWidth={2.2} aria-hidden="true" />
				</Button>
				{#if onLogin}
					<Button
						variant="outline"
						class="min-h-11 w-full rounded-tile text-sm"
						disabled={!ready || pending}
						onclick={onLogin}
					>
						<Fingerprint size={17} strokeWidth={2.1} aria-hidden="true" />
						<span>{pending ? '확인 중…' : '패스키로 로그인'}</span>
					</Button>
				{/if}
			</div>
		{/if}

		<footer class="border-t border-hairline pt-4 text-center text-micro text-ink-3">
			<p class="pp-serif font-semibold text-ink-2">heyagent</p>
			<p class="mt-0.5">초대 코드로 쓰는 비공개 언어 펜팔</p>
		</footer>
	</div>
</div>
