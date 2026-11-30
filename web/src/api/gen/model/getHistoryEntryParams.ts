import type { GetHistoryEntryHourCycle } from "./getHistoryEntryHourCycle.ts";

export type GetHistoryEntryParams = {
  /**
   * The IANA time zone the clock times are worded in, such as Europe/London
   */
  zone: string;
  /**
   * The reader's hour cycle: h12 words 2:02 PM, h23 words 14:02
   */
  hourCycle?: GetHistoryEntryHourCycle;
};
