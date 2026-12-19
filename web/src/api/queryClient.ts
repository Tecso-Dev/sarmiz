import { QueryClient } from '@tanstack/react-query'
import { ApiError } from './ApiError'

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: (failureCount, error) => {
        if (error instanceof ApiError) {
          if (error.status >= 400 && error.status < 500) {
            return false
          }

          if (error.status >= 500 && error.status < 600) {
            return failureCount < 2
          }

          return false
        }

        return failureCount < 2
      },
    },
  },
})
