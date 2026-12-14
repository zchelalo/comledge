import { z } from 'zod'
import type {
  ArticleOption,
  SectionOption,
} from '@/modules/article/domain/types'

export const articleOptionWireSchema = z.object({
  id: z.string(),
  key: z.string(),
  name: z.string(),
})

export const sectionOptionWireSchema = z.object({
  id: z.string(),
  name: z.string(),
  slug: z.string(),
})

export function toArticleOption(
  wire: z.infer<typeof articleOptionWireSchema>,
): ArticleOption {
  return { id: wire.id, key: wire.key, name: wire.name }
}

export function toSectionOption(
  wire: z.infer<typeof sectionOptionWireSchema>,
): SectionOption {
  return { id: wire.id, name: wire.name, slug: wire.slug }
}
