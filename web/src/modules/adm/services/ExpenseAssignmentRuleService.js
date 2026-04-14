// src/modules/adm/services/ExpenseAssignmentRuleService.js
import httpClient from '@/shared/services/httpClient';
import Model from '../models/ExpenseAssignmentRuleModel';

const handleResponse = (response) => {
    if (response?.data?.success) {
        const data = response.data.data;
        if (Array.isArray(data)) {
            return data.map((item) => new Model(item));
        }
        return new Model(data);
    }
    throw new Error(response?.data?.message || 'Error en la respuesta del servidor');
};

const handleError = (error) => {
    throw error;
};

// GET /api/v1/admin/expense-assignment-rules
export const getAll = async () => {
    try {
        const res = await httpClient.get('/admin/expense-assignment-rules');
        return handleResponse(res);
    } catch (err) {
        handleError(err);
    }
};

// GET /api/v1/admin/expense-assignment-rule/{id}
export const getById = async (id) => {
    try {
        const res = await httpClient.get(`/admin/expense-assignment-rule/${id}`);
        return handleResponse(res);
    } catch (err) {
        handleError(err);
    }
};

export default {
    getAll,
    getById
};
