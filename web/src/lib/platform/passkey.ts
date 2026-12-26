import type { Account } from '#lib/domain/mail.ts';
import { api } from './http.ts';

export async function passkey(code: string): Promise<Account> {
	let credential: Credential | null;
	if (code) {
		const options = await api<{ publicKey: PublicKeyCredentialCreationOptionsJSON }>(
			'auth/register/start',
			'POST',
			{ code }
		);
		credential = await navigator.credentials.create({
			publicKey: PublicKeyCredential.parseCreationOptionsFromJSON(options.publicKey)
		});
	} else {
		const options = await api<{ publicKey: PublicKeyCredentialRequestOptionsJSON }>(
			'auth/login/start',
			'POST'
		);
		credential = await navigator.credentials.get({
			publicKey: PublicKeyCredential.parseRequestOptionsFromJSON(options.publicKey)
		});
	}
	if (!(credential instanceof PublicKeyCredential)) {
		throw new Error('인증을 취소했어요.');
	}
	await api('auth/finish', 'POST', credential.toJSON());
	return api<Account>('session');
}
