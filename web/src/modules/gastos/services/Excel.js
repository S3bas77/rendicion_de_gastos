import * as XLSX from 'xlsx';

// Función para exportar los datos a un archivo Excel
function exportToExcel(data, fileName, sheetName) {
    const ws = XLSX.utils.json_to_sheet(data);
    const wb = XLSX.utils.book_new();
    XLSX.utils.book_append_sheet(wb, ws, sheetName);
    const excelFile = XLSX.write(wb, { bookType: 'xlsx', bookSST: false, type: 'binary' });
    const blob = new Blob([s2ab(excelFile)], { type: 'application/octet-stream' });
    const link = document.createElement('a');
    link.href = URL.createObjectURL(blob);
    link.download = `${fileName}.xlsx`; // Nombre del archivo
    link.click();
}

// Función auxiliar para convertir la cadena binaria a ArrayBuffer
function s2ab(s) {
    const buf = new ArrayBuffer(s.length);
    const view = new Uint8Array(buf);
    for (let i = 0; i < s.length; i++) {
        view[i] = s.charCodeAt(i) & 0xff;
    }
    return buf;
}

export default {
    exportToExcel
};
