import { z } from 'zod'
import type { ArticleInput } from '@/modules/article/domain/types'

const schema = z.object({
  title: z.string().trim().min(1).max(200),
  slug: z
    .string()
    .trim()
    .min(1)
    .max(100)
    .refine((value) => value.toLowerCase() !== 'new')
    .refine((value) => !/[/?#]/.test(value)),
  articleTypeId: z.string().min(1),
  articleLevelId: z.string().min(1),
  sectionId: z.string().nullable(),
  contentJson: z.unknown(),
  contentText: z.string(),
})

const empty: ArticleInput = {
  title: '',
  slug: '',
  articleTypeId: '',
  articleLevelId: '',
  sectionId: null,
  contentJson: { type: 'doc', content: [] },
  contentText: '',
}

export { empty, schema }
