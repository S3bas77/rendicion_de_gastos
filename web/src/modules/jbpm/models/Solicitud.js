export default class Solicitud {
    constructor(props = {}) {
        // 1) Copia todas las propiedades de props a this
        Object.assign(this, props);

        // 2) Convierte los campos de fecha (si vienen como string) en objetos Date
        if (this.date_created) {
            this.date_created = new Date(this.date_created);
        } else {
            this.date_created = null;
        }

        if (this.date_updated) {
            this.date_updated = new Date(this.date_updated);
        } else {
            this.date_updated = null;
        }
    }

    // aquí podrías añadir métodos o getters específicos, por ejemplo:
    get isActive() {
        return this.estado === 'A';
    }
}

/* export class Solicitud {
    constructor(data = {}) {
        this.codigo_solicitud = data.codigo_solicitud || '0000000';
        this.status_request_id = data.status_request_id || 'Borrado';
        this.register_date = data.register_date || this.formatearFecha( new Date());
        this.due_date = data.due_date || this.formatearFecha( new Date());
        this.rendition_date = data.rendition_date || this.formatearFecha( new Date());
        this.cliente_id = data.cliente_id || 0;
        this.proyecto_id = data.proyecto_id || 0;
        this.employee_id = data.employee_id || 0;
        this.payment_type_id = data.payment_type_id || 0;
        this.business_partners_id = data.business_partners_id || 0;
        this.cuenta_bancaria = data.cuenta_bancaria || '';
        this.associated_account= data.associated_account|| ''
        this.monto = data.monto || 0.0;
        this.currency_type_id = data.currency_type_id || '';
        this.titulo = data.titulo || '';
        this.justificacion = data.justificacion || '';
        this.tipo_solicitud_id = data.tipo_solicitud_id || 0;
        this.codigo_jbpm = data.codigo_jbpm || 0;
        this.banco_id = data.banco_id || 0;
        this.carnet = data.carnet || '';
        this.departamento_id = data.departamento_id || 0;
        this.regional_id = data.regional_id || 0;
        this.area_id = data.area_id || 0;
        this.prioridad = data.prioridad || '';
        this.business_unit_id = data.business_unit_id || 0;
    }
    formatearFecha(fecha) {
        const d = new Date(fecha);
        const dia = String(d.getDate()).padStart(2, '0');
        const mes = String(d.getMonth() + 1).padStart(2, '0');
        const anio = d.getFullYear();
        const horas = String(d.getHours()).padStart(2, '0');
        const minutos = String(d.getMinutes()).padStart(2, '0');
        return `${dia}/${mes}/${anio} ${horas}:${minutos}`;
    }
} */
