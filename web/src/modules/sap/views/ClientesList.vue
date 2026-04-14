<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Administración' }, { label: 'Business Partners' }, { label: 'Listado' }]"
    />

    <div class="card">
        <!-- Toolbar para acciones -->
        <div class="fixed-buttons-list">
            <Toolbar class="!p-2 !rounded-2xl" style="padding: 0; background: transparent">
                <template #start>
                    <Button
                        v-if="false"
                        label="Nuevo"
                        icon="pi pi-plus"
                        severity="primary"
                        @click="openNew"
                        class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                    />
                </template>
                <template #end>
                    <div class="flex gap-2">
                        <Button
                            label="Editar"
                            icon="pi pi-pencil"
                            severity="warn"
                            :disabled="selecteds.length !== 1"
                            @click="editar(selecteds[0])"
                        />
                        <Button
                            label="Eliminar"
                            icon="pi pi-trash"
                            severity="danger"
                            :disabled="!selecteds.length"
                            @click="openDialogDelete(false)"
                        />
                    </div>
                </template>
            </Toolbar>
        </div>

        <!-- DataTable de Business Partners -->
        <DataTable
            responsiveLayout="stack"
            v-model:filters="filters"
            v-model:selection="selecteds"
            :value="listado"
            dataKey="id"
            :loading="loading"
            paginator
            :rows="10"
            :rowsPerPageOptions="[10, 20, 50, 100]"
            :globalFilterFields="[
                'customer_sap_code',
                'customer_name',
                'bussiness_partner_sap_id',
                'social_reason',
                'business_name',
                'partner_type',
                'status'
            ]"
            scrollable
            scroll-height="calc(100vh - 325px)"
        >
            <template #header>
                <div class="hidden md:inline-block w-full">
                    <div class="flex justify-between items-center">
                        <Button
                            class="mr-2 [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            type="button"
                            icon="pi pi-filter-slash"
                            label="Limpiar"
                            outlined
                            @click="clearFilter"
                        />
                        <span class="flex items-center gap-2">
                            <i class="pi pi-search"></i>
                            <InputText v-model="filters['global'].value" placeholder="Buscar..." />
                        </span>
                    </div>
                </div>
            </template>

            <Column frozen selectionMode="multiple" headerStyle="width: 3rem" :exportable="false" />

            <!-- Todas las columnas según tu tabla -->

            <Column field="customer_sap_code" header="SAP ID" sortable class="min-w-25" />
            <Column field="customer_name" header="Razón Social" sortable class="min-w-45" />
            <Column field="customer_trade_name" header="Nombre Comercial" sortable class="min-w-45" />
            <Column field="status" header="Estado" :showFilterMenu="false" class="min-w-8">
                <template #body="{ data }">
                    <Tag :value="data.status === 'A' ? 'Activo' : 'Inactivo'" :severity="utils.getSeverityColorEstado(data.status)" />
                </template>
            </Column>
            <!-- <Column field="regional_id" header="Regional" sortable class="min-w-25" /> -->
            <!--  <Column field="partner_type" header="Tipo Socio" sortable class="min-w-30" />
            <Column field="business_partner_type" header="Tipo Socio Neg." sortable class="min-w-45" /> -->
            <!--<Column field="identification_type" header="Tipo Identificación" sortable class="min-w-45" />
            <Column field="mail" header="Email" sortable class="min-w-20" />
            <Column field="phone_number" header="Teléfono" sortable class="min-w-15" />
            <Column field="city" header="Ciudad" sortable class="min-w-10" />
            <Column field="department" header="Departamento" sortable class="min-w-15" />
            <Column field="country" header="País" sortable class="min-w-15" />
            <Column field="bank_account" header="Cuenta Bancaria" sortable class="min-w-45" />
            <Column field="associated_account" header="Cuenta Asociada" sortable class="min-w-45" />
            <Column field="expense_limit_amount" header="Límite Gasto ($)" sortable dataType="numeric" class="min-w-45" />
            <Column field="expense_limit_day" header="Límite Gasto (días)" sortable class="min-w-45" />
            <Column field="overdue_limit_amount" header="Límite Mora ($)" sortable dataType="numeric" class="min-w-45" />
            <Column field="overdue_limit_days" header="Límite Mora (días)" sortable class="min-w-45" />
            <Column
                field="applicant_expense_limit_amount"
                header="Límite Gasto Solicitante ($)"
                sortable
                dataType="numeric"
                class="min-w-45"
            />
            <Column
                field="project_manager_authorization_limit"
                header="Límite Autoriz. Jefe Proyecto ($)"
                sortable
                dataType="numeric"
                class="min-w-45"
            />
            <Column
                field="director_authorization_limit_amount"
                header="Límite Autoriz. Director ($)"
                sortable
                dataType="numeric"
                class="min-w-45"
            />
            <Column field="client_monthly_expense_report_deadline" header="Corte Rend. Cliente" dataType="date" class="min-w-45">
                <template #body="{ data }">
                    {{ utils.formatDateMinutes(new Date(data.client_monthly_expense_report_deadline)) }}
                </template>
            </Column>
            <Column field="emba_monthly_expense_report_deadline" header="Corte Rend. EMBA" dataType="date" class="min-w-45">
                <template #body="{ data }">
                    {{ utils.formatDateMinutes(new Date(data.emba_monthly_expense_report_deadline)) }}
                </template>
            </Column>
            <Column field="sla_max_days_to_submit_expense_reports" header="SLA Rendición (días)" sortable class="min-w-45" />
            <Column field="status" header="Estado" :showFilterMenu="false" class="min-w-8">
                <template #body="{ data }">
                    <Tag :value="data.status === 'A' ? 'Activo' : 'Inactivo'" :severity="utils.getSeverityColorEstado(data.status)" />
                </template>
            </Column>
            <Column field="user_created" header="Creado por" class="min-w-40" />
            <Column field="date_created" header="Fecha Creación" dataType="date" class="min-w-45">
                <template #body="{ data }">
                    {{ utils.formatDateMinutes(new Date(data.date_created)) }}
                </template>
            </Column>
            <Column field="user_updated" header="Modificado por" class="min-w-40">
                <template #body="{ data }">{{ data.user_updated || '—' }}</template>
            </Column>
            <Column field="date_updated" header="Fecha Modif." dataType="date" class="min-w-45">
                <template #body="{ data }">
                    {{ utils.formatDateMinutes(new Date(data.date_updated)) }}
                </template>
            </Column>-->
        </DataTable>

        <!-- Diálogo de confirmación -->
        <Dialog class="w-160" v-model:visible="showDialogDelete" modal header="Confirmación de eliminación">
            <span class="text-surface-500 dark:text-surface-400 text-lg block mb-2">
                ¿Desea dar de baja o eliminar definitivamente {{ selecteds.length }} registro(s)? Esta acción es irreversible.
            </span>
            <template #footer>
                <Button label="Cancelar" outlined severity="secondary" @click="showDialogDelete = false" autofocus />
                <Button label="Dar de baja" icon="pi pi-ban" severity="danger" @click="confirmDelete(true)" />
                <Button label="Eliminar" icon="pi pi-trash" severity="primary" @click="confirmDelete(false)" />
            </template>
        </Dialog>
    </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { FilterMatchMode } from '@primevue/core';
import { useToast } from 'primevue/usetoast';
import { useRouter } from 'vue-router';
import utils from '@/utils/utils';
import Breadcrumb from 'primevue/breadcrumb';
import { Column } from 'primevue';
import DatePicker from 'primevue/datepicker';
import Tag from 'primevue/tag';

import clientService from '@/modules/sap/services/CustomerService';

const listado = ref<any[]>([]);
const loading = ref(true);
const selecteds = ref<any[]>([]);
const filters = ref<any>({});
const showDialogDelete = ref(false);
const isSoftDelete = ref(true);

const router = useRouter();
const toast = useToast();

function initFilters() {
    filters.value = {
        global: { value: null, matchMode: FilterMatchMode.CONTAINS },
        status: { value: null, matchMode: FilterMatchMode.EQUALS }
    };
}
initFilters();

onMounted(async () => {
    try {
        listado.value = await clientService.getAll('A');
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudo cargar socios de negocio', life: 3000 });
    } finally {
        loading.value = false;
    }
});

const clearFilter = () => initFilters();
const openNew = () => router.push({ name: 'configuracion-maestro-clientes-form' });
const editar = (item: any) => router.push({ name: 'configuracion-maestro-clientes-form', params: { id: item.id } });

function openDialogDelete(soft: boolean) {
    isSoftDelete.value = soft;
    showDialogDelete.value = true;
}

async function confirmDelete(soft: boolean) {
    showDialogDelete.value = false;
    loading.value = true;

    try {
        if (soft) {
            await Promise.all(
                selecteds.value.map((model) =>
                    clientService.update(model.id, {
                        ...model,
                        status: 'I',
                        user_updated: 'system',
                        date_updated: new Date().toISOString()
                    }))
            );
            toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Socios dados de baja.', life: 3000 });
        } else {
            await Promise.all(selecteds.value.map((m) => clientService.deleteFinal(m.id)));
            toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Socios eliminados.', life: 3000 });
        }
        listado.value = await clientService.getAll();
        selecteds.value = [];
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudo completar la operación.', life: 3000 });
    } finally {
        loading.value = false;
    }
}
</script>
