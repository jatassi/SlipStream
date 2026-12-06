/**
 * Why a stuck file waits for you, when its subtitle's state can't tell it
 * @nullable
 */
export type SubtitlesWantReportReason = "reported_again" | "has_subtitle" | "not_wanted" | null;
