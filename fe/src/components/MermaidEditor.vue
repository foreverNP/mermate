<template>
	<codemirror v-model="code" :extensions="extensions" @update:modelValue="updateCode" />
</template>

<script lang="ts">
	import { defineComponent, ref, watch } from "vue";
	import { Codemirror } from "vue-codemirror";
	import { mermaid } from "codemirror-lang-mermaid";
	import { basicSetup } from "codemirror";
	import type { Extension } from "@codemirror/state";

	export default defineComponent({
		name: "MermaidEditor",
		components: {
			Codemirror,
		},
		props: {
			modelValue: {
				type: String,
				required: true,
			},
		},
		setup(props, { emit }) {
			const code = ref(props.modelValue);

			const extensions: Extension[] = [basicSetup, mermaid()];

			const updateCode = (newCode: string): void => {
				emit("update:modelValue", newCode);
			};

			watch(
				() => props.modelValue,
				newValue => {
					if (newValue !== code.value) {
						code.value = newValue;
					}
				}
			);

			return {
				code,
				extensions,
				updateCode,
			};
		},
	});
</script>
