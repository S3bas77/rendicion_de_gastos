// src/modules/reports/composables/useReporteExportacion.js
import { useToast } from 'primevue/usetoast';

export function useReporteExportacion({ fetchAllRowsForExport, mapRowExportExcel, mapRowExport }) {
    const toast = useToast();

    // Detecta y limpia fechas "sentinela" tipo 0000-xx-xx, 0001-xx-xx o años muy antiguos
    function sanitizeDateValue(value) {
        if (value === null || value === undefined) return value;

        const text = String(value).trim();
        if (!text) return text;

        // 1) ISO-like: yyyy-mm-dd ...
        const isoMatch = text.match(/^(\d{4})-(\d{2})-(\d{2})/);
        if (isoMatch) {
            const year = parseInt(isoMatch[1], 10);
            // cualquier año 0, 1 o <= 1900 lo consideramos inválido
            if (!Number.isFinite(year) || year <= 1900) {
                return '';
            }
        }

        // 2) Por si acaso, descartar explícitamente estos prefijos
        if (text.startsWith('0000-') || text.startsWith('0001-')) {
            return '';
        }

        // 3) Si ya viene formateado tipo "31/12/1, ..." o similar
        /* if (text.includes('/1,') || /\b0001\b/.test(text)) {
            return '';
        }*/

        // 4) Intento final con Date, por si viene en otro formato
        const d = value instanceof Date ? value : new Date(text);
        if (!Number.isNaN(d.getTime())) {
            const year = d.getFullYear();
            if (year <= 1900) {
                return '';
            }
        }

        return value;
    }

    // Recorre todas las columnas del objeto y limpia las fechas sentinela
    function sanitizeRow(row) {
        if (!row || typeof row !== 'object') return row;

        const clean = {};
        const dateKeys = new Set([
            // (ADD)
            'Fecha Sol. Fondo',
            'Fecha Desembolso',
            'Fecha Rendición'
        ]);

        for (const [key, value] of Object.entries(row)) {
            clean[key] = dateKeys.has(key) ? sanitizeDateValue(value) : value; // (MOD)
        }
        return clean;
    }

    async function exportExcel(tipoReporte = 'general') {
        const xlsxMod = await import('xlsx');
        const XLSX = xlsxMod?.default?.utils ? xlsxMod.default : xlsxMod;

        try {
            const allRows = await fetchAllRowsForExport(1000);

            // Pasar el tipo de reporte al mapRowExportExcel
            const rawData = allRows.length
                ? allRows.map((row) => mapRowExportExcel(row, tipoReporte)) // Pasamos 'tipoReporte'
                : [mapRowExportExcel({}, tipoReporte)];

            // Limpia fechas antes de mandarlas al Excel
            const data = rawData.map(sanitizeRow);

            const wb = XLSX.utils.book_new();
            const ws = XLSX.utils.json_to_sheet(data);
            XLSX.utils.book_append_sheet(wb, ws, 'Reporte');

            // Asignar el nombre del archivo según el tipo de reporte
            let fileName = '';
            if (tipoReporte === 'general') {
                fileName = `Reporte_General_${new Date().toLocaleDateString()}.xlsx`;
            } else if (tipoReporte === 'solicitudRendicion') {
                fileName = `Reporte_Solicitud_Rendicion_${new Date().toLocaleDateString()}.xlsx`;
            }

            // Generar el archivo con el nombre específico
            XLSX.writeFile(wb, fileName);

            toast.add({
                severity: 'success',
                summary: 'Exportación exitosa',
                detail: 'Se generó el archivo Excel',
                life: 3000
            });
        } catch (e) {
            console.error('Error exportando Excel:', e);
            toast.add({
                severity: 'error',
                summary: 'Error',
                detail: 'No se pudo exportar a Excel',
                life: 4000
            });
        }
    }

    async function exportPDF() {
        const jsPDF = (await import('jspdf')).default;
        const autoTable = (await import('jspdf-autotable')).default;

        try {
            const allRows = await fetchAllRowsForExport(1000);

            const rawMapped = allRows.length ? allRows.map(mapRowExport) : [mapRowExport({})];

            // Limpia fechas también para el PDF
            const mapped = rawMapped.map(sanitizeRow);

            const doc = new jsPDF({ unit: 'pt', format: 'a4' });
            doc.setFontSize(12);
            doc.text('Reporte General de Solicitudes', 40, 40);

            autoTable(doc, {
                startY: 60,
                head: [Object.keys(mapped[0])],
                body: mapped.map((r) => Object.values(r)),
                styles: { fontSize: 8, cellPadding: 4, halign: 'center', valign: 'middle' },
                headStyles: { fillColor: [178, 34, 34], textColor: 255, fontStyle: 'bold' },
                alternateRowStyles: { fillColor: [250, 250, 250] },
                margin: { left: 40, right: 40 },
                theme: 'grid'
            });

            const nombre = `reporte_general_${new Date().toISOString().slice(0, 10)}.pdf`;
            doc.save(nombre);

            toast.add({
                severity: 'success',
                summary: 'Exportación exitosa',
                detail: 'Se generó el archivo PDF',
                life: 3000
            });
        } catch (e) {
            console.error('Error exportando PDF:', e);
            toast.add({
                severity: 'error',
                summary: 'Error',
                detail: 'No se pudo exportar a PDF',
                life: 4000
            });
        }
    }

    return { exportExcel, exportPDF };
}
