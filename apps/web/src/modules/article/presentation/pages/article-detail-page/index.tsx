import { useParams } from '@tanstack/react-router'
import { ArticleDetailContent } from '@/modules/article/presentation/pages/article-detail-page/article-detail-content'

export function ArticleDetailPage() {
  const { articleSlug = '' } = useParams({ strict: false }) as {
    articleSlug?: string
  }
  return <ArticleDetailContent key={articleSlug} articleSlug={articleSlug} />
}
