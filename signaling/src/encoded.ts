import { z } from "zod";

export const encoded = z.string().regex(/^[A-Za-z0-9_-]{43}$/);
