# shorterner-web (Vue 3)

Local dev:

```bash
cd web
npm i
npm run dev
```

Notes:

- Backend default: http://127.0.0.1:8888
- In dev we call API via /api/* and use Vite proxy to avoid CORS.
- Short link origin is controlled by VITE_SHORT_ORIGIN (defaults to backend origin).

