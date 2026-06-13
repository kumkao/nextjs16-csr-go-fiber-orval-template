import { defineConfig } from 'orval';

export default defineConfig({
  wms: {
    input: {
      target: '../backend/docs/swagger.json',
    },
    output: {
      mode: 'tags-split',
      target: 'src/generated',
      schemas: 'src/generated/model',
      client: 'react-query',
      httpClient: 'axios',
      override: {
        mutator: {
          path: 'src/lib/api/mutator.ts',
          name: 'customInstance',
        },
      },
    },
  },
});
