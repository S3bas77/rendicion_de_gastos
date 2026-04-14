export default class SupplierModel {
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

        // 3) Agregar aquí otros campos si es necesario (por ejemplo, para el campo status, business_type, etc.)
        // Se pueden aplicar validaciones o transformaciones adicionales
        if (this.status) {
            this.status = this.status === 'A' ? 'Activo' : 'Inactivo'; // Si 'A' es 'Activo', sino 'Inactivo'
        }
    }
}
