import {
  onlineManager,
  QueryClient,
  QueryClientProvider,
  type UseMutationResult,
} from '@tanstack/react-query'
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  articleAttachmentsQueryKey,
  articleExternalLinksQueryKey,
} from '@/modules/article/application/articles'
import {
  type ArticleFileUploadAttempt,
  ArticleFileUploadError,
  ArticleOfflineError,
  useDeleteArticleFileMutation,
  useUploadArticleFileMutation,
} from '@/modules/article/application/files'
import type { ArticleFile } from '@/modules/article/domain/types'
import { ApiError } from '@/shared/http/api-error'

const api = vi.hoisted(() => ({
  confirmArticleFileUpload: vi.fn(),
  deleteArticleFile: vi.fn(),
  requestArticleFileUpload: vi.fn(),
  uploadToSignedUrl: vi.fn(),
}))

vi.mock('@/modules/article/adapters/http', () => ({ articleApi: api }))

const articleId = 'article-1'
const file = new File([new Uint8Array(10)], 'informe.pdf', {
  type: 'application/pdf',
})
const confirmed = { id: 'file-1' } as ArticleFile
const upload = {
  expiresAt: '2026-09-28T17:10:00Z',
  id: 'upload-1',
  uploadUrl: 'https://storage.example/put',
}

let uploadMutation: UseMutationResult<
  ArticleFile,
  ArticleFileUploadError,
  ArticleFileUploadAttempt,
  unknown
> | null = null
let deleteMutation: UseMutationResult<void, Error, string, unknown> | null =
  null

function Harness() {
  uploadMutation = useUploadArticleFileMutation(articleId)
  deleteMutation = useDeleteArticleFileMutation(articleId)
  return null
}

function apiError(code: string, status = 409) {
  return new ApiError({ code, message: code, status })
}

describe('article attachment mutations', () => {
  let container: HTMLDivElement
  let root: Root
  let client: QueryClient

  beforeEach(async () => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    vi.clearAllMocks()
    onlineManager.setOnline(true)
    client = new QueryClient({
      defaultOptions: {
        mutations: { retry: 0 },
        queries: { retry: 0 },
      },
    })
    client.setQueryData([...articleAttachmentsQueryKey(articleId)], {
      pageParams: [undefined],
      pages: [{ items: [] }],
    })
    client.setQueryData([...articleAttachmentsQueryKey('article-2')], {
      pageParams: [undefined],
      pages: [{ items: [] }],
    })
    client.setQueryData([...articleExternalLinksQueryKey(articleId)], {
      pageParams: [undefined],
      pages: [{ items: [] }],
    })
    container = document.createElement('div')
    document.body.appendChild(container)
    root = createRoot(container)
    await act(async () => {
      root.render(
        <QueryClientProvider client={client}>
          <Harness />
        </QueryClientProvider>,
      )
    })
  })

  afterEach(() => {
    onlineManager.setOnline(true)
    act(() => root.unmount())
    container.remove()
    client.clear()
    uploadMutation = null
    deleteMutation = null
  })

  function assertOnlyAttachmentsInvalidated() {
    expect(
      client.getQueryState([...articleAttachmentsQueryKey(articleId)])
        ?.isInvalidated,
    ).toBe(true)
    expect(
      client.getQueryState([...articleAttachmentsQueryKey('article-2')])
        ?.isInvalidated,
    ).toBe(false)
    expect(
      client.getQueryState([...articleExternalLinksQueryKey(articleId)])
        ?.isInvalidated,
    ).toBe(false)
  }

  it('requests, uploads and confirms once, then invalidates only the article attachments', async () => {
    api.requestArticleFileUpload.mockResolvedValue(upload)
    api.uploadToSignedUrl.mockResolvedValue(undefined)
    api.confirmArticleFileUpload.mockResolvedValue(confirmed)

    await act(async () => {
      await uploadMutation?.mutateAsync({
        file,
        mimeType: 'application/pdf',
      })
    })

    expect(api.requestArticleFileUpload).toHaveBeenCalledWith(articleId, {
      inlineImage: false,
      mimeType: 'application/pdf',
      originalName: 'informe.pdf',
      sizeBytes: 10,
    })
    expect(api.uploadToSignedUrl).toHaveBeenCalledWith(
      upload.uploadUrl,
      file,
      'application/pdf',
    )
    expect(api.confirmArticleFileUpload).toHaveBeenCalledTimes(1)
    expect(api.confirmArticleFileUpload).toHaveBeenCalledWith(
      articleId,
      'upload-1',
      'available',
    )
    assertOnlyAttachmentsInvalidated()
  })

  it('retrying after a confirmation 503 confirms the same upload without another PUT', async () => {
    const failure = apiError('storage_unavailable', 503)
    api.requestArticleFileUpload.mockResolvedValue(upload)
    api.uploadToSignedUrl.mockResolvedValue(undefined)
    api.confirmArticleFileUpload
      .mockRejectedValueOnce(failure)
      .mockResolvedValueOnce(confirmed)
    let caught: unknown

    await act(async () => {
      try {
        await uploadMutation?.mutateAsync({
          file,
          mimeType: 'application/pdf',
        })
      } catch (error) {
        caught = error
      }
    })

    expect(caught).toBeInstanceOf(ArticleFileUploadError)
    expect((caught as ArticleFileUploadError).original).toBe(failure)
    expect((caught as ArticleFileUploadError).uploadId).toBe('upload-1')

    await act(async () => {
      await uploadMutation?.mutateAsync({
        file,
        mimeType: 'application/pdf',
        uploadId: 'upload-1',
      })
    })

    expect(api.requestArticleFileUpload).toHaveBeenCalledTimes(1)
    expect(api.uploadToSignedUrl).toHaveBeenCalledTimes(1)
    expect(api.confirmArticleFileUpload).toHaveBeenCalledTimes(2)
    expect(api.confirmArticleFileUpload.mock.calls).toEqual([
      [articleId, 'upload-1', 'available'],
      [articleId, 'upload-1', 'available'],
    ])
    assertOnlyAttachmentsInvalidated()
  })

  it('opens one replacement after a not-ready confirmation and ignores cleanup failure', async () => {
    api.confirmArticleFileUpload
      .mockRejectedValueOnce(apiError('article_file_not_ready', 409))
      .mockRejectedValueOnce(new Error('cleanup failed'))
      .mockResolvedValueOnce(confirmed)
    api.requestArticleFileUpload.mockResolvedValue({
      ...upload,
      id: 'upload-new',
      uploadUrl: 'https://storage.example/put-new',
    })
    api.uploadToSignedUrl.mockResolvedValue(undefined)

    await act(async () => {
      await uploadMutation?.mutateAsync({
        file,
        mimeType: 'application/pdf',
        uploadId: 'upload-old',
      })
    })

    expect(api.confirmArticleFileUpload.mock.calls).toEqual([
      [articleId, 'upload-old', 'available'],
      [articleId, 'upload-old', 'error'],
      [articleId, 'upload-new', 'available'],
    ])
    expect(api.requestArticleFileUpload).toHaveBeenCalledTimes(1)
    expect(api.uploadToSignedUrl).toHaveBeenCalledWith(
      'https://storage.example/put-new',
      file,
      'application/pdf',
    )
  })

  it('opens one replacement after a missing upload without marking the old id', async () => {
    api.confirmArticleFileUpload
      .mockRejectedValueOnce(apiError('article_file_not_found', 404))
      .mockResolvedValueOnce(confirmed)
    api.requestArticleFileUpload.mockResolvedValue({
      ...upload,
      id: 'upload-new',
      uploadUrl: 'https://storage.example/put-new',
    })
    api.uploadToSignedUrl.mockResolvedValue(undefined)

    await act(async () => {
      await uploadMutation?.mutateAsync({
        file,
        mimeType: 'application/pdf',
        uploadId: 'upload-old',
      })
    })

    expect(api.confirmArticleFileUpload.mock.calls).toEqual([
      [articleId, 'upload-old', 'available'],
      [articleId, 'upload-new', 'available'],
    ])
    expect(api.requestArticleFileUpload).toHaveBeenCalledTimes(1)
  })

  it('does not open a replacement for a non-recoverable confirmation failure', async () => {
    const failure = apiError('storage_unavailable', 503)
    api.confirmArticleFileUpload.mockRejectedValueOnce(failure)
    let caught: unknown

    await act(async () => {
      try {
        await uploadMutation?.mutateAsync({
          file,
          mimeType: 'application/pdf',
          uploadId: 'upload-old',
        })
      } catch (error) {
        caught = error
      }
    })

    expect(caught).toBeInstanceOf(ArticleFileUploadError)
    expect((caught as ArticleFileUploadError).original).toBe(failure)
    expect((caught as ArticleFileUploadError).uploadId).toBe('upload-old')
    expect(api.requestArticleFileUpload).not.toHaveBeenCalled()
    expect(api.uploadToSignedUrl).not.toHaveBeenCalled()
  })

  it('drops the old upload id when a replacement request fails', async () => {
    api.confirmArticleFileUpload.mockRejectedValueOnce(
      apiError('article_file_not_found', 404),
    )
    api.requestArticleFileUpload.mockRejectedValueOnce(new Error('network'))
    let caught: unknown

    await act(async () => {
      try {
        await uploadMutation?.mutateAsync({
          file,
          mimeType: 'application/pdf',
          uploadId: 'upload-old',
        })
      } catch (error) {
        caught = error
      }
    })

    expect(caught).toBeInstanceOf(ArticleFileUploadError)
    expect((caught as ArticleFileUploadError).uploadId).toBeUndefined()
  })

  it('keeps only the new upload id when a replacement upload fails', async () => {
    api.confirmArticleFileUpload.mockRejectedValueOnce(
      apiError('article_file_not_found', 404),
    )
    api.requestArticleFileUpload.mockResolvedValue({
      ...upload,
      id: 'upload-new',
    })
    api.uploadToSignedUrl.mockRejectedValueOnce(new Error('network'))
    let caught: unknown

    await act(async () => {
      try {
        await uploadMutation?.mutateAsync({
          file,
          mimeType: 'application/pdf',
          uploadId: 'upload-old',
        })
      } catch (error) {
        caught = error
      }
    })

    expect(caught).toBeInstanceOf(ArticleFileUploadError)
    expect((caught as ArticleFileUploadError).uploadId).toBe('upload-new')
  })

  it('deletes a file and invalidates only the article attachments', async () => {
    api.deleteArticleFile.mockResolvedValue(undefined)

    await act(async () => {
      await deleteMutation?.mutateAsync('file-1')
    })

    expect(api.deleteArticleFile).toHaveBeenCalledWith(articleId, 'file-1')
    assertOnlyAttachmentsInvalidated()
  })

  it('rejects offline uploads immediately and preserves an existing upload id for a manual retry', async () => {
    onlineManager.setOnline(false)
    let caught: unknown

    await act(async () => {
      try {
        await uploadMutation?.mutateAsync({
          file,
          mimeType: 'application/pdf',
          uploadId: 'upload-existing',
        })
      } catch (error) {
        caught = error
      }
    })

    expect(caught).toBeInstanceOf(ArticleFileUploadError)
    expect((caught as ArticleFileUploadError).original).toBeInstanceOf(
      ArticleOfflineError,
    )
    expect((caught as ArticleFileUploadError).uploadId).toBe('upload-existing')
    expect(api.requestArticleFileUpload).not.toHaveBeenCalled()
    expect(api.uploadToSignedUrl).not.toHaveBeenCalled()
    expect(api.confirmArticleFileUpload).not.toHaveBeenCalled()

    onlineManager.setOnline(true)
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 0))
    })
    expect(api.requestArticleFileUpload).not.toHaveBeenCalled()
    expect(api.confirmArticleFileUpload).not.toHaveBeenCalled()

    api.confirmArticleFileUpload.mockResolvedValue(confirmed)
    await act(async () => {
      await uploadMutation?.mutateAsync({
        file,
        mimeType: 'application/pdf',
        uploadId: 'upload-existing',
      })
    })

    expect(api.confirmArticleFileUpload).toHaveBeenCalledTimes(1)
    expect(api.confirmArticleFileUpload).toHaveBeenCalledWith(
      articleId,
      'upload-existing',
      'available',
    )
    expect(api.requestArticleFileUpload).not.toHaveBeenCalled()
    expect(api.uploadToSignedUrl).not.toHaveBeenCalled()
  })

  it('rejects offline new uploads without queuing them when connectivity returns', async () => {
    onlineManager.setOnline(false)
    let caught: unknown

    await act(async () => {
      try {
        await uploadMutation?.mutateAsync({
          file,
          mimeType: 'application/pdf',
        })
      } catch (error) {
        caught = error
      }
    })

    expect(caught).toBeInstanceOf(ArticleFileUploadError)
    expect((caught as ArticleFileUploadError).original).toBeInstanceOf(
      ArticleOfflineError,
    )
    expect((caught as ArticleFileUploadError).uploadId).toBeUndefined()
    expect(api.requestArticleFileUpload).not.toHaveBeenCalled()

    onlineManager.setOnline(true)
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 0))
    })
    expect(api.requestArticleFileUpload).not.toHaveBeenCalled()
    expect(api.uploadToSignedUrl).not.toHaveBeenCalled()
    expect(api.confirmArticleFileUpload).not.toHaveBeenCalled()

    api.requestArticleFileUpload.mockResolvedValue(upload)
    api.uploadToSignedUrl.mockResolvedValue(undefined)
    api.confirmArticleFileUpload.mockResolvedValue(confirmed)
    await act(async () => {
      await uploadMutation?.mutateAsync({
        file,
        mimeType: 'application/pdf',
      })
    })
    expect(api.requestArticleFileUpload).toHaveBeenCalledTimes(1)
    expect(api.uploadToSignedUrl).toHaveBeenCalledTimes(1)
    expect(api.confirmArticleFileUpload).toHaveBeenCalledTimes(1)
  })

  it('rejects offline deletes without queuing them when connectivity returns', async () => {
    onlineManager.setOnline(false)
    let caught: unknown

    await act(async () => {
      try {
        await deleteMutation?.mutateAsync('file-1')
      } catch (error) {
        caught = error
      }
    })

    expect(caught).toBeInstanceOf(ArticleOfflineError)
    expect(api.deleteArticleFile).not.toHaveBeenCalled()

    onlineManager.setOnline(true)
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 0))
    })
    expect(api.deleteArticleFile).not.toHaveBeenCalled()

    api.deleteArticleFile.mockResolvedValue(undefined)
    await act(async () => {
      await deleteMutation?.mutateAsync('file-1')
    })
    expect(api.deleteArticleFile).toHaveBeenCalledTimes(1)
  })
})
