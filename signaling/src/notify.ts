import type { Room } from "./index";
import { pending } from "./pending";
export type Notice = { key: string; room: string; nonce: string };

export async function notify(
	storage: DurableObjectStorage,
	{
		rooms,
		notices,
	}: { rooms: DurableObjectNamespace<Room>; notices: Notice[] },
) {
	// 通知先が応答しなくても、確定済みの失効を失敗と表示せず、未送信分を次回に残す。
	await Promise.allSettled(
		notices.map(async ({ key, room, nonce }) => {
			await rooms.getByName(`v2:${room}`).disconnect(key, nonce);
			storage.sql.exec("DELETE FROM notices WHERE nonce=?", nonce);
		}),
	);

	if (!pending(storage.sql)) {
		await storage.deleteAlarm();
	}
}
