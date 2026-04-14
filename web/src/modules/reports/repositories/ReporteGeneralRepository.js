// src/modules/reports/repositories/ReporteGeneralRepository.js
import SolicitudServices from '@/modules/gastos/services/SolicitudServices';
import { getCabeceraByRequestNumber, getDetallesByCabeceraId } from '@/modules/gastos/services/RendicionServices';
import businessPartnersService from '@/modules/sap/services/BusinessPartnerService';
import ExpenseAssignmentRuleService from '@/modules/adm/services/ExpenseAssignmentRuleService';

async function fetchAllPaged(fnCall, baseParams = {}, headers = {}, pageKey = 'page', pageSizeKey = 'pageSize') {
    const accum = [];
    let page = 1;
    const pageSize = baseParams[pageSizeKey] ?? 500;
    while (true) {
        const params = { ...baseParams, [pageKey]: page, [pageSizeKey]: pageSize };
        const resp = await fnCall(params, headers);
        const data = Array.isArray(resp?.data?.data)
            ? resp.data.data
            : Array.isArray(resp?.data?.items)
              ? resp.data.items
              : Array.isArray(resp?.data)
                ? resp.data
                : Array.isArray(resp)
                  ? resp
                  : [];
        accum.push(...data);
        if (data.length < pageSize) break;
        page += 1;
        if (page > 10000) break;
    }
    return accum;
}

export const ReporteGeneralRepository = {
    async getSolicitudesPaginated(params) {
        const resp = await SolicitudServices.getAllPaginated(params);
        const data = resp?.data?.data ?? resp?.data ?? resp?.items ?? [];
        const totalRecords = resp?.data?.totalRecords ?? resp?.totalRecords ?? resp?.meta?.total ?? data.length;
        const pageSize = resp?.data?.pageSize ?? resp?.pageSize ?? resp?.meta?.pageSize ?? params?.page_size ?? 20;
        const page = resp?.data?.page ?? resp?.page ?? resp?.meta?.page ?? params?.page ?? 1;
        return { data, totalRecords, pageSize, page };
    },

    async getRendicionDetallesByRequestNumber(requestNumber) {
        const cab = await getCabeceraByRequestNumber(requestNumber);
        if (!cab?.id) return [];
        const dets = await getDetallesByCabeceraId(cab.id).catch(() => []);
        return dets || [];
    },

    async getAllEmpleados() {
        const headers = { 'Content-Type': 'application/json' };
        const rows = await fetchAllPaged(
            (p, h) => businessPartnersService.getViewBusinessParnertsPaginated({ ...p, source_table: 'employees' }, h),
            { pageSize: 500 },
            headers
        );
        return rows;
    },
    async getAssignmentRules() {
        const rules = await ExpenseAssignmentRuleService.getAll();
        // devolvemos tal cual, el mapeo lo hacemos en el composable
        return Array.isArray(rules) ? rules : [];
    },

    async getAllBeneficiarios() {
        const headers = { 'Content-Type': 'application/json' };
        const [rawEmp, rawSup] = await Promise.all([
            fetchAllPaged(
                (p, h) => businessPartnersService.getViewBusinessParnertsPaginated({ ...p, source_table: 'employees' }, h),
                { pageSize: 500 },
                headers
            ),
            fetchAllPaged(
                (p, h) => businessPartnersService.getViewBusinessParnertsPaginated({ ...p, source_table: 'suppliers' }, h),
                { pageSize: 500 },
                headers
            )
        ]);

        return { employees: rawEmp, suppliers: rawSup };
    },

    async getProcessImage(containerId, instanceId) {
        return SolicitudServices.image(containerId, instanceId);
    }
};

export default ReporteGeneralRepository;
