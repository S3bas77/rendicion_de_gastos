import axios from 'axios';
import Logger from '@/utils/Logger';
import apiConfig from '@/config/apiConfig';

const httpClient = axios.create({
    baseURL: apiConfig.fullUrl,
    timeout: 10000
});

// Interceptor para peticiones
httpClient.interceptors.request.use(
    (config) => {
        Logger.logRequest(config);
        return config;
    },
    (error) => {
        Logger.logError(error);
        return Promise.reject(error);
    }
);

// Interceptor para respuestas
httpClient.interceptors.response.use(
    (response) => {
        Logger.logResponse(response);
        return response;
    },
    (error) => {
        Logger.logError(error);
        return Promise.reject(error);
    }
);

export default httpClient;
