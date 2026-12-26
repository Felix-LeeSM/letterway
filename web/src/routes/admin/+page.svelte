<script lang="ts">
import { onMount } from 'svelte';
import { Button } from '#lib/components/ui/button/index.ts';
import ToastHost from '#lib/components/ui/ToastHost.svelte';
import type { Account } from '#lib/domain/mail.ts';
import { apiClient } from '#lib/platform/apiClient.ts';
import { clearStoredDrafts } from '#lib/platform/draftStorage.ts';
import AdminDashboardScreen from '#lib/screens/AdminDashboardScreen.svelte';
import { toast } from '#lib/ui/toast.svelte.ts';

let account = $state<Account>();
let ready = $state(false);
let error = $state('');

async function loadSession(): Promise<void> {
	try {
		account = await apiClient.auth.getSession();
	} catch {
		account = undefined;
	} finally {
		ready = true;
	}
}

async function logout(): Promise<void> {
	try {
		await apiClient.auth.logout();
		clearStoredDrafts(account?.id);
		location.replace('/');
	} catch {
		error = '로그아웃을 완료하지 못했어요.';
	}
}

onMount(() => {
	void loadSession();
});
</script>

<div class="min-h-dvh bg-canvas text-ink-1" data-tone="T1">
	<ToastHost text={toast.text} seq={toast.seq} raiseKey={toast.seq} />

	{#if !ready}
		<p class="py-20 text-center text-caption text-ink-3">확인하는 중…</p>
	{:else if account?.admin}
		{#if error}
			<p role="alert" class="mx-auto mt-4 max-w-6xl rounded-tile bg-error-bg px-4 py-2 text-caption font-semibold text-error-ink">
				{error}
			</p>
		{/if}
		<AdminDashboardScreen
			onBack={() => location.assign('/')}
			onNavigate={(view) => location.assign(view === 'world' ? '/admin/world' : '/admin')}
			onLogout={() => void logout()}
		/>
	{:else}
		<main class="mx-auto grid max-w-md gap-4 px-4 py-20 text-center">
			<h1 class="text-xl font-bold text-ink-1">운영자 전용 화면이에요</h1>
			<p class="text-sm text-ink-2">관리자 계정으로 로그인한 뒤 다시 열어 주세요.</p>
			<Button href="/" class="mx-auto min-h-11 rounded-tile px-5 text-sm">홈으로 돌아가기</Button>
		</main>
	{/if}
</div>
