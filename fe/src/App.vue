<template>
	<router-view></router-view>
</template>

<script lang="ts">
	import { defineComponent, onMounted } from "vue";
	import { useMainStore } from "@/stores/main";

	export default defineComponent({
		name: "App",
		setup() {
			const mainStore = useMainStore();

			onMounted(() => {
				mainStore.initSettings();
			});

			return {
				mainStore,
			};
		},
	});
</script>

<style></style>
