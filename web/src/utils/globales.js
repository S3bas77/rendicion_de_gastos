class Globals {
    static estadoOptions = [
        { name: 'Activo', code: 'A' },
        { name: 'Inactivo', code: 'I' }
    ];

    static tipoSolicitudGastoOptions = ['Fondos para gastos de cliente', 'Fondos para operaciones Internas'];
    static tipoSolicitudGastoDesembolsoOptions = ['Fondos para gastos del cliente', 'Fondos para Operaciones Internas'];

    static tipoUsuarioOptions = [
        { name: 'Empleado', code: 'empleado' },
        { name: 'Cliente', code: 'cliente' }
    ];

    static tipoSolicitudGastoOptions = [
        { name: 'Fondos para gastos de cliente', code: 'Reembolsable' },
        { name: 'Fondos para operaciones Internas', code: 'NoReembolsable' }
    ];

    static tipoGastoRendicionOptions = [
        { name: 'Con Factura', code: 'con-factura' },
        { name: 'Sin Factura', code: 'sin-factura' },
        { name: 'Deposito', code: 'deposito' }
    ];

    static tipoCampoOptions = [
        { label: 'String', value: 'string' },
        { label: 'Númerico', value: 'numerico' },
        { label: 'Entero', value: 'entero' },
        { label: 'Decimal', value: 'decimal' },
        { label: 'Fecha', value: 'fecha' },
        { label: 'Fecha y hora', value: 'fecha_hora' },
        { label: 'Booleano', value: 'booleano' },
        { label: 'Map', value: 'map' }
    ];

    // Tipo de gasto rendicion
    static tipoGastoRendicionOptions = [
        { name: 'Con Factura', code: 'con-factura' },
        { name: 'Sin Factura', code: 'sin-factura' },
        { name: 'Deposito Transferencia', code: 'deposito-transferencia' }
    ];

    static maximoPaginado = 999999;

    static EstadoJBPM = Object.freeze({
        STATE_PENDING: 0,
        STATE_ACTIVE: 1,
        STATE_COMPLETED: 2,
        STATE_ABORTED: 3,
        STATE_SUSPENDED: 4,
        EDIT: 5
    });

    // ✅ referencia correcta
    static EstadoJBPMNombre = Object.freeze(Object.fromEntries(Object.entries(this.EstadoJBPM).map(([k, v]) => [v, k])));

    // Helpers opcionales
    static getEstadoNombre = (code) => this.EstadoJBPMNombre[Number(code)] ?? 'STATE_UNKNOWN';

    static getEstadoCode = (name) => this.EstadoJBPM[name];

    static EstadoJBPMOptions = Object.freeze(Object.entries(this.EstadoJBPM).map(([label, value]) => ({ label, value })));
}

export const tipoGastoRendicionIvaOptions = [
    { name: '13%', code: '13', tipo: 'con-factura' },
    { name: 'RC-IVA', code: '16', tipo: 'sin-factura' },
    { name: 'EXENTO', code: 'EXENTO', tipo: 'con-factura' },
    { name: 'EXENTO', code: 'EXENTO', tipo: 'sin-factura' }
];

export default Globals;
