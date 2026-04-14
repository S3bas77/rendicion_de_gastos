import { computed } from 'vue';
import { useRoute } from 'vue-router';

/**
 * Detecta si la vista actual debe estar en modo solo lectura
 * según los parámetros `from` y `tab`.
 *
 * Se aplica para:
 *  - resumen-solicitudes
 *  - gasto-aprobaciones
 *  - gasto-desembolso
 */
export function useReadonlyMode() {
    const route = useRoute();
    const bloqueados = ['resumen-solicitudes', 'gasto-aprobaciones', 'gasto-desembolso'];

    const isReadonlyMode = computed(() => {
        const from = String(route.query.from || '');
        const tab = String(route.query.tab || '0');
        return bloqueados.includes(from) && tab === '1';
    });

    return { isReadonlyMode };
}
