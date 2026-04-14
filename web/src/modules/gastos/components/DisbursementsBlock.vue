<template>
  <!-- Renderiza solo si hay registros -->
  <div v-if="rows.length" class="rounded-xl bg-white shadow-sm p-4">
    <div class="flex items-center justify-between mb-3">
      <h3 class="text-base font-semibold text-surface-700">
        Desembolsos ({{ rows.length }})
      </h3>
      <span class="text-xs text-surface-500">Pagos y registro SAP</span>
    </div>

    <div class="overflow-x-auto">
      <table class="min-w-full text-sm">
        <thead class="text-left bg-surface-50" v-once>
          <tr>
            <th class="px-3 py-2">Estado</th>
            <th class="px-3 py-2">Doc. Pago</th>
            <th class="px-3 py-2">Asiento</th>
            <th class="px-3 py-2">Banco</th>
            <th class="px-3 py-2">Pago Banco</th>
            <th class="px-3 py-2">Fecha Pago</th>
            <th class="px-3 py-2">Fecha SAP</th>
            <th class="px-3 py-2">Beneficiario</th>
            <th class="px-3 py-2 text-right">Monto</th>
            <th class="px-3 py-2 text-right">Usuario</th>
            <th class="px-3 py-2 text-right">Cuenta Bancaria</th>
             <th class="px-3 py-2 text-right">Cuenta Asociada</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in rows" :key="r.id" class="border-t">
            <td class="px-3 py-2">
              {{ r.canceled ? 'Anulado' : (r.subflow_state?.name || '—') }}
            </td>
            <td class="px-3 py-2">{{ r.payment_doc_number || '—' }}</td>
            <td class="px-3 py-2">{{ r.accounting_entry_number || '—' }}</td>
             <td class="px-3 py-2">{{ r.bank_name || '—' }}</td>
            <td class="px-3 py-2">{{ r.bank_payment ? 'Sí' : 'No' }}</td>
            <td class="px-3 py-2">{{ fmtFecha(r.bank_payment_date) }}</td>
            <td class="px-3 py-2">{{ fmtFecha(r.sap_disbursements_date) }}</td>
            <td class="px-3 py-2">
              {{ r.expense_request?.beneficiary?.name || '—' }}
            </td>
            <td class="px-3 py-2 text-right">
              {{ fmtMonto(r.amount, r.curr_code) }}
            </td>
            <td class="px-3 py-2">{{ r.usuario_asignado.username || '—' }}</td>
            <td class="px-3 py-2">{{ r.account_number || '—' }}</td>
            <td class="px-3 py-2">{{ r.associated_account_code || '—' }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onBeforeUnmount } from 'vue';
import disbService from '../services/DisbursementServices.js';

// Tipado mínimo de los campos usados (evita any y autocompleta)
type Currency = { curr_code?: string | null };
type Beneficiary = { name?: string | null };
type ExpenseRequest = {
  amount?: number | null;
  currency_type?: Currency | null;
  beneficiary?: Beneficiary | null;
};
type SubflowState = { name?: string | null };
type Row = {
  id: number | string;
  canceled?: boolean;
  bank_payment?: boolean;
  bank_payment_date?: string | null;
  sap_disbursements_date?: string | null;
  payment_doc_number?: string | null;
  accounting_entry_number?: string | null;
  subflow_state?: SubflowState | null;
  expense_request?: ExpenseRequest | null;
};

const props = defineProps<{
  expenseRequestId: number | null;
}>();

const rows = ref<Row[]>([]);
const abortRef = ref<AbortController | null>(null);

// ====== Formatters (reutilizables) ======
const dateTimeFmt = new Intl.DateTimeFormat('es-BO', {
  year: 'numeric', month: '2-digit', day: '2-digit',
  hour: '2-digit', minute: '2-digit'
});
const currencyCache = new Map<string, Intl.NumberFormat>();
const getCurrencyFmt = (code: string) => {
  if (!currencyCache.has(code)) {
    currencyCache.set(code, new Intl.NumberFormat('es-BO', { style: 'currency', currency: code }));
  }
  return currencyCache.get(code)!;
};

// ====== Helpers ======
const isSentinel = (iso?: string | null) =>
  !iso || iso.startsWith('0000-12-31') || iso.startsWith('0001-01-01');

const fmtFecha = (iso?: string | null) => {
  if (isSentinel(iso)) return '—';
  const d = new Date(String(iso));
  return Number.isNaN(d.getTime()) ? '—' : dateTimeFmt.format(d);
};

const fmtMonto = (m?: number | null, curr?: string | null) => {
  const val = Number(m ?? 0);
  const code = (curr === 'BS' || !curr) ? 'BOB' : curr;
  return getCurrencyFmt(code).format(val);
};

// ====== Carga con cancelación de requests ======
const load = async () => {
  rows.value = [];

  // Validación temprana (seguridad + evitar llamadas innecesarias)
  const id = Number(props.expenseRequestId);
  if (!Number.isInteger(id) || id <= 0) return;

  // Cancelar request previo si existe
  abortRef.value?.abort();
  abortRef.value = new AbortController();
  const signal = abortRef.value.signal;

  try {
    const res = await disbService.getAllPaginated(
      {
        page: 1,
        pageSize: 50,
        expense_request_id: id
      },
      // Si usas Axios >= 1, soporta AbortController vía { signal }
      { signal } as any
    );

    // Normaliza: { items } | { data } | Array
    const list: unknown =
      Array.isArray(res) ? res :
      (res?.items && Array.isArray(res.items)) ? res.items :
      (res?.data && Array.isArray(res.data)) ? res.data :
      [];

    if (signal.aborted) return; // componente ya pidió cancelar

    rows.value = (list as Row[]).filter(Boolean);
  } catch (e: any) {
    if (e?.name === 'CanceledError' || e?.message === 'canceled' || e?.code === 'ERR_CANCELED') {
      // request cancelado: no hacemos nada
      return;
    }
    // Log mínimo para diagnóstico sin exponer detalles internos
    console.error('[DisbursementsMini] load error');
    rows.value = [];
  }
};

// Un solo watcher con immediate
watch(() => props.expenseRequestId, load, { immediate: true });

// Abort al desmontar
onBeforeUnmount(() => {
  abortRef.value?.abort();
});
</script>
