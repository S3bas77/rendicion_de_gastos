// src/modules/gastos/models/KpiAprobacionItem.js
export default class KpiAprobacionItem {
  constructor({
    usuario_asignado_id = 0,
    expense_type = '',
    pendientes = 0,
    en_plazo = 0,
    vencidos = 0,
    rechazadas = 0,
    cumplimiento_aprobacion_pct = 0
  } = {}) {
    this.usuarioAsignadoId = usuario_asignado_id;
    this.expenseType = expense_type; // "GastoCliente" | "GastoInterno"
    this.pendientes = Number(pendientes || 0);
    this.enPlazo = Number(en_plazo || 0);
    this.vencidos = Number(vencidos || 0);
    this.rechazadas = Number(rechazadas || 0);
    this.cumplimientoAprobacionPct = Number(cumplimiento_aprobacion_pct || 0);
  }
}
