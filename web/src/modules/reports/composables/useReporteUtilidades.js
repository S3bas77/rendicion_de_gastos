// src/modules/reports/composables/useReporteUtilidades.js
import utils from '@/utils/utils';
import Globals from '@/utils/globales';

export function str(v) {
    return (v ?? '').toString().trim();
}
export function num(v, d = 0) {
    const n = Number(v);
    return Number.isFinite(n) ? n : d;
}
export const nToNumber = (v) => (v == null ? 0 : Number(v) || 0);
export const cents = (n) => Math.round(nToNumber(n) * 100);

export function formatDMYHM(v) {
    if (!v) return '';
    const d = new Date(v);
    if (Number.isNaN(d.getTime())) return '';
    return new Intl.DateTimeFormat('es-BO', {
        timeZone: 'America/La_Paz',
        day: '2-digit',
        month: '2-digit',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit'
    }).format(d);
}
export function formatDMYHMfiltro(v) {
    if (!v) return '';
    const d = new Date(v);
    if (Number.isNaN(d.getTime())) return '';
    return new Intl.DateTimeFormat('es-BO', {
        timeZone: 'America/La_Paz',
        day: '2-digit',
        month: '2-digit',
        year: 'numeric'
    }).format(d);
}
export function formatMonto(n) {
    return utils.formatNumber(Number(n ?? 0));
}
export function formatExportDate(isoLike) {
    if (!isoLike) return '';
    const s = String(isoLike).trim();
    return s.replace('T', ' ').replace('Z', '').slice(0, 19);
}

export function mapEmpleado(it) {
    const e = it?.employee ?? it ?? {};
    return {
        id: e?.id ?? it?.id ?? null,
        employee_id: e?.id ?? null,
        sap_code: String(e?.employee_sap_code ?? e?.sap_code ?? it?.employee_sap_code ?? it?.sap_code ?? '').trim(),
        name: String(e?.full_name ?? e?.name ?? it?.full_name ?? it?.name ?? '').trim()
    };
}

export function mapBP(it) {
    const e = it?.employee ?? null;
    if (e) {
        return {
            id: e?.id ?? null,
            sap_code: String(e?.employee_sap_code ?? '').trim(),
            name: String(e?.full_name ?? '').trim(),
            bank_name: e?.bank_name ?? '',
            bank_account: e?.bank_account ?? ''
        };
    }
    return {
        id: it?.id ?? null,
        sap_code: String(it?.sap_code ?? it?.customer_sap_code ?? it?.customer_code ?? it?.supplier_code ?? '').trim(),
        name: String(it?.name ?? it?.customer_name ?? it?.supplier_name ?? '').trim(),
        bank_name: it?.bank_name ?? '',
        bank_account: it?.bank_account ?? ''
    };
}

export const DEFAULT_JBPM_STATES = [
    Globals.getEstadoNombre(0),
    Globals.getEstadoNombre(1),
    Globals.getEstadoNombre(2),
    Globals.getEstadoNombre(3),
    Globals.getEstadoNombre(4),
    Globals.getEstadoNombre(5)
];

export function normalizeDate(d) {
    if (!d) return null;
    if (typeof d === 'string') return d;
    const y = d.getFullYear();
    const m = String(d.getMonth() + 1).padStart(2, '0');
    const day = String(d.getDate()).padStart(2, '0');
    return `${y}-${m}-${day}`;
}

export function getFlowStateDisplay(row) {
    let status = 'En edición';
    const direct = row?.ExpenseRequestEvent?.flow_state;
    if (typeof direct === 'string' && direct.trim()) return direct.trim();
    const events = Array.isArray(row?.ExpenseRequestEvents) ? row.ExpenseRequestEvents : [];
    if (events.length > 0) {
        const first = events[0]?.flow_state ?? '';
        status = first && first.trim() ? first.trim() : 'En edición';
    }

    if (status === 'Pendiente reembolso' && row.jbpm_instance_state === 'STATE_COMPLETED') {
        return 'Completado';
    }

    return status;
}

/* Column helpers */
export const getEmpleadoCodigo = (r) => str(r?.employee?.employee_sap_code);
export const getEmpleadoNombre = (r) => str(r?.employee?.full_name);
export const getBeneficiarioCodigo = (r) => str(r?.business_partners_id);
export const getBeneficiarioNombre = (r) => str(r?.beneficiary?.name);
export const getClienteCodigo = (r) => str(r?.client_id);
export const getClienteNombre = (r) => str(r?.client?.customer_name ?? r?.client?.name ?? r?.client_name);
export const getProyectoCodigo = (r) => str(r?.project?.Code);
export const getProyectoNombre = (r) => str(r?.project?.Name);
export const getContactoClienteGasto = (r) => str(r?.client?.contact_name);

export function getFechaDesembolso(r) {
    if (r?.desembolso != null) {
        const directo = r?.desembolso.sap_disbursements_date;
        if (directo) return directo;
    }
    return null;
}
export function getMontoDesembolsado(r) {
    if (r?.desembolso != null) {
        const directo = r?.desembolso.sap_disbursements_date;
        if (directo != null) return num(r?.amount);
    }
    return 0;
}

export function getNumeroRendicion(r) {
    return str(r?.rendicion_cabecera?.rendicion_number ?? r?.rendicion?.codigo);
}
export function getFechaRendicion(r) {
    const candidates = [
        r?.rendicion_cabecera?.rendicion_date,
        r?.rendicion_cabecera?.register_date,
        r?.rendicion?.fecha,
        r?.rendicion?.date,
        r?.rendicion?.register_date,
        r?.rendicion_date,
        r?.fecha_rendicion
    ];
    for (const c of candidates) {
        if (c && String(c).trim() !== '') return c;
    }
    return null;
}
