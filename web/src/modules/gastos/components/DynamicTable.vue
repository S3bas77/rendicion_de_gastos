<template>
    <DataTable
        :value="processList"
        :loading="loading"
        :lazy="true"
        :paginator="true"
        :rows="rows"
        :first="first"
        :totalRecords="totalRecords"
        :filters="filters"
        :sortField="sortField"
        :sortOrder="sortOrder"
        dataKey="id"
        responsiveLayout="stack"
        :rowHover="true"
        :rowsPerPageOptions="[5, 10, 20, 50]"
        paginatorTemplate="RowsPerPageDropdown CurrentPageReport PrevPageLink NextPageLink"
        currentPageReportTemplate="Mostrando {first} a {last} de {totalRecords} registros"
        scrollable
        scroll-height="calc(100vh - 125px)"
        @lazyLoad="$emit('lazy-load', $event)"
    >
        <!-- Columnas Dinámicas -->
        <Column
            v-for="col in columns"
            :key="col.field"
            :field="col.field"
            :header="col.header"
            :sortable="col.sortable ?? true"
            :class="col.class"
        >
            <template v-if="col.slot === 'custom'" #body="{ data }">
                <span v-html="col.format ? col.format(data[col.field], data) : data[col.field]" />
            </template>
        </Column>

        <!-- Columna de Acciones -->
        <Column v-if="actions.length > 0" header="Acciones" :exportable="false" class="min-w-20">
            <template #body="{ data }">
                <div class="flex gap-2">
                    <Button
                        v-for="action in actions"
                        :key="action.label"
                        :icon="action.icon"
                        :severity="action.severity || 'primary'"
                        :variant="action.variant || 'text'"
                        :size="action.size || 'small'"
                        :class="action.class || '!rounded-2xl shadow'"
                        v-tooltip="action.tooltip"
                        @click="() => action.handler(data)"
                    />
                </div>
            </template>
        </Column>
    </DataTable>
</template>

<script setup>
import { defineProps, defineEmits } from 'vue';
import DataTable from 'primevue/datatable';
import Column from 'primevue/column';
import Button from 'primevue/button';

const props = defineProps({
    processList: Array,
    loading: Boolean,
    rows: Number,
    first: Number,
    totalRecords: Number,
    filters: Object,
    sortField: String,
    sortOrder: Number,
    columns: {
        type: Array,
        required: true
    },
    actions: {
        type: Array,
        default: () => []
    }
});

const emit = defineEmits(['lazy-load']);
</script>

<style scoped>
/***** Add custom styles if needed *****/
</style>
