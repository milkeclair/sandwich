import { z } from "zod";
export const devices = z.object({
	devices: z.array(
		z.object({
			key: z.string(),
			generation: z.string(),
			receiver: z.boolean(),
		}),
	),
});
