// src/main.ts
import { createApp } from 'vue';
import { createPinia } from 'pinia';

import App from './App.vue';
import router from './router';

import { definePreset } from '@primeuix/themes';
import Aura from '@primeuix/themes/aura';
import PrimeVue from 'primevue/config';
import ConfirmationService from 'primevue/confirmationservice';
import ToastService from 'primevue/toastservice';

import { VueFilesPreview } from 'vue-files-preview';
import '@/assets/styles.scss';

import VueGoogleLogin from 'vue3-google-login';
import { initTokenManager } from '@/shared/services/tokenManager';
import { loadAuthDurations } from '@/service/parametrosAuth';

// === PrimeVue Preset ===
const MyPreset = definePreset(Aura, {
    semantic: {
        primary: {
            50: '#fdf1f1',
            100: '#fad0d3',
            200: '#f6a1a7',
            300: '#f1737b',
            400: '#ed444f',
            500: '#cb131f',
            600: '#9c0e17',
            700: '#6d0a10',
            800: '#3f0509',
            900: '#270306',
            950: '#100102'
        }
    }
});

const app = createApp(App);

// === Plugins (antes de mount) ===
app.use(createPinia());
app.use(router);

app.component('VueFilesPreview', VueFilesPreview);

app.use(PrimeVue, {
    locale: {
        accept: 'Aceptar',
        reject: 'Rechazar',
        startsWith: 'Comienza con',
        contains: 'Contiene',
        notContains: 'No contiene',
        endsWith: 'Termina con',
        equals: 'Igual a',
        notEquals: 'No es igual a',
        noFilter: 'Sin filtro',
        lt: 'Menor que',
        lte: 'Menor o igual que',
        gt: 'Mayor que',
        gte: 'Mayor o igual que',
        dateIs: 'La fecha es',
        dateIsNot: 'La fecha no es',
        dateBefore: 'La fecha es anterior a',
        dateAfter: 'La fecha es posterior a',
        clear: 'Limpiar',
        apply: 'Aplicar',
        matchAll: 'Coincidir con todas',
        matchAny: 'Coincidir con cualquiera',
        addRule: 'Agregar regla',
        removeRule: 'Eliminar regla',
        choose: 'Seleccionar',
        upload: 'Subir',
        cancel: 'Cancelar',
        completed: 'Completado',
        pending: 'Pendiente',
        fileSizeTypes: ['B', 'KB', 'MB', 'GB', 'TB', 'PB', 'EB', 'ZB', 'YB'],
        dayNames: ['Domingo', 'Lunes', 'Martes', 'Miércoles', 'Jueves', 'Viernes', 'Sábado'],
        dayNamesShort: ['Dom', 'Lun', 'Mar', 'Mié', 'Jue', 'Vie', 'Sáb'],
        dayNamesMin: ['Do', 'Lu', 'Ma', 'Mi', 'Ju', 'Vi', 'Sa'],
        monthNames: [
            'Enero',
            'Febrero',
            'Marzo',
            'Abril',
            'Mayo',
            'Junio',
            'Julio',
            'Agosto',
            'Septiembre',
            'Octubre',
            'Noviembre',
            'Diciembre'
        ],
        monthNamesShort: ['Ene', 'Feb', 'Mar', 'Abr', 'May', 'Jun', 'Jul', 'Ago', 'Sep', 'Oct', 'Nov', 'Dic'],
        chooseYear: 'Seleccionar año',
        chooseMonth: 'Seleccionar mes',
        chooseDate: 'Seleccionar fecha',
        prevDecade: 'Década anterior',
        nextDecade: 'Próxima década',
        prevYear: 'Año anterior',
        nextYear: 'Próximo año',
        prevMonth: 'Mes anterior',
        nextMonth: 'Próximo mes',
        prevHour: 'Hora anterior',
        nextHour: 'Hora siguiente',
        prevMinute: 'Minuto anterior',
        nextMinute: 'Minuto siguiente',
        prevSecond: 'Segundo anterior',
        nextSecond: 'Siguiente segundo',
        am: 'a.m.',
        pm: 'p.m.',
        today: 'Hoy',
        weekHeader: 'Sem',
        firstDayOfWeek: 0,
        showMonthAfterYear: false,
        dateFormat: 'dd/mm/yy',
        weak: 'Débil',
        medium: 'Media',
        strong: 'Fuerte',
        passwordPrompt: 'Introduzca una contraseña',
        searchMessage: '{0} resultados disponibles',
        selectionMessage: '{0} elementos seleccionados',
        emptySelectionMessage: 'Ningún elemento seleccionado',
        emptySearchMessage: 'No se encontraron resultados',
        fileChosenMessage: '{0} archivos',
        noFileChosenMessage: 'Ningún archivo seleccionado',
        emptyMessage: 'No hay opciones disponibles',
        aria: {
            trueLabel: 'Verdadero',
            falseLabel: 'Falso',
            nullLabel: 'No seleccionado',
            star: '1 estrella',
            stars: '{star} estrellas',
            selectAll: 'Todos los elementos seleccionados',
            unselectAll: 'Todos los elementos deseleccionados',
            close: 'Cerrar',
            previous: 'Anterior',
            next: 'Siguiente',
            navigation: 'Navegación',
            scrollTop: 'Ir arriba',
            moveTop: 'Mover arriba',
            moveUp: 'Subir',
            moveDown: 'Bajar',
            moveBottom: 'Mover abajo',
            moveToTarget: 'Mover al destino',
            moveToSource: 'Mover al origen',
            moveAllToTarget: 'Mover todo al destino',
            moveAllToSource: 'Mover todo al origen',
            pageLabel: 'Página {page}',
            firstPageLabel: 'Primera página',
            lastPageLabel: 'Última página',
            nextPageLabel: 'Página siguiente',
            prevPageLabel: 'Página anterior',
            rowsPerPageLabel: 'Filas por página',
            jumpToPageDropdownLabel: 'Ir al desplegable de página',
            jumpToPageInputLabel: 'Ir al campo de página',
            selectRow: 'Fila seleccionada',
            unselectRow: 'Fila deseleccionada',
            expandRow: 'Expandir fila',
            collapseRow: 'Contraer fila',
            showFilterMenu: 'Mostrar menú de filtro',
            hideFilterMenu: 'Ocultar menú de filtro',
            filterOperator: 'Operador de filtro',
            filterConstraint: 'Restricción de filtro',
            editRow: 'Editar fila',
            saveEdit: 'Guardar edición',
            cancelEdit: 'Cancelar edición',
            listView: 'Vista de lista',
            gridView: 'Vista de cuadrícula',
            slide: 'Movimiento',
            slideNumber: 'Movimiento {slideNumber}',
            zoomImage: 'Ampliar imagen',
            zoomIn: 'Acercar',
            zoomOut: 'Alejar',
            rotateRight: 'Rotar derecha',
            rotateLeft: 'Rotar izquierda'
        }
    },
    theme: {
        preset: MyPreset,
        options: { darkModeSelector: '.app-dark' }
    }
});

app.use(ToastService);
app.use(ConfirmationService);

// Google Login
app.use(VueGoogleLogin, {
    clientId: import.meta.env.VITE_GOOGLE_CLIENT_ID
});

// === Token Manager (ventana quemada a 10s) ===
// ⬇️ Inicializa con FALLBACKS (no llama BD)
const DEBUG =
    String(import.meta.env.VITE_TOKEN_DEBUG ?? '')
        .trim()
        .toLowerCase() === 'true' || String(import.meta.env.VITE_TOKEN_DEBUG).trim() === '1';

const SAFETY_ENV = Number(import.meta.env.VITE_TOKEN_SAFETY_WINDOW_SEC);
const safetyWindowSec = Number.isFinite(SAFETY_ENV) ? SAFETY_ENV : 10; // fallback 10s

initTokenManager({
    debug: DEBUG,
    tag: 'auth',
    safetyWindowSec // ← viene del .env
    // (si usas también política por minutos vía BD, esos van por configureTokenPolicyFromDB)
});

app.mount('#app');
