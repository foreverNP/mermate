<template>
	<div class="flex flex-col h-full bg-base-100">
		<!-- Panel with buttons -->
		<div v-if="lastDiagram" class="p-2 flex items-center justify-end">
			<button class="btn btn-secondary" @click="toggleEdit">
				{{ isEditing ? "Показать диаграмму" : "Редактировать код" }}
			</button>

			<button class="btn btn-primary ml-2" @click="downloadAsSvg">SVG</button>
		</div>

		<div class="flex-1 overflow-auto p-4">
			<!-- If there is a diagram -->
			<div v-if="lastDiagram">
				<div v-if="!isEditing">
					<vue-mermaid-string
						:value="lastDiagram"
						:options="mermaidOptions"
						class="mermaid flex justify-center items-center w-full h-full"
						@parse-error="handleParseError" />
					<div v-if="parseError" class="text-red-500 mt-2">Ошибка рендеринга диаграммы: {{ parseError }}</div>
				</div>

				<!-- Editor -->
				<div v-else>
					<MermaidEditor v-model="diagramCode" class="w-full h-64" />

					<div class="mt-2 flex gap-2 items-center">
						<button class="btn b tn-accent" @click="applyChanges">Применить</button>
						<!-- Show error if any -->
						<div v-if="parseError" class="text-red-500">Ошибка рендеринга диаграммы: {{ parseError }}</div>
					</div>
				</div>
			</div>

			<!-- If there is no diagram at all -->
			<div v-else class="flex justify-center items-center h-full">Нет диаграммы в текущем чате.</div>
		</div>
	</div>
</template>

<script lang="ts">
	import { computed, ref, watch, defineComponent } from "vue";
	import type { ComputedRef, Ref } from "vue";
	import { useMainStore } from "@/stores/main";
	import VueMermaidString from "vue-mermaid-string";
	import MermaidEditor from "@/components/MermaidEditor.vue";
	import type { Chat, Message } from "@/models/models";

	interface MermaidOptions {
		theme: string;
		flowchart: {
			curve: string;
		};
	}

	export default defineComponent({
		name: "DiagramWindow",
		components: {
			VueMermaidString,
			MermaidEditor,
		},
		setup() {
			const mainStore = useMainStore();
			const parseError: Ref<string | null> = ref(null);

			const mermaidOptions: MermaidOptions = {
				theme: "default", // 'default', 'dark', 'forest', 'neutral', 'base'
				flowchart: {
					curve: "basis", // 'linear', 'basis', 'cardinal', 'step'
				},
			};

			const currentChat: ComputedRef<Chat | null> = computed(() => mainStore.currentChat);

			// Use selected diagram message if set, otherwise fallback to last diagram message
			const selectedDiagramMessage: ComputedRef<Message | null> = computed(() => mainStore.selectedDiagramMessage);

			const lastDiagramMessage: ComputedRef<Message | null> = computed(() => {
				if (selectedDiagramMessage.value) return selectedDiagramMessage.value;
				if (!currentChat.value) return null;
				const reversed = [...currentChat.value.messages].reverse();
				return reversed.find(msg => msg.diagram) || null;
			});

			// Достаем сам код диаграммы из последнего сообщения
			const lastDiagram: ComputedRef<string | null> = computed(() => lastDiagramMessage.value?.diagram || null);

			const isEditing: Ref<boolean> = ref(false);

			// Текстовая копия кода, чтобы юзер мог редактировать
			const diagramCode: Ref<string> = ref("");

			// Когда "lastDiagram" меняется (или при первом рендере), подгружаем в "diagramCode"
			watch(
				() => lastDiagram.value,
				newVal => {
					// Обнуляем parseError и берём актуальный код
					parseError.value = null;
					diagramCode.value = newVal || "";
				},
				{ immediate: true }
			);

			// Clear selected diagram message if chat changes
			watch(
				() => currentChat.value?.id,
				() => {
					mainStore.setSelectedDiagramMessage(null);
				}
			);

			const toggleEdit = (): void => {
				isEditing.value = !isEditing.value;
			};

			const applyChanges = (): void => {
				if (!lastDiagramMessage.value) return;
				// Обновляем диаграмму в сообщении
				lastDiagramMessage.value.diagram = diagramCode.value;
				parseError.value = null;

				// Возвращаемся в режим просмотра
				isEditing.value = false;
			};

			const handleParseError = (error: Error): void => {
				parseError.value = error.message || "Неизвестная ошибка при парсинге диаграммы.";
			};

			const downloadAsSvg = (): void => {
				const svgElement = document.querySelector(".mermaid svg");
				if (!svgElement) {
					console.warn("SVG-диаграмма не найдена.");
					return;
				}
				const serializer = new XMLSerializer();
				let svgString = serializer.serializeToString(svgElement);

				if (!svgString.includes('xmlns="http://www.w3.org/2000/svg"')) {
					svgString = svgString.replace("<svg ", '<svg xmlns="http://www.w3.org/2000/svg" ');
				}

				const blob = new Blob([svgString], {
					type: "image/svg+xml;charset=utf-8",
				});
				const url = URL.createObjectURL(blob);

				const downloadLink = document.createElement("a");
				downloadLink.href = url;
				downloadLink.download = "diagram.svg";
				document.body.appendChild(downloadLink);
				downloadLink.click();
				document.body.removeChild(downloadLink);

				URL.revokeObjectURL(url);
			};

			return {
				mermaidOptions,
				parseError,
				handleParseError,
				currentChat,
				selectedDiagramMessage,
				lastDiagramMessage,
				lastDiagram,
				isEditing,
				diagramCode,
				toggleEdit,
				applyChanges,
				downloadAsSvg,
			};
		},
	});
</script>

<style scoped></style>
