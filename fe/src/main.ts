import { createApp } from "vue";
import App from "./App.vue";
import router from "./router";
import { createPinia } from "pinia";
import VueMermaidString from "vue-mermaid-string";

import "./assets/app.css";

const app = createApp(App);

app.component("VueMermaidString", VueMermaidString);
app.use(router);
app.use(createPinia());

app.mount("#app");
