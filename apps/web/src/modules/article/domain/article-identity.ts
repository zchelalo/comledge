import { z } from 'zod'

export const ARTICLE_TITLE_MAX_LENGTH = 200
export const ARTICLE_SLUG_MAX_LENGTH = 100

const uuidPattern =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

export const articleTitleSchema = z
  .string()
  .trim()
  .min(1)
  .max(ARTICLE_TITLE_MAX_LENGTH)

export const articleSlugSchema = z
  .string()
  .trim()
  .min(1)
  .max(ARTICLE_SLUG_MAX_LENGTH)
  .refine((value) => value.toLowerCase() !== 'new')
  .refine((value) => !/[/?#]/.test(value))
  .refine((value) => !uuidPattern.test(value))

export const articleIdentitySchema = z.object({
  slug: articleSlugSchema,
  title: articleTitleSchema,
})

export type ArticleIdentityInput = z.infer<typeof articleIdentitySchema>

export function isValidArticleSlug(value: string): boolean {
  return articleSlugSchema.safeParse(value).success
}
