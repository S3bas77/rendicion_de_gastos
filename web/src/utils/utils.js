class Utils {
    // ========= NUEVO: alfabetos para IDs cortos ========
    static RANDOM_ALPHABET_BASE62 = '0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ';
    /**
     * Devuelve el usuario de sesión parseado desde localStorage o null. */
    static getUserSession() {
        const user = localStorage.getItem('app-user-info');
        if (!user) return null;
        try {
            return JSON.parse(user);
        } catch (e) {
            console.error('Error al parsear el usuario de sesión:', e);
            return null;
        }
    }

    /**
     * Genera un ID aleatorio de longitud fija usando un alfabeto dado.
     * Usa crypto.getRandomValues si está disponible; si no, cae a Math.random.
     * @param {number} len Longitud (por defecto 6)
     * @param {string} alphabet Alfabeto a usar (por defecto base62)
     * @returns {string}
     */
    static randomId(len = 6, alphabet = Utils.RANDOM_ALPHABET_BASE62) {
        if (!len || len < 1) len = 6;
        if (!alphabet || alphabet.length < 2) alphabet = Utils.RANDOM_ALPHABET_BASE62;

        const out = [];
        const useCrypto =
            typeof globalThis !== 'undefined' && globalThis.crypto && typeof globalThis.crypto.getRandomValues === 'function';

        if (useCrypto) {
            const bytes = new Uint8Array(len);
            globalThis.crypto.getRandomValues(bytes);
            for (let i = 0; i < len; i++) {
                out.push(alphabet[bytes[i] % alphabet.length]);
            }
        } else {
            for (let i = 0; i < len; i++) {
                out.push(alphabet[Math.floor(Math.random() * alphabet.length)]);
            }
        }
        return out.join('');
    }

    /**
     * Genera un ID con prefijo y parte aleatoria corta.
     * @param {string} prefix Prefijo (p.ej. "pro-ext-")
     * @param {number} len Longitud de la parte aleatoria (por defecto 6)
     * @param {string} alphabet Opcional alfabeto
     * @returns {string}
     */
    static generatePrefixedId(prefix, len = 6, alphabet = Utils.RANDOM_ALPHABET_BASE62) {
        return `${prefix}${Utils.randomId(len, alphabet)}`;
    }

    /**
     * Devuelve un Set con los nombres de grupo del usuario (normalizados). */
    static _getUserGroupNamesSet() {
        const session = Utils.getUserSession();
        if (!session || !Array.isArray(session.usuario_grupo)) return new Set();
        const norm = (s) =>
            String(s || '')
                .trim()
                .toUpperCase();
        const names = session.usuario_grupo
            .map((ug) => ug?.grupo?.nombre)
            .filter(Boolean)
            .map(norm);
        return new Set(names);
    }

    /**
     * ¿El usuario pertenece al grupo exacto indicado?
     * @param {string} groupName
     * @returns {boolean}
     */
    static userHasGroup(groupName) {
        if (!groupName) return false;
        const groups = Utils._getUserGroupNamesSet();
        return groups.has(String(groupName).trim().toUpperCase());
    }
    /**
     * Alias sencillo específico para Tesorería.
     * @returns {boolean}

    static isTesoreria() {
        return Utils.userHasGroup('GRUPO_TESORERIA');
    }*/

    /**
     * Calcula la cantidad de días de atraso en base a una fecha de vencimiento.
     * - Si la fecha es anterior a hoy: devuelve el número de días transcurridos desde esa fecha (>= 1).
     * - Si la fecha es igual o posterior a hoy: devuelve 0.
     * @param {Date|string|number|null|undefined} dueDate - Fecha de vencimiento a evaluar.
     * @returns {number} Días de atraso (0 si no hay atraso o fecha inválida).
     */
    static getDelayDays(dueDate) {
        if (!dueDate) return 0;

        const fechaLimite = new Date(dueDate);
        if (isNaN(fechaLimite.getTime())) return 0;

        const hoy = new Date();
        // Normalizamos a solo fecha (sin horas)
        hoy.setHours(0, 0, 0, 0);
        fechaLimite.setHours(0, 0, 0, 0);

        const diffMs = hoy - fechaLimite;
        const diffDias = Math.floor(diffMs / (1000 * 60 * 60 * 24));

        return diffDias > 0 ? diffDias : 0;
    }

    /**
     * Formatea una fecha (día/mes/año) o devuelve cadena vacía si no es válida.
     * @param {Date|null|undefined} value
     * @returns {string}
     */
    static formatDate(value) {
        if (!value || !(value instanceof Date) || isNaN(value.getTime())) {
            return '';
        }
        return value.toLocaleDateString('es-ES', {
            day: '2-digit',
            month: '2-digit',
            year: 'numeric'
        });
    }

    /**
     * Formatea una fecha con hora, minuto y segundo en formato dd/mm/aaaa HH:MM:SS (24h).
     * Si el valor no es un Date válido, devuelve cadena vacía.
     *
     * @param {Date|null|undefined} value - Fecha a formatear.
     * @returns {string} Fecha formateada o cadena vacía.
     */
    static formatDateMinutes = (value) => {
        if (!value || !(value instanceof Date) || isNaN(value.getTime())) {
            return '';
        }
        return value.toLocaleString('es-ES', {
            day: '2-digit',
            month: '2-digit',
            year: 'numeric',
            hour: '2-digit',
            minute: '2-digit',
            //second: '2-digit',
            hour12: false // Usa formato 24h; pon true si prefieres AM/PM
        });
    };

    /**
     * Formatea un número con separador de miles '.'.
     * @param {number|string|null|undefined} value - Número a formatear.
     * @returns {string} Cadena con separador de miles o cadena vacía si no es válido.
     */
    static formatNumber(value) {
        if (value === null || value === undefined || value === '') {
            return '';
        }

        const number = Number(value);
        if (isNaN(number)) {
            return '';
        }

        // Convierte a entero si viene con decimales innecesarios
        const parts = number.toFixed(2).split('.'); // Asegura que tenga 2 decimales
        parts[0] = parts[0].replace(/\B(?=(\d{3})+(?!\d))/g, '.'); // Formatea el número con miles

        return parts.join(',');
    }

    static getSeverityColorEstado = (status) => {
        switch (status) {
            case 'A':       return 'success';
            case 'I':       return 'danger';
            case 'new':     return 'info';
            case 'edi':     return 'warn';
            case 'renewal': return null;
        }
    };

    static buildCodeForm(template, variables) {
        return template.replace(/#(.*?)#/g, (_, key) => {
            return variables[key] ?? `#${key}#`; // si no existe, lo deja igual
        });
    }

    static getUserSession() {
        const user = localStorage.getItem('app-user-info');
        if (user) {
            try {
                return JSON.parse(user);
            } catch (e) {
                console.error('Error al parsear el usuario de sesión:', e);
                return null;
            }
        }
        return null;
    }

    static getUserNameSession() {
        const user = localStorage.getItem('app-user-info');
        if (user) {
            try {
                const { username } = JSON.parse(user);
                // Si nombre_completo está vacío, null o undefined, devolvemos mensaje por defecto
                return username && username.trim() ? username : 'Usuario no encontrado';
            } catch (e) {
                console.error('Error al parsear el usuario de sesión:', e);
                return 'Usuario no encontrado';
            }
        }
        return 'Usuario no encontrado';
    }
    static getRemainingDays(dueDate, { clampToZero = false } = {}) {
        if (!dueDate) return 0;

        const fechaLimite = new Date(dueDate);
        if (isNaN(fechaLimite.getTime())) return 0;

        // Normalizar a fecha (sin horas)
        const hoy = new Date();
        hoy.setHours(0, 0, 0, 0);
        fechaLimite.setHours(0, 0, 0, 0);

        const diffMs = fechaLimite.getTime() - hoy.getTime(); // futuro = positivo
        const diffDias = Math.floor(diffMs / 86_400_000); // 1000*60*60*24

        // clampToZero=true => nunca negativo (si ya venció, devuelve 0)
        return clampToZero ? Math.max(diffDias, 0) : diffDias;
    }
    static isUserGroupAdmin = (groupName) => {
        return groupName === 'GRUPO_ADMIN';
    };

    static ADMIN_GROUPS = ['GRUPO_APROBADOR_DIRECCION', 'GRUPO_TESORERIA', 'GRUPO_CONTABILIDAD', 'GRUPO_ADMIN'];
    static isReasignedGroup = (groupNames = []) => groupNames.some((g) => this.ADMIN_GROUPS.includes(g.grupo.nombre));

    static solicitudValue(data) {
        if (!data) return '(Sin datos)';

        if (data.expense_type === 'NoReembolsable') {
            return data.beneficiary?.name ? `${data.beneficiary.name} - ${data.title}` : '(Sin beneficiario)';
        } else if (data.expense_type === 'Reembolsable') {
            return data.client?.customer_name ? `${data.client.customer_name} - ${data.title}` : '(Sin cliente)';
        } else {
            return '(Sin beneficiario)';
        }
    }
    static encodeQuery(obj) {
        return btoa(JSON.stringify(obj));
    }

    static decodeQuery(str) {
        try {
            return JSON.parse(atob(str));
        } catch {
            return null;
        }
    }
}

export default Utils;
