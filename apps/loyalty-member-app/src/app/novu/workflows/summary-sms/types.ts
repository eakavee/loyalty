import z from 'zod';
import { payloadSchema } from './schemas';

export type PayloadSchema = z.infer<typeof payloadSchema>;
