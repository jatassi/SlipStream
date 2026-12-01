import type { IconName } from "../ui/icon";
import type { WorksContentTypeIcon } from "../api/gen/model";

export const contentTypeIcons = {
  film: "film",
  tv: "tv",
  note: "music",
  "open-book": "book",
  headphones: "headphones",
  panels: "layout",
  image: "image",
  shapes: "shapes",
} as const satisfies Record<WorksContentTypeIcon, IconName>;
