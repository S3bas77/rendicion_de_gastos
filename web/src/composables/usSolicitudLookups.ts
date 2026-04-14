import { ref } from 'vue';
// @ts-ignore
import customerService from '@/modules/sap/services/CustomerService';
// @ts-ignore
import projectsService from '@/modules/sap/services/ProjectService';
// @ts-ignore
import requetingClientService from '@/modules/gastos/services/RequestingClientServices';
// @ts-ignore
import businessPartnersService from '@/modules/sap/services/BusinessPartnerService';
// @ts-ignore
import Globals from '@/utils/globales';

type Cliente = { id: number|string; customer_sap_code: string|number; customer_name: string };
type Proyecto = { ID: number|string; Name: string; CompanyDB?: string|number; UAbogadoEncargado?: string; responsible_id?: number };
type Solicitante = { id: number|string; requesting_client_name: string; isNew?: boolean; newName?: string };
type Beneficiario = { id: any; sap_code: any; name: string; bank_name?: string; bank_account?: string };

const cache = {
  customers: ref<Cliente[]>([]),
  projects: ref<Proyecto[]>([]),
  solicitantes: ref<Solicitante[]>([]),
  beneficiarios: ref<Beneficiario[]>([]),
};

const loading = {
  customers: ref(false),
  projects: ref(false),
  solicitantes: ref(false),
  beneficiarios: ref(false),
};

async function loadCustomers(force = false) {
  if (loading.customers.value) return;
  if (cache.customers.value.length && !force) return;
  loading.customers.value = true;
  try {
    // tu actual: getAll('A')
    cache.customers.value = await customerService.getAll('A');
  } finally {
    loading.customers.value = false;
  }
}

function filterCustomers(query = '') {
  const q = (query || '').toLowerCase();
  return cache.customers.value
    .filter(c => (c.customer_name || '').toLowerCase().startsWith(q))
    .slice(0, 10);
}

// Proyectos por cliente SAP
async function loadProjectsByClientSap(sapCode: string|number) {
  loading.projects.value = true;
  try {
    cache.projects.value = await projectsService.getBySapCodeClient(sapCode);
  } finally {
    loading.projects.value = false;
  }
}

// Solicitantes por cliente (id interno)
async function loadSolicitantesByClient(clientId: number|string) {
  loading.solicitantes.value = true;
  try {
    const resp = await requetingClientService.getByClientProjectId(clientId);
    cache.solicitantes.value = Array.isArray(resp) ? resp : [];
  } catch {
    cache.solicitantes.value = [];
  } finally {
    loading.solicitantes.value = false;
  }
}

function filterSolicitantes(query = ''): Solicitante[] {
  const q = (query || '').toLowerCase();
  const base = cache.solicitantes.value.filter(s => (s.requesting_client_name || '').toLowerCase().includes(q)).slice(0, 10);
  if (base.length === 0 && q) {
    return [{ id: 'new', requesting_client_name: `Crear "${query}"`, isNew: true, newName: query }];
  }
  return base;
}

async function crearSolicitante(clientId: number|string, nombre: string) {
  const created = await requetingClientService.create({
    client_project_id: clientId,
    requesting_client_name: nombre,
    status: 'A'
  });
  // refresca lista
  await loadSolicitantesByClient(clientId);
  return created;
}

// Beneficiarios (empleados o proveedores según contexto)
async function loadBeneficiarios(opts?: { businessUnitId?: number|string; source?: 'employees'|'suppliers'|'all' }) {
  loading.beneficiarios.value = true;
  try {
    const params: any = { pageSize: Globals.maximoPaginado };
    if (opts?.businessUnitId) params.business_unit_id = opts.businessUnitId;
    if (opts?.source === 'employees') params.source_table = 'employees';
    else if (opts?.source === 'suppliers') params.source_table = 'suppliers';
    else params.source_table = 'employees'; // y si quieres duplicar: 'suppliers' también
    const headers = { 'Content-Type': 'application/json' };
    const resp = await businessPartnersService.getViewBusinessParnertsPaginated(params, headers);
    cache.beneficiarios.value = resp?.data ?? [];
  } finally {
    loading.beneficiarios.value = false;
  }
}

function filterBeneficiarios(query = '') {
  const q = (query || '').toLowerCase();
  return cache.beneficiarios.value
    .filter(b => (b.name || '').toLowerCase().includes(q))
    .slice(0, 10);
}

export function useSolicitudLookups() {
  return {
    // state
    cache, loading,
    // customers
    loadCustomers, filterCustomers,
    // projects
    loadProjectsByClientSap,
    // solicitantes
    loadSolicitantesByClient, filterSolicitantes, crearSolicitante,
    // beneficiarios
    loadBeneficiarios, filterBeneficiarios,
  };
}
