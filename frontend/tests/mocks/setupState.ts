import { type Component, createVaporApp, vaporInteropPlugin } from "vue";

/**
 * Mounts a component and gives access to what its `<script setup>` declares, which is
 * private otherwise. With `render: false` only the script runs.
 */
export function mountSetup(
  component: Component,
  props: Record<string, unknown> = {},
  { root = document.createElement("div"), render = true }: { root?: Element; render?: boolean } = {},
) {
  const target = render ? component : { ...component, render: () => [] };
  const app = createVaporApp(target as Parameters<typeof createVaporApp>[0], props);
  app.use(vaporInteropPlugin);
  app.mount(root);
  // biome-ignore lint/suspicious/noExplicitAny: the names depend on the component
  const { setupState } = (app as any)._instance;
  return { app, root, state: setupState };
}
