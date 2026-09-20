import { z } from 'zod'

export const userSchema = z.object({
  id: z.string(),
  email: z.email(),
  first_name: z.string(),
  second_name: z.string(),
  first_last_name: z.string(),
  second_last_name: z.string(),
  display_name: z.string(),
  created_at: z.string(),
  updated_at: z.string(),
  deleted_at: z.string().nullable().optional(),
})

export type User = z.infer<typeof userSchema>
