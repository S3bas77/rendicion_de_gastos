// src/modules/masters/models/BankAccountModel.js
export default class BankAccountModel {
  constructor(data = {}) {
    this.id = data.id;

    this.account_number = data.account_number || '';
    this.bank_name = data.bank_name || '';
    this.account_type = data.account_type || '';
    this.currency_type_id = data.currency_type_id ?? null;
    this.business_unit_id = data.business_unit_id ?? null;

    this.status = data.status || 'A';
    this.is_default = !!data.is_default;

    this.associated_account_code = data.associated_account_code ?? null;

    this.user_created = data.user_created ?? null;
    this.date_created = data.date_created ?? null;
    this.user_updated = data.user_updated ?? null;
    this.date_updated = data.date_updated ?? null;
  }
}
