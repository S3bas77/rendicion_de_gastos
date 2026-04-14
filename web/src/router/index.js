import { createRouter, createWebHistory } from 'vue-router';
import AppLayout from '@/layout/AppLayout.vue';
import AboutView from '../views/AboutView.vue';
import { checkToken, refrescarToken } from '@/modules/auth/services/authService.js';

import { SESSION_STORAGE_KEYS as SK } from '@/config/appConfig';

const routes = [
    {
        path: '/forgot-password',
        name: 'forgot-password',
        component: () => import('@/modules/auth/views/ForgotPassword.vue'),
        meta: { public: true }
    },
    {
        path: '/reset-password',
        name: 'reset-password',
        component: () => import('@/modules/auth/views/ResetPassword.vue'),
        meta: { public: true }
    },
    {
        path: '/first-password',
        component: () => import('@/layout/BlankLayout.vue'),
        meta: { requiresAuth: true },
        children: [
            {
                path: '',
                name: 'first-password',
                component: () => import('@/modules/auth/views/FirstPassword.vue'),
                meta: { firstPasswordRoute: true }
            }
        ]
    },
    {
        path: '/',
        component: AppLayout,
        meta: { requiresAuth: true },
        children: [
            {
                path: '',
                name: 'home',
                component: () => import('@/views/HomePageJbpm.vue')
            },

            {
                path: 'panel-informacion',
                name: '/panel-informacion',
                component: () => import('@/views/HomePage.vue')
            },
            {
                path: 'about',
                name: 'about',
                component: AboutView
            },

            /*--------- START - SAP MASTER ---------  */
            {
                path: '/configuracion/clientes-form/:id?',
                name: 'configuracion-maestro-clientes-form',
                component: () => import('@/modules/sap/views/ClientesForm.vue')
            },
            {
                path: '/configuracion/maestros/cuentas-bancarias',
                name: 'configuracion-maestros-cuentas-bancarias',
                component: () => import('@/modules/sap/views/BusinessUnitBankAccountList.vue')
            },
            {
                path: '/configuracion/maestros/cuentas-bancarias/form/:id?',
                name: 'configuracion-maestros-cuentas-bancarias-form',
                component: () => import('@/modules/sap/views/BusinessUnitBankAccountForm.vue')
            },
            {
                path: '/configuracion/maestros/clientes',
                name: 'configuracion-maestros-clientes',
                component: () => import('@/modules/sap/views/ClientesList.vue')
            },
            {
                path: '/configuracion/maestros/empleados',
                name: 'configuracion-maestros-empleados',
                component: () => import('@/modules/sap/views/EmployeeList.vue')
            },
            {
                path: '/configuracion/empleados-form/:id?',
                name: 'configuracion-maestro-empleados-form',
                component: () => import('@/modules/sap/views/EmployeeForm.vue')
            },
            {
                path: '/configuracion/maestros/proveedores',
                name: 'configuracion-maestros-proveedores',
                component: () => import('@/modules/sap/views/SupplierList.vue') // Vista para listar proveedores
            },
            {
                path: '/configuracion/proveedores-form/:id?',
                name: 'configuracion-maestro-proveedores-form',
                component: () => import('@/modules/sap/views/SupplierForm.vue') // Vista para crear o editar proveedores
            },

            {
                path: '/configuracion/maestros/unidad-negocio',
                name: 'configuracion-maestros-unidad-negocio',
                component: () => import('@/modules/sap/views/BusinessUnitList.vue')
            },
            {
                path: '/configuracion/unidad-negocio-form/:id?',
                name: 'configuracion-maestro-unidad-negocio-form',
                component: () => import('@/modules/sap/views/BusinessUnitForm.vue')
            },
            {
                path: '/configuracion/maestros/proyectos',
                name: 'configuracion-maestros-proyectos',
                component: () => import('@/modules/sap/views/ProjectsList.vue')
            },
            {
                path: '/configuracion/maestros/area',
                name: 'configuracion-maestros-area',
                component: () => import('@/modules/sap/views/AreaList.vue')
            },
            {
                path: '/configuracion/maestros/area-form/:id?',
                name: 'configuracion-maestros-area-form',
                component: () => import('@/modules/sap/views/AreaForm.vue')
            },
            {
                path: '/configuracion/maestros/regional',
                name: 'configuracion-maestros-regional',
                component: () => import('@/modules/sap/views/RegionalList.vue')
            },
            {
                path: '/configuracion/maestros/regional-form/:id?',
                name: 'configuracion-maestros-regional-form',
                component: () => import('@/modules/sap/views/RegionalForm.vue')
            },
            // 👇 NUEVO: Centros de referencia (listado)
            {
                path: '/configuracion/maestros/centro',
                name: 'configuracion-maestros-centro',
                component: () => import('@/modules/sap/views/CenterReferenceList.vue')
            },
            // 👇 NUEVO: Centros de referencia (form)
            {
                path: '/configuracion/maestros/centro-form/:id?',
                name: 'configuracion-maestros-centro-form',
                component: () => import('@/modules/sap/views/CenterReferenceForm.vue')
            },
            /*--------- END - SAP MASTER ---------  */
            {
                path: '/configuracion/parametros/:grupos?',
                name: 'configuracion-parametros-list',
                component: () => import('@/modules/adm/views/ParametrosListado.vue')
            },
            {
                path: '/configuracion/parametros-form/:id?',
                name: 'configuracion-parametros-form',
                component: () => import('@/modules/adm/views/ParametrosForm.vue')
            },
            {
                path: '/configuracion/seguridad/usuarios',
                name: 'usuarios-list',
                component: () => import('@/modules/adm/views/UsuarioList.vue')
            },
            {
                path: '/configuracion/seguridad/usuario-form/:id?',
                name: 'usuarios-form',
                component: () => import('@/modules/adm/views/UsuarioForm.vue')
            },
            {
                path: '/configuracion/seguridad/roles',
                name: 'roles-list',
                component: () => import('@/modules/adm/views/RolListado.vue')
            },
            {
                path: '/configuracion/seguridad/roles-form/:id?',
                name: 'roles-form',
                component: () => import('@/modules/adm/views/RolForm.vue')
            },
            {
                path: '/configuracion/seguridad/grupos',
                name: 'grupo-list',
                component: () => import('@/modules/adm/views/GrupoListado.vue')
            },
            {
                path: '/configuracion/seguridad/grupo-form/:id?',
                name: 'grupo-form',
                component: () => import('@/modules/adm/views/GrupoForm.vue')
            },
            {
                path: '/configuracion/seguridad/permisos',
                name: 'permisos-list',
                component: () => import('@/modules/adm/views/PermisosListado.vue')
            },
            {
                path: '/configuracion/seguridad/permiso-form/:id?',
                name: 'permisos-form',
                component: () => import('@/modules/adm/views/PermisoForm.vue')
            },
            {
                path: '/configuracion/parametros/estados-solicitud',
                name: 'status-list',
                component: () => import('@/modules/adm/views/StatusRequestListado.vue')
            },
            {
                path: '/configuracion/parametros/estados-solicitud-form/:id?',
                name: 'status-form',
                component: () => import('@/modules/adm/views/StatusRequestForm.vue')
            },
            /*--------- GESTION GASTO ---------  */
            {
                path: '/gastos/registro/:tipo/:id?',
                name: 'registro-gasto',
                component: () => import('@/modules/gastos/views/SolicitudGastoForm.vue')
            },
            {
                path: '/gastos/registro/:tipo/:id?',
                name: 'registro-gasto',
                component: () => import('@/modules/gastos/views/SolicitudGastoForm.vue')
            },
            {
                path: '/gastos/resumen-solicitudes',
                name: 'resumen-solicitudes',
                component: () => import('@/modules/gastos/views/ResumenSolicitudList.vue')
            },

            //{
            //    path: '/gastos/solicitud/nuevo',
            //    name: 'ProcessForm',
            //    component: () => import('@/modules/jbpm/views/ProcessFormbk.vue')
            //},

            /*--------- END - GESTION GASTO ---------  */
            {
                path: '/gastos/renficion/:tipo/:id?/:expenseType?',
                name: 'rendicion-gasto-cliente',
                component: () => import('@/modules/gastos/views/RendicionGastoForm.vue')
            },
            {
                path: '/gastos/rendicion/:tipo/:tab?',
                name: 'rendicion',
                component: () => import('@/modules/gastos/views/RedincionGastoList.vue')
            },
            {
                path: '/gastos/liquidacion',
                name: 'liquidacion-gasto-cliente',
                component: () => import('@/modules/gastos/views/LiquidacionGastoList.vue')
            },

            // proveedores-start //
            {
                path: '/gastos/proveedores',
                name: 'proveedor-list',
                component: () => import('@/modules/adm/views/ProveedorList.vue')
            },
            {
                path: '/gastos/proveedores/form/:id?',
                name: 'proveedor-form',
                component: () => import('@/modules/adm/views/ProveedorForm.vue')
            },
            // proveedores-end //

            // gestion-gastos-start //
            {
                path: '/gastos/aprobaciones',
                name: 'gasto-aprobaciones',
                component: () => import('@/modules/gastos/views/AprobacionesList.vue')
            },
            {
                path: '/gastos/desembolsos',
                name: 'gasto-desembolso',
                component: () => import('@/modules/gastos/views/DesembolsoList.vue')
            },
            {
                path: '/configuracion/contabilidad/cuentas',
                name: 'cuentas-contables-list',
                component: () => import('@/modules/adm/views/CuentaContableList.vue')
            },
            {
                path: '/configuracion/contabilidad/cuentas-form/:id?',
                name: 'cuentas-contables-form',
                component: () => import('@/modules/adm/views/CuentaContableForm.vue')
            },
            /**/
            {
                path: '/configuracion/contabilidad/categorias',
                name: 'gastos-categoria-list',
                component: () => import('@/modules/adm/views/GastoCategoriaList.vue')
            },
            {
                path: '/configuracion/contabilidad/gastos-categorias-form/:id?',
                name: 'gastos-categoria-form',
                component: () => import('@/modules/adm/views/GastoCategoriaForm.vue')
            },
            /**/
            {
                path: '/configuracion/contabilidad/subcategorias',
                name: 'gastos-subcategoria-list',
                component: () => import('@/modules/adm/views/GastoSubCategoriaList.vue')
            },
            {
                path: '/configuracion/contabilidad/gastos-subcategoria-form/:id?',
                name: 'gastos-subcategoria-form',
                component: () => import('@/modules/adm/views/GastoSubCategoriaForm.vue')
            },
            // gestion-gastos-end //

            // gestion-reportes //
            {
                path: '/reportes/general',
                name: 'reportes-general',
                component: () => import('@/modules/reports/views/ReporteGeneralSolicitudes.vue')
            },
            {
                path: '/reportes/solicitudes',
                name: 'reportes-solicitudes',
                component: () => import('@/modules/reports/views/ReporteSolicitudesRendicion.vue')
            },
            {
                path: '/reportes/kpi',
                name: 'reportes-kpi',
                component: () => import('@/modules/reports/views/ReporteKpi.vue')
            },
            // gestion-reportes-end //

            {
                path: 'jbpm/processdetails',
                name: 'JbpmProcessDetails',
                component: () => import('@/modules/jbpm/views/ProcessDetail.vue')
            },
            {
                path: 'jbpm/tasklist',
                name: 'JbpmList',
                component: () => import('@/modules/jbpm/views/TaskList.vue')
            },
            {
                path: '/jbpm/formtask',
                name: 'JbpmTask',
                component: () => import('@/modules/jbpm/views/TaskForm.vue')
            },
            {
                path: 'jbpm/setting',
                name: 'Configuraciones',
                component: () => import('@/modules/jbpm/views/setting.vue')
            },
            {
                path: 'jbpm/listDoc',
                name: 'Configuraciones',
                component: () => import('@/modules/jbpm/views/ListDoc.vue')
            },
            {
                path: 'jbpm/config',
                name: 'ConfigVariables',
                component: () => import('@/modules/jbpm/views/ConfigVar.vue')
            },

            {
                path: '/jbpm/definitions',
                name: 'Definitions',
                component: () => import('@/modules/jbpm/views/Definitions.vue')
            },
            {
                path: '/jbpm/panel',
                name: 'Panel',
                component: () => import('@/modules/jbpm/views/PanelInformacion.vue')
            }
        ]
    },
    {
        path: '/login',
        children: [
            {
                path: '',
                name: 'login',
                component: () => import('@/modules/auth/views/LoginVue.vue'),
                meta: { requiresAuth: false }
            }
        ]
    },
    {
        path: '/logout',
        name: 'logout',
        beforeEnter: async (to, from, next) => {
            //await authService.logout()
            // Luego redirige a la página de login
            next({ name: 'login' });
        }
    },

    // Redirect any undefined routes
    {
        path: '/:pathMatch(.*)*',
        redirect: { name: 'home' }
    }
];

const router = createRouter({
    history: createWebHistory(),
    routes
});

// ✅ 2️⃣ Agregar el guard que bloquea edición de históricos
const bloqueados = ['resumen-solicitudes', 'gasto-aprobaciones', 'gasto-desembolso'];

// ✅ Un solo beforeEach robusto
router.beforeEach(async (to, from, next) => {
    const bloqueados = ['resumen-solicitudes', 'gasto-aprobaciones', 'gasto-desembolso'];

    try {
        // --- BLOQUEO DE ACCESO DIRECTO A HISTÓRICOS PARA EDITAR ---
        if (bloqueados.includes(String(to.query.from)) && to.query.tab === '1') {
            // 👇 si intenta editar manualmente (p. ej., guardando cambios), se bloquea desde el form
            to.meta.forceReadonly = true;
        }

        // --- VALIDACIÓN DE AUTENTICACIÓN ---
        const requiresAuth = to.matched.some((r) => r.meta.requiresAuth);
        if (!requiresAuth) return next();

        const provider = localStorage.getItem(SK.PROVIDER) || 'local';
        const isAuthenticated = await checkToken(provider);
        if (!isAuthenticated) {
            return next({ name: 'login', query: { redirect: to.fullPath } });
        }

        // --- MANEJO DE CONTRASEÑA OBLIGATORIA ---
        const isGoogle = provider === 'google';
        const goingToFirstPwd = to.matched.some((r) => r.meta.firstPasswordRoute);

        if (!isGoogle) {
            const user = JSON.parse(localStorage.getItem('app-user-info') || 'null');
            const raw =
                user?.must_change_password ??
                user?.mustChangePassword ??
                user?.first_login ??
                (user?.last_password_changed_at ? false : null);

            const mustChange = raw === true || raw === 'true' || raw === 1 || raw === '1';

            if (mustChange && !goingToFirstPwd) {
                return next({ name: 'first-password', query: { redirect: to.fullPath } });
            }
            if (!mustChange && goingToFirstPwd) {
                return next({ name: 'home' });
            }
        } else if (goingToFirstPwd) {
            return next({ name: 'home' });
        }

        next();
        refrescarToken?.(provider);
    } catch (e) {
        console.error('Auth guard error:', e);
        next({ name: 'login' });
    }
});

export default router;
