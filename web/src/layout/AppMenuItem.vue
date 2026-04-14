<script setup>
import { ref, onBeforeMount, watch, computed } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { useLayout } from '@/layout/composables/layout';

const props = defineProps({ item: Object, index: Number, root: { type: Boolean, default: true }, parentItemKey: String });
const router = useRouter();
const route = useRoute();
const { layoutState, setActiveMenuItem } = useLayout();

const isActiveMenu = ref(false);
const itemKey = ref('');

const isActiveRoute = computed(() => {
    if (!props.item.to) return false;
    return route.path === props.item.to; // solo exacto
});

// si un padre tiene algún hijo activo, mantén abierto el submenú
const hasActiveChild = computed(
    () =>
        Array.isArray(props.item.items) &&
        props.item.items.some((ch) => ch.to && (route.path === ch.to || route.path.startsWith(ch.to + '/')))
);

onBeforeMount(() => {
    itemKey.value = props.parentItemKey ? `${props.parentItemKey}-${props.index}` : String(props.index);
    const active = layoutState.activeMenuItem;
    const isExact = active === itemKey.value;
    const isNested = Boolean(active && active.startsWith(`${itemKey.value}-`));
    isActiveMenu.value = isExact || isNested || hasActiveChild.value;
});

watch(
    () => route.fullPath,
    () => {
        if (props.root && hasActiveChild.value) setActiveMenuItem(itemKey.value);
        if (hasActiveChild.value) isActiveMenu.value = true;
    }
);

function toggleMenu(e) {
    e.preventDefault();
    isActiveMenu.value = !isActiveMenu.value;
    if (props.root) setActiveMenuItem(isActiveMenu.value ? itemKey.value : '');
}
function leafClick(e) {
    e.preventDefault();
    if (props.item.to) router.push({ path: props.item.to });
    else if (props.item.url) window.location.href = props.item.url;
}
</script>

<template>
    <li :class="[{ 'layout-root-menuitem': root, 'active-menuitem': isActiveMenu }, item.styleClass]">
        <template v-if="item.items && item.items.length">
            <button
                type="button"
                class="flex items-center p-2 layout-menuitem-root-text font-bold w-full"
                :class="{ 'active-route': hasActiveChild }"
                @click="toggleMenu"
            >
                <i v-if="item.icon" :class="item.icon" class="layout-menuitem-icon mr-2" />
                <span class="layout-menuitem-text text-left">{{ item.label }}</span>
                <i class="pi pi-fw pi-angle-down layout-submenu-toggler ml-auto"></i>
            </button>
            <ul v-show="isActiveMenu" class="layout-submenu">
                <app-menu-item
                    v-for="(child, idx) in item.items"
                    :key="idx"
                    :item="child"
                    :index="idx"
                    :root="false"
                    :parentItemKey="itemKey"
                />
            </ul>
        </template>

        <template v-else>
            <button
                type="button"
                class="flex items-center p-2 layout-menuitem-root-text w-full"
                :class="{ 'active-route': isActiveRoute }"
                @click="leafClick"
            >
                <i v-if="item.icon" :class="item.icon" class="layout-menuitem-icon mr-2" />
                <span class="layout-menuitem-text text-left">{{ item.label }}</span>
            </button>
        </template>
    </li>
</template>
