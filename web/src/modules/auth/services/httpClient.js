// src/modules/auth/services/httpClient.js
import axios from 'axios';

const httpClient = axios.create({
  baseURL: import.meta.env.VITE_API_MYAPPS_URL || 'http://localhost:3000',
  withCredentials: false, // sin cookies → menos problemas de CORS
  timeout: 30000,
  headers: { 'Content-Type': 'application/json' },
});

// ⚠️ Importante: aquí NO seteamos Authorization.
// El header Authorization lo gestiona el tokenManager en sus interceptores.

export default httpClient;
