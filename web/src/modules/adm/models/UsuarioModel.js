/*export default class UsuarioModel {
    constructor({
        id,
        tipo,
        sap_codigo_empleado,
        username,
        pass,
        fecha_validez,
        ultimo_inicio,
        estado,
        user_created,
        date_created,
        user_updated,
        date_updated
    }) {
        this.id = id;
        this.tipo = tipo;
        this.sap_codigo_empleado = sap_codigo_empleado;
        this.username = username;
        this.pass = pass;
        this.fecha_validez = fecha_validez ? new Date(fecha_validez) : null;
        this.ultimo_inicio = ultimo_inicio ? new Date(ultimo_inicio) : null;
        this.estado = estado;
        this.user_created = user_created;
        this.date_created = date_created ? new Date(date_created) : null;
        this.user_updated = user_updated;
        this.date_updated = date_updated ? new Date(date_updated) : null;
    }
}
*/

export default class UsuarioModel {
    constructor(props = {}) {
        // 1) Copia todas las propiedades de props a this
        Object.assign(this, props);

        // 2) Convierte los campos de fecha (si vienen como string) en objetos Date
        if (this.fecha_validez) {
            this.fecha_validez = new Date(this.fecha_validez);
        } else {
            this.fecha_validez = null;
        }

        if (this.ultimo_inicio) {
            this.ultimo_inicio = new Date(this.ultimo_inicio);
        } else {
            this.ultimo_inicio = null;
        }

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
