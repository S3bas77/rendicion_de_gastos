// src/services/configureTokenPolicy.ts
import { loadAuthDurations } from '@/service/parametrosAuth';


/**
 * Llama a BD ya con token, y actualiza la política del Token Manager.
 * No cambia el ciclo actual; solo actualiza minutos y re-agenda.
 */
export async function configureTokenPolicyFromDB() {
    try {
        const { accessMin, refreshMin } = await loadAuthDurations();
        // Si en tu BD vienen como strings válidas, loadAuthDurations ya normaliza a number
        await setPolicyMinutes({
            firstCycleMin: accessMin, // p.ej 1
            nextCyclesMin: refreshMin, // p.ej 10
            reschedule: true
        });
        console.warn('[auth] Política de minutos actualizada desde BD:', { accessMin, refreshMin });
    } catch (e) {
        console.warn('[auth] No se pudo actualizar la política desde BD (se mantienen fallbacks).', e);
    }
}
