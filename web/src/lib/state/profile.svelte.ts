import {
	emptyProfile,
	normalizeProfile,
	type ProfileData,
	validateProfileInterests
} from '#lib/domain/mail.ts';
import { type ApiClient, api } from '#lib/platform/http.ts';

export type ProfileDeps = {
	api: ApiClient;
	notify: (message: string) => void;
};

export function createProfileState(deps: Partial<ProfileDeps> = {}) {
	const resolved: ProfileDeps = {
		api: deps.api ?? api,
		notify: deps.notify ?? (() => undefined)
	};
	let profile = $state<ProfileData>(emptyProfile());
	let message = $state('');
	let busy = $state(false);
	let view = $state<'loading' | 'failed' | 'show' | 'edit'>('loading');

	async function load(): Promise<void> {
		view = 'loading';
		message = '';
		try {
			const current = await resolved.api<Partial<ProfileData> | null>('profile');
			profile = normalizeProfile(current);
			view = 'show';
		} catch {
			view = 'failed';
			message = '프로필을 불러오지 못했어요.';
		}
	}

	async function save(pendingInterest: string): Promise<{ ok: boolean; consumed: boolean }> {
		if (busy) {
			return { ok: false, consumed: false };
		}
		busy = true;
		try {
			const checked = validateProfileInterests(profile.interests, pendingInterest);
			if (checked.error) {
				message = checked.error;
				return { ok: false, consumed: false };
			}
			const payload: ProfileData = { ...profile, interests: checked.nextInterests };
			profile = normalizeProfile(await resolved.api<ProfileData>('profile', 'PUT', payload));
			view = 'show';
			message = '';
			resolved.notify('프로필을 저장했어요.');
			return { ok: true, consumed: Boolean(pendingInterest.trim()) };
		} catch {
			message = '이름과 아이디를 확인해 주세요. 아이디는 영문, 숫자, 밑줄로 작성해 주세요.';
			return { ok: false, consumed: false };
		} finally {
			busy = false;
		}
	}

	return {
		get profile() {
			return profile;
		},
		set profile(v: ProfileData) {
			profile = v;
		},
		get message() {
			return message;
		},
		set message(v: string) {
			message = v;
		},
		get busy() {
			return busy;
		},
		get view() {
			return view;
		},
		set view(v: 'loading' | 'failed' | 'show' | 'edit') {
			view = v;
		},
		load,
		save
	};
}
