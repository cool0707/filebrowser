import i18n from "@/i18n/index.ts";
import { getters, mutations } from "@/store/index.ts";

const SEEN_KEY = "seenHalloweenMessage";

/** Tells once that the theme is there for the day, with a way to turn it off. */
export function showHalloweenNotice() {
  if (getters.eventTheme() !== "halloween" || localStorage.getItem(SEEN_KEY)) return;
  const { t } = i18n.global;
  const dismiss = () => {
    localStorage.setItem(SEEN_KEY, "true");
    mutations.closeTopPrompt();
  };
  mutations.showPrompt({
    name: "generic",
    pinned: true,
    props: {
      title: t("prompts.halloweenTitle"),
      body: t("prompts.halloweenBody"),
      buttons: [
        { label: t("general.close", { suffix: "" }), action: dismiss },
        {
          label: t("general.disable"),
          action: () => {
            mutations.disableEventThemes();
            dismiss();
          },
          primary: true,
        },
      ],
    },
  });
}
