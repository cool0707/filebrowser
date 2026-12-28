// What `vue` is in the unit tests: `createApp` can mount Vapor components, as in main.ts
import { createApp as createVueApp, vaporInteropPlugin } from "vue/dist/vue.esm-bundler.js";

export * from "vue/dist/vue.esm-bundler.js";

export const createApp: typeof createVueApp = (...args) => createVueApp(...args).use(vaporInteropPlugin);
