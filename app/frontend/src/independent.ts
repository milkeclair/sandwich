const profileMask = 0xfc;
const profileZero = 0x80;
const syncCode = Array.from("\x49\x83\x42", (byte) => byte.charCodeAt(0));

const typeMask = 0x78;
const sequenceHeader = 0x08;
export function independent(bytes: Uint8Array, codec: string) {
	if (codec === "video/AV1") {
		return bytes.length > 1 && (bytes[0] & typeMask) === sequenceHeader;
	}

	return (
		(bytes[0] & profileMask) === profileZero &&
		syncCode.every((byte, index) => bytes[index + 1] === byte)
	);
}
