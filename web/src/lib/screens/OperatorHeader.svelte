<script lang="ts">
import { ArrowLeft, Globe2, LayoutDashboard, LogOut, RefreshCw, ShieldCheck } from '@lucide/svelte';
import { Badge } from '#lib/components/ui/badge/index.ts';
import { Button } from '#lib/components/ui/button/index.ts';

interface Props {
	active: 'dashboard' | 'world';
	title: string;
	busy?: boolean;
	onBack: () => void;
	onNavigate: (view: 'dashboard' | 'world') => void;
	onReload?: () => void;
	onLogout: () => void;
}

let { active, title, busy = false, onBack, onNavigate, onReload, onLogout }: Props = $props();
</script>

<header class="border-b border-hairline bg-card">
	<div class="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-2 px-4 py-3 sm:px-6">
		<div class="flex min-w-0 flex-wrap items-center gap-2">
			<Button variant="secondary" size="sm" class="min-h-10 rounded-tile border border-hairline text-ink-1 hover:bg-hairline" onclick={onBack}>
				<ArrowLeft size={15} strokeWidth={2.2} aria-hidden="true" />
				<span>우편함으로</span>
			</Button>
			<div class="flex min-w-0 items-center gap-2">
				<h1 class="truncate text-lg font-bold tracking-tight text-ink-1" {title}>{title}</h1>
				<Badge tone="neutral" class="px-2.5 text-micro">
					<ShieldCheck size={12} strokeWidth={2.2} aria-hidden="true" />
					<span>운영자 전용</span>
				</Badge>
			</div>
		</div>

		<nav aria-label="운영 화면 이동" class="flex flex-wrap items-center gap-1.5">
			<Button
				variant={active === 'dashboard' ? 'default' : 'outline'}
				size="sm"
				aria-current={active === 'dashboard' ? 'page' : undefined}
				class="min-h-10 rounded-tile"
				onclick={() => onNavigate('dashboard')}
			>
				<LayoutDashboard size={15} strokeWidth={2} aria-hidden="true" />
				<span>운영 대시보드</span>
			</Button>
			<Button
				variant={active === 'world' ? 'default' : 'outline'}
				size="sm"
				aria-current={active === 'world' ? 'page' : undefined}
				class="min-h-10 rounded-tile"
				onclick={() => onNavigate('world')}
			>
				<Globe2 size={15} strokeWidth={2} aria-hidden="true" />
				<span>펜팔들의 하루</span>
			</Button>
			{#if onReload}
				<Button variant="outline" size="sm" disabled={busy} class="min-h-10 rounded-tile text-ink-2" onclick={onReload}>
					<RefreshCw size={14} strokeWidth={2} aria-hidden="true" />
					<span>새로고침</span>
				</Button>
			{/if}
			<Button variant="outline" size="sm" class="min-h-10 rounded-tile text-confirm-ink hover:bg-confirm-bg" onclick={onLogout}>
				<LogOut size={14} strokeWidth={2} aria-hidden="true" />
				<span>로그아웃</span>
			</Button>
		</nav>
	</div>
</header>
