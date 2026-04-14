export default class PaymentTypeModel {
    constructor({
        id,
        name,
        status,
        user_created,
        date_created,
        user_updated,
        date_updated
    }) {
        this.id = id;
        this.name = name;
        this.status = status;
        this.user_created = user_created;
        this.date_created = date_created ? new Date(date_created) : null;
        this.user_updated = user_updated;
        this.date_updated = date_updated ? new Date(date_updated) : null;
    }
}
