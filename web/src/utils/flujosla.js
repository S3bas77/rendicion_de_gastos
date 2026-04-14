
class flujoSLA {
    static EXCLUIR_FINES_DE_SEMANA = true;
    static DEFAULT_SLA_DAYS = 5;

    /* ========================= Helpers internos ========================= */
    static _parseISO(d) {
        if (!d) return null;
        const date = new Date(d);
        return isNaN(date.getTime()) ? null : date;
    }

    static _pickCurrentEvent(row) {
        // Prioridad: ExpenseRequestEvent -> primer elemento de ExpenseRequestEvents
        if (row?.ExpenseRequestEvent) return row.ExpenseRequestEvent;
        const list = Array.isArray(row?.ExpenseRequestEvents) ? row.ExpenseRequestEvents : [];
        return list.length ? list[0] : null;
    }

    static _startDateForFlow(row) {
        // Base: created_date del evento; fallback: start_date; luego: register_date/date_created
        const ev = this._pickCurrentEvent(row);
        const a = this._parseISO(ev?.created_date);
        if (a) return a;
        const b = this._parseISO(ev?.start_date);
        if (b) return b;
        const c = this._parseISO(row?.register_date);
        if (c) return c;
        const d = this._parseISO(row?.date_created);
        if (d) return d;
        return new Date(); // último fallback
    }

    static _addDaysSkippingWeekends(start, days, skipWeekends) {
        const dt = new Date(start);
        let remaining = Number(days || 0);

        if (!skipWeekends) {
            dt.setDate(dt.getDate() + remaining);
            return dt;
        }
        if (remaining <= 0) return dt;

        while (remaining > 0) {
            dt.setDate(dt.getDate() + 1);
            const day = dt.getDay(); // 0=Dom, 6=Sáb
            if (day !== 0 && day !== 6) remaining--;
        }
        return dt;
    }

    static _norm(s) {
        return (s ?? '').toString().trim().toLowerCase();
    }

    /* ========================= API del util ========================= */

    /**
     * Construye un índice { clave: días } desde la tabla de reglas.
     * Por defecto clave = task_name (también genera alias por flow_state).
     *
     * @param {Array} rules - items con { task_name, flow_state, deadline_days, status }
     * @returns {Object} index - { [task_name_norm]: days, [flow_state_norm]: days }
     */
    static buildRulesIndex(rules = []) {
        const idx = {};
        for (const r of rules) {
            if (r?.status && r.status !== 'A') continue; // solo activas
            const days = Number(r?.deadline_days ?? this.DEFAULT_SLA_DAYS);
            const kTask = this._norm(r?.task_name);
            const kFlow = this._norm(r?.flow_state);
            if (kTask) idx[kTask] = days;
            if (kFlow) idx[kFlow] = days; // alias por si llega por flow_state
        }
        return idx;
    }

    /**
     * Devuelve los días de SLA de una fila usando el índice de reglas.
     * Prioriza task_name; si no, prueba flow_state; fallback a DEFAULT_SLA_DAYS.
     */
    static getDeadlineDaysForRow(row, rulesIndex = {}, { defaultDays = this.DEFAULT_SLA_DAYS } = {}) {
        const ev = this._pickCurrentEvent(row);
        const k1 = this._norm(ev?.task_name || row?.task_name);
        const k2 = this._norm(ev?.flow_state);

        if (k1 && Number.isFinite(rulesIndex[k1])) return Number(rulesIndex[k1]);
        if (k2 && Number.isFinite(rulesIndex[k2])) return Number(rulesIndex[k2]);
        return Number(defaultDays);
    }

    /**
     * Texto “Estado flujo” (como acordamos antes).
     */
    static getFlowStateDisplay(row) {
        let status="En edición"
        const direct = row?.ExpenseRequestEvent?.flow_state;
        if (typeof direct === 'string' && direct.trim()) return direct.trim();
        const events = Array.isArray(row?.ExpenseRequestEvents) ? row.ExpenseRequestEvents : [];
        if (events.length > 0) {
            const first = events[0]?.flow_state ?? '';
            status= first && first.trim() ? first.trim() : 'En edición';
        }

        if(status==="Pendiente reembolso" && row.jbpm_instance_state==="STATE_COMPLETED"){
            return "Completado";
        }

        return status;
    }

    /**
     * Fecha límite (Plazo Estado) = fecha inicio del estado + días(D) según reglas.
     */
    static computePlazoDate(
        row,
        rulesIndex = {},
        { skipWeekends = this.EXCLUIR_FINES_DE_SEMANA, defaultDays = this.DEFAULT_SLA_DAYS } = {}
    ) {
        const inicio = this._startDateForFlow(row);
        const days = this.getDeadlineDaysForRow(row, rulesIndex, { defaultDays });
        return this._addDaysSkippingWeekends(inicio, days, skipWeekends);
    }

    /**
     * “Cumplimiento Estado”: compara now (o end_date si está completado) vs due.
     * - Si el evento está completado y tiene end_date → compara end_date.
     * - Si no, compara now.
     */
    static computeCumplimiento(row, rulesIndex = {}, opts = {}) {
        const due = this.computePlazoDate(row, rulesIndex, opts);
        const ev = this._pickCurrentEvent(row);
        const fin = this._parseISO(ev?.end_date);

        const referencia = fin || new Date();
        return referencia > due ? 'Plazo vencido' : 'Plazo en tiempo';
    }

    /**
     * Días restantes (pos) o de atraso (neg).
     */
    static computeRemainingDays(row, rulesIndex = {}, opts = {}) {
        const due = this.computePlazoDate(row, rulesIndex, opts);
        const ev = this._pickCurrentEvent(row);
        const fin = this._parseISO(ev?.end_date);
        const base = fin || new Date();

        const ms = due.getTime() - base.getTime();
        return Math.floor(ms / (1000 * 60 * 60 * 24));
    }

    static cumplimientoClass(label) {
        return label === 'Plazo vencido' ? 'text-red-600 font-semibold' : 'text-green-600 font-semibold';
    }

    static formatDMYHM(date) {
        if (!date) return '—';
        const d = new Date(date);
        if (isNaN(d.getTime())) return '—';
        const dd = String(d.getDate()).padStart(2, '0');
        const mm = String(d.getMonth() + 1).padStart(2, '0');
        const yy = d.getFullYear();
        const hh = String(d.getHours()).padStart(2, '0');
        const mi = String(d.getMinutes()).padStart(2, '0');
        return `${dd}/${mm}/${yy} ${hh}:${mi}`;
    }
}
export default flujoSLA;
