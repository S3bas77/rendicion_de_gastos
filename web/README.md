## Documentación: Aplicación RRHH

Esta documentación describe la aplicación de Recursos Humanos con la funcionalidad de **solicitud de permiso**. La aplicación está desarrollada en **Vue 3** utilizando **Vite** para el empaquetado, con una **estructura modular** basada en un patrón de diseño orientado a componentes y separación de responsabilidades.
Se hace uso de **PrimeVue** para los componentes de interfaz, **Pinia** para la gestión del estado y **Vue Router** para la navegación.

## ⚙️ Prerrequisitos

Antes de continuar, asegúrate de tener instalados los siguientes componentes:

- **Node.js** y **npm** (o **yarn**) – Descárgalos desde [nodejs.org](https://nodejs.org/)
- **Vite** – Para iniciar el entorno de desarrollo.

## 🚀 Instalación y Configuración

### ✅ Clonar el Repositorio

```sh
git  clone  https://github.com/tu_usuario/rrhh-solicitud-permiso.git
cd  rrhh-solicitud-permiso
```

### ✅ Configurar el Archivo de Variables de Entorno

Crea un archivo .env en la raíz del proyecto con la siguiente configuración (modifica los valores según tu entorno):

```
VITE_USE_HTTPS=true

# Configuración de autenticación con Keycloak
VITE_AUTH_PROVIDER=keycloak
VITE_KEYCLOAK_REALM=myapps
VITE_KEYCLOAK_CLIENT_ID=web-myapps-superadm
VITE_KEYCLOAK_URL=https://keycloackdev.myapps.bo
VITE_KEYCLOAK_REDIRECT_URI=https://localhost:5173/login
VITE_KEYCLOAK_LOGOUT_REDIRECT_URI=https://localhost:5173/login

# Configuración de API
VITE_API_MYAPPS_URL=http://10.0.0.16:8080/api/v2
VITE_API_BASE_URL=https://backendgo.myapps.bo
VITE_API_VERSION=/api/v1
```

### ✅ Instalar Dependencias

Utiliza npm para instalar las dependencias:

```
npm install
```

### 🛠️ Ejecución de la Aplicación

Para iniciar la aplicación en modo desarrollo, utiliza el siguiente comando:

```
npm run dev
```

### 📦 Comprobar Paquetes Desactualizados

Para listar las dependencias que no están en la versión más reciente, ejecuta:

```sh
npm outdated
```

#### 🔄 Actualizar Dependencias

Para actualizar las dependencias a la versión indicada en la columna **Wanted**, ejecuta:

```sh
npm update
```

### Run Unit Tests with [Vitest](https://vitest.dev/)

```sh
npm run test:unit
```

### Run End-to-End Tests with [Cypress](https://www.cypress.io/)

```sh
npm run test:e2e:dev
```

This runs the end-to-end tests against the Vite development server.
It is much faster than the production build.

But it's still recommended to test the production build with `test:e2e` before deploying (e.g. in CI environments):

```sh
npm run build
npm run test:e2e
```

### Lint with [ESLint](https://eslint.org/)

```sh
npm run lint
```
