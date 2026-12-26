<script lang="ts">
import { Bookmark, Compass, Mail, UserRound } from '@lucide/svelte';
import { cubicInOut } from 'svelte/easing';
import { prefersReducedMotion, Tween } from 'svelte/motion';
import { Button } from '#lib/components/ui/button/index.ts';

const items = [
	{ label: '우편함', icon: Mail },
	{ label: '펜팔 찾기', icon: Compass },
	{ label: '표현 노트', icon: Bookmark },
	{ label: '내 프로필', icon: UserRound }
] as const;

interface Props {
	activeTab: string;
	unreadCount?: number;
	onSelect: (label: string) => void;
}

let { activeTab, unreadCount = 0, onSelect }: Props = $props();

const activeIndex = $derived(items.findIndex((item) => item.label === activeTab));
const position = Tween.of(() => Math.max(0, activeIndex), {
	duration: () => (prefersReducedMotion.current ? 0 : 290),
	easing: cubicInOut
});
</script>

<nav
	aria-label="주 메뉴"
	class="relative grid h-[calc(58px+env(safe-area-inset-bottom))] shrink-0 grid-cols-4 border-t border-hairline bg-card pb-[env(safe-area-inset-bottom)] text-micro font-bold break-keep select-none"
>
	{#if activeIndex >= 0}
		<span
			data-nav-indicator
			aria-hidden="true"
			class="pointer-events-none absolute top-0 left-0 h-0.5 w-1/4 translate-x-(--tx) bg-accent"
			style="--tx: {position.current * 100}%"
		></span>
	{/if}
	{#each items as item (item.label)}
		{@const isActive = item.label === activeTab}
		<Button
			variant="unstyled"
			size="none"
			class="relative flex min-w-0 flex-col items-center justify-center gap-0.5 px-1 text-micro font-bold transition-colors {isActive
				? 'text-accent'
				: 'text-ink-3 hover:text-ink-1'} focus-visible:-outline-offset-2"
			aria-current={isActive ? 'page' : undefined}
			onclick={() => onSelect(item.label)}
		>
			<span class="relative inline-flex">
				<item.icon size={20} strokeWidth={isActive ? 2.2 : 1.9} aria-hidden="true" />
				{#if item.label === '우편함' && unreadCount > 0 && !isActive}
					<span class="absolute -top-0.5 -right-1 size-2 rounded-full bg-accent ring-2 ring-card">
						<span class="sr-only">읽지 않은 편지 있음</span>
					</span>
				{/if}
			</span>
			<span>{item.label}</span>
		</Button>
	{/each}
</nav>
