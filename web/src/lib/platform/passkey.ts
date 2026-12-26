import type { Account } from '#lib/domain/mail.ts';
import { type ApiClient, apiClient } from './apiClient.ts';

export async function passkey(
	code: string,
	authClient: ApiClient['auth'] = apiClient.auth
): Promise<Account> {
	let credential: Credential | null;
	if (code) {
		const options = await authClient.startRegistration(code);
		credential = await navigator.credentials.create({
			publicKey: PublicKeyCredential.parseCreationOptionsFromJSON(options.publicKey)
		});
	} else {
		const options = await authClient.startLogin();
		credential = await navigator.credentials.get({
			publicKey: PublicKeyCredential.parseRequestOptionsFromJSON(options.publicKey)
		});
	}
	if (!(credential instanceof PublicKeyCredential)) {
		throw new Error('인증을 취소했어요.');
	}
	await authClient.finishPasskey(credential.toJSON());
	return authClient.getSession();
}
