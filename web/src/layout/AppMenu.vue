<template>
    <ul class="layout-menu">
        <!--<li class="layout-menu-avatar">
            <div class="flex">
                <Avatar src="/src/assets/images/generic-avatar.png" class="mr-2 mt-2" size="xlarge" shape="circle" />
                <div class="flex flex-col justify-center pl-2">
                    <span class="text-900 font-bold line-height-3 truncate max-w-[10rem]" title="Javier Oliveira Mosquera">
                        Javier Oliveira Mosquera
                    </span>
                    <span class="text-500 line-height-3 pt-2">javi.oliver@gmail.com</span>
                </div>
            </div>
        </li>
        <li class="menu-separator">
            <Divider><label class="text-surface-500 dark:text-surface-0"></label></Divider>
        </li>-->

        <template v-for="(item, i) in menu" :key="item">
            <app-menu-item v-if="!item.separator" :item="item" :index="i"></app-menu-item>
        </template>
    </ul>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import AppMenuItem from './AppMenuItem.vue';
import servicesPermisos from '@/modules/adm/services/PermisosServices';

const user = JSON.parse(localStorage.getItem('app-user-info'));

const menu = ref([]);

onMounted(async () => {
    await cargarListaPermisos();
});

async function cargarListaPermisos() {
    try {
        const resp = await servicesPermisos.getByUserName(user.username);
        //const resp = await servicesPermisos.getAll()
        const lista = resp.data?.data ?? resp.data ?? (Array.isArray(resp) ? resp : []);

        // Filtrar: sólo menús activos (ignorando tipo 'A')
        const listaMenus = (Array.isArray(lista) ? lista : []).filter((p) => {
            const tipo = (p.tipo ?? 'M').toString().trim().toUpperCase();
            const estado = (p.estado ?? 'A').toString().trim().toUpperCase();
            return estado === 'A' && tipo !== 'A';
        });

        const tree = buildTree(listaMenus);
        menu.value = mapTreeToMenu(tree);
    } catch (e) {
        console.error('Error cargando permisos:', e);
    }
}

function buildTree(list = []) {
    const map = {};
    const roots = [];

    list.forEach((item) => {
        map[item.id] = { id: item.id, data: item, children: [] };
    });

    list.forEach((item) => {
        if (item.id_padre && map[item.id_padre]) {
            map[item.id_padre].children.push(map[item.id]);
        } else {
            roots.push(map[item.id]);
        }
    });

    function sortRec(nodes) {
        nodes.sort((a, b) => a.data.orden - b.data.orden);
        nodes.forEach((n) => sortRec(n.children));
    }
    sortRec(roots);

    return roots;
}

function mapTreeToMenu(nodes) {
    return nodes.map((node) => {
        const { nombre, icono, ruta } = node.data;
        const mi = { label: nombre, icon: icono };
        if (ruta) {
            mi.to = ruta;
        }
        // SI TIENE HIJOS
        if (node.children.length) {
            mi.items = mapTreeToMenu(node.children);
            mi.styleClass = 'font-bold';
        }
        return mi;
    });
}
</script>
