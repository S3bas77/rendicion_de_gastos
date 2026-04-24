const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || ''
const API_VERSION = import.meta.env.VITE_API_VERSION || '/api/v1'

// Exporta una configuración centralizada
export default {
  baseUrl: API_BASE_URL,
  version: API_VERSION,
  fullUrl: `${API_BASE_URL}${API_VERSION}`,
}
