import { z } from 'zod'
import {
  articleSlugSchema,
  articleTitleSchema,
} from '@/modules/article/domain/article-identity'
import type { ArticleInput } from '@/modules/article/domain/types'

const schema = z.object({
  title: articleTitleSchema,
  slug: articleSlugSchema,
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
