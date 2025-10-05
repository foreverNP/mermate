import { createRouter, createWebHistory, type RouteRecordRaw } from "vue-router";
import LoginView from "@/views/LoginView.vue";
import MainView from "@/views/MainView.vue";
import { ROUTES, ROUTE_NAMES } from "@/constants/routes";
import { useMainStore } from "@/stores/main";

const routes: RouteRecordRaw[] = [
	{
		path: ROUTES.LOGIN,
		name: ROUTE_NAMES.LOGIN,
		component: LoginView,
	},
	{
		path: ROUTES.CHAT,
		name: ROUTE_NAMES.CHAT,
		component: MainView,
		meta: {
			requiresAuth: true,
		},
	},
	// Catch-all route for unknown paths - redirects to CHAT
	{
		path: "/:pathMatch(.*)*",
		redirect: ROUTES.CHAT,
	},
];

const router = createRouter({
	history: createWebHistory(),
	routes,
});

// Navigation guard
router.beforeEach((to, from, next) => {
	const store = useMainStore();

	if (to.meta.requiresAuth) {
		if (!store.tokens) {
			next({ path: ROUTES.LOGIN });
		} else {
			next();
		}
	} else {
		next();
	}
});

export default router;
