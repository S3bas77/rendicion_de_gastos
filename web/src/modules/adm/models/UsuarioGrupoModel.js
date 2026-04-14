export default class UsuarioGrupoModel {
    constructor(props = {}) {
        // 1) Copia todas las propiedades de props a this
        Object.assign(this, props);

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
