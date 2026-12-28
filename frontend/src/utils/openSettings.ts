import { router } from "@/router/index.ts";
import { getters, mutations, state } from "@/store/index.ts";

/** Opens the settings and remembers the open file or folder, so closing them leads back to it */
export function openSettings(): void {
  mutations.setPreviousHistoryItem({
    name: state.req.name ?? "",
    source: state.req.source ?? "",
    path: state.req.path ?? "",
    isShare: getters.isShare(),
  });
  void router.push({ path: "/settings" });
  mutations.closeTopPrompt();
}
