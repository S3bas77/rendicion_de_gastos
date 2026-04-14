// src/services/parametrosAuth.ts
import parametrosService from '@/modules/adm/services/ParametrosService';

function toInt(val: any, def: number) {
  const n = Number.parseInt(String(val), 10);
  return Number.isFinite(n) ? n : def;
}

/** Lee ambos parámetros y devuelve minutos como números */
export async function loadAuthDurations() {
  const [acc, ref] = await Promise.all([
    parametrosService.getByCode('jwt_expiration_minutes'),
    parametrosService.getByCode('jwt_refresh_expiration_minutes')
  ]);
  const accessMin  = toInt(acc?.valor, 60);       // fallback 60 min
  const refreshMin = toInt(ref?.valor, 43200);    // fallback 30 días
  return { accessMin, refreshMin };
}
