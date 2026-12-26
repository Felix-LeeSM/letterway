<script lang="ts">
import { onMount } from 'svelte';
import ToastHost from '#lib/components/ui/ToastHost.svelte';
import { TAB_ORDER } from '#lib/domain/mail.ts';
import { apiClient } from '#lib/platform/apiClient.ts';
import { passkey } from '#lib/platform/passkey.ts';
import AdminDashboardScreen from '#lib/screens/AdminDashboardScreen.svelte';
import BottomNav from '#lib/screens/BottomNav.svelte';
import InboxScreen from '#lib/screens/InboxScreen.svelte';
import LandingScreen from '#lib/screens/LandingScreen.svelte';
import LoginScreen from '#lib/screens/LoginScreen.svelte';
import NotificationsScreen from '#lib/screens/NotificationsScreen.svelte';
import PartnerProfileScreen from '#lib/screens/PartnerProfileScreen.svelte';
import PoolScreen from '#lib/screens/PoolScreen.svelte';
import ProfileScreen from '#lib/screens/ProfileScreen.svelte';
import SavedNotesScreen from '#lib/screens/SavedNotesScreen.svelte';
import ThreadScreen from '#lib/screens/ThreadScreen.svelte';
import WorldTimelineScreen from '#lib/screens/WorldTimelineScreen.svelte';
import { createMailboxState } from '#lib/state/mailbox.svelte.ts';
import { prefersReducedMotion } from '#lib/ui/motion.ts';
import { toast } from '#lib/ui/toast.svelte.ts';

const mail = createMailboxState({
	client: apiClient,
	passkey: (code) => passkey(code, apiClient.auth),
	nowIso: () => new Date().toISOString(),
	takeInvite: () => window.takeInvite?.() ?? '',
	isFileProtocol: () => location.protocol === 'file:',
	notify: (message) => toast.show(message)
});

let screenArea = $state<HTMLDivElement>();
let previousTab = $state<string | null>(null);

$effect(() => {
	const next = mail.showBottomNav ? mail.tab : null;
	const prev = previousTab;
	previousTab = next;
	if (!prev || !next || prev === next || !screenArea || prefersReducedMotion()) {
		return;
	}
	const fromIdx = TAB_ORDER.indexOf(prev as (typeof TAB_ORDER)[number]);
	const toIdx = TAB_ORDER.indexOf(next as (typeof TAB_ORDER)[number]);
	if (fromIdx < 0 || toIdx < 0) {
		return;
	}
	const direction = Math.sign(toIdx - fromIdx);
	const animation = screenArea.animate(
		[
			{ transform: `translateX(${direction * 22}px)`, opacity: 0.45 },
			{ transform: 'translateX(0)', opacity: 1 }
		],
		{ duration: 245, easing: 'cubic-bezier(0.215, 0.61, 0.355, 1)' }
	);
	return () => animation.cancel();
});

onMount(() => {
	void mail.init();
});
</script>

{#if mail.isOperatorView}
	<div class="min-h-dvh bg-canvas [overflow-wrap:anywhere] [word-break:keep-all]" data-tone="T1">
		<ToastHost text={toast.text} seq={toast.seq} raiseKey={toast.seq} />
		{#if mail.tab === '펜팔들의 하루'}
			<WorldTimelineScreen
				onBack={() => {
					mail.tab = '우편함';
					void mail.load();
				}}
				onNavigate={(view) => {
					mail.tab = view === 'world' ? '펜팔들의 하루' : '운영 현황';
				}}
				onLogout={() => void mail.logout()}
			/>
		{:else}
			<AdminDashboardScreen
				onBack={() => {
					mail.tab = '우편함';
					void mail.load();
				}}
				onNavigate={(view) => {
					mail.tab = view === 'world' ? '펜팔들의 하루' : '운영 현황';
				}}
				onLogout={() => void mail.logout()}
			/>
		{/if}
	</div>
{:else}
	<div class="desk-stage bg-canvas [overflow-wrap:anywhere] [word-break:keep-all]" data-tone="T1">
		<div class="phone-frame" data-modal-frame>
			<div class="app-shell" data-modal-area>
				<ToastHost text={toast.text} seq={toast.seq} raiseKey={toast.seq} />

				<div bind:this={screenArea} class="flex min-h-0 flex-1 flex-col overflow-hidden">
					{#if !mail.account}
						{#if mail.code || mail.authScreen === 'login'}
							<LoginScreen
								code={mail.code}
								recovery={mail.recovery}
								ready={mail.ready}
								pending={mail.pending}
								error={mail.error}
								onBack={() => {
									mail.code = '';
									mail.recovery = false;
									mail.error = '';
									mail.authScreen = 'landing';
								}}
								onPasskey={() => void mail.login()}
								onPreviewCode={(trimmed) => mail.previewManualCode(trimmed)}
								onClearCode={() => {
									mail.code = '';
									mail.recovery = false;
									mail.error = '';
								}}
							/>
						{:else}
							<LandingScreen
								pending={mail.pending}
								ready={mail.ready}
								error={mail.error}
								onStart={() => {
									mail.error = '';
									mail.authScreen = 'login';
								}}
								onLogin={() => void mail.login()}
							/>
						{/if}
					{:else if mail.landingPreview}
						<LandingScreen
							preview={true}
							onStart={() => {
								mail.landingPreview = false;
							}}
							onBack={() => {
								mail.landingPreview = false;
							}}
						/>
					{:else if mail.alertsOpen}
						<NotificationsScreen
							personaNames={mail.personaNames}
							onBack={() => {
								mail.alertsOpen = false;
								void mail.loadAlertsCount();
							}}
							onOpenThread={(personaId) => mail.openThreadById(personaId)}
							onChange={(count) => {
								mail.unreadNotices = count;
							}}
						/>
					{:else if mail.selected}
						<PartnerProfileScreen
							person={mail.selected}
							clockIso={mail.clockIso}
							myInterests={mail.myInterests}
							saving={mail.saving}
							onBack={() => {
								mail.selected = undefined;
							}}
							onOpenThread={(person) => {
								mail.current = person;
								mail.selected = undefined;
							}}
							onToggleFavourite={(person) => void mail.toggleFavourite(person)}
						/>
					{:else if mail.current}
						<ThreadScreen
							id={mail.current.id}
							name={mail.current.name}
							zone={mail.current.zone}
							accountId={mail.account.id}
							city={mail.current.city}
							distance={mail.current.distance}
							pace={mail.current.pace}
							language={mail.current.language}
							onDraftChange={() => mail.refreshDrafts()}
							onOpenProfile={() => {
								mail.selected = mail.current;
							}}
							close={() => {
								mail.current = undefined;
								mail.refreshDrafts();
								void mail.load();
							}}
						/>
					{:else if mail.tab === '표현 노트'}
						<SavedNotesScreen
							personaNames={mail.personaNames}
							unreadNotices={mail.unreadNotices}
							onOpenAlerts={() => {
								mail.alertsOpen = true;
							}}
						/>
					{:else if mail.tab === '내 프로필'}
						<ProfileScreen
							admin={mail.account.admin}
							unreadNotices={mail.unreadNotices}
							onOpenAlerts={() => {
								mail.alertsOpen = true;
							}}
							onOpenNotes={() => mail.selectTab('표현 노트')}
							onOpenAdmin={() => {
								mail.current = undefined;
								mail.alertsOpen = false;
								mail.tab = '운영 현황';
							}}
							onOpenWorld={() => {
								mail.current = undefined;
								mail.alertsOpen = false;
								mail.tab = '펜팔들의 하루';
							}}
							onOpenLanding={() => {
								mail.landingPreview = true;
							}}
							onEditingChange={(editing) => {
								mail.editingProfile = editing;
							}}
							onLogout={() => void mail.logout()}
						/>
					{:else if mail.tab === '펜팔 찾기'}
						<PoolScreen
							people={mail.people}
							activeChatIds={mail.activeChatIds}
							clockIso={mail.clockIso}
							unreadNotices={mail.unreadNotices}
							onOpenAlerts={() => {
								mail.alertsOpen = true;
							}}
							onSelect={(person) => {
								mail.selected = person;
							}}
						/>
					{:else}
						<InboxScreen
							admin={mail.account.admin}
							error={mail.error}
							unreadNotices={mail.unreadNotices}
							inboxCards={mail.inboxCards}
							draftCards={mail.draftCards}
							onOpenAlerts={() => {
								mail.alertsOpen = true;
							}}
							onOpenAdmin={() => {
								mail.current = undefined;
								mail.alertsOpen = false;
								mail.tab = '운영 현황';
							}}
							onOpenPool={() => mail.selectTab('펜팔 찾기')}
							onSelectPersona={(person) => {
								mail.current = person;
							}}
							onSelectThread={(personaId) => {
								mail.current = mail.people.find((p) => p.id === personaId);
							}}
						/>
					{/if}
				</div>

				{#if mail.showBottomNav}
					<BottomNav
						activeTab={mail.tab}
						unreadCount={mail.unreadThreads}
						onSelect={(next) => mail.selectTab(next)}
					/>
				{/if}
			</div>
		</div>
	</div>
{/if}
