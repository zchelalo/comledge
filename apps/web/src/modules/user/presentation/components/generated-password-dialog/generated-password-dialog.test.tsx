import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import '@/i18n'
import { GeneratedPasswordDialog } from '@/modules/user/presentation/components/generated-password-dialog'

describe('GeneratedPasswordDialog clipboard safety', () => {
  let container: HTMLDivElement
  let root: Root

  beforeEach(() => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    container = document.createElement('div')
    document.body.appendChild(container)
    root = createRoot(container)
  })

  afterEach(() => {
    act(() => root.unmount())
    container.remove()
    document.body.innerHTML = ''
  })

  async function render(password?: string) {
    await act(async () => {
      root.render(
        <GeneratedPasswordDialog onClose={() => {}} password={password} />,
      )
    })
  }

  function deferred() {
    let resolve!: () => void
    let reject!: (reason?: unknown) => void
    const promise = new Promise<void>((resolvePromise, rejectPromise) => {
      resolve = resolvePromise
      reject = rejectPromise
    })
    return { promise, reject, resolve }
  }

  async function clickCopy() {
    await act(async () => {
      copyButton()?.click()
      await Promise.resolve()
    })
  }

  async function settle(action: () => void) {
    await act(async () => {
      action()
      await Promise.resolve()
      await Promise.resolve()
    })
  }

  function copyButton() {
    return Array.from(document.body.querySelectorAll('button')).find(
      (button) =>
        button.textContent?.includes('Copiar') ||
        button.textContent?.includes('Copiada'),
    ) as HTMLButtonElement | undefined
  }

  it('announces a clipboard failure without showing the password and resets for a new password', async () => {
    const writeText = vi.fn().mockRejectedValue(new Error('denied'))
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText },
    })
    await render('secret-password')

    await act(async () => {
      copyButton()?.click()
    })
    const alert = document.body.querySelector('[role="alert"]')
    expect(alert?.textContent).toContain('No se pudo copiar la contraseña')
    expect(alert?.textContent).not.toContain('secret-password')
    expect(copyButton()?.textContent).toContain('Copiar')

    writeText.mockResolvedValueOnce(undefined)
    await render('new-secret-password')
    expect(copyButton()?.textContent).toContain('Copiar')
    await act(async () => {
      copyButton()?.click()
    })
    expect(writeText).toHaveBeenLastCalledWith('new-secret-password')
    expect(copyButton()?.textContent).toContain('Copiada')

    await render('third-secret-password')
    expect(copyButton()?.textContent).toContain('Copiar')
    expect(document.body.querySelector('[role="alert"]')).toBeNull()
  })

  it('ignores a late clipboard success after the password changes', async () => {
    const pending = deferred()
    const writeText = vi.fn().mockReturnValueOnce(pending.promise)
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText },
    })
    await render('secret-password')
    await clickCopy()

    await render('new-secret-password')
    await settle(() => pending.resolve())
    expect(copyButton()?.textContent).toContain('Copiar')
    expect(document.body.querySelector('[role="alert"]')).toBeNull()
  })

  it('ignores a late clipboard failure after closing and reopening the dialog', async () => {
    const pending = deferred()
    const writeText = vi.fn().mockReturnValueOnce(pending.promise)
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText },
    })
    await render('secret-password')
    await clickCopy()

    await render()
    await render('new-secret-password')
    await settle(() => pending.reject(new Error('denied')))
    expect(copyButton()?.textContent).toContain('Copiar')
    expect(document.body.querySelector('[role="alert"]')).toBeNull()
  })

  it('only lets the latest copy attempt publish a failure', async () => {
    const first = deferred()
    const second = deferred()
    const writeText = vi
      .fn()
      .mockReturnValueOnce(first.promise)
      .mockReturnValueOnce(second.promise)
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText },
    })
    await render('secret-password')
    await clickCopy()
    await clickCopy()
    await settle(() => second.reject(new Error('denied')))
    expect(copyButton()?.textContent).toContain('Copiar')
    expect(
      document.body.querySelector('[role="alert"]')?.textContent,
    ).toContain('No se pudo copiar la contraseña')

    await settle(() => first.resolve())
    expect(copyButton()?.textContent).toContain('Copiar')
    expect(document.body.querySelector('[role="alert"]')).not.toBeNull()
  })

  it('keeps the latest success when an earlier copy fails late', async () => {
    const first = deferred()
    const second = deferred()
    const writeText = vi
      .fn()
      .mockReturnValueOnce(first.promise)
      .mockReturnValueOnce(second.promise)
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText },
    })
    await render('secret-password')
    await clickCopy()
    await clickCopy()
    await settle(() => second.resolve())
    expect(copyButton()?.textContent).toContain('Copiada')

    await settle(() => first.reject(new Error('denied')))
    expect(copyButton()?.textContent).toContain('Copiada')
    expect(document.body.querySelector('[role="alert"]')).toBeNull()
  })
})
