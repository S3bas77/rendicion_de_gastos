import axios from 'axios';
import Logger from '@/utils/Logger';
import apiConfig from '@/config/apiConfig';

const user = JSON.parse(localStorage.getItem('app-user-info'));
const username = localStorage.getItem('app-user-name');

const config = {
    auth: {
        username: username,
        password: ''
    },
    headers: {
        'Content-Type': 'application/json'
    }
};

const httpClient = axios.create({
    baseURL: apiConfig.fullUrl,
    timeout: 10000,
    ...config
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
