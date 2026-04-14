export default class Solicitud {
    constructor(props = {}) {
        // 1) Copia todas las propiedades de props a this
        Object.assign(this, props);

        this.request_status_id = props.request_status_id ?? 1;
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

        if (this.rendition_date) {
            this.rendition_date = new Date(this.rendition_date);
        } else {
            this.rendition_date = null;
        }

        if (this.register_date) {
            this.register_date = new Date(this.register_date);
        } else {
            this.register_date = null;
        }

        this.amount = props.amount ?? 0.0;
        this.attachments = Array.isArray(props.attachments) ? props.attachments : [];
        this.action = props.action;
    }

    // aquí podrías añadir métodos o getters específicos, por ejemplo:
    get isActive() {
        return this.estado === 'A';
    }
}
