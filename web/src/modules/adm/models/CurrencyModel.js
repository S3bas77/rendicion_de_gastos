export default class EmpleadoModel {
    constructor({
        id,
        curr_code,
        curr_name,
        status,
        user_created,
        date_created,
        user_updated,
        date_updated
    }) {
        this.id = id;
        this.curr_code = curr_code;
        this.curr_name = curr_name;
        this.status = status;
        this.user_created = user_created;
        this.date_created = date_created ? new Date(date_created) : null;
        this.user_updated = user_updated;
        this.date_updated = date_updated ? new Date(date_updated) : null;
    }
}
