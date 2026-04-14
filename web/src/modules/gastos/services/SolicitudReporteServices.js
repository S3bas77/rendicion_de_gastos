// src/modules/gastos/services/reportes.service.js
import httpClient from '@/shared/services/httpClient';

// Intenta extraer el nombre de archivo del header Content-Disposition
const getFilenameFromDisposition = (header) => {
    if (!header) return null;
    const match = /filename\*?=(?:UTF-8'')?["']?([^"';\n]+)["']?/i.exec(header);
    return match ? decodeURIComponent(match[1]) : null;
};

// Abre el PDF en una NUEVA pestaña.
// Técnica "pre-open": abre un tab en blanco por el gesto del usuario y luego lo rellena
const openExpenseRequestPdf = async (id) => {
    // abrir de inmediato para que el navegador no bloquee el popup
    const popup = window.open('', '_blank');

    try {
        const res = await httpClient.get(`/gastos/reports/expense-request/${id}`, {
            responseType: 'blob',
            headers: { Accept: 'application/pdf' }
        });

        const blob = new Blob([res.data], { type: 'application/pdf' });
        const url = URL.createObjectURL(blob);

        if (popup) {
            popup.location = url; // carga el PDF en esa pestaña
            // Limpieza del object URL después de 1 minuto
            setTimeout(() => URL.revokeObjectURL(url), 60_000);
        } else {
            // fallback: si el popup fue bloqueado
            window.open(url, '_blank');
            setTimeout(() => URL.revokeObjectURL(url), 60_000);
        }
    } catch (err) {
        // si falló, cierra el popup vacío y propaga
        if (popup) popup.close();
        const msg = err?.response?.data?.message || 'No se pudo generar el PDF';
        throw new Error(msg);
    }
};

// (Opcional) Si quieres DESCARGAR el archivo en vez de abrirlo:
const downloadExpenseRequestPdf = async (id) => {
    const res = await httpClient.get(`/gastos/reports/expense-request/${id}`, {
        responseType: 'blob',
        headers: { Accept: 'application/pdf' }
    });

    const blob = new Blob([res.data], { type: 'application/pdf' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    const filename = getFilenameFromDisposition(res.headers['content-disposition']) || `solicitud_${id}.pdf`;

    a.href = url;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
};

export default {
    openExpenseRequestPdf,
    downloadExpenseRequestPdf
};
