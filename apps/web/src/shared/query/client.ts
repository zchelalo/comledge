import { QueryClient } from '@tanstack/react-query'

export const queryClient = new QueryClient({
  defaultOptions: {
    mutations: { retry: 0 },
    queries: { refetchOnWindowFocus: false, retry: 0, staleTime: 30_000 },
  },
})
