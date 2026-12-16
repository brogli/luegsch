import { defineConfig } from 'orval'

export default defineConfig({
  api: {
    input: '../api/openapi.yaml',
    output: {
      mode: 'single',
      target: './src/api/generated/api.ts',
      client: 'vue-query',
      httpClient: 'fetch',
      clean: true,
      override: {
        mutator: { path: './src/api/fetcher.ts', name: 'customFetch' },
        fetch: { includeHttpResponseReturnType: false, forceSuccessResponse: true },
      },
    },
  },
})
