/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_IDLE_TIMEOUT_MINUTES: string;
  readonly VITE_IDLE_WARN_SECONDS: string;
  readonly VITE_IDLE_DEBUG?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
