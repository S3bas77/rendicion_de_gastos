// src/modules/auth/services/keycloakAuth.js
import Keycloak from 'keycloak-js'

const keycloak = new Keycloak({
  url: import.meta.env.VITE_KEYCLOAK_URL,
  realm: import.meta.env.VITE_KEYCLOAK_REALM,
  clientId: import.meta.env.VITE_KEYCLOAK_CLIENT_ID,
})

// Variable para cachear la inicialización
let initPromise = null

// Función para inicializar Keycloak solo una vez
function initKeycloak() {
  console.log('Initializing Keycloak...', initPromise)

  const hasAuthParams =
    window.location.hash.includes('code=') || window.location.hash.includes('error=')

  // Reiniciar initPromise si ya completó un ciclo de autenticación
  if (hasAuthParams && initPromise) {
    initPromise = null
  }

  if (!initPromise) {
    console.log('hasAuthParams', hasAuthParams)
    initPromise = keycloak
      .init({
        onLoad: hasAuthParams ? 'check-sso' : 'login-required',
        checkLoginIframe: false,
        pkceMethod: 'S256',
        redirectUri:
          import.meta.env.VITE_KEYCLOAK_REDIRECT_URI || window.location.origin + '/login',
      })
      .then((authenticated) => {
        console.log('Resultado de la autenticación:', authenticated)
        if (authenticated) {
          // Obtener la expiración de la sesión (Tiempo Unix en segundos)

          const currentTime = Math.floor(Date.now() / 1000)
          const sessionExpiry = keycloak.refreshTokenParsed.exp
          console.log('Tiempo restante de la sesión sso:', sessionExpiry - currentTime)

          // Guardar tokens e información del usuario
          localStorage.setItem('app-token', keycloak.token)
          localStorage.setItem('app-refresh-token', keycloak.refreshToken)
          localStorage.setItem('app-token-expiry', keycloak.tokenParsed.exp)
          localStorage.setItem(
            'app-user-info',
            JSON.stringify({
              username: keycloak.tokenParsed.preferred_username,
              email: keycloak.tokenParsed.email,
              name: keycloak.tokenParsed.name,
              roles: keycloak.tokenParsed.resource_access.jbpm.roles || [],
            }),
          )
          if (window.location.hash) {
            window.history.replaceState(null, '', window.location.pathname)
          }
        }
        return authenticated
      })
      .catch((error) => {
        console.error('Error inicializando Keycloak:', error)
        return false
      })
  }
  return initPromise
}

async function login() {
  const authenticated = await initKeycloak()
  console.log('Authenticated:', authenticated)
  if (!authenticated) {
    // Si no se autenticó, forzar el login redirigiendo a Keycloak
    keycloak.login()
    return null
  }
  return {
    token: keycloak.token,
    refreshToken: keycloak.refreshToken,
    userInfo: keycloak.tokenParsed,
  }
}
async function initKey() {
  const authenticated = await initKeycloak()
  console.log('Authenticated:', authenticated)
}

async function checkToken() {
  console.log('Checking token...')
  const token = localStorage.getItem('app-token')
  const tokenExpiry = localStorage.getItem('app-token-expiry')

  if (token && tokenExpiry) {
    const currentTime = Math.floor(Date.now() / 1000)
    if (currentTime < parseInt(tokenExpiry)) {
      console.log('Token is valid')
      return true
    } else {
      console.log('Token has expired')
      // Borra solo los datos locales, pero no reinicia la instancia de Keycloak
      localStorage.removeItem('app-token')
      localStorage.removeItem('app-refresh-token')
      localStorage.removeItem('app-token-expiry')
      localStorage.removeItem('app-user-info')
    }
  }
  return false
}
async function refrescarToken(minValidity = 30) {
  // Si nunca llamamos a initKeycloak(), initPromise será null
  if (!initPromise) {
    console.warn('Keycloak no está inicializado. Llama primero a initKeycloak() o login().')
    // Aquí, en lugar de excepción, podrías disparar un toast, un alert, lo que quieras:
    //window.alert('Sesión no iniciada: Keycloak no está instanciado.')
    return null
  }

  try {
    const refreshed = await keycloak.updateToken(minValidity)
    if (refreshed) {
      localStorage.setItem('app-token', keycloak.token)
      localStorage.setItem('app-refresh-token', keycloak.refreshToken)
      localStorage.setItem('app-token-expiry', keycloak.tokenParsed.exp)
      console.log('Token actualizado correctamente')
    } else {
      console.log('El token sigue siendo válido')
    }
    return keycloak.token
  } catch (error) {
    console.error('Error al refrescar el token:', error)
    throw error
  }
}

async function logout() {
  localStorage.removeItem('app-token')
  localStorage.removeItem('app-refresh-token')
  localStorage.removeItem('app-token-expiry')
  localStorage.removeItem('app-user-info')

  // No inicializar antes de logout
  if (keycloak.authenticated) {
    console.log('autenticado')

    keycloak.logout({
      redirectUri: import.meta.env.VITE_KEYCLOAK_LOGOUT_REDIRECT_URI || window.location.origin,
    })
  } else {
    console.log('no autenticado')
    // Si no está autenticado, simplemente redirige
    window.location.href =
      import.meta.env.VITE_KEYCLOAK_LOGOUT_REDIRECT_URI || window.location.origin
  }
}

export default {
  login,
  checkToken,
  logout,
  keycloak,
  refrescarToken,
  initKey,
}
