export async function downsize(file: File): Promise<Blob> {
	if (!file.type.startsWith('image/') || file.size > 20 * 1024 * 1024) {
		throw new Error('이미지 파일을 확인하세요.');
	}
	const image = await createImageBitmap(file, { imageOrientation: 'from-image' });
	try {
		const longest = Math.max(image.width, image.height);
		if (longest > Math.min(image.width, image.height) * 4) {
			throw new Error('사진 비율을 확인하세요.');
		}
		const scale = Math.min(1, 1000 / longest);
		const canvas = document.createElement('canvas');
		canvas.width = Math.round(image.width * scale);
		canvas.height = Math.round(image.height * scale);
		const context = canvas.getContext('2d', { alpha: false });
		if (!context) {
			throw new Error('사진을 열 수 없어요.');
		}
		context.drawImage(image, 0, 0, canvas.width, canvas.height);
		return await new Promise<Blob>((resolve, reject) =>
			canvas.toBlob(
				(blob) => (blob ? resolve(blob) : reject(new Error('사진 변환 실패'))),
				'image/jpeg',
				0.8
			)
		);
	} finally {
		image.close();
	}
}
