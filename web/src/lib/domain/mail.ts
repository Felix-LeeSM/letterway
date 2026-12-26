export type Account = { id: number; admin: boolean };

export type BadgeTone = 'neutral' | 'accent' | 'info' | 'ok' | 'warn' | 'danger' | 'outline';

export type Penpal = {
	id: string;
	name: string;
	handle?: string;
	age?: number;
	gender?: string;
	hometown?: string;
	city: string;
	country?: string;
	hometownNote?: string;
	quote?: string;
	zone: string;
	distance: number;
	pace: string;
	language: string;
	status: string;
	traits: string[];
	interests?: string[];
	about: string;
	favourite: boolean;
};

export type InboxThread = {
	personaId: string;
	name: string;
	preview: string;
	unread: number;
	state: string;
	city?: string;
	language?: string;
	zone?: string;
	distance?: number;
	lastAt?: string;
	due?: string | null;
	hasPhoto?: boolean;
};

export type NoteMark = {
	id: string;
	kind?: string;
	paragraph: number;
	sentence: number;
};

export type ThreadLetter = {
	id: string;
	from: string;
	sent: string;
	read: string | null;
	body: string[][];
	photos: string[];
	notes: NoteMark[];
};

export type ThreadDetail = {
	state: string;
	due: string | null;
	letters: ThreadLetter[];
};

export type NoteEntry = {
	id: string;
	persona: string;
	language?: string;
	kind: string;
	original: string;
	context?: string;
	suggestion: string;
	alternative: string;
	tone: string;
	explanation: string;
	saved: boolean;
};

export type ProfileData = Record<'display_name' | 'handle' | 'city' | 'bio', string> &
	Record<'japanese_level' | 'english_level', number> & { interests: string[] };

const displayNameKey = 'display_name';
const japaneseLevelKey = 'japanese_level';
const englishLevelKey = 'english_level';

export type NoticeItem = {
	id: string;
	read: boolean;
	kind: string;
	persona: string | null;
	created: string;
};

export const ALL_TRAITS = [
	'이모지 적음',
	'담백함',
	'장난기',
	'플러팅 가능',
	'답장 며칠',
	'반말'
] as const;

export const PROFICIENCY_LEVELS = ['기초', '일상', '모국어'] as const;

export const PRESET_INTERESTS = [
	'필름 사진',
	'독서',
	'산책',
	'요리',
	'전시',
	'음악',
	'카페',
	'여행'
] as const;

export const TAB_ORDER = ['우편함', '펜팔 찾기', '표현 노트', '내 프로필'] as const;

export function emptyProfile(): ProfileData {
	return {
		[displayNameKey]: '',
		handle: '',
		city: '',
		bio: '',
		interests: [],
		[japaneseLevelKey]: 1,
		[englishLevelKey]: 1
	};
}

export function normalizeProfile(raw: Partial<ProfileData> | null | undefined): ProfileData {
	if (!raw || typeof raw !== 'object' || !('handle' in raw)) {
		return emptyProfile();
	}
	return {
		[displayNameKey]: raw.display_name ?? '',
		handle: raw.handle ?? '',
		city: raw.city ?? '',
		bio: raw.bio ?? '',
		interests: Array.isArray(raw.interests) ? raw.interests : [],
		[japaneseLevelKey]: raw.japanese_level ?? 1,
		[englishLevelKey]: raw.english_level ?? 1
	};
}

export function languageName(lang?: string): string {
	if (lang === 'ja') {
		return '일본어';
	}
	if (lang === 'en') {
		return '영어';
	}
	return '';
}

export function langAttr(language?: string): 'ja' | 'en' | undefined {
	return language === 'ja' || language === 'en' ? language : undefined;
}

export function langCodeBadge(language?: string): string {
	return language === 'ja' ? 'JA' : language === 'en' ? 'EN' : '';
}

export function proficiencyLabel(level: number): string {
	return PROFICIENCY_LEVELS[Math.max(0, Math.min(2, level - 1))] ?? '기초';
}

export function formatLocalTime(zone: string | undefined, atIso: string): string {
	if (!zone || !atIso) {
		return '';
	}
	const ref = new Date(atIso);
	if (Number.isNaN(ref.getTime())) {
		return '';
	}
	try {
		return new Intl.DateTimeFormat('ko-KR', {
			timeZone: zone,
			hour: '2-digit',
			minute: '2-digit',
			hour12: false
		}).format(ref);
	} catch {
		return '';
	}
}

export function formatTimeDiffFromSeoul(zone: string | undefined, atIso: string): string {
	if (!zone || !atIso) {
		return '';
	}
	const now = new Date(atIso);
	if (Number.isNaN(now.getTime())) {
		return '';
	}
	try {
		const asOffset = (tz: string): number => {
			const parts = new Intl.DateTimeFormat('en-US', {
				timeZone: tz,
				year: 'numeric',
				month: '2-digit',
				day: '2-digit',
				hour: '2-digit',
				minute: '2-digit',
				hour12: false
			}).formatToParts(now);
			const get = (type: string) => Number(parts.find((p) => p.type === type)?.value ?? 0);
			const hour = get('hour') === 24 ? 0 : get('hour');
			return Date.UTC(get('year'), get('month') - 1, get('day'), hour, get('minute'));
		};
		const diffHours = Math.round((asOffset(zone) - asOffset('Asia/Seoul')) / 3_600_000);
		if (diffHours === 0) {
			return '시차 없음';
		}
		return diffHours > 0 ? `+${diffHours}시간` : `${diffHours}시간`;
	} catch {
		return '';
	}
}

export function formatShortDateTime(iso: string | undefined | null, timeZone?: string): string {
	if (!iso) {
		return '';
	}
	const ref = new Date(iso);
	if (Number.isNaN(ref.getTime())) {
		return '';
	}
	try {
		return new Intl.DateTimeFormat('ko-KR', {
			timeZone: timeZone || undefined,
			month: 'short',
			day: 'numeric',
			hour: 'numeric',
			minute: '2-digit'
		}).format(ref);
	} catch {
		return new Intl.DateTimeFormat('ko-KR', {
			month: 'short',
			day: 'numeric',
			hour: 'numeric',
			minute: '2-digit'
		}).format(ref);
	}
}

export function formatDayLabel(iso: string): string {
	const ref = new Date(iso);
	if (Number.isNaN(ref.getTime())) {
		return '';
	}
	try {
		return new Intl.DateTimeFormat('ko-KR', {
			month: 'short',
			day: 'numeric',
			weekday: 'short'
		}).format(ref);
	} catch {
		return '';
	}
}

export function formatArrivalLabel(thread: InboxThread): string {
	if (thread.state === 'scheduled' && thread.due) {
		const formatted = formatShortDateTime(thread.due);
		return thread.city ? `${thread.city}에서 오는 중 · ${formatted}` : `${formatted} 도착 예정`;
	}
	if (thread.state === 'sending') {
		return '전달 중';
	}
	if (thread.state === 'delayed') {
		return '답장이 평소보다 조금 늦어지고 있어요';
	}
	if (thread.lastAt) {
		return formatShortDateTime(thread.lastAt);
	}
	return '최근 대화';
}

export function filterPoolPeople(
	people: Penpal[],
	language: 'all' | 'ja' | 'en',
	selectedTraits: string[]
): Penpal[] {
	return people.filter((person) => {
		if (language !== 'all' && person.language !== language) {
			return false;
		}
		if (selectedTraits.length === 0) {
			return true;
		}
		return selectedTraits.every((trait) => person.traits.includes(trait));
	});
}

export function filterNotifications(items: NoticeItem[], filter: 'all' | 'unread'): NoticeItem[] {
	return filter === 'unread' ? items.filter((item) => !item.read) : items;
}

export function joinSentenceSpace(text: string, language?: string): string {
	if (language === 'ja') {
		return /[〜~…]$/.test(text.trimEnd()) ? ' ' : '';
	}
	return ' ';
}

export function cityTimeLine(
	language: string | undefined,
	city: string | undefined,
	zone: string | undefined,
	atIso: string
): string {
	return [languageName(language), [city, formatLocalTime(zone, atIso)].filter(Boolean).join(' ')]
		.filter(Boolean)
		.join(' · ');
}

export function formatPartnerLocation(person: Penpal): string {
	const genderLabel = person.gender === 'female' ? '여성' : person.gender === 'male' ? '남성' : '';
	return [
		person.age ? `${person.age}` : '',
		genderLabel,
		[person.city, person.country].filter(Boolean).join(', ')
	]
		.filter(Boolean)
		.join(' · ');
}

export function formatPartnerMeta(
	city: string,
	distance: number,
	zone: string,
	atIso: string
): string {
	return [city, distance ? `${distance.toLocaleString()}km` : '', formatLocalTime(zone, atIso)]
		.filter(Boolean)
		.join(' · ');
}

export function formatPaceText(pace: string): string {
	if (!pace) {
		return '반나절에서 며칠 뒤에 도착해요.';
	}
	return pace.startsWith('보통 ') ? `${pace} 걸려요.` : `보통 ${pace} 걸려요.`;
}

export function noteKindBadge(kind: string): { label: string; tone: BadgeTone } {
	return kind === 'correction'
		? { label: '표현 다듬기', tone: 'accent' }
		: { label: '어감 노트', tone: 'info' };
}

export function validateProfileInterests(
	interests: string[],
	pending: string
): { nextInterests: string[]; error: string } {
	const next = [...interests];
	if (pending.trim()) {
		if (next.length >= 20) {
			return { nextInterests: next, error: '관심사는 각각 40자까지, 총 20개까지 넣을 수 있어요.' };
		}
		next.push(pending.trim());
	}
	if (next.length > 20 || next.some((item) => Array.from(item).length > 40)) {
		return { nextInterests: next, error: '관심사는 각각 40자까지, 총 20개까지 넣을 수 있어요.' };
	}
	return { nextInterests: next, error: '' };
}
