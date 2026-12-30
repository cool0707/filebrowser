import { onBeforeUnmount, onMounted, reactive, readonly } from "vue";

const RESIZES = "interactive-widget=resizes-content";

/** Part of the page that a screen keyboard covers, and how far the page was moved up for it */
export function keyboardSpace(pageHeight: number, view: Pick<VisualViewport, "height" | "offsetTop" | "scale">) {
  // Zoomed in, the visible part is smaller without any keyboard
  if (Math.abs(view.scale - 1) > 0.01) return { covered: 0, moved: 0 };
  return {
    covered: Math.max(0, Math.round(pageHeight - view.height)),
    moved: Math.max(0, Math.round(view.offsetTop)),
  };
}

/**
 * Keeps a page above the screen keyboard while the component is there. By default phones lay the
 * keyboard over the page and let the user move the page, toolbars included, to reach its end.
 * Browsers that can are told to make the page smaller instead. For the others (Safari) the
 * component has to leave out the space returned here, which is 0 everywhere else.
 */
export function useKeyboardSpace() {
  const space = reactive({ covered: 0, moved: 0 });
  let meta: HTMLMetaElement | null = null;
  let before = "";

  function update() {
    const view = window.visualViewport;
    if (view) Object.assign(space, keyboardSpace(document.documentElement.clientHeight, view));
  }

  onMounted(() => {
    meta = document.querySelector<HTMLMetaElement>('meta[name="viewport"]');
    if (meta) {
      before = meta.content;
      meta.content = `${before}, ${RESIZES}`;
    }
    window.visualViewport?.addEventListener("resize", update);
    window.visualViewport?.addEventListener("scroll", update);
    update();
  });

  onBeforeUnmount(() => {
    if (meta) meta.content = before;
    window.visualViewport?.removeEventListener("resize", update);
    window.visualViewport?.removeEventListener("scroll", update);
  });

  return readonly(space);
}
