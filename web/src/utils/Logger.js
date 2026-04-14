// src/utils/Logger.js
class Logger {
  // Función para obtener la marca de tiempo
  static getTimestamp() {
    return new Date().toISOString()
  }

  static logRequest(config) {
    // Construye la URL completa si es posible
    const fullUrl = config.baseURL ? `${config.baseURL}${config.url}` : config.url
    console.info(`[${this.getTimestamp()}][Request] ${config.method.toUpperCase()} ${fullUrl}`, {
      url: fullUrl,
      method: config.method,
      headers: config.headers,
      params: config.params,
      data: config.data,
    })
  }

  static logResponse(response) {
    const fullUrl = response.config.baseURL
      ? `${response.config.baseURL}${response.config.url}`
      : response.config.url
    console.info(`[${this.getTimestamp()}][Response] ${response.status} ${fullUrl}`, {
      url: fullUrl,
      data: response.data,
      headers: response.headers,
    })
  }

  static logError(error) {
    let errorInfo = {
      message: error.message,
      stack: error.stack,
    }

    // Si existe la configuración de la petición
    if (error.config) {
      const fullUrl = error.config.baseURL
        ? `${error.config.baseURL}${error.config.url}`
        : error.config.url
      errorInfo.config = {
        method: error.config.method,
        url: fullUrl,
        headers: error.config.headers,
        params: error.config.params,
        data: error.config.data,
      }
    }

    // Si hay respuesta del servidor, añade sus datos
    if (error.response) {
      errorInfo.response = {
        status: error.response.status,
        data: error.response.data,
        headers: error.response.headers,
      }
    }

    if (error.config) {
      console.error(
        `[${this.getTimestamp()}][Error] ${error.config.method.toUpperCase()} ${error.config.baseURL ? error.config.baseURL + error.config.url : error.config.url}`,
        errorInfo,
      )
    } else {
      console.error(`[${this.getTimestamp()}][Error]`, errorInfo)
    }
  }
}

export default Logger
