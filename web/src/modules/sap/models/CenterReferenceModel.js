// src/modules/sap/models/CenterReferenceModel.js
export default class CenterReferenceModel {
    constructor(props = {}) {
        // Copia todo lo que venga del backend
        Object.assign(this, props);

        // Normalización de claves para usar indistinto code/center_code, name/center_name
        this.id = this.id ?? this.ID ?? null;

        this.center_code = this.center_code ?? this.code ?? this.CentroCode ?? null;
        this.center_name = this.center_name ?? this.name ?? this.CentroName ?? null;

        // Alias cortos para usar en tablas/selects
        this.code = this.center_code;
        this.name = this.center_name;

        // Fechas a Date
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
}
