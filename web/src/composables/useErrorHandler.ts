// src/composables/useErrorHandler.ts
import { useToast } from 'primevue/usetoast';

type HandleOpts = {
  summary?: string;
  fallback?: string;
  life?: number;
  severity?: 'error' | 'warn' | 'success' | 'info';
};

function tryParseJSON(input: any): any {
  if (typeof input !== 'string') return input;
  try {
    return JSON.parse(input);
  } catch {
    return input; // no es JSON, devuelve tal cual
  }
}

export function useErrorHandler() {
  const toast = useToast();

  function extract(err: any) {
    const status = err?.response?.status;
    // data puede ser objeto o string; intentamos parsear si es string JSON
    const rawData = err?.response?.data;
    const data = tryParseJSON(rawData);

    // message en varias variantes
    const msg =
      data?.message ??
      data?.Message ??
      err?.message ??
      '';

    const detail =
      data?.error?.[0]?.message ??
      data?.errors?.[0]?.message ??
      data?.detail ??
      '';

    const code = data?.code || err?.code || '';

    const text = `${msg} ${detail}`.trim();
    const lower = text.toLowerCase();

    return { status, msg, detail, code, text, lower, data };
  }

  function humanizeError(err: any, fallback = 'Ocurrió un error'): string {
    const { status, msg, detail, code, lower, data } = extract(err);

    // 409 del backend → usar el message que envías desde Go
    if (status === 409) {
      return msg || 'Operación no permitida por conflicto de datos.';
    }

    // 400/422 validaciones
    if (status === 400 || status === 422) {
      const arr = data?.error || data?.errors || [];
      if (Array.isArray(arr) && arr.length) {
        const joined = arr.map((e: any) => e?.message).filter(Boolean).join(' | ');
        if (joined) return joined;
      }
      if (msg) return msg;
    }

    // FK 23503
    if (lower.includes('sqlstate 23503') || lower.includes('foreign key constraint')) {
      if (lower.includes('usuario_grupo')) {
        return 'No se puede eliminar el grupo porque tiene usuarios asociados. Quite o reasigne los usuarios antes de eliminarlo.';
      }
      if (lower.includes('grupo_rol')) {
        return 'No se puede eliminar el grupo porque tiene roles asociados. Quite los roles antes de eliminarlo.';
      }
      return 'No se puede eliminar porque tiene registros relacionados. Elimine las relaciones y vuelva a intentar.';
    }

    // Único 23505
    if (lower.includes('sqlstate 23505') || lower.includes('duplicate key')) {
      return msg || 'Ya existe un registro con ese valor.';
    }

    // Timeouts/red
    if (code === 'ECONNABORTED' || lower.includes('timeout')) {
      return 'Tiempo de espera agotado. Verifique su conexión o inténtelo nuevamente.';
    }
    if (lower.includes('network error')) {
      return 'No hay conexión con el servidor. Verifique su red e inténtelo otra vez.';
    }

    return msg || fallback;
  }

  function handleError(err: any, opts: HandleOpts | string = {}) {
    const o: HandleOpts = typeof opts === 'string' ? { fallback: opts } : (opts || {});
    const summary = o.summary ?? 'Error';
    const life = o.life ?? 6000;
    const detail = humanizeError(err, o.fallback ?? 'Ocurrió un error');

    toast.add({ severity: o.severity ?? 'error', summary, detail, life });
    console.error('[handleError]', err);
    return detail;
  }

  return { handleError, humanizeError };
}
