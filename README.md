# MAM Frontend (Chunk Upload + Processing Status)

Production-like single-page frontend for Media Asset Management upload flow:
- chunked upload (64 MB),
- pause/resume via AbortController,
- restore upload session from localStorage after page reload,
- poll backend for asset processing status.

## Run

```bash
npm install
npm run dev
```

App uses API Gateway/BFF endpoints under `/api/v1`.
