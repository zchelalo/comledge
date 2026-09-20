import { QueryClientProvider } from '@tanstack/react-query'
import type { PropsWithChildren } from 'react'
import { I18nextProvider } from 'react-i18next'
import { ThemeProvider } from '@/app/providers/theme-provider'
import { ToastProvider } from '@/app/providers/toast-provider'
import { i18n } from '@/i18n'
import { queryClient } from '@/shared/query/client'

export function AppProvider({ children }: PropsWithChildren) {
  return (
    <QueryClientProvider client={queryClient}>
      <I18nextProvider i18n={i18n}>
        <ThemeProvider>
          <ToastProvider />
          {children}
        </ThemeProvider>
      </I18nextProvider>
    </QueryClientProvider>
  )
}
