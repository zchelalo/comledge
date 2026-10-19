import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import '@/i18n'
import { ProfilePage } from '@/modules/user/presentation/pages/profile-page'
import { ApiError } from '@/shared/http/api-error'

const router = vi.hoisted(() => ({ navigate: vi.fn() }))
const cache = vi.hoisted(() => ({ removeQueries: vi.fn() }))
const changePassword = vi.hoisted(() => ({
  isPending: false,
  mutateAsync: vi.fn(),
}))
const toastState = vi.hoisted(() => ({ error: vi.fn() }))

vi.mock('@tanstack/react-router', () => ({
  useNavigate: () => router.navigate,
}))

vi.mock('@tanstack/react-query', () => ({
  useQueryClient: () => cache,
}))

vi.mock('@/modules/user/application/current-user', () => ({
  useCurrentUserQuery: () => ({
    data: { display_name: 'Ada Lovelace', email: 'ada@example.com' },
    isError: false,
    isLoading: false,
  }),
  userQueryKey: ['user'],
}))

vi.mock('@/modules/auth/application/session', () => ({
  useChangePasswordMutation: () => changePassword,
}))

vi.mock('@/shared/utils/toast', () => ({ toast: toastState }))

async function flush() {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 0))
  })
}

async function setInputValue(input: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(
    HTMLInputElement.prototype,
    'value',
  )?.set
  await act(async () => {
    setter?.call(input, value)
    input.dispatchEvent(new Event('input', { bubbles: true }))
  })
}

describe('ProfilePage password change', () => {
  let container: HTMLDivElement
  let root: Root

  beforeEach(() => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    router.navigate.mockClear()
    cache.removeQueries.mockClear()
    changePassword.mutateAsync.mockReset()
    changePassword.isPending = false
    toastState.error.mockClear()
    container = document.createElement('div')
    document.body.appendChild(container)
    root = createRoot(container)
  })

  afterEach(() => {
    act(() => root.unmount())
    container.remove()
  })

  it('shows identity as read-only and submits only the passwords', async () => {
    changePassword.mutateAsync.mockResolvedValue(undefined)
    await act(async () => {
      root.render(<ProfilePage />)
    })
    await flush()

    expect(container.textContent).toContain('Ada Lovelace')
    expect(container.textContent).toContain('ada@example.com')
    expect(container.querySelector('input[type="email"]')).toBeNull()

    await setInputValue(
      container.querySelector('#current-password') as HTMLInputElement,
      'old-password',
    )
    await setInputValue(
      container.querySelector('#new-password') as HTMLInputElement,
      'new-password-123',
    )
    await setInputValue(
      container.querySelector('#confirm-password') as HTMLInputElement,
      'new-password-123',
    )
    const form = container.querySelector('form') as HTMLFormElement
    await act(async () => {
      form.dispatchEvent(
        new Event('submit', { bubbles: true, cancelable: true }),
      )
    })
    await flush()

    expect(changePassword.mutateAsync).toHaveBeenCalledWith({
      currentPassword: 'old-password',
      newPassword: 'new-password-123',
    })
    expect(cache.removeQueries).toHaveBeenCalledWith({ queryKey: ['user'] })
    expect(router.navigate).toHaveBeenCalledWith({
      search: { notice: 'password-changed', redirect: undefined },
      to: '/sign-in',
    })
  })

  it('blocks submission when the confirmation does not match', async () => {
    await act(async () => {
      root.render(<ProfilePage />)
    })
    await flush()

    await setInputValue(
      container.querySelector('#current-password') as HTMLInputElement,
      'old-password',
    )
    await setInputValue(
      container.querySelector('#new-password') as HTMLInputElement,
      'new-password-123',
    )
    await setInputValue(
      container.querySelector('#confirm-password') as HTMLInputElement,
      'different-password',
    )
    const form = container.querySelector('form') as HTMLFormElement
    await act(async () => {
      form.dispatchEvent(
        new Event('submit', { bubbles: true, cancelable: true }),
      )
    })
    await flush()

    expect(changePassword.mutateAsync).not.toHaveBeenCalled()
    expect(router.navigate).not.toHaveBeenCalled()
    expect(container.querySelector('[role="alert"]')).not.toBeNull()
  })

  it('keeps the session and reports the API error on failure', async () => {
    changePassword.mutateAsync.mockRejectedValue(
      new ApiError({
        code: 'invalid_current_password',
        message: 'incorrect',
        status: 400,
      }),
    )
    await act(async () => {
      root.render(<ProfilePage />)
    })
    await flush()

    await setInputValue(
      container.querySelector('#current-password') as HTMLInputElement,
      'wrong-password',
    )
    await setInputValue(
      container.querySelector('#new-password') as HTMLInputElement,
      'new-password-123',
    )
    await setInputValue(
      container.querySelector('#confirm-password') as HTMLInputElement,
      'new-password-123',
    )
    const form = container.querySelector('form') as HTMLFormElement
    await act(async () => {
      form.dispatchEvent(
        new Event('submit', { bubbles: true, cancelable: true }),
      )
    })
    await flush()

    expect(toastState.error).toHaveBeenCalledTimes(1)
    expect(cache.removeQueries).not.toHaveBeenCalled()
    expect(router.navigate).not.toHaveBeenCalled()
  })
})
